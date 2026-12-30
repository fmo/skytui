package app

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/session"
)

type sessionsLoadedMsg struct {
	records []session.Record
	err     error
}

type sessionSaveResultMsg struct {
	err error
}

func saveSession(store *session.Store, completedAt time.Time, duration time.Duration, projectID string) tea.Cmd {
	if store == nil || projectID == "" {
		return nil
	}

	return func() tea.Msg {
		return sessionSaveResultMsg{err: store.Append(completedAt, duration, projectID)}
	}
}

func loadSessions(store *session.Store) tea.Cmd {
	if store == nil {
		return nil
	}

	return func() tea.Msg {
		records, err := store.Load()
		return sessionsLoadedMsg{records: records, err: err}
	}
}

func (m model) openSessions() (model, tea.Cmd) {
	m.page = sessionsPage
	if m.sessionsLoading {
		return m, nil
	}

	cmd := loadSessions(m.sessionStore)
	m.sessionsLoading = cmd != nil
	return m, cmd
}

func (m model) updateSessions(msg tea.Msg) (model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "a":
			if !m.sessionsLoading {
				return m.openAddSession()
			}
		case "esc":
			m.page = dashboardPage
		}
	}
	return m, nil
}
