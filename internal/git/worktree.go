package git

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

var (
	ErrNotGitRepo      = errors.New("not a git repository")
	ErrWorktreeNotFound = errors.New("worktree not found")
)

// CommandRunner abstracts os/exec for testing.
type CommandRunner interface {
	Run(name string, args ...string) ([]byte, error)
	RunInDir(dir string, name string, args ...string) ([]byte, error)
}

// DefaultRunner executes real commands via os/exec.
type DefaultRunner struct{}

func (r DefaultRunner) Run(name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	return cmd.CombinedOutput()
}

func (r DefaultRunner) RunInDir(dir string, name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	return cmd.CombinedOutput()
}

// WorktreeInfo holds parsed info about a single git worktree.
type WorktreeInfo struct {
	Path   string
	HEAD   string
	Branch string
	Bare   bool
}

// GetRepoRoot returns the git repository root directory.
func GetRepoRoot(runner CommandRunner) (string, error) {
	out, err := runner.Run("git", "rev-parse", "--show-toplevel")
	if err != nil {
		return "", ErrNotGitRepo
	}
	return strings.TrimSpace(string(out)), nil
}

// GetCurrentBranch returns the current branch name.
func GetCurrentBranch(runner CommandRunner) (string, error) {
	out, err := runner.Run("git", "branch", "--show-current")
	if err != nil {
		return "", fmt.Errorf("getting current branch: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// WorktreeAdd creates a new git worktree.
func WorktreeAdd(runner CommandRunner, path string, branch string) error {
	args := []string{"worktree", "add"}
	if branch != "" {
		args = append(args, "-b", branch, path)
	} else {
		args = append(args, path)
	}
	out, err := runner.Run("git", args...)
	if err != nil {
		return fmt.Errorf("git worktree add: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

// WorktreeRemove removes a git worktree.
func WorktreeRemove(runner CommandRunner, path string, force bool) error {
	args := []string{"worktree", "remove", path}
	if force {
		args = append(args, "--force")
	}
	out, err := runner.Run("git", args...)
	if err != nil {
		return fmt.Errorf("git worktree remove: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

// WorktreeList parses git worktree list --porcelain output.
func WorktreeList(runner CommandRunner) ([]WorktreeInfo, error) {
	out, err := runner.Run("git", "worktree", "list", "--porcelain")
	if err != nil {
		return nil, fmt.Errorf("git worktree list: %w", err)
	}
	return parseWorktreeListPorcelain(string(out))
}

// BranchFromWorktree returns the branch for a given worktree path.
func BranchFromWorktree(runner CommandRunner, path string) (string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolving path: %w", err)
	}

	worktrees, err := WorktreeList(runner)
	if err != nil {
		return "", err
	}

	for _, wt := range worktrees {
		if wt.Path == absPath {
			return wt.Branch, nil
		}
	}
	return "", ErrWorktreeNotFound
}

// parseWorktreeListPorcelain parses the --porcelain output format.
// Format:
//
//	worktree /path/to/dir
//	HEAD abc123
//	branch refs/heads/main
//	<blank line>
func parseWorktreeListPorcelain(output string) ([]WorktreeInfo, error) {
	var worktrees []WorktreeInfo
	var current WorktreeInfo
	inEntry := false

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimRight(line, "\r")

		if line == "" {
			if inEntry {
				worktrees = append(worktrees, current)
				current = WorktreeInfo{}
				inEntry = false
			}
			continue
		}

		if strings.HasPrefix(line, "worktree ") {
			current.Path = strings.TrimPrefix(line, "worktree ")
			inEntry = true
		} else if strings.HasPrefix(line, "HEAD ") {
			current.HEAD = strings.TrimPrefix(line, "HEAD ")
		} else if strings.HasPrefix(line, "branch ") {
			ref := strings.TrimPrefix(line, "branch ")
			current.Branch = strings.TrimPrefix(ref, "refs/heads/")
		} else if line == "bare" {
			current.Bare = true
			inEntry = true
		} else if line == "detached" {
			// detached HEAD, no branch
			inEntry = true
		}
	}

	// Handle last entry if no trailing newline
	if inEntry {
		worktrees = append(worktrees, current)
	}

	return worktrees, nil
}
