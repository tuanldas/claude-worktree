package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsurePersistentDir(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	dir, err := EnsurePersistentDir("myproject", "main")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("dir not created: %v", err)
	}
	if !info.IsDir() {
		t.Error("expected directory")
	}

	// Idempotent
	dir2, err := EnsurePersistentDir("myproject", "main")
	if err != nil {
		t.Fatalf("second call failed: %v", err)
	}
	if dir != dir2 {
		t.Errorf("paths differ: %q vs %q", dir, dir2)
	}
}

func TestListBranches(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	EnsurePersistentDir("myproject", "main")
	EnsurePersistentDir("myproject", "feat-xyz")
	EnsurePersistentDir("myproject", "fix-bug")

	// Create a file (should be excluded)
	projectDir, _ := PersistentDir("myproject", "")
	parentDir := filepath.Dir(projectDir)
	os.WriteFile(filepath.Join(parentDir, "config.yaml"), []byte("test"), 0644)

	branches, err := ListBranches("myproject")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(branches) != 3 {
		t.Fatalf("got %d branches, want 3: %v", len(branches), branches)
	}
}

func TestListBranches_nonexistent(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	branches, err := ListBranches("nonexistent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if branches != nil {
		t.Errorf("expected nil, got %v", branches)
	}
}

func TestBranchDirExists(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	EnsurePersistentDir("myproject", "main")

	exists, err := BranchDirExists("myproject", "main")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !exists {
		t.Error("expected main to exist")
	}

	exists, err = BranchDirExists("myproject", "nonexistent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exists {
		t.Error("expected nonexistent to not exist")
	}
}

func TestMigrateExistingSessions(t *testing.T) {
	t.Run("migrates files and dirs", func(t *testing.T) {
		src := t.TempDir()
		dst := t.TempDir()

		// Create fake session files
		os.WriteFile(filepath.Join(src, "aaa.jsonl"), []byte("data1"), 0644)
		os.WriteFile(filepath.Join(src, "bbb.jsonl"), []byte("data2"), 0644)
		os.WriteFile(filepath.Join(src, "sessions-index.json"), []byte("{}"), 0644)
		os.Mkdir(filepath.Join(src, "uuid-dir"), 0755)
		os.WriteFile(filepath.Join(src, "uuid-dir", "agent.jsonl"), []byte("agent"), 0644)

		err := MigrateExistingSessions(src, dst)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Verify files moved to dst
		if _, err := os.Stat(filepath.Join(dst, "aaa.jsonl")); err != nil {
			t.Error("aaa.jsonl not migrated")
		}
		if _, err := os.Stat(filepath.Join(dst, "bbb.jsonl")); err != nil {
			t.Error("bbb.jsonl not migrated")
		}
		if _, err := os.Stat(filepath.Join(dst, "uuid-dir", "agent.jsonl")); err != nil {
			t.Error("uuid-dir/agent.jsonl not migrated")
		}

		// Verify src is empty
		entries, _ := os.ReadDir(src)
		if len(entries) != 0 {
			t.Errorf("src should be empty, has %d entries", len(entries))
		}
	})

	t.Run("skips symlink", func(t *testing.T) {
		tmpDir := t.TempDir()
		target := filepath.Join(tmpDir, "target")
		link := filepath.Join(tmpDir, "link")
		os.Mkdir(target, 0755)
		os.Symlink(target, link)

		err := MigrateExistingSessions(link, filepath.Join(tmpDir, "dst"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// Should be a no-op
	})

	t.Run("skips nonexistent", func(t *testing.T) {
		err := MigrateExistingSessions("/nonexistent/path", "/tmp/dst")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}
