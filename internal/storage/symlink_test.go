package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCreateSymlink(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	persistentDir := filepath.Join(t.TempDir(), "persistent")
	os.MkdirAll(persistentDir, 0755)

	t.Run("creates new symlink", func(t *testing.T) {
		err := CreateSymlink("/Users/test/project", persistentDir)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Verify symlink exists
		linkPath := filepath.Join(tmpHome, ".claude", "projects", "-Users-test-project")
		target, err := os.Readlink(linkPath)
		if err != nil {
			t.Fatalf("symlink not created: %v", err)
		}
		if target != persistentDir {
			t.Errorf("target: got %q, want %q", target, persistentDir)
		}
	})

	t.Run("idempotent same target", func(t *testing.T) {
		err := CreateSymlink("/Users/test/project", persistentDir)
		if err != nil {
			t.Fatalf("idempotent call should not error: %v", err)
		}
	})

	t.Run("different target returns error", func(t *testing.T) {
		otherDir := filepath.Join(t.TempDir(), "other")
		os.MkdirAll(otherDir, 0755)
		err := CreateSymlink("/Users/test/project", otherDir)
		if !errors.Is(err, ErrSymlinkExists) {
			t.Errorf("got %v, want ErrSymlinkExists", err)
		}
	})

	t.Run("real dir blocks symlink", func(t *testing.T) {
		// Create a real directory at the symlink path
		linkPath := filepath.Join(tmpHome, ".claude", "projects", "-Users-test-realdir")
		os.MkdirAll(linkPath, 0755)

		err := CreateSymlink("/Users/test/realdir", persistentDir)
		if !errors.Is(err, ErrRealDirExists) {
			t.Errorf("got %v, want ErrRealDirExists", err)
		}
	})
}

func TestRemoveSymlink(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	target := filepath.Join(t.TempDir(), "target")
	os.MkdirAll(target, 0755)

	t.Run("removes existing symlink", func(t *testing.T) {
		CreateSymlink("/Users/test/project", target)
		err := RemoveSymlink("/Users/test/project")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		linkPath := filepath.Join(tmpHome, ".claude", "projects", "-Users-test-project")
		if _, err := os.Lstat(linkPath); !os.IsNotExist(err) {
			t.Error("symlink should be removed")
		}
	})

	t.Run("idempotent when not exists", func(t *testing.T) {
		err := RemoveSymlink("/Users/test/nonexistent")
		if err != nil {
			t.Fatalf("should not error for non-existent: %v", err)
		}
	})
}

func TestIsSymlink(t *testing.T) {
	tmpDir := t.TempDir()

	t.Run("symlink", func(t *testing.T) {
		target := filepath.Join(tmpDir, "target")
		link := filepath.Join(tmpDir, "link")
		os.Mkdir(target, 0755)
		os.Symlink(target, link)

		got, err := IsSymlink(link)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !got {
			t.Error("expected true for symlink")
		}
	})

	t.Run("real directory", func(t *testing.T) {
		realDir := filepath.Join(tmpDir, "realdir")
		os.Mkdir(realDir, 0755)

		got, err := IsSymlink(realDir)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got {
			t.Error("expected false for real directory")
		}
	})

	t.Run("nonexistent", func(t *testing.T) {
		got, err := IsSymlink(filepath.Join(tmpDir, "nope"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got {
			t.Error("expected false for nonexistent")
		}
	})
}

func TestSymlinkTarget(t *testing.T) {
	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "target")
	link := filepath.Join(tmpDir, "link")
	os.Mkdir(target, 0755)
	os.Symlink(target, link)

	got, err := SymlinkTarget(link)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != target {
		t.Errorf("got %q, want %q", got, target)
	}

	// Real dir should error
	_, err = SymlinkTarget(target)
	if !errors.Is(err, ErrNotASymlink) {
		t.Errorf("got %v, want ErrNotASymlink", err)
	}
}

func TestValidateSymlink(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	target := filepath.Join(t.TempDir(), "target")
	os.MkdirAll(target, 0755)

	CreateSymlink("/Users/test/project", target)

	t.Run("correct target", func(t *testing.T) {
		valid, err := ValidateSymlink("/Users/test/project", target)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !valid {
			t.Error("expected valid")
		}
	})

	t.Run("wrong target", func(t *testing.T) {
		valid, err := ValidateSymlink("/Users/test/project", "/wrong/target")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if valid {
			t.Error("expected invalid")
		}
	})
}
