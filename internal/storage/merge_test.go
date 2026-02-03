package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMergeSessions(t *testing.T) {
	t.Run("copies jsonl files", func(t *testing.T) {
		src := t.TempDir()
		dst := t.TempDir()

		os.WriteFile(filepath.Join(src, "aaa-111.jsonl"), []byte("data1"), 0644)
		os.WriteFile(filepath.Join(src, "bbb-222.jsonl"), []byte("data2"), 0644)

		result, err := MergeSessions(src, dst)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(result.CopiedFiles) != 2 {
			t.Errorf("CopiedFiles: got %d, want 2", len(result.CopiedFiles))
		}

		// Verify content
		data, _ := os.ReadFile(filepath.Join(dst, "aaa-111.jsonl"))
		if string(data) != "data1" {
			t.Errorf("content mismatch: got %q", string(data))
		}
	})

	t.Run("copies subdirectories recursively", func(t *testing.T) {
		src := t.TempDir()
		dst := t.TempDir()

		// Create UUID dir with nested content
		os.MkdirAll(filepath.Join(src, "uuid-123", "subagents"), 0755)
		os.WriteFile(filepath.Join(src, "uuid-123", "data.json"), []byte("meta"), 0644)
		os.WriteFile(filepath.Join(src, "uuid-123", "subagents", "agent-1.jsonl"), []byte("agent"), 0644)

		result, err := MergeSessions(src, dst)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(result.CopiedDirs) != 1 {
			t.Errorf("CopiedDirs: got %d, want 1", len(result.CopiedDirs))
		}

		// Verify nested content
		data, err := os.ReadFile(filepath.Join(dst, "uuid-123", "subagents", "agent-1.jsonl"))
		if err != nil {
			t.Fatalf("nested file not copied: %v", err)
		}
		if string(data) != "agent" {
			t.Errorf("content mismatch: got %q", string(data))
		}
	})

	t.Run("skips sessions-index.json", func(t *testing.T) {
		src := t.TempDir()
		dst := t.TempDir()

		os.WriteFile(filepath.Join(src, "sessions-index.json"), []byte("{}"), 0644)
		os.WriteFile(filepath.Join(src, "aaa.jsonl"), []byte("data"), 0644)

		result, err := MergeSessions(src, dst)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(result.CopiedFiles) != 1 {
			t.Errorf("CopiedFiles: got %d, want 1", len(result.CopiedFiles))
		}

		// sessions-index.json should NOT be in dst
		if _, err := os.Stat(filepath.Join(dst, "sessions-index.json")); !os.IsNotExist(err) {
			t.Error("sessions-index.json should not be copied")
		}
	})

	t.Run("skips existing files", func(t *testing.T) {
		src := t.TempDir()
		dst := t.TempDir()

		os.WriteFile(filepath.Join(src, "aaa.jsonl"), []byte("new"), 0644)
		os.WriteFile(filepath.Join(dst, "aaa.jsonl"), []byte("existing"), 0644)

		result, err := MergeSessions(src, dst)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(result.SkippedFiles) != 1 {
			t.Errorf("SkippedFiles: got %d, want 1", len(result.SkippedFiles))
		}

		// Existing content should be preserved
		data, _ := os.ReadFile(filepath.Join(dst, "aaa.jsonl"))
		if string(data) != "existing" {
			t.Errorf("existing file should not be overwritten, got %q", string(data))
		}
	})

	t.Run("empty source", func(t *testing.T) {
		src := t.TempDir()
		dst := t.TempDir()

		result, err := MergeSessions(src, dst)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(result.CopiedFiles) != 0 || len(result.CopiedDirs) != 0 {
			t.Error("expected empty result for empty source")
		}
	})

	t.Run("nonexistent source", func(t *testing.T) {
		dst := t.TempDir()
		result, err := MergeSessions("/nonexistent/path", dst)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result.CopiedFiles) != 0 {
			t.Error("expected empty result for nonexistent source")
		}
	})
}
