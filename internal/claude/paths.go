package claude

import (
	"os"
	"path/filepath"
	"strings"
)

// EncodePath converts an absolute path to Claude Code's encoded format.
// "/Users/foo/project" -> "-Users-foo-project"
func EncodePath(absPath string) string {
	return strings.ReplaceAll(absPath, "/", "-")
}

// DecodePath resolves an encoded path back to the original absolute path.
// Cannot simply reverse the encoding because paths may contain "-".
// Uses repoPath if available, otherwise falls back to naive replacement.
func DecodePath(encoded string, repoPath string) string {
	if repoPath != "" {
		return repoPath
	}
	return strings.ReplaceAll(encoded, "-", "/")
}

// ClaudeProjectsDir returns the default Claude projects directory.
func ClaudeProjectsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".claude", "projects"), nil
}

// ClaudeProjectDir returns the full path to a Claude project dir for a given absolute path.
// e.g., ~/.claude/projects/-Users-foo-project
func ClaudeProjectDir(absPath string) (string, error) {
	projectsDir, err := ClaudeProjectsDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(projectsDir, EncodePath(absPath)), nil
}

// SanitizeBranchName converts a git branch name to a safe directory name.
// "feat/my-feature" -> "feat-my-feature"
func SanitizeBranchName(branch string) string {
	return strings.ReplaceAll(branch, "/", "-")
}
