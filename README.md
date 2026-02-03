# claude-worktree

Manage Claude Code sessions across git worktrees. Preserves conversation history when deleting worktrees and supports running Claude on multiple branches simultaneously.

## Problem

Claude Code stores sessions by project path at `~/.claude/projects/<encoded-path>/`. Each git worktree has a different absolute path, so Claude treats each as a separate project. Deleting a worktree means losing all its sessions.

## Solution

`claude-worktree` creates persistent storage at `~/.claude-worktree/` and uses symlinks into `~/.claude/projects/` so that:

- Each branch gets its own persistent session directory
- Deleting a worktree preserves all sessions
- Sessions can be merged back to the main branch
- Multiple worktrees can run Claude simultaneously without conflicts

## Install

```bash
# Go install
go install github.com/tuanldas/claude-worktree@latest

# Homebrew
brew install tuanldas/tap/claude-worktree

# From source
git clone https://github.com/tuanldas/claude-worktree.git
cd claude-worktree
make install
```

## Quick Start

```bash
# Create a worktree with persistent sessions
claude-worktree add ../my-feature feat/my-feature

# Work with Claude in both the main repo and the worktree...

# List all worktrees and session counts
claude-worktree list

# Remove worktree (sessions auto-merge to main)
claude-worktree remove ../my-feature

# Resume any session from main
claude-worktree resume
```

## Commands

### Core

| Command | Description |
|---------|-------------|
| `add <path> [branch]` | Create worktree with persistent Claude sessions |
| `remove <path>` | Remove worktree, merge sessions to main |
| `list` | List worktrees with session counts and status |

### Session Management

| Command | Description |
|---------|-------------|
| `sessions [branch]` | List sessions in detail (ID, date, summary) |
| `backup [branch]` | Create timestamped backup (`--all` for all branches) |
| `restore <path>` | Restore sessions from a backup |
| `cleanup` | Remove orphan sessions (`--days N`, `--dry-run`) |

### Configuration

| Command | Description |
|---------|-------------|
| `config [key] [value]` | View/set global config |
| `config --project [key] [value]` | View/set per-project config |
| `hook install` | Install post-checkout git hook |
| `hook uninstall` | Remove the git hook |

### Interactive

| Command | Description |
|---------|-------------|
| `resume [session-id]` | Resume a session (interactive picker if no ID) |
| `dashboard` | TUI dashboard with worktree and session browser |

## How It Works

```
~/.claude-worktree/                          # Persistent storage
  projects/
    my-project/
      config.yaml                            # Per-project config
      main/          <-- symlink <-- ~/.claude/projects/-Users-...-project/
      feat-xyz/      <-- symlink <-- ~/.claude/projects/-Users-...-feature/

When removing a worktree:
  1. Copy *.jsonl + UUID subdirs from feat-xyz/ to main/
     (sessions-index.json is NOT copied - Claude rebuilds it)
  2. Remove symlink
  3. git worktree remove
  => /resume in main sees all conversations including from feature branches
```

No conflicts on merge because each session has a unique UUID name.

## Configuration

### Global (`~/.claude-worktree/config.yaml`)

| Key | Default | Description |
|-----|---------|-------------|
| `claude_projects_dir` | `~/.claude/projects` | Claude's project directory |
| `auto_merge_on_remove` | `true` | Merge sessions when removing worktree |
| `auto_backup_before_merge` | `true` | Backup before merging |
| `cleanup_after_days` | `30` | Days before orphan cleanup |

### Per-project (`~/.claude-worktree/projects/<name>/config.yaml`)

| Key | Default | Description |
|-----|---------|-------------|
| `repo_path` | - | Absolute path to the repository |
| `main_branch` | `main` | Main branch name |
| `merge_strategy` | `copy` | `copy` or `move` |

## Remove Flags

```bash
claude-worktree remove <path>            # Merge sessions then remove
claude-worktree remove <path> --no-merge # Remove without merging
claude-worktree remove <path> --force    # Force remove (uncommitted changes)
claude-worktree remove <path> --clean    # Also delete persistent storage
```

## License

MIT
