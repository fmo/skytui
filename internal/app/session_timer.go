package app

import (
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/app/layout"
	"github.com/fmo/skytui/v2/internal/storage"
	"github.com/fmo/skytui/v2/internal/timer"
)

type tickMsg struct {
	session *timer.Session
}

func tickTime(session *timer.Session) tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg {
		return tickMsg{session: session}
	})
}

func (m model) canStartSession() bool {
	return !m.projectPage.loading && m.cyclePersistence.ready
}

func (m model) longBreakDue() bool {
	return m.completedPomodoros >= m.pomodorosPerCycle
}

func (m *model) startFocusSession(now time.Time) {
	m.setSession(timer.New(timer.Focus, m.focusDuration, now))
}

func (m *model) restorePausedFocus(paused storage.PausedFocus, now time.Time) tea.Cmd {
	if paused.Duration <= 0 {
		return nil
	}
	m.session = timer.RestorePausedFocus(paused.Duration, paused.Remaining, now)
	m.sessionProjectID = paused.ProjectID
	m.progress.FullColor = layout.SessionColor(timer.Focus)
	return tea.Batch(m.progress.SetPercent(m.session.Progress()), tickTime(m.session))
}

func (m *model) startLongBreak(now time.Time) {
	m.setSession(timer.New(timer.LongBreak, m.longBreakDuration, now))
}

func (m *model) setSession(session *timer.Session) {
	m.cyclePersistence.pausedFocus = storage.PausedFocus{}
	m.session = session
	m.sessionProjectID = ""
	if session.Kind() == timer.Focus {
		m.sessionProjectID = m.activeProject().ID
	}
	m.progress.FullColor = layout.SessionColor(session.Kind())
}

func (m *model) togglePause(now time.Time) tea.Cmd {
	if m.session.Status() == timer.Paused {
		slog.Info("resuming the session", "remaining", m.session.Remaining().String())
		m.session.Resume(now)
		m.cyclePersistence.pausedFocus = storage.PausedFocus{}
		return m.saveTimerState()
	}

	slog.Info("pausing the session", "remaining", m.session.Remaining().String())
	m.session.Pause(now)
	if m.session.Kind() != timer.Focus || m.session.Status() != timer.Paused {
		return nil
	}
	m.cyclePersistence.pausedFocus = storage.PausedFocus{
		Duration:  m.session.Duration(),
		Remaining: m.session.Remaining(),
		ProjectID: m.sessionProjectID,
	}
	return m.saveTimerState()
}

func (m *model) updateTimer(tick tickMsg) tea.Cmd {
	if m.session == nil || tick.session != m.session || m.session.Status() == timer.Completed {
		return nil
	}

	if m.session.Status() == timer.Paused {
		return tickTime(m.session)
	}

	now := time.Now()
	m.session.Tick(now)
	if m.session.Status() == timer.Completed {
		return m.completeSession(now)
	}

	cmd := m.progress.SetPercent(m.session.Progress())
	return tea.Batch(cmd, tickTime(m.session))
}

func (m *model) completeSession(now time.Time) tea.Cmd {
	slog.Info("countdown ends")
	kind := m.session.Kind()
	if kind == timer.Focus {
		return m.completeFocusSession(now)
	}
	return tea.Batch(m.endBreak(), notifySessionCompletion(m.notifier, kind))
}

func (m *model) endBreak() tea.Cmd {
	if m.session.Kind() == timer.LongBreak {
		m.completedPomodoros = 0
	}
	return m.clearSession()
}

func (m *model) clearSession() tea.Cmd {
	m.session = nil
	m.sessionProjectID = ""
	m.cyclePersistence.pausedFocus = storage.PausedFocus{}
	return tea.Batch(m.progress.SetPercent(0), m.saveTimerState())
}

func (m *model) completeFocusSession(now time.Time) tea.Cmd {
	m.completedPomodoros++
	save := saveSession(m.sessionStore, now, m.session.Duration(), m.sessionProjectID)

	if m.longBreakDue() {
		m.startLongBreak(now)
	} else {
		m.setSession(timer.New(timer.ShortBreak, m.shortBreakDuration, now))
	}

	notify := notifySessionCompletion(m.notifier, timer.Focus)
	return tea.Batch(m.progress.SetPercent(0), save, m.saveTimerState(), notify, tickTime(m.session))
}
