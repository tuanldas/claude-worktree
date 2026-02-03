package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// MergeResult contains statistics about a merge operation.
type MergeResult struct {
	CopiedFiles  []string
	CopiedDirs   []string
	SkippedFiles []string
}

// MergeSessions copies session files from srcDir to dstDir.
// Copies *.jsonl files (excluding sessions-index.json) and subdirectories (recursively).
// Skips sessions-index.json because Claude rebuilds it automatically.
func MergeSessions(srcDir string, dstDir string) (*MergeResult, error) {
	result := &MergeResult{}

	entries, err := os.ReadDir(srcDir)
	if err != nil {
		if os.IsNotExist(err) {
			return result, nil
		}
		return nil, fmt.Errorf("reading source dir: %w", err)
	}

	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return nil, fmt.Errorf("creating destination dir: %w", err)
	}

	for _, e := range entries {
		name := e.Name()
		src := filepath.Join(srcDir, name)
		dst := filepath.Join(dstDir, name)

		// Skip sessions-index.json
		if strings.EqualFold(name, "sessions-index.json") {
			continue
		}

		if e.IsDir() {
			// Check if dir already exists in dst
			if _, err := os.Stat(dst); err == nil {
				result.SkippedFiles = append(result.SkippedFiles, name)
				continue
			}
			if err := copyDirRecursive(src, dst); err != nil {
				return nil, fmt.Errorf("copying dir %s: %w", name, err)
			}
			result.CopiedDirs = append(result.CopiedDirs, name)
		} else if strings.HasSuffix(name, ".jsonl") {
			// Check if file already exists in dst
			if _, err := os.Stat(dst); err == nil {
				result.SkippedFiles = append(result.SkippedFiles, name)
				continue
			}
			if err := copyFile(src, dst); err != nil {
				return nil, fmt.Errorf("copying file %s: %w", name, err)
			}
			result.CopiedFiles = append(result.CopiedFiles, name)
		}
	}

	return result, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}

	// Preserve permissions
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	return os.Chmod(dst, info.Mode())
}

func copyDirRecursive(src, dst string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dst, srcInfo.Mode()); err != nil {
		return err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, e := range entries {
		srcPath := filepath.Join(src, e.Name())
		dstPath := filepath.Join(dst, e.Name())

		if e.IsDir() {
			if err := copyDirRecursive(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}
