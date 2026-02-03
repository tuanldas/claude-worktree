package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeRunnerWithRepo returns repo root for hook tests.
type fakeRunnerWithRepo struct {
	repoRoot string
}

func (f fakeRunnerWithRepo) Run(name string, args ...string) ([]byte, error) {
	return []byte(f.repoRoot + "\n"), nil
}

func (f fakeRunnerWithRepo) RunInDir(dir string, name string, args ...string) ([]byte, error) {
	return []byte(f.repoRoot + "\n"), nil
}

func setupFakeRepo(t *testing.T) (string, CommandRunner) {
	t.Helper()
	repoRoot := t.TempDir()
	os.MkdirAll(filepath.Join(repoRoot, ".git", "hooks"), 0755)
	return repoRoot, fakeRunnerWithRepo{repoRoot: repoRoot}
}

func TestInstallHook_newFile(t *testing.T) {
	repoRoot, runner := setupFakeRepo(t)

	err := InstallHook(runner)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hookPath := filepath.Join(repoRoot, ".git", "hooks", "post-checkout")
	data, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatalf("hook not created: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "#!/bin/bash") {
		t.Error("missing shebang")
	}
	if !strings.Contains(content, hookMarkerStart) {
		t.Error("missing start marker")
	}
	if !strings.Contains(content, hookMarkerEnd) {
		t.Error("missing end marker")
	}
	if !strings.Contains(content, "claude-worktree _hook post-checkout") {
		t.Error("missing hook command")
	}

	// Check executable permission
	info, _ := os.Stat(hookPath)
	if info.Mode()&0111 == 0 {
		t.Error("hook should be executable")
	}
}

func TestInstallHook_existingFile(t *testing.T) {
	repoRoot, runner := setupFakeRepo(t)

	hookPath := filepath.Join(repoRoot, ".git", "hooks", "post-checkout")
	existing := "#!/bin/bash\necho 'existing hook'\n"
	os.WriteFile(hookPath, []byte(existing), 0755)

	err := InstallHook(runner)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, _ := os.ReadFile(hookPath)
	content := string(data)

	if !strings.Contains(content, "existing hook") {
		t.Error("existing content should be preserved")
	}
	if !strings.Contains(content, hookMarkerStart) {
		t.Error("our block should be appended")
	}
}

func TestInstallHook_idempotent(t *testing.T) {
	_, runner := setupFakeRepo(t)

	InstallHook(runner)
	err := InstallHook(runner)
	if err != nil {
		t.Fatalf("second install should not error: %v", err)
	}
}

func TestUninstallHook_removesBlock(t *testing.T) {
	repoRoot, runner := setupFakeRepo(t)

	hookPath := filepath.Join(repoRoot, ".git", "hooks", "post-checkout")
	content := "#!/bin/bash\necho 'before'\n" + hookContent + "\necho 'after'\n"
	os.WriteFile(hookPath, []byte(content), 0755)

	err := UninstallHook(runner)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, _ := os.ReadFile(hookPath)
	result := string(data)

	if strings.Contains(result, hookMarkerStart) {
		t.Error("start marker should be removed")
	}
	if !strings.Contains(result, "before") {
		t.Error("content before block should be preserved")
	}
	if !strings.Contains(result, "after") {
		t.Error("content after block should be preserved")
	}
}

func TestUninstallHook_removesFileIfEmpty(t *testing.T) {
	repoRoot, runner := setupFakeRepo(t)

	// Install then uninstall — file should be deleted since only our content
	InstallHook(runner)
	err := UninstallHook(runner)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hookPath := filepath.Join(repoRoot, ".git", "hooks", "post-checkout")
	if _, err := os.Stat(hookPath); !os.IsNotExist(err) {
		t.Error("hook file should be removed when empty")
	}
}

func TestUninstallHook_noFile(t *testing.T) {
	_, runner := setupFakeRepo(t)

	err := UninstallHook(runner)
	if err != nil {
		t.Fatalf("should not error when no hook exists: %v", err)
	}
}

func TestHookInstalled(t *testing.T) {
	_, runner := setupFakeRepo(t)

	installed, err := HookInstalled(runner)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if installed {
		t.Error("should not be installed initially")
	}

	InstallHook(runner)

	installed, err = HookInstalled(runner)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !installed {
		t.Error("should be installed after InstallHook")
	}
}

func TestRemoveMarkerBlock(t *testing.T) {
	input := "line1\n# --- claude-worktree hook start ---\nhook content\n# --- claude-worktree hook end ---\nline2\n"
	result := removeMarkerBlock(input, hookMarkerStart, hookMarkerEnd)

	if strings.Contains(result, "hook content") {
		t.Error("block content should be removed")
	}
	if !strings.Contains(result, "line1") || !strings.Contains(result, "line2") {
		t.Error("surrounding lines should be preserved")
	}
}
