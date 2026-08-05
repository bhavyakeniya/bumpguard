package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "bumpguard",
	Short: "Upgrade preflight for your observability stack",
	Long: `bumpguard checks whether a new version of a component is safe to
upgrade to: it applies a stability age gate, walks the breaking changes on
the upgrade path, and cross-references them against what your stack
actually uses. The final merge is always yours.`,
	SilenceUsage: true,
}

// Execute runs the CLI. Exit codes: 0 clear, 1 blocked, 2 error.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(2)
	}
}
