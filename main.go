package main

import "github.com/tuanldas/claude-worktree/cmd"

// version is set via ldflags at build time.
var version = "dev"

func main() {
	cmd.SetVersion(version)
	cmd.Execute()
}
