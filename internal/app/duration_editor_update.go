package app

import (
	"errors"
	"fmt"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type durationEditor struct {
	input textinput.Model
	err   error
}

func newDurationEditor(focusDuration time.Duration) durationEditor {
	input := textinput.New()
	input.Prompt = "Duration: "
	input.Placeholder = "10m"
	input.SetValue(focusDuration.String())
	input.CharLimit = 10
	input.SetWidth(10)

	return durationEditor{
		input: input,
		err:   nil,
	}
}

func (m *model) updateDurationEditor(msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "esc" {
		m.screen = dashboardScreen
		return nil
	}

	editor, duration, cmd := m.durationEditor.Update(msg)
	m.durationEditor = editor
	if duration == nil {
		return cmd
	}

	m.focusDuration = *duration
	m.screen = dashboardScreen
	m.successMessage = fmt.Sprintf("Focus duration changed to %s", formatDuration(m.focusDuration))
	return clearSuccessMessageAfterDelay()
}

func (d durationEditor) Update(msg tea.Msg) (durationEditor, *time.Duration, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if ok {
		switch key.String() {
		case "enter":
			duration, err := time.ParseDuration(d.input.Value())
			if err != nil {
				d.err = err
				return d, nil, nil
			}

			if duration < time.Second || duration%time.Second != 0 {
				d.err = errors.New("duration should be at least one second and use whole seconds")
				return d, nil, nil
			}

			return d, &duration, nil
		}
	}

	var cmd tea.Cmd
	d.input, cmd = d.input.Update(msg)

	return d, nil, cmd
}
