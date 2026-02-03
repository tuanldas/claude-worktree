package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/tuanldas/claude-worktree/internal/config"
)

// BackupMetadata records info about a backup.
type BackupMetadata struct {
	Timestamp string               `json:"timestamp"`
	Project   string               `json:"project"`
	Branches  []BackupBranchInfo   `json:"branches"`
}

// BackupBranchInfo records branch-level stats in a backup.
type BackupBranchInfo struct {
	Name         string `json:"name"`
	SessionCount int    `json:"session_count"`
}

// BackupResult contains the result of a backup operation.
type BackupResult struct {
	BackupDir string
	Metadata  BackupMetadata
}

// CreateBackup backs up session data for specified branches (or all if branches is nil).
func CreateBackup(projectName string, branches []string) (*BackupResult, error) {
	// If no branches specified, back up all
	if len(branches) == 0 {
		var err error
		branches, err = ListBranches(projectName)
		if err != nil {
			return nil, fmt.Errorf("listing branches: %w", err)
		}
	}

	if len(branches) == 0 {
		return nil, fmt.Errorf("no branches to back up")
	}

	// Create backup directory
	backupDir, err := newBackupDir(projectName)
	if err != nil {
		return nil, fmt.Errorf("creating backup dir: %w", err)
	}

	metadata := BackupMetadata{
		Timestamp: time.Now().Format(time.RFC3339),
		Project:   projectName,
	}

	for _, branch := range branches {
		srcDir, err := PersistentDir(projectName, branch)
		if err != nil {
			return nil, fmt.Errorf("resolving branch dir %s: %w", branch, err)
		}

		// Check if source exists
		if _, err := os.Stat(srcDir); os.IsNotExist(err) {
			continue
		}

		dstDir := filepath.Join(backupDir, branch)
		if err := copyDirRecursive(srcDir, dstDir); err != nil {
			return nil, fmt.Errorf("backing up branch %s: %w", branch, err)
		}

		// Count sessions
		count := countJsonlFiles(dstDir)
		metadata.Branches = append(metadata.Branches, BackupBranchInfo{
			Name:         branch,
			SessionCount: count,
		})
	}

	// Write metadata
	metaData, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshaling metadata: %w", err)
	}
	if err := os.WriteFile(filepath.Join(backupDir, "backup.json"), metaData, 0644); err != nil {
		return nil, fmt.Errorf("writing metadata: %w", err)
	}

	return &BackupResult{
		BackupDir: backupDir,
		Metadata:  metadata,
	}, nil
}

// RestoreBackup restores sessions from a backup directory.
// If targetBranch is empty, restores all branches found in the backup.
func RestoreBackup(projectName string, backupDir string, targetBranch string) (*RestoreResult, error) {
	// Read metadata
	metaPath := filepath.Join(backupDir, "backup.json")
	metaData, err := os.ReadFile(metaPath)
	if err != nil {
		return nil, fmt.Errorf("reading backup metadata: %w", err)
	}

	var metadata BackupMetadata
	if err := json.Unmarshal(metaData, &metadata); err != nil {
		return nil, fmt.Errorf("parsing backup metadata: %w", err)
	}

	result := &RestoreResult{}

	for _, branchInfo := range metadata.Branches {
		if targetBranch != "" && branchInfo.Name != targetBranch {
			continue
		}

		srcDir := filepath.Join(backupDir, branchInfo.Name)
		if _, err := os.Stat(srcDir); os.IsNotExist(err) {
			continue
		}

		dstDir, err := EnsurePersistentDir(projectName, branchInfo.Name)
		if err != nil {
			return nil, fmt.Errorf("creating persistent dir for %s: %w", branchInfo.Name, err)
		}

		mergeResult, err := MergeSessions(srcDir, dstDir)
		if err != nil {
			return nil, fmt.Errorf("restoring branch %s: %w", branchInfo.Name, err)
		}

		result.Branches = append(result.Branches, RestoreBranchResult{
			Name:         branchInfo.Name,
			CopiedFiles:  len(mergeResult.CopiedFiles),
			CopiedDirs:   len(mergeResult.CopiedDirs),
			SkippedFiles: len(mergeResult.SkippedFiles),
		})
	}

	return result, nil
}

// RestoreResult contains the result of a restore operation.
type RestoreResult struct {
	Branches []RestoreBranchResult
}

// RestoreBranchResult contains per-branch restore stats.
type RestoreBranchResult struct {
	Name         string
	CopiedFiles  int
	CopiedDirs   int
	SkippedFiles int
}

// ListBackups returns available backup directories for a project, sorted newest first.
func ListBackups(projectName string) ([]BackupMetadata, error) {
	backupsDir, err := backupsBaseDir(projectName)
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(backupsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var backups []BackupMetadata
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		metaPath := filepath.Join(backupsDir, e.Name(), "backup.json")
		data, err := os.ReadFile(metaPath)
		if err != nil {
			continue
		}
		var meta BackupMetadata
		if err := json.Unmarshal(data, &meta); err != nil {
			continue
		}
		backups = append(backups, meta)
	}

	// Sort newest first
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].Timestamp > backups[j].Timestamp
	})

	return backups, nil
}

func backupsBaseDir(projectName string) (string, error) {
	base, err := config.BaseDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "backups", projectName), nil
}

func newBackupDir(projectName string) (string, error) {
	base, err := backupsBaseDir(projectName)
	if err != nil {
		return "", err
	}
	timestamp := time.Now().Format("20060102T150405")
	dir := filepath.Join(base, timestamp)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}

func countJsonlFiles(dir string) int {
	matches, _ := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	count := 0
	for _, m := range matches {
		if filepath.Base(m) != "sessions-index.json" {
			count++
		}
	}
	return count
}
