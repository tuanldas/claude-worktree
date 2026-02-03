package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tuanldas/claude-worktree/internal/claude"
)

var (
	ErrSymlinkExists  = errors.New("symlink already exists with different target")
	ErrNotASymlink    = errors.New("path is not a symlink")
	ErrRealDirExists  = errors.New("real directory exists at symlink path, migrate sessions first")
)

// CreateSymlink creates a symlink from Claude's project dir to the persistent storage dir.
// ~/.claude/projects/<encoded-path> -> persistentDir
// Idempotent: if symlink already points to correct target, no-op.
func CreateSymlink(worktreeAbsPath string, persistentDir string) error {
	linkPath, err := claude.ClaudeProjectDir(worktreeAbsPath)
	if err != nil {
		return err
	}

	info, err := os.Lstat(linkPath)
	if err == nil {
		// Path exists
		if info.Mode()&os.ModeSymlink != 0 {
			// It's a symlink — check target
			target, err := os.Readlink(linkPath)
			if err != nil {
				return fmt.Errorf("reading symlink: %w", err)
			}
			if target == persistentDir {
				return nil // Already correct
			}
			return fmt.Errorf("%w: %s -> %s (want %s)", ErrSymlinkExists, linkPath, target, persistentDir)
		}
		// Real directory exists
		return fmt.Errorf("%w: %s", ErrRealDirExists, linkPath)
	}

	if !os.IsNotExist(err) {
		return err
	}

	// Ensure parent directory exists
	if err := os.MkdirAll(filepath.Dir(linkPath), 0755); err != nil {
		return fmt.Errorf("creating parent dir: %w", err)
	}

	return os.Symlink(persistentDir, linkPath)
}

// RemoveSymlink removes the symlink for a worktree path. Idempotent.
func RemoveSymlink(worktreeAbsPath string) error {
	linkPath, err := claude.ClaudeProjectDir(worktreeAbsPath)
	if err != nil {
		return err
	}

	info, err := os.Lstat(linkPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // Already gone
		}
		return err
	}

	if info.Mode()&os.ModeSymlink == 0 {
		return fmt.Errorf("%w: %s", ErrNotASymlink, linkPath)
	}

	return os.Remove(linkPath)
}

// ValidateSymlink checks if the symlink for a worktree path points to the expected target.
func ValidateSymlink(worktreeAbsPath string, expectedTarget string) (bool, error) {
	linkPath, err := claude.ClaudeProjectDir(worktreeAbsPath)
	if err != nil {
		return false, err
	}

	target, err := SymlinkTarget(linkPath)
	if err != nil {
		return false, err
	}

	return target == expectedTarget, nil
}

// IsSymlink checks if a path is a symlink.
func IsSymlink(path string) (bool, error) {
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return info.Mode()&os.ModeSymlink != 0, nil
}

// SymlinkTarget returns where a symlink points.
func SymlinkTarget(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return "", fmt.Errorf("%w: %s", ErrNotASymlink, path)
	}
	return os.Readlink(path)
}
