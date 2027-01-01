package app

import (
	"log/slog"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/app/layout"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case projectCreateResultMsg:
		return m.applyProjectCreateResult(msg)
	case projectsLoadedMsg:
		m = m.applyProjectsLoaded(msg)
		if msg.err != nil {
			slog.Error("load projects", "err", msg.err)
		}
	case activeProjectSetMsg:
		m = m.applyActiveProjectSet(msg)
	case manualSessionSavedMsg:
		return m.applyManualSessionSaved(msg)
	case cycleLoadedMsg:
		cmd = m.applyCycleLoaded(msg)
	case cycleSavedMsg:
		cmd = m.applyCycleSaved(msg)
	case sessionSaveResultMsg:
		if msg.err != nil {
			slog.Error("save completed session", "err", msg.err)
		}
	case notificationResultMsg:
		if msg.err != nil {
			slog.Error("send completion notification", "err", msg.err)
		}
	case sessionsLoadedMsg:
		m.sessionsLoading = false
		if msg.err != nil {
			slog.Error("cant load sessions", "err", msg.err)
			return m, nil
		}
		m.sessions = msg.records
	case weeklyStatsLoadedMsg:
		m.weeklyStatsPage = weeklyStatsPageModel{weeks: msg.weeks, err: msg.err}
	case monthlyStatsLoadedMsg:
		m.monthlyStatsPage = monthlyStatsPageModel{months: msg.months, err: msg.err}
	case tickMsg:
		cmd = m.updateTimer(msg)
	case progress.FrameMsg:
		m.progress, cmd = m.progress.Update(msg)
	case tea.WindowSizeMsg:
		m.width = msg.Width
		contentWidth := layout.ContentWidth(layout.PanelWidth(m.width))
		m.progress.SetWidth(min(max(1, contentWidth-progressLabelWidth), maxProgressWidth))
	default:
		switch m.page {
		case dashboardPage:
			return m.updateDashboard(msg)
		case sessionsPage:
			return m.updateSessions(msg)
		case addSessionPage:
			return m.updateAddSession(msg)
		case projectsPage:
			return m.updateProjects(msg)
		case weeklyStatsPage:
			return m.updateWeeklyStats(msg)
		case monthlyStatsPage:
			return m.updateMonthlyStats(msg)
		}
	}
	return m, cmd
}
