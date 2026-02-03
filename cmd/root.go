package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "claude-worktree",
	Short: "Manage Claude Code sessions across git worktrees",
	Long: `claude-worktree creates persistent session storage with symlinks
so that deleting a worktree preserves conversation history
and sessions can be merged back to the main branch.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "[X] %s\n", err)
		os.Exit(1)
	}
}

// SetVersion sets the version string displayed by --version.
func SetVersion(v string) {
	rootCmd.Version = v
}

func init() {
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose output")
}
