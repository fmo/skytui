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

type model struct {
	session  *timer.Session
	progress progress.Model
	width    int
}

func New(_ *session.Store, focusDuration, _ time.Duration, _ bool, _ notifier.Notifier) model {
	return model{
		session:  timer.New(timer.Focus, focusDuration, time.Now()),
		progress: progress.New(progress.WithColors(layout.SessionColor(timer.Focus))),
	}
}

func (m model) Init() tea.Cmd {
	return tickTime()
}
