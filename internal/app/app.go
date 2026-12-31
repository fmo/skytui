package app

import (
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/app/layout"
	"github.com/fmo/skytui/v2/internal/notifier"
	"github.com/fmo/skytui/v2/internal/project"
	"github.com/fmo/skytui/v2/internal/session"
	"github.com/fmo/skytui/v2/internal/timer"
)

type page int

const (
	dashboardPage page = iota
	sessionsPage
	addSessionPage
	projectsPage
	weeklyStatsPage
	monthlyStatsPage
	durationEditorPage
)

type model struct {
	session            *timer.Session
	sessionProjectID   string
	focusDuration      time.Duration
	shortBreakDuration time.Duration
	completedPomodoros int
	progress           progress.Model

	page  page
	width int

	sessionStore *session.Store
	projectStore *project.Store
	notifier     notifier.Notifier

	sessions []session.Record
	projects []project.Project

	sessionsLoading    bool
	addSessionPage     addSessionPageModel
	projectPage        projectsPageModel
	weeklyStatsPage    weeklyStatsPageModel
	monthlyStatsPage   monthlyStatsPageModel
	durationEditorPage durationEditorPageModel
}

func New(sessionStore *session.Store, projectStore *project.Store, focusDuration, shortBreakDuration time.Duration, notificationsEnabled bool, sessionNotifier notifier.Notifier) model {
	if !notificationsEnabled {
		sessionNotifier = nil
	}

	return model{
		focusDuration:      focusDuration,
		shortBreakDuration: shortBreakDuration,
		progress:           progress.New(progress.WithColors(layout.SessionColor(timer.Focus))),
		sessionStore:       sessionStore,
		projectStore:       projectStore,
		notifier:           sessionNotifier,
		projectPage:        projectsPageModel{loading: true},
	}
}

func (m model) Init() tea.Cmd {
	return loadProjects(m.projectStore)
}
