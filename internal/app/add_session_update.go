package app

import (
	"errors"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/project"
	"github.com/fmo/skytui/v2/internal/session"
	"github.com/fmo/skytui/v2/internal/timer"
)

type addSessionPageModel struct {
	input   textinput.Model
	project project.Project
	saving  bool
	err     error
}

type manualSessionSavedMsg struct {
	err error
}

func (m model) openAddSession() (model, tea.Cmd) {
	input := textinput.New()
	input.Prompt = "Duration: "
	input.Placeholder = "25m"

	m.page = addSessionPage
	m.addSessionPage = addSessionPageModel{input: input, project: m.activeProject()}
	if m.addSessionPage.project.ID == "" {
		return m, nil
	}
	cmd := m.addSessionPage.input.Focus()
	return m, cmd
}

func (m model) updateAddSession(msg tea.Msg) (model, tea.Cmd) {
	form := &m.addSessionPage
	if form.saving {
		return m, nil
	}

	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			form.input.Blur()
			m.page = sessionsPage
			return m, nil
		case "enter":
			if form.project.ID == "" {
				return m, nil
			}
			duration, err := time.ParseDuration(strings.TrimSpace(form.input.Value()))
			if err == nil {
				err = timer.ValidateDuration(duration)
			}
			if err != nil {
				form.err = err
				return m, nil
			}

			form.input.Blur()
			form.err = nil
			form.saving = true
			return m, saveManualSession(m.sessionStore, time.Now(), duration, form.project.ID)
		}
	}

	var cmd tea.Cmd
	form.input, cmd = form.input.Update(msg)
	return m, cmd
}

func saveManualSession(store *session.Store, completedAt time.Time, duration time.Duration, projectID string) tea.Cmd {
	return func() tea.Msg {
		if store == nil {
			return manualSessionSavedMsg{err: errors.New("session store is unavailable")}
		}
		return manualSessionSavedMsg{err: store.Append(completedAt, duration, projectID)}
	}
}

func (m model) applyManualSessionSaved(msg manualSessionSavedMsg) (model, tea.Cmd) {
	form := &m.addSessionPage
	form.saving = false
	if msg.err != nil {
		form.err = msg.err
		cmd := form.input.Focus()
		return m, cmd
	}
	return m.openSessions()
}
