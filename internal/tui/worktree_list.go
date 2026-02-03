package tui

import "fmt"

// BranchItem represents a branch in the worktree list panel.
type BranchItem struct {
	Name         string
	Path         string
	SessionCount int
	IsActive     bool
}

func (b BranchItem) statusLabel() string {
	if b.IsActive {
		return activeStatusStyle.Render("[active]")
	}
	return orphanStatusStyle.Render("[orphan]")
}

func renderWorktreeList(branches []BranchItem, cursor int, focused bool, width, height int) string {
	title := panelTitleStyle.Render("Worktrees")
	content := title + "\n"

	if len(branches) == 0 {
		content += dimStyle.Render("  (no branches)")
	}

	for i, b := range branches {
		if i >= height-3 { // Leave room for title, border
			content += dimStyle.Render(fmt.Sprintf("  ... +%d more", len(branches)-i))
			break
		}

		prefix := "  "
		style := normalItemStyle
		if i == cursor {
			prefix = "> "
			style = selectedItemStyle
		}

		label := fmt.Sprintf("%s (%d)", b.Name, b.SessionCount)
		line := prefix + style.Render(label) + " " + b.statusLabel()
		content += line + "\n"
	}

	borderStyle := panelBorderStyle
	if focused {
		borderStyle = activePanelBorderStyle
	}

	return borderStyle.Width(width).Height(height).Render(content)
}
