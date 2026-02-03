package config

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

var ErrNotFound = errors.New("config not found")

const baseDirName = ".claude-worktree"

// ProjectConfig holds per-project configuration.
type ProjectConfig struct {
	RepoPath      string `yaml:"repo_path"`
	MainBranch    string `yaml:"main_branch"`
	MergeStrategy string `yaml:"merge_strategy"`
	Created       string `yaml:"created"`
}

// BaseDir returns ~/.claude-worktree
func BaseDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, baseDirName), nil
}

// ProjectDir returns ~/.claude-worktree/projects/<projectName>
func ProjectDir(projectName string) (string, error) {
	base, err := BaseDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "projects", projectName), nil
}

// ReadProjectConfig reads the per-project config file.
func ReadProjectConfig(projectName string) (*ProjectConfig, error) {
	dir, err := ProjectDir(projectName)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var cfg ProjectConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// WriteProjectConfig writes the per-project config file.
func WriteProjectConfig(projectName string, cfg *ProjectConfig) error {
	dir, err := ProjectDir(projectName)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, "config.yaml"), data, 0644)
}

// ProjectNameFromPath derives a project name from the repository root path.
func ProjectNameFromPath(repoRoot string) string {
	return filepath.Base(repoRoot)
}

// NewProjectConfig creates a ProjectConfig with defaults.
func NewProjectConfig(repoPath, mainBranch string) *ProjectConfig {
	return &ProjectConfig{
		RepoPath:      repoPath,
		MainBranch:    mainBranch,
		MergeStrategy: "copy",
		Created:       time.Now().Format(time.RFC3339),
	}
}
