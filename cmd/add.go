package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tuanldas/claude-worktree/internal/claude"
	"github.com/tuanldas/claude-worktree/internal/config"
	"github.com/tuanldas/claude-worktree/internal/git"
	"github.com/tuanldas/claude-worktree/internal/storage"
)

var addCmd = &cobra.Command{
	Use:   "add <path> [branch]",
	Short: "Create a worktree with persistent Claude sessions",
	Long: `Creates a git worktree and sets up persistent session storage
so Claude Code sessions are preserved across worktree lifecycle.`,
	Args: cobra.RangeArgs(1, 2),
	RunE: runAdd,
}

func init() {
	rootCmd.AddCommand(addCmd)
}

func runAdd(cmd *cobra.Command, args []string) error {
	runner := git.DefaultRunner{}

	// 1. Validate: must be in a git repo
	repoRoot, err := git.GetRepoRoot(runner)
	if err != nil {
		return fmt.Errorf("not a git repository\n      Try: run from inside a git repo")
	}

	// 2. Parse args
	worktreePath, err := filepath.Abs(args[0])
	if err != nil {
		return fmt.Errorf("resolving path: %w", err)
	}

	var branch string
	if len(args) > 1 {
		branch = args[1]
	} else {
		branch = filepath.Base(worktreePath)
	}
	sanitizedBranch := claude.SanitizeBranchName(branch)
	projectName := config.ProjectNameFromPath(repoRoot)

	// 3. Git worktree add
	if err := git.WorktreeAdd(runner, worktreePath, branch); err != nil {
		return err
	}

	// 4. Ensure persistent dir for new branch
	persistentDir, err := storage.EnsurePersistentDir(projectName, sanitizedBranch)
	if err != nil {
		return fmt.Errorf("creating persistent storage: %w", err)
	}

	// 5. First-time project setup
	_, cfgErr := config.ReadProjectConfig(projectName)
	if errors.Is(cfgErr, config.ErrNotFound) {
		if err := firstTimeSetup(runner, repoRoot, projectName); err != nil {
			// Non-fatal: the worktree is already created
			fmt.Fprintf(os.Stderr, "[!] First-time setup warning: %s\n", err)
		}
	}

	// 6. Create symlink for the new worktree
	if err := storage.CreateSymlink(worktreePath, persistentDir); err != nil {
		if errors.Is(err, storage.ErrRealDirExists) {
			// Claude already created sessions for this path — migrate them
			claudeDir, _ := claude.ClaudeProjectDir(worktreePath)
			if migrateErr := storage.MigrateExistingSessions(claudeDir, persistentDir); migrateErr != nil {
				return fmt.Errorf("migrating existing sessions: %w", migrateErr)
			}
			os.Remove(claudeDir)
			// Retry symlink creation
			if err := storage.CreateSymlink(worktreePath, persistentDir); err != nil {
				return fmt.Errorf("creating symlink after migration: %w", err)
			}
		} else {
			return fmt.Errorf("creating symlink: %w", err)
		}
	}

	// 7. Output
	fmt.Println("[OK] Worktree created with persistent session")
	fmt.Printf("     Path: %s\n", args[0])
	fmt.Printf("     Branch: %s\n", branch)
	fmt.Printf("     Sessions: symlinked to %s\n", persistentDir)
	return nil
}

func firstTimeSetup(runner git.CommandRunner, repoRoot string, projectName string) error {
	mainBranch, err := git.GetCurrentBranch(runner)
	if err != nil {
		return fmt.Errorf("detecting main branch: %w", err)
	}
	if mainBranch == "" {
		mainBranch = "main"
	}

	sanitizedMain := claude.SanitizeBranchName(mainBranch)
	mainPersistent, err := storage.EnsurePersistentDir(projectName, sanitizedMain)
	if err != nil {
		return fmt.Errorf("creating main persistent dir: %w", err)
	}

	// Migrate existing Claude sessions to persistent storage
	claudeDir, err := claude.ClaudeProjectDir(repoRoot)
	if err != nil {
		return err
	}

	isLink, _ := storage.IsSymlink(claudeDir)
	if !isLink {
		if err := storage.MigrateExistingSessions(claudeDir, mainPersistent); err != nil {
			return fmt.Errorf("migrating sessions: %w", err)
		}
		// Remove the now-empty directory so we can create a symlink
		os.Remove(claudeDir)
	}

	// Create symlink for main repo
	if err := storage.CreateSymlink(repoRoot, mainPersistent); err != nil {
		if !errors.Is(err, storage.ErrSymlinkExists) {
			return fmt.Errorf("creating main symlink: %w", err)
		}
	}

	// Write project config
	cfg := config.NewProjectConfig(repoRoot, mainBranch)
	if err := config.WriteProjectConfig(projectName, cfg); err != nil {
		return fmt.Errorf("writing project config: %w", err)
	}

	fmt.Println("[i] First-time setup complete")
	fmt.Printf("    Project: %s\n", projectName)
	fmt.Printf("    Main branch: %s\n", mainBranch)

	// Show warning about Claude Code sessions
	if hasExisting(mainPersistent) {
		fmt.Println("    Existing sessions migrated to persistent storage")
	}

	return nil
}

func hasExisting(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".jsonl") {
			return true
		}
	}
	return false
}
