package claude

import (
	"testing"
)

func TestEncodePath(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"/Users/foo/project", "-Users-foo-project"},
		{"/Users/tuanldas/Desktop/Codes/tuanldas/ccs", "-Users-tuanldas-Desktop-Codes-tuanldas-ccs"},
		{"/", "-"},
		{"/Users/my-user/my-project", "-Users-my-user-my-project"},
		{"/path/with spaces/dir", "-path-with spaces-dir"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := EncodePath(tt.input)
			if got != tt.want {
				t.Errorf("EncodePath(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestDecodePath(t *testing.T) {
	t.Run("with repoPath", func(t *testing.T) {
		got := DecodePath("-Users-my-user-my-project", "/Users/my-user/my-project")
		want := "/Users/my-user/my-project"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("fallback without repoPath", func(t *testing.T) {
		got := DecodePath("-Users-foo-project", "")
		want := "/Users/foo/project"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("fallback with hyphens produces wrong result", func(t *testing.T) {
		// This demonstrates why repoPath is needed
		got := DecodePath("-Users-my-user-my-project", "")
		// Naive decode turns all - to / which is incorrect
		if got == "/Users/my-user/my-project" {
			t.Error("naive decode should NOT correctly handle paths with hyphens")
		}
	})
}

func TestSanitizeBranchName(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"main", "main"},
		{"feat/my-feature", "feat-my-feature"},
		{"fix/bug/nested", "fix-bug-nested"},
		{"simple-branch", "simple-branch"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := SanitizeBranchName(tt.input)
			if got != tt.want {
				t.Errorf("SanitizeBranchName(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
