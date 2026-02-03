#!/bin/bash
# post-checkout hook template for claude-worktree
# Install with: claude-worktree hook install

# --- claude-worktree hook start ---
if command -v claude-worktree &>/dev/null; then
    claude-worktree _hook post-checkout "$@"
fi
# --- claude-worktree hook end ---
