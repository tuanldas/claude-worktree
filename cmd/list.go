package cmd

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/tuanldas/claude-worktree/internal/claude"
	"github.com/tuanldas/claude-worktree/internal/config"
	"github.com/tuanldas/claude-worktree/internal/git"
	"github.com/tuanldas/claude-worktree/internal/storage"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List worktrees and their session status",
	Args:  cobra.NoArgs,
	RunE:  runList,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
	runner := git.DefaultRunner{}

	// 1. Get repo info
	repoRoot, err := git.GetRepoRoot(runner)
	if err != nil {
		return fmt.Errorf("not a git repository")
	}
	projectName := config.ProjectNameFromPath(repoRoot)

	// 2. Read project config
	projectCfg, cfgErr := config.ReadProjectConfig(projectName)
	if errors.Is(cfgErr, config.ErrNotFound) {
		fmt.Printf("[i] Project %q not set up yet. Run 'claude-worktree add' first.\n", projectName)
		return nil
	}
	if cfgErr != nil {
		return fmt.Errorf("reading project config: %w", cfgErr)
	}

	// 3. Get active worktrees
	worktrees, err := git.WorktreeList(runner)
	if err != nil {
		return fmt.Errorf("listing worktrees: %w", err)
	}

	// Build map: sanitized branch name -> worktree path
	activeBranches := make(map[string]string)
	for _, wt := range worktrees {
		if wt.Branch != "" {
			sanitized := claude.SanitizeBranchName(wt.Branch)
			activeBranches[sanitized] = wt.Path
		}
	}

	// 4. Get all persistent branches
	branches, err := storage.ListBranches(projectName)
	if err != nil {
		return fmt.Errorf("listing branches: %w", err)
	}

	// 5. Print output
	fmt.Printf("PROJECT: %s (%s)\n\n", projectName, projectCfg.RepoPath)
	fmt.Printf("%-20s %-30s %-10s %s\n", "BRANCH", "PATH", "SESSIONS", "STATUS")

	for _, branch := range branches {
		branchDir, err := storage.PersistentDir(projectName, branch)
		if err != nil {
			continue
		}
		sessionCount, _ := claude.CountSessions(branchDir)

		path := "-"
		status := "[orphan]"
		if wtPath, ok := activeBranches[branch]; ok {
			relPath, err := filepath.Rel(repoRoot, wtPath)
			if err == nil && relPath == "." {
				path = "."
			} else if err == nil {
				path = relPath
			} else {
				path = wtPath
			}
			status = "[active]"
		}

		fmt.Printf("%-20s %-30s %-10d %s\n", branch, path, sessionCount, status)
	}

	return nil
}
