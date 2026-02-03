package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteAndReadProjectConfig(t *testing.T) {
	// Override home dir for testing
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	cfg := &ProjectConfig{
		RepoPath:      "/Users/test/project",
		MainBranch:    "main",
		MergeStrategy: "copy",
		Created:       "2026-02-03T12:00:00+07:00",
	}

	err := WriteProjectConfig("test-project", cfg)
	if err != nil {
		t.Fatalf("WriteProjectConfig: %v", err)
	}

	// Verify file exists
	dir, _ := ProjectDir("test-project")
	if _, err := os.Stat(filepath.Join(dir, "config.yaml")); err != nil {
		t.Fatalf("config.yaml not created: %v", err)
	}

	// Read back
	got, err := ReadProjectConfig("test-project")
	if err != nil {
		t.Fatalf("ReadProjectConfig: %v", err)
	}

	if got.RepoPath != cfg.RepoPath {
		t.Errorf("RepoPath: got %q, want %q", got.RepoPath, cfg.RepoPath)
	}
	if got.MainBranch != cfg.MainBranch {
		t.Errorf("MainBranch: got %q, want %q", got.MainBranch, cfg.MainBranch)
	}
	if got.MergeStrategy != cfg.MergeStrategy {
		t.Errorf("MergeStrategy: got %q, want %q", got.MergeStrategy, cfg.MergeStrategy)
	}
}

func TestReadProjectConfig_notFound(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	_, err := ReadProjectConfig("nonexistent")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v, want ErrNotFound", err)
	}
}

func TestProjectNameFromPath(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"/Users/test/project", "project"},
		{"/Users/test/my-app", "my-app"},
		{"/Users/test/project/", "project"},
		{"/a", "a"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := ProjectNameFromPath(tt.input)
			if got != tt.want {
				t.Errorf("ProjectNameFromPath(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestBaseDir(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	got, err := BaseDir()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join(tmpHome, ".claude-worktree")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestNewProjectConfig(t *testing.T) {
	cfg := NewProjectConfig("/Users/test/project", "main")
	if cfg.RepoPath != "/Users/test/project" {
		t.Errorf("RepoPath: got %q", cfg.RepoPath)
	}
	if cfg.MainBranch != "main" {
		t.Errorf("MainBranch: got %q", cfg.MainBranch)
	}
	if cfg.MergeStrategy != "copy" {
		t.Errorf("MergeStrategy: got %q", cfg.MergeStrategy)
	}
	if cfg.Created == "" {
		t.Error("Created should not be empty")
	}
}
