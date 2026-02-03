package claude

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadSessionIndex(t *testing.T) {
	t.Run("valid JSON", func(t *testing.T) {
		dir := t.TempDir()
		data := `{
			"version": 1,
			"entries": [
				{
					"sessionId": "88cc42f1-d2df-46e8-bcb3-a700ff66ded4",
					"fullPath": "/tmp/88cc42f1.jsonl",
					"firstPrompt": "hello",
					"summary": "test session",
					"messageCount": 10,
					"created": "2026-01-21T09:03:20.654Z",
					"modified": "2026-01-26T01:55:07.772Z",
					"gitBranch": "main",
					"projectPath": "/Users/test/project",
					"isSidechain": false
				}
			],
			"originalPath": "/Users/test/project"
		}`
		os.WriteFile(filepath.Join(dir, "sessions-index.json"), []byte(data), 0644)

		idx, err := ReadSessionIndex(dir)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if idx.Version != 1 {
			t.Errorf("Version: got %d, want 1", idx.Version)
		}
		if len(idx.Entries) != 1 {
			t.Fatalf("Entries: got %d, want 1", len(idx.Entries))
		}
		if idx.Entries[0].SessionID != "88cc42f1-d2df-46e8-bcb3-a700ff66ded4" {
			t.Errorf("SessionID: got %q", idx.Entries[0].SessionID)
		}
		if idx.OriginalPath != "/Users/test/project" {
			t.Errorf("OriginalPath: got %q", idx.OriginalPath)
		}
	})

	t.Run("file not found", func(t *testing.T) {
		dir := t.TempDir()
		_, err := ReadSessionIndex(dir)
		if err == nil {
			t.Fatal("expected error for missing file")
		}
	})

	t.Run("invalid JSON", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "sessions-index.json"), []byte("not json"), 0644)
		_, err := ReadSessionIndex(dir)
		if err == nil {
			t.Fatal("expected error for invalid JSON")
		}
	})
}

func TestCountSessions(t *testing.T) {
	dir := t.TempDir()
	// Create session files
	os.WriteFile(filepath.Join(dir, "aaa-111.jsonl"), []byte("{}"), 0644)
	os.WriteFile(filepath.Join(dir, "bbb-222.jsonl"), []byte("{}"), 0644)
	os.WriteFile(filepath.Join(dir, "ccc-333.jsonl"), []byte("{}"), 0644)
	// Create sessions-index.json (should be excluded)
	os.WriteFile(filepath.Join(dir, "sessions-index.json"), []byte("{}"), 0644)

	count, err := CountSessions(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 3 {
		t.Errorf("got %d, want 3", count)
	}
}

func TestListSessionFiles(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "aaa.jsonl"), []byte("{}"), 0644)
	os.WriteFile(filepath.Join(dir, "sessions-index.json"), []byte("{}"), 0644)
	os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("hi"), 0644)

	files, err := ListSessionFiles(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("got %d files, want 1", len(files))
	}
	if filepath.Base(files[0]) != "aaa.jsonl" {
		t.Errorf("got %q, want aaa.jsonl", filepath.Base(files[0]))
	}
}

func TestListSessionDirs(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "uuid-1111"), 0755)
	os.Mkdir(filepath.Join(dir, "uuid-2222"), 0755)
	os.WriteFile(filepath.Join(dir, "file.jsonl"), []byte("{}"), 0644)

	dirs, err := ListSessionDirs(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(dirs) != 2 {
		t.Fatalf("got %d dirs, want 2", len(dirs))
	}
}

func TestListSessionDirs_nonexistentDir(t *testing.T) {
	dirs, err := ListSessionDirs("/nonexistent/path")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dirs != nil {
		t.Errorf("expected nil, got %v", dirs)
	}
}

func TestIsSessionIndexFile(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"sessions-index.json", true},
		{"aaa-111.jsonl", false},
		{"/path/to/sessions-index.json", true},
		{"other.json", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsSessionIndexFile(tt.name); got != tt.want {
				t.Errorf("IsSessionIndexFile(%q) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}
