package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tuanldas/claude-worktree/internal/claude"
	"github.com/tuanldas/claude-worktree/internal/config"
	"github.com/tuanldas/claude-worktree/internal/git"
	"github.com/tuanldas/claude-worktree/internal/storage"
)

var restoreCmd = &cobra.Command{
	Use:   "restore <backup-path>",
	Short: "Restore sessions from a backup",
	Long:  `Restores session data from a backup directory. Restores all branches or a specific one with --branch.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runRestore,
}

func init() {
	rootCmd.AddCommand(restoreCmd)
	restoreCmd.Flags().String("branch", "", "restore only this branch")
}

func runRestore(cmd *cobra.Command, args []string) error {
	backupDir := args[0]
	branch, _ := cmd.Flags().GetString("branch")
	runner := git.DefaultRunner{}

	repoRoot, err := git.GetRepoRoot(runner)
	if err != nil {
		return fmt.Errorf("not a git repository")
	}
	projectName := config.ProjectNameFromPath(repoRoot)

	targetBranch := ""
	if branch != "" {
		targetBranch = claude.SanitizeBranchName(branch)
	}

	result, err := storage.RestoreBackup(projectName, backupDir, targetBranch)
	if err != nil {
		return fmt.Errorf("restoring backup: %w", err)
	}

	if len(result.Branches) == 0 {
		fmt.Println("[!] No branches restored")
		return nil
	}

	fmt.Println("[OK] Backup restored")
	for _, b := range result.Branches {
		fmt.Printf("     %s: %d files, %d dirs copied", b.Name, b.CopiedFiles, b.CopiedDirs)
		if b.SkippedFiles > 0 {
			fmt.Printf(" (%d skipped)", b.SkippedFiles)
		}
		fmt.Println()
	}
	return nil
}
