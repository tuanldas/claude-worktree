package git

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	hookMarkerStart = "# --- claude-worktree hook start ---"
	hookMarkerEnd   = "# --- claude-worktree hook end ---"
	hookContent     = `# --- claude-worktree hook start ---
if command -v claude-worktree &>/dev/null; then
    claude-worktree _hook post-checkout "$@"
fi
# --- claude-worktree hook end ---`
)

// InstallHook installs the post-checkout hook into the git repo.
// If a post-checkout hook already exists, appends the claude-worktree block.
// Idempotent: if the block already exists, no-op.
func InstallHook(runner CommandRunner) error {
	repoRoot, err := GetRepoRoot(runner)
	if err != nil {
		return err
	}

	hookPath := filepath.Join(repoRoot, ".git", "hooks", "post-checkout")

	// Read existing content if any
	existing, err := os.ReadFile(hookPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("reading hook: %w", err)
	}

	content := string(existing)

	// Already installed?
	if strings.Contains(content, hookMarkerStart) {
		return nil
	}

	// Ensure hooks directory exists
	if err := os.MkdirAll(filepath.Dir(hookPath), 0755); err != nil {
		return fmt.Errorf("creating hooks dir: %w", err)
	}

	if content == "" {
		// New file
		content = "#!/bin/bash\n" + hookContent + "\n"
	} else {
		// Append to existing
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += hookContent + "\n"
	}

	return os.WriteFile(hookPath, []byte(content), 0755)
}

// UninstallHook removes the claude-worktree block from the post-checkout hook.
// If the file becomes empty (only shebang), removes the file.
func UninstallHook(runner CommandRunner) error {
	repoRoot, err := GetRepoRoot(runner)
	if err != nil {
		return err
	}

	hookPath := filepath.Join(repoRoot, ".git", "hooks", "post-checkout")

	existing, err := os.ReadFile(hookPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // Nothing to uninstall
		}
		return fmt.Errorf("reading hook: %w", err)
	}

	content := string(existing)
	if !strings.Contains(content, hookMarkerStart) {
		return nil // Not installed
	}

	// Remove the block between markers (inclusive)
	cleaned := removeMarkerBlock(content, hookMarkerStart, hookMarkerEnd)

	// If only shebang remains, delete the file
	trimmed := strings.TrimSpace(cleaned)
	if trimmed == "" || trimmed == "#!/bin/bash" || trimmed == "#!/bin/sh" {
		return os.Remove(hookPath)
	}

	return os.WriteFile(hookPath, []byte(cleaned), 0755)
}

// HookInstalled checks if the claude-worktree hook is installed.
func HookInstalled(runner CommandRunner) (bool, error) {
	repoRoot, err := GetRepoRoot(runner)
	if err != nil {
		return false, err
	}

	hookPath := filepath.Join(repoRoot, ".git", "hooks", "post-checkout")
	data, err := os.ReadFile(hookPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	return strings.Contains(string(data), hookMarkerStart), nil
}

func removeMarkerBlock(content, startMarker, endMarker string) string {
	var result []string
	inBlock := false

	for _, line := range strings.Split(content, "\n") {
		if strings.TrimSpace(line) == startMarker {
			inBlock = true
			continue
		}
		if strings.TrimSpace(line) == endMarker {
			inBlock = false
			continue
		}
		if !inBlock {
			result = append(result, line)
		}
	}

	return strings.Join(result, "\n")
}
