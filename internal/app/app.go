package app

import (
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/config"
	"github.com/fmo/skytui/internal/notifier"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

type screen int

const (
	dashboardScreen screen = iota
	projectScreen
	projectFilterScreen
	statsScreenWeekly
	statsScreenMonthly
	durationEditorScreen
	historyScreen
)

type buttons int

const (
	deleteButton buttons = iota
	escButton
)

type model struct {
	settings             *config.Config
	notifier             notifier.Notifier
	progress             progress.Model
	sessionStore         *session.Store
	projectStore         *project.Store
	session              *timer.Session
	notificationsEnabled bool
	projects             []project.Project
	activeProject        project.Project
	sessionProjectID     string
	screen               screen
	width, height        int
	shortBreakDuration   time.Duration
	focusDuration        time.Duration
	successMessage       string
	sessions             []session.Record
	todaysTotal          time.Duration
	thisWeek             time.Duration
	thisMonth            time.Duration
	allTime              time.Duration
	projectFilter        session.Filter
	projectPicker        projectPicker
	projectFilterPicker  projectFilterPicker
	statsPage            statsPage
	durationEditor       durationEditor
	historyPage          historyPage
	backupStatus         backupStatus
	backupPath           string
	backupError          error
}

func New(
	sessionStore *session.Store,
	projectStore *project.Store,
	settings *config.Config,
	focusDuration,
	shortBreakDuration time.Duration,
	notificationsEnabled bool,
	notifier notifier.Notifier,
) (model, error) {
	selectedProjectID := ""
	if settings != nil {
		selectedProjectID = settings.LoadActiveProjectID()
	}

	var projects []project.Project
	if projectStore != nil {
		var err error
		projects, err = projectStore.Load()
		if err != nil {
			return model{}, err
		}
	}

	return model{
		projects:             projects,
		projectStore:         projectStore,
		projectPicker:        newProjectPicker(projects, selectedProjectID),
		settings:             settings,
		screen:               projectScreen,
		sessionStore:         sessionStore,
		projectFilter:        session.Filter{Mode: session.AllProjects},
		progress:             progress.New(progress.WithColors(layout.SessionColor(timer.Focus))),
		focusDuration:        focusDuration,
		shortBreakDuration:   shortBreakDuration,
		notificationsEnabled: notificationsEnabled,
		notifier:             notifier,
	}, nil
}

func (m model) Init() tea.Cmd {
	return nil
}
