package cmd

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
	"github.com/tuanldas/claude-worktree/internal/config"
	"github.com/tuanldas/claude-worktree/internal/git"
)

var configCmd = &cobra.Command{
	Use:   "config [key] [value]",
	Short: "View or set configuration",
	Long: `View or set global configuration values.
Use --project to view or set per-project configuration.

Examples:
  claude-worktree config                              # View all global config
  claude-worktree config auto_merge_on_remove         # View one key
  claude-worktree config auto_merge_on_remove false   # Set one key
  claude-worktree config --project merge_strategy move # Per-project config`,
	Args: cobra.MaximumNArgs(2),
	RunE: runConfig,
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.Flags().Bool("project", false, "use per-project config instead of global")
}

func runConfig(cmd *cobra.Command, args []string) error {
	isProject, _ := cmd.Flags().GetBool("project")

	if isProject {
		return runProjectConfig(args)
	}
	return runGlobalConfig(args)
}

func runGlobalConfig(args []string) error {
	switch len(args) {
	case 0:
		// Show all
		cfg, err := config.ReadGlobalConfig()
		if err != nil {
			return fmt.Errorf("reading global config: %w", err)
		}
		keys := config.ListGlobalConfigKeys()
		sort.Strings(keys)
		for _, k := range keys {
			val, _ := config.GetGlobalConfigValue(k)
			fmt.Printf("%-30s %s\n", k, val)
		}
		_ = cfg
		return nil

	case 1:
		// Get one key
		val, err := config.GetGlobalConfigValue(args[0])
		if err != nil {
			return err
		}
		fmt.Println(val)
		return nil

	case 2:
		// Set one key
		if err := config.SetGlobalConfigValue(args[0], args[1]); err != nil {
			return err
		}
		fmt.Printf("[OK] %s = %s\n", args[0], args[1])
		return nil
	}
	return nil
}

func runProjectConfig(args []string) error {
	runner := git.DefaultRunner{}
	repoRoot, err := git.GetRepoRoot(runner)
	if err != nil {
		return fmt.Errorf("not a git repository")
	}
	projectName := config.ProjectNameFromPath(repoRoot)

	switch len(args) {
	case 0:
		// Show all project config
		cfg, err := config.ReadProjectConfig(projectName)
		if err != nil {
			return fmt.Errorf("reading project config: %w", err)
		}
		fmt.Printf("PROJECT: %s\n\n", projectName)
		keys := config.ListProjectConfigKeys()
		sort.Strings(keys)
		for _, k := range keys {
			val, _ := config.GetProjectConfigValue(projectName, k)
			fmt.Printf("%-30s %s\n", k, val)
		}
		_ = cfg
		return nil

	case 1:
		// Get one key
		val, err := config.GetProjectConfigValue(projectName, args[0])
		if err != nil {
			return err
		}
		fmt.Println(val)
		return nil

	case 2:
		// Set one key
		if err := config.SetProjectConfigValue(projectName, args[0], args[1]); err != nil {
			return err
		}
		fmt.Printf("[OK] %s.%s = %s\n", projectName, args[0], args[1])
		return nil
	}
	return nil
}
