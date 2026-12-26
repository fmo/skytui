package app

import (
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/session"
)

type sessionsLoadedMsg struct {
	records []session.Record
	err     error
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

func (m model) updateSessions(key tea.KeyPressMsg) (model, tea.Cmd) {
	if key.String() == "esc" {
		m.page = dashboardPage
	}

	return m, nil
}
