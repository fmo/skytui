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

type screen int

const (
	dashboardScreen screen = iota
	statsWeeklyScreen
	statsMonthlyScreen
	durationEditorScreen
	historyScreen
)

type buttons int

const (
	deleteButton buttons = iota
	escButton
)

type model struct {
	sessionStore *session.Store
	notifier     notifier.Notifier

	session              *timer.Session
	focusDuration        time.Duration
	shortBreakDuration   time.Duration
	notificationsEnabled bool
	progress             progress.Model

	sessions []session.Record
	// Recalculate totals when sessions reload to avoid scanning history on every dashboard render.
	totals session.Totals

	screen         screen
	width, height  int
	successMessage string

	durationEditorPage durationEditorPage
	historyPage        historyPage
	statsPage          statsPage
}

func New(sessionStore *session.Store, focusDuration, shortBreakDuration time.Duration, notificationsEnabled bool, notifier notifier.Notifier) model {
	return model{
		sessionStore: sessionStore,
		notifier:     notifier,

		session:              timer.New(timer.Focus, focusDuration, time.Now()),
		focusDuration:        focusDuration,
		shortBreakDuration:   shortBreakDuration,
		notificationsEnabled: notificationsEnabled,
		progress:             progress.New(progress.WithColors(layout.SessionColor(timer.Focus))),

		screen: dashboardScreen,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(loadSessions(), tickTime())
}
