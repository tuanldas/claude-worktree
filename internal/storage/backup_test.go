package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCreateBackup(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	// Setup persistent dirs with session data
	mainDir, _ := EnsurePersistentDir("testproj", "main")
	featDir, _ := EnsurePersistentDir("testproj", "feat-x")

	os.WriteFile(filepath.Join(mainDir, "aaa.jsonl"), []byte("main-data"), 0644)
	os.WriteFile(filepath.Join(mainDir, "bbb.jsonl"), []byte("main-data2"), 0644)
	os.WriteFile(filepath.Join(featDir, "ccc.jsonl"), []byte("feat-data"), 0644)

	t.Run("backup all branches", func(t *testing.T) {
		result, err := CreateBackup("testproj", nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(result.Metadata.Branches) != 2 {
			t.Fatalf("got %d branches, want 2", len(result.Metadata.Branches))
		}

		// Verify backup files exist
		if _, err := os.Stat(filepath.Join(result.BackupDir, "main", "aaa.jsonl")); err != nil {
			t.Error("main/aaa.jsonl not backed up")
		}
		if _, err := os.Stat(filepath.Join(result.BackupDir, "feat-x", "ccc.jsonl")); err != nil {
			t.Error("feat-x/ccc.jsonl not backed up")
		}

		// Verify metadata
		if _, err := os.Stat(filepath.Join(result.BackupDir, "backup.json")); err != nil {
			t.Error("backup.json not created")
		}
	})

	t.Run("backup specific branch", func(t *testing.T) {
		result, err := CreateBackup("testproj", []string{"main"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(result.Metadata.Branches) != 1 {
			t.Fatalf("got %d branches, want 1", len(result.Metadata.Branches))
		}
		if result.Metadata.Branches[0].Name != "main" {
			t.Errorf("branch: got %q, want main", result.Metadata.Branches[0].Name)
		}
		if result.Metadata.Branches[0].SessionCount != 2 {
			t.Errorf("session count: got %d, want 2", result.Metadata.Branches[0].SessionCount)
		}
	})

	t.Run("no branches to backup", func(t *testing.T) {
		_, err := CreateBackup("emptyproj", nil)
		if err == nil {
			t.Fatal("expected error for empty project")
		}
	})
}

func TestRestoreBackup(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	// Create a fake backup directory
	backupDir := filepath.Join(t.TempDir(), "backup")
	os.MkdirAll(filepath.Join(backupDir, "main"), 0755)
	os.MkdirAll(filepath.Join(backupDir, "feat-y"), 0755)

	os.WriteFile(filepath.Join(backupDir, "main", "aaa.jsonl"), []byte("data1"), 0644)
	os.WriteFile(filepath.Join(backupDir, "feat-y", "bbb.jsonl"), []byte("data2"), 0644)

	metadata := BackupMetadata{
		Timestamp: "2026-02-03T12:00:00Z",
		Project:   "testproj",
		Branches: []BackupBranchInfo{
			{Name: "main", SessionCount: 1},
			{Name: "feat-y", SessionCount: 1},
		},
	}
	metaData, _ := json.MarshalIndent(metadata, "", "  ")
	os.WriteFile(filepath.Join(backupDir, "backup.json"), metaData, 0644)

	t.Run("restore all branches", func(t *testing.T) {
		result, err := RestoreBackup("testproj", backupDir, "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(result.Branches) != 2 {
			t.Fatalf("got %d branches, want 2", len(result.Branches))
		}

		// Verify files restored to persistent dir
		mainDir, _ := PersistentDir("testproj", "main")
		if _, err := os.Stat(filepath.Join(mainDir, "aaa.jsonl")); err != nil {
			t.Error("main/aaa.jsonl not restored")
		}
	})

	t.Run("restore specific branch", func(t *testing.T) {
		// Use a different project name to avoid conflict
		result, err := RestoreBackup("testproj2", backupDir, "feat-y")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(result.Branches) != 1 {
			t.Fatalf("got %d branches, want 1", len(result.Branches))
		}
		if result.Branches[0].Name != "feat-y" {
			t.Errorf("branch: got %q, want feat-y", result.Branches[0].Name)
		}
	})
}

func TestListBackups(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	// Create two backup directories with metadata
	base, _ := backupsBaseDir("testproj")

	for _, ts := range []string{"20260201T120000", "20260203T120000"} {
		dir := filepath.Join(base, ts)
		os.MkdirAll(dir, 0755)
		meta := BackupMetadata{
			Timestamp: ts,
			Project:   "testproj",
			Branches:  []BackupBranchInfo{{Name: "main", SessionCount: 1}},
		}
		data, _ := json.MarshalIndent(meta, "", "  ")
		os.WriteFile(filepath.Join(dir, "backup.json"), data, 0644)
	}

	backups, err := ListBackups("testproj")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(backups) != 2 {
		t.Fatalf("got %d backups, want 2", len(backups))
	}

	// Should be sorted newest first
	if backups[0].Timestamp != "20260203T120000" {
		t.Errorf("first backup: got %q, want 20260203T120000", backups[0].Timestamp)
	}
}

func TestListBackups_nonexistent(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	backups, err := ListBackups("nonexistent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if backups != nil {
		t.Errorf("expected nil, got %v", backups)
	}
}
