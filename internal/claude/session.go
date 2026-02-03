package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

const sessionIndexFile = "sessions-index.json"

// SessionIndex represents Claude Code's sessions-index.json.
type SessionIndex struct {
	Version      int            `json:"version"`
	Entries      []SessionEntry `json:"entries"`
	OriginalPath string         `json:"originalPath"`
}

// SessionEntry represents a single session in the index.
type SessionEntry struct {
	SessionID    string `json:"sessionId"`
	FullPath     string `json:"fullPath"`
	FileMtime    int64  `json:"fileMtime"`
	FirstPrompt  string `json:"firstPrompt"`
	Summary      string `json:"summary"`
	MessageCount int    `json:"messageCount"`
	Created      string `json:"created"`
	Modified     string `json:"modified"`
	GitBranch    string `json:"gitBranch"`
	ProjectPath  string `json:"projectPath"`
	IsSidechain  bool   `json:"isSidechain"`
}

// ReadSessionIndex reads and parses sessions-index.json from a directory.
func ReadSessionIndex(dir string) (*SessionIndex, error) {
	data, err := os.ReadFile(filepath.Join(dir, sessionIndexFile))
	if err != nil {
		return nil, err
	}

	var index SessionIndex
	if err := json.Unmarshal(data, &index); err != nil {
		return nil, err
	}
	return &index, nil
}

// CountSessions counts *.jsonl files in a directory, excluding sessions-index.json.
func CountSessions(dir string) (int, error) {
	files, err := ListSessionFiles(dir)
	if err != nil {
		return 0, err
	}
	return len(files), nil
}

// ListSessionFiles returns paths of *.jsonl files, excluding sessions-index.json.
func ListSessionFiles(dir string) ([]string, error) {
	matches, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if err != nil {
		return nil, err
	}

	var files []string
	for _, m := range matches {
		if filepath.Base(m) != sessionIndexFile {
			files = append(files, m)
		}
	}
	return files, nil
}

// ListSessionDirs returns paths of subdirectories in a directory.
// These are typically UUID-named directories containing session metadata.
func ListSessionDirs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, filepath.Join(dir, e.Name()))
		}
	}
	return dirs, nil
}

// IsSessionIndexFile returns true if the filename is sessions-index.json.
func IsSessionIndexFile(name string) bool {
	return strings.EqualFold(filepath.Base(name), sessionIndexFile)
}
