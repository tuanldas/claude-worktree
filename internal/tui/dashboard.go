package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Panel identifies which panel is focused.
type Panel int

const (
	PanelWorktrees Panel = iota
	PanelSessions
)

// DashboardData holds the data displayed by the dashboard.
type DashboardData struct {
	ProjectName string
	RepoPath    string
	Branches    []BranchItem
	// Sessions maps branch name -> session list
	Sessions map[string][]SessionItem
}

// Model is the bubbletea model for the dashboard.
type Model struct {
	data           DashboardData
	activePanel    Panel
	worktreeCursor int
	sessionCursor  int
	width          int
	height         int
	quitting       bool

	// ResumeSessionID is set when user selects a session to resume.
	ResumeSessionID string
}

// NewModel creates a new dashboard model.
func NewModel(data DashboardData) Model {
	return Model{
		data:        data,
		activePanel: PanelWorktrees,
		width:       80,
		height:      24,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit

		case "tab":
			if m.activePanel == PanelWorktrees {
				m.activePanel = PanelSessions
				m.sessionCursor = 0
			} else {
				m.activePanel = PanelWorktrees
			}
			return m, nil

		case "up", "k":
			if m.activePanel == PanelWorktrees {
				if m.worktreeCursor > 0 {
					m.worktreeCursor--
					m.sessionCursor = 0
				}
			} else {
				if m.sessionCursor > 0 {
					m.sessionCursor--
				}
			}
			return m, nil

		case "down", "j":
			if m.activePanel == PanelWorktrees {
				if m.worktreeCursor < len(m.data.Branches)-1 {
					m.worktreeCursor++
					m.sessionCursor = 0
				}
			} else {
				sessions := m.currentSessions()
				if m.sessionCursor < len(sessions)-1 {
					m.sessionCursor++
				}
			}
			return m, nil

		case "left", "h":
			m.activePanel = PanelWorktrees
			return m, nil

		case "right", "l":
			m.activePanel = PanelSessions
			m.sessionCursor = 0
			return m, nil

		case "enter":
			if m.activePanel == PanelSessions {
				sessions := m.currentSessions()
				if m.sessionCursor < len(sessions) {
					m.ResumeSessionID = sessions[m.sessionCursor].ID
					m.quitting = true
					return m, tea.Quit
				}
			} else {
				// Switch to sessions panel when pressing enter on a branch
				m.activePanel = PanelSessions
				m.sessionCursor = 0
			}
			return m, nil
		}
	}

	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	// Calculate panel widths
	leftWidth := m.width*2/5 - 2
	rightWidth := m.width*3/5 - 2
	panelHeight := m.height - 5 // Reserve for title + status + help

	if leftWidth < 20 {
		leftWidth = 20
	}
	if rightWidth < 30 {
		rightWidth = 30
	}
	if panelHeight < 5 {
		panelHeight = 5
	}

	// Title
	title := titleStyle.Render(fmt.Sprintf(" claude-worktree: %s ", m.data.ProjectName))

	// Panels
	currentBranch := ""
	if m.worktreeCursor < len(m.data.Branches) {
		currentBranch = m.data.Branches[m.worktreeCursor].Name
	}

	leftPanel := renderWorktreeList(
		m.data.Branches,
		m.worktreeCursor,
		m.activePanel == PanelWorktrees,
		leftWidth,
		panelHeight,
	)

	rightPanel := renderSessionBrowser(
		m.currentSessions(),
		m.sessionCursor,
		m.activePanel == PanelSessions,
		currentBranch,
		rightWidth,
		panelHeight,
	)

	panels := lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel)

	// Status bar
	totalSessions := 0
	for _, sessions := range m.data.Sessions {
		totalSessions += len(sessions)
	}
	status := statusBarStyle.Render(
		fmt.Sprintf("%d branches, %d sessions total", len(m.data.Branches), totalSessions),
	)

	// Help
	help := helpStyle.Render("  arrows/hjkl: navigate  tab: switch panel  enter: resume session  q: quit")

	return lipgloss.JoinVertical(lipgloss.Left, title, panels, status, help)
}

func (m Model) currentSessions() []SessionItem {
	if m.worktreeCursor >= len(m.data.Branches) {
		return nil
	}
	branch := m.data.Branches[m.worktreeCursor].Name
	return m.data.Sessions[branch]
}

// GetResumeSessionID returns the session ID to resume, if any.
func (m Model) GetResumeSessionID() string {
	return m.ResumeSessionID
}
