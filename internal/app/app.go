package app

import (
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/notifier"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

type page int

const (
	dashboardPage page = iota
	sessionsPage
	projectsPage
)

type model struct {
	session       *timer.Session
	progress      progress.Model
	page          page
	width         int
	sessionStore  *session.Store
	projectsStore *project.Store
	sessions      []session.Record

	projects projectsPageModel
}

func New(sessionStore *session.Store, projectStore *project.Store, focusDuration, _ time.Duration, _ bool, _ notifier.Notifier) model {
	return model{
		session:       timer.New(timer.Focus, focusDuration, time.Now()),
		progress:      progress.New(progress.WithColors(layout.SessionColor(timer.Focus))),
		sessionStore:  sessionStore,
		projectsStore: projectStore,
	}
}

func (m model) Init() tea.Cmd {
	return tickTime()
}
