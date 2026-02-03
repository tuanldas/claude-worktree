package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"github.com/tuanldas/claude-worktree/internal/claude"
	"github.com/tuanldas/claude-worktree/internal/config"
	"github.com/tuanldas/claude-worktree/internal/git"
	"github.com/tuanldas/claude-worktree/internal/storage"
	"github.com/tuanldas/claude-worktree/internal/tui"
)

var dashboardCmd = &cobra.Command{
	Use:   "dashboard",
	Short: "Interactive TUI dashboard",
	Long:  `Opens an interactive terminal dashboard to browse worktrees and sessions.`,
	Args:  cobra.NoArgs,
	RunE:  runDashboard,
}

func init() {
	rootCmd.AddCommand(dashboardCmd)
}

func runDashboard(cmd *cobra.Command, args []string) error {
	runner := git.DefaultRunner{}

	repoRoot, err := git.GetRepoRoot(runner)
	if err != nil {
		return fmt.Errorf("not a git repository")
	}
	projectName := config.ProjectNameFromPath(repoRoot)

	projectCfg, cfgErr := config.ReadProjectConfig(projectName)
	if errors.Is(cfgErr, config.ErrNotFound) {
		return fmt.Errorf("project %q not set up yet. Run 'claude-worktree add' first", projectName)
	}
	if cfgErr != nil {
		return fmt.Errorf("reading project config: %w", cfgErr)
	}

	// Build dashboard data
	data, err := buildDashboardData(runner, repoRoot, projectName, projectCfg)
	if err != nil {
		return fmt.Errorf("loading data: %w", err)
	}

	// Run TUI
	model := tui.NewModel(data)
	p := tea.NewProgram(model, tea.WithAltScreen())

	finalModel, err := p.Run()
	if err != nil {
		return fmt.Errorf("TUI error: %w", err)
	}

	// Check if user selected a session to resume
	if m, ok := finalModel.(tui.Model); ok {
		if sessionID := m.GetResumeSessionID(); sessionID != "" {
			claudePath, err := exec.LookPath("claude")
			if err != nil {
				return fmt.Errorf("claude not found in PATH")
			}
			fmt.Printf("[i] Resuming session %s...\n", sessionID)
			return syscall.Exec(claudePath, []string{"claude", "--resume", sessionID}, os.Environ())
		}
	}

	return nil
}

func buildDashboardData(runner git.CommandRunner, repoRoot, projectName string, projectCfg *config.ProjectConfig) (tui.DashboardData, error) {
	data := tui.DashboardData{
		ProjectName: projectName,
		RepoPath:    projectCfg.RepoPath,
		Sessions:    make(map[string][]tui.SessionItem),
	}

	// Get active worktrees
	worktrees, err := git.WorktreeList(runner)
	if err != nil {
		return data, err
	}

	activeBranches := make(map[string]string)
	for _, wt := range worktrees {
		if wt.Branch != "" {
			sanitized := claude.SanitizeBranchName(wt.Branch)
			activeBranches[sanitized] = wt.Path
		}
	}

	// Get all persistent branches
	branches, err := storage.ListBranches(projectName)
	if err != nil {
		return data, err
	}

	for _, branch := range branches {
		branchDir, err := storage.PersistentDir(projectName, branch)
		if err != nil {
			continue
		}

		sessionCount, _ := claude.CountSessions(branchDir)

		path := ""
		isActive := false
		if wtPath, ok := activeBranches[branch]; ok {
			relPath, err := filepath.Rel(repoRoot, wtPath)
			if err == nil && relPath == "." {
				path = "."
			} else if err == nil {
				path = relPath
			}
			isActive = true
		}

		data.Branches = append(data.Branches, tui.BranchItem{
			Name:         branch,
			Path:         path,
			SessionCount: sessionCount,
			IsActive:     isActive,
		})

		// Load sessions for this branch
		data.Sessions[branch] = loadBranchSessions(branchDir)
	}

	return data, nil
}

func loadBranchSessions(branchDir string) []tui.SessionItem {
	var items []tui.SessionItem

	index, err := claude.ReadSessionIndex(branchDir)
	if err != nil {
		// No index — list raw files
		files, _ := claude.ListSessionFiles(branchDir)
		for _, f := range files {
			name := strings.TrimSuffix(filepath.Base(f), ".jsonl")
			items = append(items, tui.SessionItem{
				ID:      name,
				Summary: "(no index)",
			})
		}
		return items
	}

	for _, entry := range index.Entries {
		summary := entry.Summary
		if summary == "" {
			summary = entry.FirstPrompt
		}
		// Clean up summary
		summary = strings.ReplaceAll(summary, "\n", " ")
		summary = strings.TrimSpace(summary)

		items = append(items, tui.SessionItem{
			ID:       entry.SessionID,
			Summary:  summary,
			Created:  entry.Created,
			Messages: entry.MessageCount,
		})
	}

	return items
}
