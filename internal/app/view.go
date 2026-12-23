package app

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var errorColor = lipgloss.Color("#D96C75")

func (m model) View() tea.View {
	switch m.screen {
	case statsScreenWeekly:
		return tea.NewView(m.statsPage.ViewWeekly(m.width))
	case statsScreenMonthly:
		return tea.NewView(m.statsPage.ViewMonthly(m.width))
	case durationEditorScreen:
		return tea.NewView(m.durationEditorPage.View(m.width))
	case historyScreen:
		return tea.NewView(m.historyPage.View(m.sessions, m.width))
	default:
		return m.dashboardView()
	}
}
