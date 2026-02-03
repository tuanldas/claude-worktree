package cmd

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/tuanldas/claude-worktree/internal/claude"
	"github.com/tuanldas/claude-worktree/internal/config"
	"github.com/tuanldas/claude-worktree/internal/git"
	"github.com/tuanldas/claude-worktree/internal/storage"
)

var sessionsCmd = &cobra.Command{
	Use:   "sessions [branch]",
	Short: "List sessions in detail",
	Long:  `Lists all sessions with ID, creation date, summary, and message count. If no branch is specified, shows sessions for all branches.`,
	Args:  cobra.MaximumNArgs(1),
	RunE:  runSessions,
}

func init() {
	rootCmd.AddCommand(sessionsCmd)
}

func runSessions(cmd *cobra.Command, args []string) error {
	runner := git.DefaultRunner{}

	repoRoot, err := git.GetRepoRoot(runner)
	if err != nil {
		return fmt.Errorf("not a git repository")
	}
	projectName := config.ProjectNameFromPath(repoRoot)

	_, cfgErr := config.ReadProjectConfig(projectName)
	if errors.Is(cfgErr, config.ErrNotFound) {
		fmt.Printf("[i] Project %q not set up yet. Run 'claude-worktree add' first.\n", projectName)
		return nil
	}
	if cfgErr != nil {
		return fmt.Errorf("reading project config: %w", cfgErr)
	}

	// Determine which branches to show
	var branches []string
	if len(args) > 0 {
		sanitized := claude.SanitizeBranchName(args[0])
		exists, err := storage.BranchDirExists(projectName, sanitized)
		if err != nil {
			return fmt.Errorf("checking branch: %w", err)
		}
		if !exists {
			return fmt.Errorf("no sessions found for branch %q", args[0])
		}
		branches = []string{sanitized}
	} else {
		var err error
		branches, err = storage.ListBranches(projectName)
		if err != nil {
			return fmt.Errorf("listing branches: %w", err)
		}
	}

	if len(branches) == 0 {
		fmt.Println("[i] No sessions found")
		return nil
	}

	for i, branch := range branches {
		if i > 0 {
			fmt.Println()
		}

		branchDir, err := storage.PersistentDir(projectName, branch)
		if err != nil {
			continue
		}

		if err := printBranchSessions(branch, branchDir); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "[!] Error reading sessions for %s: %s\n", branch, err)
		}
	}

	return nil
}

func printBranchSessions(branch string, branchDir string) error {
	// Try to read session index for detailed info
	index, indexErr := claude.ReadSessionIndex(branchDir)

	// Count files as fallback
	sessionCount, _ := claude.CountSessions(branchDir)

	fmt.Printf("BRANCH: %s (%d sessions)\n", branch, sessionCount)

	if indexErr != nil || len(index.Entries) == 0 {
		// No index available — list files only
		files, err := claude.ListSessionFiles(branchDir)
		if err != nil {
			return err
		}
		if len(files) == 0 {
			fmt.Println("  (no sessions)")
			return nil
		}
		fmt.Printf("  %-12s %-13s %-40s %s\n", "ID", "CREATED", "SUMMARY", "MESSAGES")
		for _, f := range files {
			name := strings.TrimSuffix(filepath.Base(f), ".jsonl")
			id := truncateID(name)
			fmt.Printf("  %-12s %-13s %-40s %s\n", id, "-", "(no index)", "-")
		}
		return nil
	}

	fmt.Printf("  %-12s %-13s %-40s %s\n", "ID", "CREATED", "SUMMARY", "MESSAGES")
	for _, entry := range index.Entries {
		id := truncateID(entry.SessionID)
		created := formatDate(entry.Created)
		summary := truncateSummary(entry.Summary, 40)
		if summary == "" {
			summary = truncateSummary(entry.FirstPrompt, 40)
		}
		fmt.Printf("  %-12s %-13s %-40s %d\n", id, created, summary, entry.MessageCount)
	}

	return nil
}

func truncateID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

func truncateSummary(s string, maxLen int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.TrimSpace(s)
	if len(s) > maxLen {
		return s[:maxLen-3] + "..."
	}
	return s
}

func formatDate(dateStr string) string {
	t, err := time.Parse(time.RFC3339, dateStr)
	if err != nil {
		// Try other common formats
		t, err = time.Parse("2006-01-02T15:04:05.000Z", dateStr)
		if err != nil {
			return dateStr
		}
	}
	return t.Format("2006-01-02")
}
