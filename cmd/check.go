package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"loki-label-cardinality-checker/internal/component"
	"loki-label-cardinality-checker/internal/report"
	"loki-label-cardinality-checker/internal/risk"
	"loki-label-cardinality-checker/internal/scanner"
)

type checkOptions struct {
	file       string
	dir        string
	format     string
	output     string
	failOnRisk string
	component  string
}

func newCheckCmd() *cobra.Command {
	opts := checkOptions{
		format:     "text",
		failOnRisk: "none",
		component:  "auto",
	}

	cmd := &cobra.Command{
		Use:   "check",
		Short: "Scan Loki-related configuration files for risky labels",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateCheckOptions(opts); err != nil {
				return err
			}

			result, err := scanner.Scan(scanner.Options{
				File:      opts.file,
				Dir:       opts.dir,
				Component: opts.component,
			})
			if err != nil {
				return err
			}

			out, err := report.Render(result, opts.format)
			if err != nil {
				return err
			}

			if opts.output != "" {
				if err := os.WriteFile(opts.output, out, 0644); err != nil {
					return fmt.Errorf("write output: %w", err)
				}
			} else {
				fmt.Fprint(cmd.OutOrStdout(), string(out))
			}

			if risk.ShouldFail(result.Findings, opts.failOnRisk) {
				return fmt.Errorf("risk threshold exceeded: %s", opts.failOnRisk)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&opts.file, "file", "", "configuration file to scan")
	cmd.Flags().StringVar(&opts.dir, "dir", "", "directory to scan recursively")
	cmd.Flags().StringVar(&opts.format, "format", "text", "output format: text, json, or markdown")
	cmd.Flags().StringVar(&opts.output, "output", "", "write report to a file")
	cmd.Flags().StringVar(&opts.failOnRisk, "fail-on-risk", "none", "exit non-zero when findings meet this risk: none, low, medium, or high")
	cmd.Flags().StringVar(&opts.component, "component", "auto", "component type: auto, promtail, alloy, loki, or generic")

	return cmd
}

func validateCheckOptions(opts checkOptions) error {
	if opts.file == "" && opts.dir == "" {
		return errors.New("either --file or --dir is required")
	}
	if opts.file != "" && opts.dir != "" {
		return errors.New("--file and --dir cannot both be provided")
	}
	if !report.ValidFormat(opts.format) {
		return fmt.Errorf("invalid format %q: must be text, json, or markdown", opts.format)
	}
	if !component.Valid(opts.component) {
		return fmt.Errorf("invalid component %q: must be auto, promtail, alloy, loki, or generic", opts.component)
	}
	if !risk.ValidThreshold(opts.failOnRisk) {
		return fmt.Errorf("invalid fail-on-risk %q: must be none, low, medium, or high", opts.failOnRisk)
	}
	if opts.file != "" {
		info, err := os.Stat(opts.file)
		if err != nil {
			return fmt.Errorf("file does not exist: %s", opts.file)
		}
		if info.IsDir() {
			return fmt.Errorf("--file points to a directory: %s", opts.file)
		}
	}
	if opts.dir != "" {
		info, err := os.Stat(opts.dir)
		if err != nil {
			return fmt.Errorf("dir does not exist: %s", opts.dir)
		}
		if !info.IsDir() {
			return fmt.Errorf("--dir points to a file: %s", opts.dir)
		}
	}
	if opts.output != "" {
		parent := filepath.Dir(opts.output)
		if parent != "." {
			if info, err := os.Stat(parent); err != nil || !info.IsDir() {
				return fmt.Errorf("output directory does not exist: %s", parent)
			}
		}
	}
	return nil
}
