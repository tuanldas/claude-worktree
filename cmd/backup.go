package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tuanldas/claude-worktree/internal/claude"
	"github.com/tuanldas/claude-worktree/internal/config"
	"github.com/tuanldas/claude-worktree/internal/git"
	"github.com/tuanldas/claude-worktree/internal/storage"
)

var backupCmd = &cobra.Command{
	Use:   "backup [branch]",
	Short: "Backup session data",
	Long:  `Creates a timestamped backup of session data. Backs up a specific branch or all branches with --all.`,
	Args:  cobra.MaximumNArgs(1),
	RunE:  runBackup,
}

func init() {
	rootCmd.AddCommand(backupCmd)
	backupCmd.Flags().Bool("all", false, "backup all branches")
}

func runBackup(cmd *cobra.Command, args []string) error {
	all, _ := cmd.Flags().GetBool("all")
	runner := git.DefaultRunner{}

	repoRoot, err := git.GetRepoRoot(runner)
	if err != nil {
		return fmt.Errorf("not a git repository")
	}
	projectName := config.ProjectNameFromPath(repoRoot)

	var branches []string
	if len(args) > 0 {
		branches = []string{claude.SanitizeBranchName(args[0])}
	} else if !all {
		// Default: backup current branch
		currentBranch, err := git.GetCurrentBranch(runner)
		if err != nil {
			return fmt.Errorf("detecting current branch: %w", err)
		}
		branches = []string{claude.SanitizeBranchName(currentBranch)}
	}
	// If --all, branches stays nil -> CreateBackup backs up everything

	result, err := storage.CreateBackup(projectName, branches)
	if err != nil {
		return fmt.Errorf("creating backup: %w", err)
	}

	// Format output
	var parts []string
	for _, b := range result.Metadata.Branches {
		parts = append(parts, fmt.Sprintf("%s (%d sessions)", b.Name, b.SessionCount))
	}

	fmt.Printf("[OK] Backup: %s\n", result.BackupDir)
	fmt.Printf("     %s\n", strings.Join(parts, ", "))
	return nil
}
