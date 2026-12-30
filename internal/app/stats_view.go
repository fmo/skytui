package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/v2/internal/app/layout"
	"github.com/fmo/skytui/v2/internal/timer"
)

func (p statsPageModel) View(terminalWidth int) tea.View {
	title := lipgloss.NewStyle().Bold(true).Render("Stats")
	rows := []string{title, ""}
	switch {
	case p.loading:
		rows = append(rows, "Loading stats...")
	case p.err != nil:
		rows = append(rows, "Could not load stats: "+p.err.Error())
	default:
		rows = append(rows, fmt.Sprintf("%-8s  %8s  %10s", "Week", "Sessions", "Focus Time"))
		for _, week := range p.weeks {
			label := fmt.Sprintf("%04d-W%02d", week.Year, week.Week)
			focusTime := layout.FormatDuration(week.FocusTime)
			rows = append(rows, fmt.Sprintf("%-8s  %8d  %10s", label, week.Sessions, focusTime))
		}
	}
	return tea.NewView(layout.RenderPage(strings.Join(rows, "\n"), []string{"[Esc] Back"}, terminalWidth, timer.Focus))
}
