package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

var ErrNotFound = errors.New("config not found")

const baseDirName = ".claude-worktree"

// GlobalConfig holds global configuration (~/.claude-worktree/config.yaml).
type GlobalConfig struct {
	ClaudeProjectsDir     string `yaml:"claude_projects_dir"`
	AutoMergeOnRemove     bool   `yaml:"auto_merge_on_remove"`
	AutoBackupBeforeMerge bool   `yaml:"auto_backup_before_merge"`
	CleanupAfterDays      int    `yaml:"cleanup_after_days"`
}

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

// DefaultGlobalConfig returns a GlobalConfig with default values.
func DefaultGlobalConfig() *GlobalConfig {
	return &GlobalConfig{
		ClaudeProjectsDir:     "~/.claude/projects",
		AutoMergeOnRemove:     true,
		AutoBackupBeforeMerge: true,
		CleanupAfterDays:      30,
	}
}

// ReadGlobalConfig reads the global config file.
// Returns defaults if the file doesn't exist.
func ReadGlobalConfig() (*GlobalConfig, error) {
	base, err := BaseDir()
	if err != nil {
		return DefaultGlobalConfig(), nil
	}

	data, err := os.ReadFile(filepath.Join(base, "config.yaml"))
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultGlobalConfig(), nil
		}
		return nil, err
	}

	cfg := DefaultGlobalConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// WriteGlobalConfig writes the global config file.
func WriteGlobalConfig(cfg *GlobalConfig) error {
	base, err := BaseDir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(base, 0755); err != nil {
		return err
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(base, "config.yaml"), data, 0644)
}

// globalConfigKeys maps config key names to getter/setter functions.
var globalConfigKeys = map[string]struct {
	Get func(*GlobalConfig) string
	Set func(*GlobalConfig, string) error
}{
	"claude_projects_dir": {
		Get: func(c *GlobalConfig) string { return c.ClaudeProjectsDir },
		Set: func(c *GlobalConfig, v string) error { c.ClaudeProjectsDir = v; return nil },
	},
	"auto_merge_on_remove": {
		Get: func(c *GlobalConfig) string { return fmt.Sprintf("%v", c.AutoMergeOnRemove) },
		Set: func(c *GlobalConfig, v string) error {
			c.AutoMergeOnRemove = parseBool(v)
			return nil
		},
	},
	"auto_backup_before_merge": {
		Get: func(c *GlobalConfig) string { return fmt.Sprintf("%v", c.AutoBackupBeforeMerge) },
		Set: func(c *GlobalConfig, v string) error {
			c.AutoBackupBeforeMerge = parseBool(v)
			return nil
		},
	},
	"cleanup_after_days": {
		Get: func(c *GlobalConfig) string { return fmt.Sprintf("%d", c.CleanupAfterDays) },
		Set: func(c *GlobalConfig, v string) error {
			var days int
			if _, err := fmt.Sscanf(v, "%d", &days); err != nil {
				return fmt.Errorf("invalid number: %s", v)
			}
			c.CleanupAfterDays = days
			return nil
		},
	},
}

// projectConfigKeys maps config key names to getter/setter functions.
var projectConfigKeys = map[string]struct {
	Get func(*ProjectConfig) string
	Set func(*ProjectConfig, string) error
}{
	"repo_path": {
		Get: func(c *ProjectConfig) string { return c.RepoPath },
		Set: func(c *ProjectConfig, v string) error { c.RepoPath = v; return nil },
	},
	"main_branch": {
		Get: func(c *ProjectConfig) string { return c.MainBranch },
		Set: func(c *ProjectConfig, v string) error { c.MainBranch = v; return nil },
	},
	"merge_strategy": {
		Get: func(c *ProjectConfig) string { return c.MergeStrategy },
		Set: func(c *ProjectConfig, v string) error {
			if v != "copy" && v != "move" {
				return fmt.Errorf("merge_strategy must be 'copy' or 'move'")
			}
			c.MergeStrategy = v
			return nil
		},
	},
}

// GetGlobalConfigValue gets a single global config value by key.
func GetGlobalConfigValue(key string) (string, error) {
	entry, ok := globalConfigKeys[key]
	if !ok {
		return "", fmt.Errorf("unknown config key: %s", key)
	}
	cfg, err := ReadGlobalConfig()
	if err != nil {
		return "", err
	}
	return entry.Get(cfg), nil
}

// SetGlobalConfigValue sets a single global config value by key.
func SetGlobalConfigValue(key, value string) error {
	entry, ok := globalConfigKeys[key]
	if !ok {
		return fmt.Errorf("unknown config key: %s", key)
	}
	cfg, err := ReadGlobalConfig()
	if err != nil {
		return err
	}
	if err := entry.Set(cfg, value); err != nil {
		return err
	}
	return WriteGlobalConfig(cfg)
}

// GetProjectConfigValue gets a single project config value by key.
func GetProjectConfigValue(projectName, key string) (string, error) {
	entry, ok := projectConfigKeys[key]
	if !ok {
		return "", fmt.Errorf("unknown project config key: %s", key)
	}
	cfg, err := ReadProjectConfig(projectName)
	if err != nil {
		return "", err
	}
	return entry.Get(cfg), nil
}

// SetProjectConfigValue sets a single project config value by key.
func SetProjectConfigValue(projectName, key, value string) error {
	entry, ok := projectConfigKeys[key]
	if !ok {
		return fmt.Errorf("unknown project config key: %s", key)
	}
	cfg, err := ReadProjectConfig(projectName)
	if err != nil {
		return err
	}
	if err := entry.Set(cfg, value); err != nil {
		return err
	}
	return WriteProjectConfig(projectName, cfg)
}

// ListGlobalConfigKeys returns all valid global config key names.
func ListGlobalConfigKeys() []string {
	keys := make([]string, 0, len(globalConfigKeys))
	for k := range globalConfigKeys {
		keys = append(keys, k)
	}
	return keys
}

// ListProjectConfigKeys returns all valid project config key names.
func ListProjectConfigKeys() []string {
	keys := make([]string, 0, len(projectConfigKeys))
	for k := range projectConfigKeys {
		keys = append(keys, k)
	}
	return keys
}

func parseBool(s string) bool {
	return s == "true" || s == "1" || s == "yes"
}
