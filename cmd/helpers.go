package cmd

import "path/filepath"

func resolveAbsPath(path string) (string, error) {
	return filepath.Abs(path)
}
