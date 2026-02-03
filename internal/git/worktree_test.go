package git

import (
	"errors"
	"testing"
)

// fakeRunner returns canned output for testing.
type fakeRunner struct {
	output []byte
	err    error
}

func (f fakeRunner) Run(name string, args ...string) ([]byte, error) {
	return f.output, f.err
}

func (f fakeRunner) RunInDir(dir string, name string, args ...string) ([]byte, error) {
	return f.output, f.err
}

func TestGetRepoRoot(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		runner := fakeRunner{output: []byte("/Users/test/project\n")}
		root, err := GetRepoRoot(runner)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if root != "/Users/test/project" {
			t.Errorf("got %q, want %q", root, "/Users/test/project")
		}
	})

	t.Run("not a git repo", func(t *testing.T) {
		runner := fakeRunner{err: errors.New("exit status 128")}
		_, err := GetRepoRoot(runner)
		if !errors.Is(err, ErrNotGitRepo) {
			t.Errorf("got %v, want ErrNotGitRepo", err)
		}
	})
}

func TestGetCurrentBranch(t *testing.T) {
	runner := fakeRunner{output: []byte("main\n")}
	branch, err := GetCurrentBranch(runner)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if branch != "main" {
		t.Errorf("got %q, want %q", branch, "main")
	}
}

func TestParseWorktreeListPorcelain(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		want   []WorktreeInfo
	}{
		{
			name: "single worktree",
			input: "worktree /Users/test/project\nHEAD abc123\nbranch refs/heads/main\n\n",
			want: []WorktreeInfo{
				{Path: "/Users/test/project", HEAD: "abc123", Branch: "main"},
			},
		},
		{
			name: "multiple worktrees",
			input: "worktree /Users/test/project\nHEAD abc123\nbranch refs/heads/main\n\nworktree /Users/test/project-feature\nHEAD def456\nbranch refs/heads/feat/my-feature\n\n",
			want: []WorktreeInfo{
				{Path: "/Users/test/project", HEAD: "abc123", Branch: "main"},
				{Path: "/Users/test/project-feature", HEAD: "def456", Branch: "feat/my-feature"},
			},
		},
		{
			name:  "detached HEAD",
			input: "worktree /Users/test/project\nHEAD abc123\ndetached\n\n",
			want: []WorktreeInfo{
				{Path: "/Users/test/project", HEAD: "abc123", Branch: ""},
			},
		},
		{
			name:  "bare repo",
			input: "worktree /Users/test/project.git\nbare\n\n",
			want: []WorktreeInfo{
				{Path: "/Users/test/project.git", Bare: true},
			},
		},
		{
			name:  "no trailing newline",
			input: "worktree /Users/test/project\nHEAD abc123\nbranch refs/heads/main",
			want: []WorktreeInfo{
				{Path: "/Users/test/project", HEAD: "abc123", Branch: "main"},
			},
		},
		{
			name:  "empty output",
			input: "",
			want:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseWorktreeListPorcelain(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %d worktrees, want %d", len(got), len(tt.want))
			}
			for i := range got {
				if got[i].Path != tt.want[i].Path {
					t.Errorf("[%d] Path: got %q, want %q", i, got[i].Path, tt.want[i].Path)
				}
				if got[i].HEAD != tt.want[i].HEAD {
					t.Errorf("[%d] HEAD: got %q, want %q", i, got[i].HEAD, tt.want[i].HEAD)
				}
				if got[i].Branch != tt.want[i].Branch {
					t.Errorf("[%d] Branch: got %q, want %q", i, got[i].Branch, tt.want[i].Branch)
				}
				if got[i].Bare != tt.want[i].Bare {
					t.Errorf("[%d] Bare: got %v, want %v", i, got[i].Bare, tt.want[i].Bare)
				}
			}
		})
	}
}

func TestBranchFromWorktree(t *testing.T) {
	t.Run("found", func(t *testing.T) {
		porcelain := "worktree /Users/test/project\nHEAD abc\nbranch refs/heads/main\n\nworktree /Users/test/feature\nHEAD def\nbranch refs/heads/feat/x\n\n"
		runner := fakeRunner{output: []byte(porcelain)}
		branch, err := BranchFromWorktree(runner, "/Users/test/feature")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if branch != "feat/x" {
			t.Errorf("got %q, want %q", branch, "feat/x")
		}
	})

	t.Run("not found", func(t *testing.T) {
		porcelain := "worktree /Users/test/project\nHEAD abc\nbranch refs/heads/main\n\n"
		runner := fakeRunner{output: []byte(porcelain)}
		_, err := BranchFromWorktree(runner, "/Users/test/nonexistent")
		if !errors.Is(err, ErrWorktreeNotFound) {
			t.Errorf("got %v, want ErrWorktreeNotFound", err)
		}
	})
}

func TestWorktreeAdd(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		runner := fakeRunner{output: []byte("Preparing worktree\n")}
		err := WorktreeAdd(runner, "/tmp/wt", "feat/test")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		runner := fakeRunner{
			output: []byte("fatal: 'feat/test' already exists"),
			err:    errors.New("exit status 128"),
		}
		err := WorktreeAdd(runner, "/tmp/wt", "feat/test")
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestWorktreeRemove(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		runner := fakeRunner{output: []byte("")}
		err := WorktreeRemove(runner, "/tmp/wt", false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("force", func(t *testing.T) {
		runner := fakeRunner{output: []byte("")}
		err := WorktreeRemove(runner, "/tmp/wt", true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}
