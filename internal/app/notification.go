package app

import (
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/notifier"
	"github.com/fmo/skytui/v2/internal/timer"
)

type notificationResultMsg struct {
	err error
}

func notifySessionCompletion(sessionNotifier notifier.Notifier, kind timer.Kind) tea.Cmd {
	if sessionNotifier == nil {
		return nil
	}

	title := "Break complete"
	message := "Focus session is ready. Press Enter to start."
	if kind == timer.Focus {
		title = "Focus session complete"
		message = "Break started."
	}

	return func() tea.Msg {
		return notificationResultMsg{err: sessionNotifier.Notify(title, message)}
	}
}
