package app

import (
	"log/slog"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/app/layout"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case loadSessionsMsg:
		m.reloadSessions()
	case historyBackupResultMsg:
		m.historyPage.applyHistoryBackupResult(msg)
	case notificationResultMsg:
		if msg.err != nil {
			slog.Error("cant notify", "err", msg.err)
		}
	case clearSuccessMsg:
		m.successMessage = ""
	case tickMsg:
		cmd = m.updateTimer()
	case progress.FrameMsg:
		m.progress, cmd = m.progress.Update(msg)
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.width = msg.Width
		contentWidth := layout.ContentWidth(layout.PanelWidth(m.width))
		m.progress.SetWidth(min(max(1, contentWidth-progressLabelWidth), maxProgressWidth))
		cmd = m.updateScreen(msg)
	default:
		cmd = m.updateScreen(msg)
	}
	return m, cmd
}

func (m *model) updateScreen(msg tea.Msg) tea.Cmd {
	switch m.screen {
	case dashboardScreen:
		return m.updateDashboard(msg)
	case projectScreen:
		return m.updateProjectScreen(msg)
	case projectFilterScreen:
		return m.updateProjectFilter(msg)
	case statsScreenWeekly, statsScreenMonthly:
		return m.updateStats(msg)
	case durationEditorScreen:
		return m.updateDurationEditor(msg)
	case historyScreen:
		return m.updateHistory(msg)
	}
	return nil
}

type clearSuccessMsg struct{}

func clearSuccessMessageAfterDelay() tea.Cmd {
	return tea.Tick(2*time.Second, func(time.Time) tea.Msg {
		return clearSuccessMsg{}
	})
}
