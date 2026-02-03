package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/tuanldas/claude-worktree/internal/claude"
	"github.com/tuanldas/claude-worktree/internal/config"
	"github.com/tuanldas/claude-worktree/internal/git"
	"github.com/tuanldas/claude-worktree/internal/storage"
)

var resumeCmd = &cobra.Command{
	Use:   "resume [session-id]",
	Short: "Resume a Claude session",
	Long: `Resume a Claude Code session. Without a session ID, shows an interactive
picker to choose from available sessions.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runResume,
}

func init() {
	rootCmd.AddCommand(resumeCmd)
}

type sessionItem struct {
	id      string
	branch  string
	summary string
	created string
}

func runResume(cmd *cobra.Command, args []string) error {
	// Direct resume with session ID
	if len(args) == 1 {
		return execClaudeResume(args[0])
	}

	// Interactive picker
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

	// Collect all sessions from all branches
	branches, err := storage.ListBranches(projectName)
	if err != nil {
		return fmt.Errorf("listing branches: %w", err)
	}

	var items []sessionItem
	for _, branch := range branches {
		branchDir, err := storage.PersistentDir(projectName, branch)
		if err != nil {
			continue
		}

		index, err := claude.ReadSessionIndex(branchDir)
		if err != nil {
			// No index — list raw files
			files, _ := claude.ListSessionFiles(branchDir)
			for _, f := range files {
				name := strings.TrimSuffix(filepath.Base(f), ".jsonl")
				items = append(items, sessionItem{
					id:      name,
					branch:  branch,
					summary: "(no index)",
				})
			}
			continue
		}

		for _, entry := range index.Entries {
			summary := entry.Summary
			if summary == "" {
				summary = truncateSummary(entry.FirstPrompt, 50)
			}
			items = append(items, sessionItem{
				id:      entry.SessionID,
				branch:  branch,
				summary: summary,
				created: formatDateShort(entry.Created),
			})
		}
	}

	if len(items) == 0 {
		fmt.Println("[i] No sessions found")
		return nil
	}

	// Display numbered list
	fmt.Printf("Sessions for project %q:\n\n", projectName)
	fmt.Printf("  %-4s %-12s %-15s %-12s %s\n", "#", "ID", "BRANCH", "CREATED", "SUMMARY")
	for i, item := range items {
		id := item.id
		if len(id) > 8 {
			id = id[:8]
		}
		summary := item.summary
		if len(summary) > 45 {
			summary = summary[:42] + "..."
		}
		fmt.Printf("  %-4d %-12s %-15s %-12s %s\n", i+1, id, item.branch, item.created, summary)
	}

	// Prompt for selection
	fmt.Printf("\nSelect session (1-%d) or 'q' to quit: ", len(items))
	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(answer)

	if answer == "q" || answer == "" {
		return nil
	}

	num, err := strconv.Atoi(answer)
	if err != nil || num < 1 || num > len(items) {
		return fmt.Errorf("invalid selection: %s", answer)
	}

	selected := items[num-1]
	return execClaudeResume(selected.id)
}

func execClaudeResume(sessionID string) error {
	claudePath, err := exec.LookPath("claude")
	if err != nil {
		return fmt.Errorf("claude not found in PATH\n      Try: install Claude Code CLI")
	}

	fmt.Printf("[i] Resuming session %s...\n", sessionID)

	// exec replaces the current process
	return syscall.Exec(claudePath, []string{"claude", "--resume", sessionID}, os.Environ())
}

func formatDateShort(dateStr string) string {
	t, err := time.Parse(time.RFC3339, dateStr)
	if err != nil {
		t, err = time.Parse("2006-01-02T15:04:05.000Z", dateStr)
		if err != nil {
			if len(dateStr) >= 10 {
				return dateStr[:10]
			}
			return dateStr
		}
	}
	return t.Format("2006-01-02")
}
