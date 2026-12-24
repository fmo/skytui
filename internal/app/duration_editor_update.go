package app

import (
	"fmt"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/timer"
)

type durationEditorPage struct {
	input textinput.Model
	err   error
}

func newDurationEditorPage(focusDuration time.Duration) durationEditorPage {
	input := textinput.New()
	input.Prompt = "Duration: "
	input.Placeholder = "10m"
	input.SetValue(focusDuration.String())
	input.CharLimit = 10
	input.SetWidth(10)

	return durationEditorPage{
		input: input,
		err:   nil,
	}
}

func (m *model) updateDurationEditor(msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "esc" {
		m.screen = dashboardScreen
		return nil
	}

	editor, duration, cmd := m.durationEditorPage.Update(msg)
	m.durationEditorPage = editor
	if duration == nil {
		return cmd
	}

	m.focusDuration = *duration
	m.screen = dashboardScreen
	m.successMessage = fmt.Sprintf("Focus duration changed to %s", layout.FormatDuration(m.focusDuration))
	return clearSuccessMessageAfterDelay()
}

func (d durationEditorPage) Update(msg tea.Msg) (durationEditorPage, *time.Duration, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if ok {
		switch key.String() {
		case "enter":
			duration, err := time.ParseDuration(d.input.Value())
			if err != nil {
				d.err = err
				return d, nil, nil
			}

			if err := timer.ValidateDuration(duration); err != nil {
				d.err = err
				return d, nil, nil
			}

			return d, &duration, nil
		}
	}

	var cmd tea.Cmd
	d.input, cmd = d.input.Update(msg)

	return d, nil, cmd
}
