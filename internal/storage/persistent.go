package storage

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/tuanldas/claude-worktree/internal/config"
)

// EnsurePersistentDir creates the persistent storage directory for a branch.
// Returns the absolute path to the directory.
func EnsurePersistentDir(projectName string, branch string) (string, error) {
	dir, err := PersistentDir(projectName, branch)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("creating persistent dir for %s/%s: %w", projectName, branch, err)
	}
	return dir, nil
}

// PersistentDir returns the path to a branch's persistent directory without creating it.
func PersistentDir(projectName string, branch string) (string, error) {
	projectDir, err := config.ProjectDir(projectName)
	if err != nil {
		return "", err
	}
	return filepath.Join(projectDir, branch), nil
}

// ListBranches returns all branch directory names under a project's persistent storage.
func ListBranches(projectName string) ([]string, error) {
	projectDir, err := config.ProjectDir(projectName)
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(projectDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var branches []string
	for _, e := range entries {
		if e.IsDir() {
			branches = append(branches, e.Name())
		}
	}
	return branches, nil
}

// BranchDirExists checks if a persistent directory exists for a branch.
func BranchDirExists(projectName string, branch string) (bool, error) {
	dir, err := PersistentDir(projectName, branch)
	if err != nil {
		return false, err
	}
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return info.IsDir(), nil
}

// MigrateExistingSessions moves all files and subdirs from a Claude project directory
// to the persistent main branch directory. Called once during first-time project setup.
// Skips if claudeProjectDir is already a symlink.
func MigrateExistingSessions(claudeProjectDir string, persistentMainDir string) error {
	// Check if it's a symlink — if so, already migrated
	info, err := os.Lstat(claudeProjectDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil
	}

	entries, err := os.ReadDir(claudeProjectDir)
	if err != nil {
		return fmt.Errorf("reading claude project dir: %w", err)
	}

	if err := os.MkdirAll(persistentMainDir, 0755); err != nil {
		return fmt.Errorf("creating persistent main dir: %w", err)
	}

	for _, e := range entries {
		src := filepath.Join(claudeProjectDir, e.Name())
		dst := filepath.Join(persistentMainDir, e.Name())

		if err := os.Rename(src, dst); err != nil {
			return fmt.Errorf("migrating %s: %w", e.Name(), err)
		}
	}

	return nil
}
