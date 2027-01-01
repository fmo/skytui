package app

import (
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/app/layout"
	"github.com/fmo/skytui/v2/internal/notifier"
	"github.com/fmo/skytui/v2/internal/project"
	"github.com/fmo/skytui/v2/internal/session"
	"github.com/fmo/skytui/v2/internal/storage"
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
)

type model struct {
	session            *timer.Session
	sessionProjectID   string
	focusDuration      time.Duration
	shortBreakDuration time.Duration
	longBreakDuration  time.Duration
	pomodorosPerCycle  int
	completedPomodoros int
	cyclePersistence   cyclePersistence
	progress           progress.Model

	page  page
	width int

	sessionStore    *session.Store
	projectStore    *project.Store
	timerStateStore *storage.TimerStateStore
	notifier        notifier.Notifier

	sessions []session.Record
	projects []project.Project

	sessionsLoading  bool
	addSessionPage   addSessionPageModel
	projectPage      projectsPageModel
	weeklyStatsPage  weeklyStatsPageModel
	monthlyStatsPage monthlyStatsPageModel
}

func New(sessionStore *session.Store, projectStore *project.Store, timerStateStore *storage.TimerStateStore, focusDuration, shortBreakDuration, longBreakDuration time.Duration, pomodorosPerCycle int, notificationsEnabled bool, sessionNotifier notifier.Notifier) model {
	if !notificationsEnabled {
		sessionNotifier = nil
	}

	return model{
		focusDuration:      focusDuration,
		shortBreakDuration: shortBreakDuration,
		longBreakDuration:  longBreakDuration,
		pomodorosPerCycle:  pomodorosPerCycle,
		cyclePersistence:   cyclePersistence{ready: timerStateStore == nil},
		progress:           progress.New(progress.WithColors(layout.SessionColor(timer.Focus))),
		sessionStore:       sessionStore,
		projectStore:       projectStore,
		timerStateStore:    timerStateStore,
		notifier:           sessionNotifier,
		projectPage:        projectsPageModel{loading: true},
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(loadProjects(m.projectStore), loadCycleProgress(m.timerStateStore))
}
