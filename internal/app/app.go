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
	statsPage
	durationEditorPage
)

type model struct {
	session            *timer.Session
	sessionProjectID   string
	focusDuration      time.Duration
	shortBreakDuration time.Duration
	progress           progress.Model

	page  page
	width int

	sessionStore *session.Store
	projectStore *project.Store

	sessions []session.Record
	projects []project.Project

	projectPage        projectsPageModel
	statsPage          statsPageModel
	durationEditorPage durationEditorPageModel
}

func New(sessionStore *session.Store, projectStore *project.Store, focusDuration, shortBreakDuration time.Duration, _ bool, _ notifier.Notifier) model {
	return model{
		focusDuration:      focusDuration,
		shortBreakDuration: shortBreakDuration,
		progress:           progress.New(progress.WithColors(layout.SessionColor(timer.Focus))),
		sessionStore:       sessionStore,
		projectStore:       projectStore,
	}
}

func (m model) Init() tea.Cmd {
	return loadProjects(m.projectStore)
}
