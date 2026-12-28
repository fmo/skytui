package app

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/session"
)

type sessionsLoadedMsg struct {
	records []session.Record
	err     error
}

type sessionSaveResultMsg struct {
	err error
}

func saveSession(store *session.Store, completedAt time.Time, duration time.Duration, projectID string) tea.Cmd {
	if store == nil {
		return nil
	}
	if projectID == "" {
		projectID = session.UnassignedProjectID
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

func (m model) updateSessions(msg tea.Msg) (model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "esc" {
		m.page = dashboardPage
	}

	return m, nil
}
