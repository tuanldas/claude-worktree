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

func TestDefaultGlobalConfig(t *testing.T) {
	cfg := DefaultGlobalConfig()
	if cfg.ClaudeProjectsDir != "~/.claude/projects" {
		t.Errorf("ClaudeProjectsDir: got %q", cfg.ClaudeProjectsDir)
	}
	if !cfg.AutoMergeOnRemove {
		t.Error("AutoMergeOnRemove should be true")
	}
	if !cfg.AutoBackupBeforeMerge {
		t.Error("AutoBackupBeforeMerge should be true")
	}
	if cfg.CleanupAfterDays != 30 {
		t.Errorf("CleanupAfterDays: got %d", cfg.CleanupAfterDays)
	}
}

func TestWriteAndReadGlobalConfig(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	cfg := &GlobalConfig{
		ClaudeProjectsDir:     "/custom/path",
		AutoMergeOnRemove:     false,
		AutoBackupBeforeMerge: true,
		CleanupAfterDays:      60,
	}

	if err := WriteGlobalConfig(cfg); err != nil {
		t.Fatalf("WriteGlobalConfig: %v", err)
	}

	got, err := ReadGlobalConfig()
	if err != nil {
		t.Fatalf("ReadGlobalConfig: %v", err)
	}

	if got.ClaudeProjectsDir != "/custom/path" {
		t.Errorf("ClaudeProjectsDir: got %q", got.ClaudeProjectsDir)
	}
	if got.AutoMergeOnRemove != false {
		t.Error("AutoMergeOnRemove should be false")
	}
	if got.CleanupAfterDays != 60 {
		t.Errorf("CleanupAfterDays: got %d", got.CleanupAfterDays)
	}
}

func TestReadGlobalConfig_defaults(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	// No file written — should return defaults
	cfg, err := ReadGlobalConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ClaudeProjectsDir != "~/.claude/projects" {
		t.Errorf("expected default, got %q", cfg.ClaudeProjectsDir)
	}
}

func TestGetSetGlobalConfigValue(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	// Set
	if err := SetGlobalConfigValue("cleanup_after_days", "90"); err != nil {
		t.Fatalf("SetGlobalConfigValue: %v", err)
	}

	// Get
	val, err := GetGlobalConfigValue("cleanup_after_days")
	if err != nil {
		t.Fatalf("GetGlobalConfigValue: %v", err)
	}
	if val != "90" {
		t.Errorf("got %q, want 90", val)
	}

	// Unknown key
	_, err = GetGlobalConfigValue("nonexistent")
	if err == nil {
		t.Error("expected error for unknown key")
	}
}

func TestGetSetProjectConfigValue(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	// Write initial config
	WriteProjectConfig("testproj", NewProjectConfig("/test/path", "main"))

	// Set
	if err := SetProjectConfigValue("testproj", "merge_strategy", "move"); err != nil {
		t.Fatalf("SetProjectConfigValue: %v", err)
	}

	// Get
	val, err := GetProjectConfigValue("testproj", "merge_strategy")
	if err != nil {
		t.Fatalf("GetProjectConfigValue: %v", err)
	}
	if val != "move" {
		t.Errorf("got %q, want move", val)
	}

	// Invalid merge_strategy
	if err := SetProjectConfigValue("testproj", "merge_strategy", "invalid"); err == nil {
		t.Error("expected error for invalid merge_strategy")
	}
}

func TestParseBool(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"true", true},
		{"1", true},
		{"yes", true},
		{"false", false},
		{"0", false},
		{"no", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := parseBool(tt.input); got != tt.want {
			t.Errorf("parseBool(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
