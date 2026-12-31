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

	title := "Focus session complete"
	message := "Short break started."
	if kind == timer.ShortBreak {
		title = "Short break complete"
		message = "Focus session is ready. Press Enter to start."
	}

	return func() tea.Msg {
		return notificationResultMsg{err: sessionNotifier.Notify(title, message)}
	}
}
