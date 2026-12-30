package app

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/timer"
)

type durationEditorPageModel struct {
	input textinput.Model
	err   error
}

func (m model) openDurationEditor() (model, tea.Cmd) {
	input := textinput.New()
	input.Prompt = "Duration: "
	input.Placeholder = "25m"
	input.SetValue(m.focusDuration.String())
	cmd := input.Focus()

	m.durationEditorPage = durationEditorPageModel{input: input}
	m.page = durationEditorPage
	return m, cmd
}

func (m model) updateDurationEditor(msg tea.Msg) (model, tea.Cmd) {
	editor := &m.durationEditorPage
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			editor.input.Blur()
			m.page = dashboardPage
			return m, nil
		case "enter":
			duration, err := time.ParseDuration(strings.TrimSpace(editor.input.Value()))
			if err == nil {
				err = timer.ValidateDuration(duration)
			}
			if err != nil {
				editor.err = err
				return m, nil
			}

			m.focusDuration = duration
			editor.input.Blur()
			m.page = dashboardPage
			return m, nil
		}
	}

	var cmd tea.Cmd
	editor.input, cmd = editor.input.Update(msg)
	return m, cmd
}
