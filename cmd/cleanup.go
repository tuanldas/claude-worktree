package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/tuanldas/claude-worktree/internal/claude"
	"github.com/tuanldas/claude-worktree/internal/config"
	"github.com/tuanldas/claude-worktree/internal/git"
	"github.com/tuanldas/claude-worktree/internal/storage"
)

var cleanupCmd = &cobra.Command{
	Use:   "cleanup",
	Short: "Remove orphan sessions and old data",
	Long: `Scans for orphan branches (persistent storage exists but worktree is deleted)
and sessions older than N days. Confirms before deleting.`,
	Args: cobra.NoArgs,
	RunE: runCleanup,
}

func init() {
	rootCmd.AddCommand(cleanupCmd)
	cleanupCmd.Flags().Int("days", 30, "remove sessions older than N days")
	cleanupCmd.Flags().Bool("dry-run", false, "show what would be removed without deleting")
}

type orphanBranch struct {
	name         string
	sessionCount int
	lastModified time.Time
}

func runCleanup(cmd *cobra.Command, args []string) error {
	days, _ := cmd.Flags().GetInt("days")
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	runner := git.DefaultRunner{}

	repoRoot, err := git.GetRepoRoot(runner)
	if err != nil {
		return fmt.Errorf("not a git repository")
	}
	projectName := config.ProjectNameFromPath(repoRoot)

	projectCfg, cfgErr := config.ReadProjectConfig(projectName)
	if errors.Is(cfgErr, config.ErrNotFound) {
		fmt.Printf("[i] Project %q not set up yet. Nothing to clean.\n", projectName)
		return nil
	}
	if cfgErr != nil {
		return fmt.Errorf("reading project config: %w", cfgErr)
	}
	_ = projectCfg

	// Get active worktrees
	worktrees, err := git.WorktreeList(runner)
	if err != nil {
		return fmt.Errorf("listing worktrees: %w", err)
	}

	activeBranches := make(map[string]bool)
	for _, wt := range worktrees {
		if wt.Branch != "" {
			activeBranches[claude.SanitizeBranchName(wt.Branch)] = true
		}
	}

	// Get all persistent branches
	branches, err := storage.ListBranches(projectName)
	if err != nil {
		return fmt.Errorf("listing branches: %w", err)
	}

	// Find orphans
	cutoff := time.Now().AddDate(0, 0, -days)
	var orphans []orphanBranch

	for _, branch := range branches {
		if activeBranches[branch] {
			continue
		}

		branchDir, err := storage.PersistentDir(projectName, branch)
		if err != nil {
			continue
		}

		count, _ := claude.CountSessions(branchDir)
		lastMod := getLastModified(branchDir)

		if lastMod.Before(cutoff) {
			orphans = append(orphans, orphanBranch{
				name:         branch,
				sessionCount: count,
				lastModified: lastMod,
			})
		}
	}

	if len(orphans) == 0 {
		fmt.Println("[OK] No orphan branches to clean up")
		return nil
	}

	// Display findings
	fmt.Printf("Found %d orphan branch(es):\n", len(orphans))
	for _, o := range orphans {
		sessionWord := "sessions"
		if o.sessionCount == 1 {
			sessionWord = "session"
		}
		fmt.Printf("  %-20s %d %s    last modified: %s\n",
			o.name, o.sessionCount, sessionWord, o.lastModified.Format("2006-01-02"))
	}
	fmt.Println()

	if dryRun {
		fmt.Println("[i] Dry run - no changes made")
		return nil
	}

	// Confirm
	fmt.Print("Remove orphan sessions? [y/N] ")
	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(strings.ToLower(answer))

	if answer != "y" && answer != "yes" {
		fmt.Println("[i] Cancelled")
		return nil
	}

	// Delete
	for _, o := range orphans {
		branchDir, err := storage.PersistentDir(projectName, o.name)
		if err != nil {
			continue
		}
		if err := os.RemoveAll(branchDir); err != nil {
			fmt.Fprintf(os.Stderr, "[!] Failed to remove %s: %s\n", o.name, err)
			continue
		}
		fmt.Printf("[OK] Removed: %s (%d sessions)\n", o.name, o.sessionCount)
	}

	return nil
}

func getLastModified(dir string) time.Time {
	var latest time.Time

	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.ModTime().After(latest) {
			latest = info.ModTime()
		}
		return nil
	})

	if latest.IsZero() {
		return time.Now()
	}
	return latest
}
