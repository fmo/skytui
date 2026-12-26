package app

import (
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/notifier"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

type Page int

const (
	dashboardPage Page = iota
	sessionsPage
	projectsPage
)

type model struct {
	session      *timer.Session
	progress     progress.Model
	page         Page
	width        int
	sessionStore *session.Store
	sessions     []session.Record

	projects projectsPageModel
}

func New(sessionStore *session.Store, focusDuration, _ time.Duration, _ bool, _ notifier.Notifier) model {
	return model{
		session:      timer.New(timer.Focus, focusDuration, time.Now()),
		progress:     progress.New(progress.WithColors(layout.SessionColor(timer.Focus))),
		sessionStore: sessionStore,
	}
}

func (m model) Init() tea.Cmd {
	return tickTime()
}
