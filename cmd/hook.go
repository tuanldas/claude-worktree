package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tuanldas/claude-worktree/internal/claude"
	"github.com/tuanldas/claude-worktree/internal/config"
	"github.com/tuanldas/claude-worktree/internal/git"
	"github.com/tuanldas/claude-worktree/internal/storage"
)

var hookCmd = &cobra.Command{
	Use:   "hook",
	Short: "Manage git hooks",
	Long:  `Install or uninstall the post-checkout git hook for automatic session management.`,
}

var hookInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install the post-checkout hook",
	Args:  cobra.NoArgs,
	RunE:  runHookInstall,
}

var hookUninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Uninstall the post-checkout hook",
	Args:  cobra.NoArgs,
	RunE:  runHookUninstall,
}

// _hook is an internal command called by the git hook.
var internalHookCmd = &cobra.Command{
	Use:    "_hook",
	Hidden: true,
	Short:  "Internal hook handler",
}

var internalPostCheckoutCmd = &cobra.Command{
	Use:    "post-checkout [prev-head] [new-head] [flag]",
	Hidden: true,
	Short:  "Handle post-checkout hook",
	Args:   cobra.RangeArgs(0, 3),
	RunE:   runInternalPostCheckout,
}

func init() {
	rootCmd.AddCommand(hookCmd)
	hookCmd.AddCommand(hookInstallCmd)
	hookCmd.AddCommand(hookUninstallCmd)

	rootCmd.AddCommand(internalHookCmd)
	internalHookCmd.AddCommand(internalPostCheckoutCmd)
}

func runHookInstall(cmd *cobra.Command, args []string) error {
	runner := git.DefaultRunner{}

	if err := git.InstallHook(runner); err != nil {
		return fmt.Errorf("installing hook: %w", err)
	}

	fmt.Println("[OK] Post-checkout hook installed")
	return nil
}

func runHookUninstall(cmd *cobra.Command, args []string) error {
	runner := git.DefaultRunner{}

	if err := git.UninstallHook(runner); err != nil {
		return fmt.Errorf("uninstalling hook: %w", err)
	}

	fmt.Println("[OK] Post-checkout hook uninstalled")
	return nil
}

// runInternalPostCheckout handles the post-checkout hook call.
// It auto-sets up symlinks when switching branches in a worktree.
func runInternalPostCheckout(cmd *cobra.Command, args []string) error {
	runner := git.DefaultRunner{}

	repoRoot, err := git.GetRepoRoot(runner)
	if err != nil {
		return nil // Silently ignore if not in a git repo
	}

	projectName := config.ProjectNameFromPath(repoRoot)

	// Check if this project is managed by claude-worktree
	_, cfgErr := config.ReadProjectConfig(projectName)
	if errors.Is(cfgErr, config.ErrNotFound) {
		return nil // Not managed, skip
	}

	// Get current working directory (the worktree)
	cwd, err := os.Getwd()
	if err != nil {
		return nil
	}

	// Get current branch
	branch, err := git.GetCurrentBranch(runner)
	if err != nil || branch == "" {
		return nil
	}

	sanitizedBranch := claude.SanitizeBranchName(branch)

	// Ensure persistent dir exists
	persistentDir, err := storage.EnsurePersistentDir(projectName, sanitizedBranch)
	if err != nil {
		return nil
	}

	// Validate or create symlink
	claudeDir, err := claude.ClaudeProjectDir(cwd)
	if err != nil {
		return nil
	}

	isLink, _ := storage.IsSymlink(claudeDir)
	if isLink {
		// Validate it points to the right place
		valid, _ := storage.ValidateSymlink(cwd, persistentDir)
		if valid {
			return nil // All good
		}
		// Fix broken symlink
		storage.RemoveSymlink(cwd)
	}

	// Create symlink (handles migration if needed)
	if err := storage.CreateSymlink(cwd, persistentDir); err != nil {
		if errors.Is(err, storage.ErrRealDirExists) {
			// Migrate and retry
			storage.MigrateExistingSessions(claudeDir, persistentDir)
			os.Remove(claudeDir)
			storage.CreateSymlink(cwd, persistentDir)
		}
	}

	return nil
}
