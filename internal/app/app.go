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
	notifier             notifier.Notifier
	progress             progress.Model
	sessionStore         *session.Store
	session              *timer.Session
	notificationsEnabled bool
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
	statsPage            statsPage
	durationEditor       durationEditor
	historyPage          historyPage
}

func New(
	sessionStore *session.Store,
	focusDuration,
	shortBreakDuration time.Duration,
	notificationsEnabled bool,
	notifier notifier.Notifier,
) model {
	return model{
		screen:               dashboardScreen,
		session:              timer.New(timer.Focus, focusDuration, time.Now()),
		sessionStore:         sessionStore,
		progress:             progress.New(progress.WithColors(layout.SessionColor(timer.Focus))),
		focusDuration:        focusDuration,
		shortBreakDuration:   shortBreakDuration,
		notificationsEnabled: notificationsEnabled,
		notifier:             notifier,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(loadSessions(), tickTime())
}
