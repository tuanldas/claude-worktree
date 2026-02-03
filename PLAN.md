# claude-worktree - Implementation Plan

Go CLI tool quan ly Claude Code sessions khi su dung git worktree.
Giu lai conversation khi xoa worktree, ho tro chay Claude dong thoi tren nhieu branch.

---

## Van de

Claude Code luu session theo duong dan du an tai `~/.claude/projects/<encoded-path>/`.
Path encoding: thay `/` thanh `-` (vd: `/Users/foo/project` -> `-Users-foo-project`).

Moi worktree co path khac -> Claude coi la project khac -> xoa worktree = mat session.

## Giai phap

Persistent storage rieng cho moi branch, symlink vao `~/.claude/projects/`:

```
~/.claude-worktree/                              # Persistent storage
  projects/
    <project-name>/
      main/            <-- symlink <-- ~/.claude/projects/-Users-...-project/
      feat-xyz/        <-- symlink <-- ~/.claude/projects/-Users-...-project-feature/

Khi xoa worktree:
  1. Auto backup (tuy chon)
  2. Copy *.jsonl + subdirs tu feat-xyz/ vao main/
     (KHONG copy sessions-index.json - Claude tu rebuild)
  3. Xoa symlink trong ~/.claude/projects/
  4. git worktree remove
  => /resume trong main thay tat ca conversation ke ca tu feature branch
```

Khong conflict khi merge vi moi session co ten UUID duy nhat.
Chay dong thoi an toan vi moi branch co thu muc persistent rieng.

---

## Session Structure (Claude Code)

```
~/.claude/projects/-Users-tuanldas-Desktop-Codes-tuanldas-ccs/
  sessions-index.json              # Index - chua projectPath, fullPath, gitBranch
  88cc42f1-...jsonl                # Conversation data
  88cc42f1-.../                    # Session metadata (tasks, plans)
```

sessions-index.json format:
```json
{
  "version": 1,
  "entries": [
    {
      "sessionId": "88cc42f1-d2df-46e8-bcb3-a700ff66ded4",
      "fullPath": "/Users/.../<uuid>.jsonl",
      "firstPrompt": "...",
      "summary": "...",
      "messageCount": 36,
      "created": "2026-01-21T09:03:20.654Z",
      "modified": "2026-01-26T01:55:07.772Z",
      "gitBranch": "main",
      "projectPath": "/Users/tuanldas/Desktop/Codes/tuanldas/ccs",
      "isSidechain": false
    }
  ],
  "originalPath": "/Users/tuanldas/Desktop/Codes/tuanldas/ccs"
}
```

---

## Project Structure

```
claude-worktree/
├── main.go
├── go.mod
├── go.sum
├── Makefile
├── .goreleaser.yaml
│
├── cmd/                              # Cobra commands
│   ├── root.go                       # Root command + global flags
│   ├── add.go                        # claude-worktree add
│   ├── remove.go                     # claude-worktree remove
│   ├── list.go                       # claude-worktree list
│   ├── sessions.go                   # claude-worktree sessions
│   ├── backup.go                     # claude-worktree backup
│   ├── restore.go                    # claude-worktree restore
│   ├── cleanup.go                    # claude-worktree cleanup
│   ├── config_cmd.go                 # claude-worktree config
│   ├── hook.go                       # claude-worktree hook install/uninstall
│   ├── resume.go                     # claude-worktree resume
│   └── dashboard.go                  # claude-worktree dashboard (TUI)
│
├── internal/
│   ├── claude/
│   │   ├── paths.go                  # Encode/decode project paths
│   │   ├── paths_test.go
│   │   ├── session.go                # Parse/write sessions-index.json
│   │   └── session_test.go
│   │
│   ├── storage/
│   │   ├── persistent.go             # Manage ~/.claude-worktree/ structure
│   │   ├── persistent_test.go
│   │   ├── symlink.go                # Create/remove/validate symlinks
│   │   ├── symlink_test.go
│   │   ├── merge.go                  # Merge sessions between branches
│   │   ├── merge_test.go
│   │   ├── backup.go                 # Backup/restore operations
│   │   └── backup_test.go
│   │
│   ├── git/
│   │   ├── worktree.go               # Git worktree operations
│   │   ├── worktree_test.go
│   │   ├── hooks.go                  # Git hook install/uninstall
│   │   └── hooks_test.go
│   │
│   ├── config/
│   │   ├── config.go                 # Global + per-project config
│   │   └── config_test.go
│   │
│   └── tui/
│       ├── dashboard.go              # Main TUI layout
│       ├── worktree_list.go          # Left panel - worktree list
│       ├── session_browser.go        # Right panel - session browser
│       └── styles.go                 # Lipgloss styles
│
└── scripts/
    └── post-checkout.sh              # Git hook template
```

---

## Go Dependencies

```
github.com/spf13/cobra                  # CLI framework
github.com/charmbracelet/bubbletea      # TUI framework
github.com/charmbracelet/lipgloss       # TUI styling
github.com/charmbracelet/bubbles        # TUI components (table, list, spinner)
gopkg.in/yaml.v3                        # Config parsing
github.com/charmbracelet/log             # Colored/structured logging cho CLI output
```

---

## Data Structures

### Config Files

```yaml
# ~/.claude-worktree/config.yaml (global)
claude_projects_dir: "~/.claude/projects"
auto_merge_on_remove: true
auto_backup_before_merge: true
cleanup_after_days: 30
```

```yaml
# ~/.claude-worktree/projects/<name>/config.yaml (per-project)
repo_path: "/Users/tuanldas/Desktop/Codes/tuanldas/ccs"
main_branch: "main"
merge_strategy: "copy"   # copy | move
created: "2026-02-03T..."
```

### Go Types

```go
// internal/claude/paths.go

// Claude Code encoding: thay "/" thanh "-"
// Vi du: "/Users/tuanldas/Desktop" -> "-Users-tuanldas-Desktop"
func EncodePath(absPath string) string {
    return strings.ReplaceAll(absPath, "/", "-")
}

// DecodePath: KHONG dung strings.ReplaceAll(encoded, "-", "/")
// vi path goc co the chua dau "-" (vd: /Users/my-user/my-project)
// -> encode: -Users-my-user-my-project
// -> decode sai: /Users/my/user/my/project
//
// Giai phap: lookup tu encoded path trong ~/.claude/projects/
// hoac luu original path trong project config.
func DecodePath(encoded string, projectCfg *ProjectConfig) string {
    // Uu tien: tra ve tu config (luon chinh xac)
    if projectCfg != nil && projectCfg.RepoPath != "" {
        return projectCfg.RepoPath
    }
    // Fallback: doc originalPath tu sessions-index.json
    // Chi dung simple replace khi khong co nguon nao khac
    return strings.ReplaceAll(encoded, "-", "/")
}
```

```go
// internal/claude/session.go

type SessionIndex struct {
    Version      int            `json:"version"`
    Entries      []SessionEntry `json:"entries"`
    OriginalPath string         `json:"originalPath"`
}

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
```

```go
// internal/config/config.go

type GlobalConfig struct {
    ClaudeProjectsDir    string `yaml:"claude_projects_dir"`
    AutoMergeOnRemove    bool   `yaml:"auto_merge_on_remove"`
    AutoBackupBeforeMerge bool  `yaml:"auto_backup_before_merge"`
    CleanupAfterDays     int    `yaml:"cleanup_after_days"`
}

type ProjectConfig struct {
    RepoPath      string `yaml:"repo_path"`
    MainBranch    string `yaml:"main_branch"`
    MergeStrategy string `yaml:"merge_strategy"`
    Created       string `yaml:"created"`
}
```

---

## Commands

### 1. `claude-worktree add <path> [branch]`

Tao worktree + tu dong setup persistent session.

```
Flow:
  1. git rev-parse --show-toplevel -> main repo path
  2. Resolve absolute path cho worktree
  3. git worktree add <path> [branch]
  4. mkdir -p ~/.claude-worktree/projects/<project>/<branch>/
  5. Lan dau cho project:
     - mv ~/.claude/projects/<main-encoded>/* -> persistent/main/
     - ln -s persistent/main/ -> ~/.claude/projects/<main-encoded>
  6. ln -s persistent/<branch>/ -> ~/.claude/projects/<worktree-encoded>
  7. Ghi project config

Edge cases:
  - Worktree da ton tai                    -> error
  - Persistent dir da co (worktree cu)     -> prompt: reuse / tao moi
  - Claude da tao session cho worktree path -> prompt: merge vao persistent / overwrite
  - Khong phai git repo                    -> error
```

### 2. `claude-worktree remove <path> [--no-merge] [--force] [--clean]`

Merge sessions ve main + xoa worktree.

```
Flow:
  1. Xac dinh branch name tu worktree
  2. --auto_backup_before_merge: tao backup
  3. Neu khong co --no-merge:
     a. Copy *.jsonl tu persistent/<branch>/ -> persistent/main/
     b. Copy subdirectories (uuid/) -> persistent/main/
     c. KHONG copy sessions-index.json
  4. rm symlink ~/.claude/projects/<worktree-encoded>
  5. git worktree remove <path>
  6. Giu persistent/<branch>/ (tru khi --clean)

Flags:
  --no-merge    Khong merge, chi xoa worktree
  --force       Force remove (uncommitted changes)
  --clean       Xoa persistent/<branch>/ sau khi merge
```

### 3. `claude-worktree list`

```
Output:
  PROJECT: ccs (/Users/tuanldas/Desktop/Codes/tuanldas/ccs)

  BRANCH            PATH                  SESSIONS  STATUS
  main              .                     4         [active]
  feat-my-feature   ../ccs-feature        2         [active]
  fix-bug-123       -                     3         [orphan]
```

- `[active]` = worktree dang ton tai
- `[orphan]` = persistent dir con nhung worktree da xoa

### 4. `claude-worktree sessions [branch]`

Liet ke sessions chi tiet. Khong truyen branch = hien tat ca.

```
Output:
  BRANCH: main (4 sessions)
  ID          CREATED      SUMMARY                         MESSAGES
  88cc42f1    2026-01-21   Cross-Account Session Sharing   36
  a279c363    2026-02-03   (current session)               12

  BRANCH: feat-my-feature (2 sessions)
  ID          CREATED      SUMMARY                         MESSAGES
  ddd-444     2026-02-02   Implement worktree support      28
  eee-555     2026-02-03   Fix edge case                   8
```

### 5. `claude-worktree backup [branch] [--all]`

```
Flow:
  1. mkdir ~/.claude-worktree/backups/<project>/<timestamp>/
  2. Copy persistent/<branch>/ vao backup (hoac --all)
  3. Ghi backup metadata (timestamp, branches, session count)

Output:
  [OK] Backup: ~/.claude-worktree/backups/ccs/2026-02-03T120000/
       main (4 sessions), feat-my-feature (2 sessions)
```

### 6. `claude-worktree restore <backup-path> [--branch <name>]`

```
Flow:
  1. Doc backup metadata
  2. Copy sessions -> persistent/<branch>/
  3. Re-create symlink neu worktree con ton tai
```

### 7. `claude-worktree cleanup [--days N] [--dry-run]`

```
Flow:
  1. Scan persistent dirs
  2. Tim orphan branches (persistent con, worktree da xoa)
  3. Tim sessions cu hon N ngay (default: 30)
  4. --dry-run: chi hien thi
  5. Confirm truoc khi xoa

Output:
  Found 2 orphan branches:
    fix-bug-123    3 sessions    last modified: 2026-01-15
    hotfix-urgent  1 session     last modified: 2026-01-10

  Remove orphan sessions? [y/N]
```

### 8. `claude-worktree config [key] [value]`

```bash
claude-worktree config                              # Xem tat ca
claude-worktree config auto_merge_on_remove         # Xem 1 key
claude-worktree config auto_merge_on_remove false   # Set 1 key
claude-worktree config --project merge_strategy move # Per-project
```

### 9. `claude-worktree hook install` / `hook uninstall`

```
Install:
  1. Kiem tra .git/hooks/post-checkout
  2. Neu co: them marker block vao cuoi
  3. Neu khong: tao file moi

Hook content:
  #!/bin/bash
  # --- claude-worktree hook start ---
  if command -v claude-worktree &>/dev/null; then
      claude-worktree _hook post-checkout "$@"
  fi
  # --- claude-worktree hook end ---

_hook post-checkout:
  - Detect worktree
  - Auto-setup symlink
  - Auto-repair broken symlinks

Uninstall:
  - Tim va xoa block giua marker comments
  - Xoa file neu trong
```

### 10. `claude-worktree resume [session-id]`

```
Khong co session-id:
  -> Hien thi tat ca sessions voi so thu tu
  -> User chon -> exec claude --resume <session-id>

Co session-id:
  -> exec claude --resume <session-id>
```

### 11. `claude-worktree dashboard`

TUI dashboard dung bubbletea.

```
┌─ claude-worktree ──────────────────────────────────┐
│                                                     │
│  Worktrees                Sessions                  │
│  ──────────               ─────────                 │
│  > main (4)               88cc42f1 - Cross-Acc..    │
│    feat-xyz (2)           a279c363 - (current)      │
│    fix-bug (3) [orphan]   b0c0c21f - Export Ca..    │
│                           c0ae8def - Export Ca..    │
│                                                     │
│  [a]dd  [r]emove  [m]erge  [b]ackup  [q]uit       │
│                                                     │
│  Status: 3 branches, 9 sessions total              │
└─────────────────────────────────────────────────────┘

- Arrow keys: navigate
- Enter on session: claude --resume
- a/r/m/b: worktree operations
- q: quit
```

---

## Implementation Phases

### Phase 1: Core (MVP)

```
Files:
  main.go, cmd/root.go, cmd/add.go, cmd/remove.go, cmd/list.go
  internal/claude/paths.go, internal/claude/session.go
  internal/storage/persistent.go, internal/storage/symlink.go
  internal/storage/merge.go, internal/git/worktree.go

Features:
  - add: tao worktree + symlink
  - remove: merge sessions + xoa worktree
  - list: liet ke worktrees + session count
```

### Phase 2: Session Management

```
Files:
  cmd/sessions.go, cmd/backup.go, cmd/restore.go, cmd/cleanup.go
  internal/storage/backup.go

Features:
  - sessions: liet ke chi tiet
  - backup / restore
  - cleanup orphan sessions
```

### Phase 3: Config + Hooks

```
Files:
  cmd/config_cmd.go, cmd/hook.go
  internal/config/config.go, internal/git/hooks.go
  scripts/post-checkout.sh

Features:
  - config: global + per-project
  - hook install / uninstall
  - auto session management via git hooks
```

### Phase 4: Resume + TUI Dashboard

```
Files:
  cmd/resume.go, cmd/dashboard.go
  internal/tui/dashboard.go, internal/tui/worktree_list.go
  internal/tui/session_browser.go, internal/tui/styles.go

Features:
  - resume: interactive session picker -> claude --resume
  - dashboard: full TUI
```

### Phase 5: Polish + Release

```
- Cross-platform testing (macOS, Linux, Windows)
- .goreleaser.yaml
- GitHub Actions CI/CD
- Homebrew formula
- README.md
```

---

## Error Handling

```
Output format (ASCII only, khong emoji):

Error:
  [X] Failed to create worktree: branch 'feat-xyz' already exists
      Try: git branch -D feat-xyz

Warning:
  [!] Persistent session dir already exists for 'feat-xyz'
      Contains 3 sessions from previous worktree
      Use --reuse to keep existing sessions

Success:
  [OK] Worktree created with persistent session
       Path: ../ccs-feature
       Branch: feat/my-feature
       Sessions: symlinked to ~/.claude-worktree/projects/ccs/feat-my-feature/

Info:
  [i] Merging 2 sessions from feat-my-feature to main...
      Copied: ddd-444.jsonl, eee-555.jsonl
```

Moi operation:
1. Validate input
2. Check preconditions (git repo? worktree exists? symlink valid?)
3. Execute
4. Verify result

---

## Testing

```bash
go test ./internal/...                    # Unit tests
go test ./cmd/... -tags=integration       # Integration tests
go test -cover ./...                      # Coverage
```

Test cases quan trong:
- EncodePath/DecodePath chinh xac (paths co dau cach, ky tu dac biet)
- Symlink create/remove idempotent
- Merge chi copy .jsonl va subdirs, KHONG copy sessions-index.json
- Merge khong ghi de file (UUID unique)
- Backup/restore round-trip khong mat du lieu
- Hook install/uninstall khong pha hook khac da co
- Cleanup chi xoa orphan, khong xoa active branches

---

## Build & Release

```yaml
# .goreleaser.yaml
builds:
  - main: .
    binary: claude-worktree
    goos: [linux, darwin, windows]
    goarch: [amd64, arm64]

brews:
  - tap: tuanldas/homebrew-tap
    name: claude-worktree
```

```bash
# Install options:
go install github.com/tuanldas/claude-worktree@latest
brew install tuanldas/tap/claude-worktree
```

---

## Verification Checklist

```bash
# 1. Build
go build -o claude-worktree .

# 2. Tao worktree trong 1 git repo
cd /path/to/project
claude-worktree add ../project-feature feat/test

# 3. Kiem tra symlink
ls -la ~/.claude/projects/ | grep project
# Expected: symlink -> ~/.claude-worktree/projects/...

# 4. Mo Claude o CA HAI directory dong thoi
# Lam viec binh thuong, khong conflict

# 5. Xoa worktree
claude-worktree remove ../project-feature
# Expected: sessions merged to main

# 6. Verify /resume trong main thay session cua feature branch

# 7. Tests
go test ./...
```
