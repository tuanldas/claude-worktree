package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tuanldas/claude-worktree/internal/claude"
	"github.com/tuanldas/claude-worktree/internal/config"
	"github.com/tuanldas/claude-worktree/internal/git"
	"github.com/tuanldas/claude-worktree/internal/storage"
)

var removeCmd = &cobra.Command{
	Use:   "remove <path>",
	Short: "Remove a worktree and optionally merge sessions to main",
	Long: `Removes a git worktree. By default, sessions are merged to the main branch's
persistent storage before removal.`,
	Args: cobra.ExactArgs(1),
	RunE: runRemove,
}

func init() {
	rootCmd.AddCommand(removeCmd)
	removeCmd.Flags().Bool("no-merge", false, "don't merge sessions to main branch")
	removeCmd.Flags().BoolP("force", "f", false, "force remove (uncommitted changes)")
	removeCmd.Flags().Bool("clean", false, "remove persistent storage after merge")
}

func runRemove(cmd *cobra.Command, args []string) error {
	noMerge, _ := cmd.Flags().GetBool("no-merge")
	force, _ := cmd.Flags().GetBool("force")
	clean, _ := cmd.Flags().GetBool("clean")

	runner := git.DefaultRunner{}

	// 1. Validate
	repoRoot, err := git.GetRepoRoot(runner)
	if err != nil {
		return fmt.Errorf("not a git repository")
	}

	worktreePath, err := resolveAbsPath(args[0])
	if err != nil {
		return fmt.Errorf("resolving path: %w", err)
	}

	projectName := config.ProjectNameFromPath(repoRoot)

	// 2. Determine branch from worktree
	branch, err := git.BranchFromWorktree(runner, worktreePath)
	if err != nil {
		return fmt.Errorf("determining branch for worktree: %w", err)
	}
	sanitizedBranch := claude.SanitizeBranchName(branch)

	// 3. Read project config
	projectCfg, err := config.ReadProjectConfig(projectName)
	if err != nil && !errors.Is(err, config.ErrNotFound) {
		return fmt.Errorf("reading project config: %w", err)
	}

	mainBranch := "main"
	if projectCfg != nil {
		mainBranch = claude.SanitizeBranchName(projectCfg.MainBranch)
	}

	// 4. Merge sessions (unless --no-merge or same as main)
	if !noMerge && sanitizedBranch != mainBranch {
		srcDir, err := storage.PersistentDir(projectName, sanitizedBranch)
		if err != nil {
			return fmt.Errorf("resolving source dir: %w", err)
		}
		dstDir, err := storage.PersistentDir(projectName, mainBranch)
		if err != nil {
			return fmt.Errorf("resolving destination dir: %w", err)
		}

		fmt.Printf("[i] Merging sessions from %s to %s...\n", sanitizedBranch, mainBranch)
		result, err := storage.MergeSessions(srcDir, dstDir)
		if err != nil {
			return fmt.Errorf("merging sessions: %w", err)
		}

		if len(result.CopiedFiles) > 0 || len(result.CopiedDirs) > 0 {
			var parts []string
			for _, f := range result.CopiedFiles {
				parts = append(parts, f)
			}
			for _, d := range result.CopiedDirs {
				parts = append(parts, d+"/")
			}
			fmt.Printf("    Copied: %s\n", strings.Join(parts, ", "))
		}
		if len(result.SkippedFiles) > 0 {
			fmt.Printf("    Skipped (already exist): %s\n", strings.Join(result.SkippedFiles, ", "))
		}
	}

	// 5. Remove symlink
	if err := storage.RemoveSymlink(worktreePath); err != nil {
		fmt.Fprintf(os.Stderr, "[!] Warning: could not remove symlink: %s\n", err)
	}

	// 6. Git worktree remove
	if err := git.WorktreeRemove(runner, worktreePath, force); err != nil {
		return err
	}

	// 7. Optionally clean persistent dir
	if clean {
		persistDir, err := storage.PersistentDir(projectName, sanitizedBranch)
		if err == nil {
			os.RemoveAll(persistDir)
			fmt.Printf("[i] Cleaned persistent storage for %s\n", sanitizedBranch)
		}
	}

	fmt.Printf("[OK] Worktree removed: %s\n", args[0])
	return nil
}
