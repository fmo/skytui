package app

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/timer"
)

var errorColor = lipgloss.Color("#D96C75")

func (m model) View() tea.View {
	switch m.screen {
	case projectScreen:
		canCancel := m.session != nil && m.session.Status() == timer.Completed
		return tea.NewView(m.projectPicker.View(m.width, canCancel, m.projects))
	case projectFilterScreen:
		return tea.NewView(m.projectFilterPicker.View(m.width, m.session.Kind()))
	case statsScreenWeekly:
		return tea.NewView(m.statsPage.ViewWeekly(m.width))
	case statsScreenMonthly:
		return tea.NewView(m.statsPage.ViewMonthly(m.width))
	case durationEditorScreen:
		return tea.NewView(m.durationEditor.View(m.width))
	case historyScreen:
		return tea.NewView(m.historyPage.View(m.width, m.manualBackupMessage()))
	default:
		return m.dashboardView()
	}
}
