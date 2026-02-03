# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Go CLI tool (`claude-worktree`) that manages Claude Code sessions across git worktrees. It creates persistent session storage with symlinks so that deleting a worktree preserves conversation history and sessions can be merged back to the main branch.

See `Plan.md` for the full specification, command flows, edge cases, and implementation phases.

## Build & Test Commands

```bash
# Build
go build -o claude-worktree .                        # Build binary
go vet ./...                                          # Static analysis

# Test
go test ./...                                         # All tests
go test ./internal/...                                # Unit tests only
go test ./cmd/... -tags=integration                   # Integration tests
go test -v -cover ./...                               # Verbose + coverage
go test -run TestFunctionName ./internal/claude/      # Single test
go test -race ./...                                   # Race detector

# Lint
golangci-lint run ./...                               # Run linter
golangci-lint run --fix ./...                         # Auto-fix

# Module
go mod tidy                                           # Clean up dependencies
```

## Architecture

### Directory Structure

```
cmd/           Cobra commands. One file per subcommand. root.go = root command + global flags.
internal/
  claude/      Claude Code data interaction: path encoding, sessions-index.json parsing.
  storage/     Persistent storage (~/.claude-worktree/), symlinks, session merging, backup/restore.
  git/         Git worktree operations, hook install/uninstall.
  config/      Global config (~/.claude-worktree/config.yaml), per-project config.
  tui/         Bubbletea dashboard: worktree list panel + session browser panel.
scripts/       Git hook templates.
```

### Layer Responsibilities

- `cmd/` is thin: parse flags, call `internal/`, format output. No business logic.
- `internal/` packages do not import each other circularly. Dependency flow: `cmd/ -> internal/*`. Between internal packages: `storage/` may use `claude/` and `config/`, `git/` is standalone.
- Each `internal/` package owns its own error types and wraps lower-level errors with context.

### Key Data Flow

```
User runs "claude-worktree add ../feat feat/xyz"
  -> cmd/add.go parses args
  -> git.WorktreeAdd() creates the worktree
  -> claude.EncodePath() computes the encoded path for the new worktree
  -> storage.EnsurePersistentDir() creates ~/.claude-worktree/projects/<project>/<branch>/
  -> storage.CreateSymlink() links ~/.claude/projects/<encoded> -> persistent dir
```

## Key Concepts

- **Persistent storage**: `~/.claude-worktree/projects/<project>/<branch>/` holds session files permanently.
- **Symlinks**: `~/.claude/projects/<encoded-path>/` symlinks to the persistent storage dir.
- **Session merge on remove**: `*.jsonl` files and UUID subdirs are copied to the main branch's persistent dir. `sessions-index.json` is **never** copied (Claude rebuilds it). No conflicts because session names are UUIDs.
- **Path encoding**: Claude Code encodes `/Users/foo/project` as `-Users-foo-project`. **DecodePath cannot simply reverse this** because paths may contain `-`. It must look up the original path from project config or `sessions-index.json`.

## Code Conventions

### Go Style

- **Naming**: Follow standard Go conventions. Exported names are PascalCase, unexported are camelCase. No stuttering (`storage.StorageManager` -> `storage.Manager`).
- **Errors**: Return `error` as the last return value. Wrap with `fmt.Errorf("operation: %w", err)` to preserve the error chain. Use sentinel errors (`var ErrNotFound = errors.New(...)`) for errors callers need to check.
- **Functions**: Keep functions short and focused. If a function exceeds ~50 lines, consider splitting. Prefer early returns over deep nesting.
- **Interfaces**: Define interfaces where they are used, not where they are implemented. Keep interfaces small (1-3 methods).
- **Context**: Pass `context.Context` as the first parameter for operations that may be cancelled (exec commands, file I/O with timeouts).

### CLI Output

ASCII prefixes only, **no emoji**:

```
[OK]  Success messages
[X]   Error messages (with "Try:" hint when possible)
[!]   Warnings
[i]   Informational messages
```

Use `charmbracelet/log` for colored output. Log levels map to prefixes: Info -> `[i]`, Warn -> `[!]`, Error -> `[X]`.

### Error Handling Pattern

Every operation follows this sequence:
1. **Validate input** - Check arguments, flags, formats
2. **Check preconditions** - Is this a git repo? Does the worktree exist? Is the symlink valid?
3. **Execute** - Perform the operation
4. **Verify result** - Confirm the expected state after execution

### Cobra Command Pattern

```go
var fooCmd = &cobra.Command{
    Use:   "foo <required-arg> [optional-arg]",
    Short: "One-line description",
    Args:  cobra.MinimumNArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        // 1. Parse flags and args
        // 2. Call internal/ functions
        // 3. Format and print output
        return nil
    },
}

func init() {
    rootCmd.AddCommand(fooCmd)
    fooCmd.Flags().BoolP("force", "f", false, "Force operation")
}
```

### Testing Conventions

- Test files live next to source: `paths.go` -> `paths_test.go`.
- Use table-driven tests for functions with multiple input/output cases.
- Use `t.TempDir()` for tests that need filesystem access. Never write to real `~/.claude/` or `~/.claude-worktree/` paths in tests.
- Test function naming: `TestFunctionName_scenario` (e.g., `TestEncodePath_withSpecialChars`).
- For `os/exec` calls (git commands), use interfaces so tests can mock the executor.

### File Operations

- Always use `os.MkdirAll` instead of `os.Mkdir` for creating directories.
- Symlink operations must be idempotent: creating a symlink that already points to the correct target is a no-op, not an error.
- When copying session files during merge, skip `sessions-index.json` explicitly. Copy only `*.jsonl` files and UUID subdirectories.

## Dependencies

| Package | Purpose |
|---|---|
| `spf13/cobra` | CLI framework |
| `charmbracelet/bubbletea` | TUI framework |
| `charmbracelet/lipgloss` | TUI styling |
| `charmbracelet/bubbles` | TUI components (table, list, spinner) |
| `charmbracelet/log` | Colored CLI output |
| `gopkg.in/yaml.v3` | Config file parsing |

## Language

Code and exported identifiers: English. Comments and Plan.md: may be in Vietnamese.
