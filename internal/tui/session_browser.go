package tui

import "fmt"

// SessionItem represents a session in the session browser panel.
type SessionItem struct {
	ID       string
	Summary  string
	Created  string
	Messages int
}

func renderSessionBrowser(sessions []SessionItem, cursor int, focused bool, branchName string, width, height int) string {
	title := panelTitleStyle.Render("Sessions")
	if branchName != "" {
		title += dimStyle.Render(fmt.Sprintf(" (%s)", branchName))
	}
	content := title + "\n"

	if len(sessions) == 0 {
		content += dimStyle.Render("  (no sessions)")
	}

	for i, s := range sessions {
		if i >= height-3 {
			content += dimStyle.Render(fmt.Sprintf("  ... +%d more", len(sessions)-i))
			break
		}

		prefix := "  "
		style := normalItemStyle
		if i == cursor {
			prefix = "> "
			style = selectedItemStyle
		}

		id := s.ID
		if len(id) > 8 {
			id = id[:8]
		}

		summary := s.Summary
		maxSummaryLen := width - 20
		if maxSummaryLen < 10 {
			maxSummaryLen = 10
		}
		if len(summary) > maxSummaryLen {
			summary = summary[:maxSummaryLen-3] + "..."
		}

		line := fmt.Sprintf("%s%s - %s", prefix, style.Render(id), summary)
		if s.Messages > 0 {
			line += dimStyle.Render(fmt.Sprintf(" (%d msgs)", s.Messages))
		}
		content += line + "\n"
	}

	borderStyle := panelBorderStyle
	if focused {
		borderStyle = activePanelBorderStyle
	}

	return borderStyle.Width(width).Height(height).Render(content)
}
