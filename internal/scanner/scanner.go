package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"loki-label-cardinality-checker/internal/component"
	"loki-label-cardinality-checker/internal/report"
	"loki-label-cardinality-checker/internal/rules"
)

type Options struct {
	File      string
	Dir       string
	Component string
}

var supportedExtensions = map[string]struct{}{
	".yaml":  {},
	".yml":   {},
	".alloy": {},
	".river": {},
	".json":  {},
}

func Scan(opts Options) (report.Result, error) {
	collector := rules.NewCollector()
	scannedFiles := 0

	if opts.File != "" {
		findings, err := scanFile(opts.File, opts.Component)
		if err != nil {
			return report.Result{}, err
		}
		collector.AddAll(findings)
		scannedFiles = 1
	} else {
		err := filepath.WalkDir(opts.Dir, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				name := entry.Name()
				if name == ".git" || name == "vendor" || name == "node_modules" {
					return filepath.SkipDir
				}
				return nil
			}
			if !SupportedFile(path) {
				return nil
			}
			findings, err := scanFile(path, opts.Component)
			if err != nil {
				return err
			}
			collector.AddAll(findings)
			scannedFiles++
			return nil
		})
		if err != nil {
			return report.Result{}, err
		}
	}

	rules.Sort(collector.Findings)
	return report.NewResult(scannedFiles, collector.Findings), nil
}

func scanFile(path string, componentOption string) ([]rules.Finding, error) {
	if !SupportedFile(path) {
		return nil, fmt.Errorf("unsupported file type: %s", path)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	detected := component.Detect(path, content, componentOption)
	return scanContent(path, content, detected), nil
}

func SupportedFile(path string) bool {
	_, ok := supportedExtensions[strings.ToLower(filepath.Ext(path))]
	return ok
}

func scanContent(path string, content []byte, detected string) []rules.Finding {
	collector := rules.NewCollector()
	ext := strings.ToLower(filepath.Ext(path))

	switch detected {
	case component.Promtail:
		collector.AddAll(scanYAML(path, content, detected))
		collector.AddAll(scanText(path, content, detected))
	case component.Alloy:
		collector.AddAll(scanText(path, content, detected))
	case component.Loki:
		if ext == ".yaml" || ext == ".yml" {
			collector.AddAll(scanYAML(path, content, detected))
		}
		collector.AddAll(scanText(path, content, detected))
	default:
		switch ext {
		case ".yaml", ".yml":
			collector.AddAll(scanYAML(path, content, detected))
		case ".json":
			collector.AddAll(scanJSON(path, content, detected))
		}
		collector.AddAll(scanText(path, content, detected))
	}

	rules.Sort(collector.Findings)
	return collector.Findings
}
