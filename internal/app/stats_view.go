package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/v2/internal/app/layout"
	"github.com/fmo/skytui/v2/internal/timer"
)

func (p weeklyStatsPageModel) View(terminalWidth int) tea.View {
	title := lipgloss.NewStyle().Bold(true).Render("Stats")
	rows := []string{title, ""}
	switch {
	case p.loading:
		rows = append(rows, "Loading stats...")
	case p.err != nil:
		rows = append(rows, "Could not load stats: "+p.err.Error())
	default:
		rows = append(rows, statsColumnHeading("Week"))
		for _, week := range p.weeks {
			label := fmt.Sprintf("%04d-W%02d", week.Year, week.Week)
			focusTime := layout.FormatDuration(week.FocusTime)
			rows = append(rows, fmt.Sprintf("%-8s  %8d  %10s", label, week.Sessions, focusTime))
		}
	}
	controls := []string{"[m] Monthly", "[Esc] Back"}
	return tea.NewView(layout.RenderPage(strings.Join(rows, "\n"), controls, terminalWidth, timer.Focus))
}

func (p monthlyStatsPageModel) View(terminalWidth int) tea.View {
	title := lipgloss.NewStyle().Bold(true).Render("Stats")
	rows := []string{title, ""}
	switch {
	case p.loading:
		rows = append(rows, "Loading stats...")
	case p.err != nil:
		rows = append(rows, "Could not load stats: "+p.err.Error())
	default:
		rows = append(rows, statsColumnHeading("Month"))
		for _, month := range p.months {
			label := fmt.Sprintf("%04d-%02d", month.Year, month.Month)
			focusTime := layout.FormatDuration(month.FocusTime)
			rows = append(rows, fmt.Sprintf("%-8s  %8d  %10s", label, month.Sessions, focusTime))
		}
	}
	controls := []string{"[w] Weekly", "[Esc] Back"}
	return tea.NewView(layout.RenderPage(strings.Join(rows, "\n"), controls, terminalWidth, timer.Focus))
}

func statsColumnHeading(period string) string {
	style := lipgloss.NewStyle().Bold(true).
		Foreground(layout.SessionColor(timer.Focus)).
		Background(lipgloss.Color("#173331")).
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		BorderForeground(layout.MutedColor())
	return style.Render(fmt.Sprintf("%-8s  %8s  %10s", period, "Sessions", "Focus Time"))
}
