package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	primaryColor   = lipgloss.Color("#7D56F4")
	secondaryColor = lipgloss.Color("#6C6C6C")
	activeColor    = lipgloss.Color("#04B575")
	orphanColor    = lipgloss.Color("#FF6347")
	borderColor    = lipgloss.Color("#444444")
	titleColor     = lipgloss.Color("#FFFDF5")

	// Styles
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(titleColor).
			Background(primaryColor).
			Padding(0, 1)

	statusBarStyle = lipgloss.NewStyle().
			Foreground(secondaryColor).
			Padding(0, 1)

	helpStyle = lipgloss.NewStyle().
			Foreground(secondaryColor)

	panelBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(borderColor).
				Padding(0, 1)

	activePanelBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(primaryColor).
				Padding(0, 1)

	panelTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(primaryColor)

	selectedItemStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(primaryColor)

	normalItemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#DDDDDD"))

	activeStatusStyle = lipgloss.NewStyle().
				Foreground(activeColor)

	orphanStatusStyle = lipgloss.NewStyle().
				Foreground(orphanColor)

	dimStyle = lipgloss.NewStyle().
			Foreground(secondaryColor)
)
