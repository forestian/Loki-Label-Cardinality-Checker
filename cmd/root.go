package cmd

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:           "loki-label-checker",
	Short:         "Analyze Loki configuration files for risky label cardinality choices",
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(newCheckCmd())
	rootCmd.AddCommand(newVersionCmd())
}
