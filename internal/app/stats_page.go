package app

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

type statsPage struct {
	filterLabel string
	weeks       []weeklyStat
	months      []monthlyStat
}

func newStatsPage(filterLabel string, records []session.Record, now time.Time) statsPage {
	return statsPage{
		filterLabel: filterLabel,
		weeks:       weeklyFocusStats(records, now),
		months:      monthlyFocusStats(records, now),
	}
}

type bucketTotals struct {
	sessions  int
	focusTime time.Duration
}

func aggregateByPeriod(records []session.Record, indexByPeriod map[[2]int]int, periodKey func(record session.Record) [2]int) []bucketTotals {
	totals := make([]bucketTotals, len(indexByPeriod))

	for _, record := range records {
		periodKey := periodKey(record)
		index, ok := indexByPeriod[periodKey]
		if !ok {
			continue
		}
		totals[index].sessions++
		totals[index].focusTime += record.Duration
	}

	return totals
}

func (s statsPage) ViewWeekly(terminalWidth int) string {
	width := layout.PanelWidth(terminalWidth)
	contentWidth := layout.ContentWidth(width)
	rows := []string{
		lipgloss.NewStyle().Bold(true).Render(layout.Truncate("Weekly Focus Statistics", contentWidth)),
		"",
		statsFilterLabel(s.filterLabel, contentWidth),
		"",
	}

	model := weeklyStatsTable(s.weeks, contentWidth)

	rows = append(rows, model.View())
	footerNavigation := "[Esc] Back   [f] Filter   [m] Monthly   [q] Quit"
	if lipgloss.Width(footerNavigation) > contentWidth {
		footerNavigation = "[Esc] [f] Filter [m] [q]"
	}

	rows = append(rows, "", lipgloss.NewStyle().Foreground(layout.MutedColor()).Render(layout.Truncate(footerNavigation, contentWidth)))

	view := layout.RenderPanel(strings.Join(rows, "\n"), width, timer.Focus)
	if terminalWidth > 0 {
		view = lipgloss.PlaceHorizontal(terminalWidth, lipgloss.Center, view)
	}

	return view
}

func (s statsPage) ViewMonthly(terminalWidth int) string {
	width := layout.PanelWidth(terminalWidth)
	contentWidth := layout.ContentWidth(width)

	rows := []string{
		lipgloss.NewStyle().Bold(true).Render(layout.Truncate("Monthly Focus Statistics", contentWidth)),
		"",
		statsFilterLabel(s.filterLabel, contentWidth),
		"",
	}
	rows = append(rows, monthlyStatsTable(s.months, contentWidth).View())
	footerNavigation := "[Esc] Back   [f] Filter   [w] Weekly   [q] Quit"
	if lipgloss.Width(footerNavigation) > contentWidth {
		footerNavigation = "[Esc] [f] Filter [w] [q]"
	}
	rows = append(rows, "", lipgloss.NewStyle().Foreground(layout.MutedColor()).Render(layout.Truncate(footerNavigation, contentWidth)))

	view := layout.RenderPanel(strings.Join(rows, "\n"), width, timer.Focus)
	if terminalWidth > 0 {
		view = lipgloss.PlaceHorizontal(terminalWidth, lipgloss.Center, view)
	}

	return view
}

func statsFilterLabel(name string, availableWidth int) string {
	if name == "" {
		name = "Unknown filter"
	}
	const prefix = "Filter: "
	return layout.Truncate(prefix+name, availableWidth)
}

func monthlyStatsTable(months []monthlyStat, availableWidth int) table.Model {
	defaultStyle := table.DefaultStyles()
	defaultStyle.Selected = lipgloss.NewStyle()

	model := table.New()
	model.SetStyles(defaultStyle)
	columns := []table.Column{{Title: "Month", Width: 8}, {Title: "Sessions", Width: 8}, {Title: "Focus Time", Width: 10}}
	if availableWidth < 34 {
		columns = []table.Column{{Title: "Month", Width: 8}, {Title: "#", Width: 3}, {Title: "Time", Width: availableWidth - 17}}
	}
	model.SetColumns(columns)
	model.SetWidth(availableWidth)
	model.SetHeight(len(months) + 1)
	model.SetRows(monthlyStatsRows(months))

	return model
}

func monthlyStatsRows(months []monthlyStat) []table.Row {
	rows := make([]table.Row, 0, len(months))

	for _, month := range months {
		date := time.Date(month.year, time.Month(month.month), 1, 0, 0, 0, 0, time.UTC)
		yearAndMonth := fmt.Sprintf("%04d-%s", month.year, date.Format("Jan"))
		rows = append(rows, table.Row{yearAndMonth, strconv.Itoa(month.sessions), formatDuration(month.focusTime)})
	}

	return rows
}

func weeklyStatsTable(weeks []weeklyStat, availableWidth int) table.Model {
	defaultStyle := table.DefaultStyles()
	defaultStyle.Selected = lipgloss.NewStyle()

	m := table.New()
	m.SetStyles(defaultStyle)
	m.SetColumns([]table.Column{{Title: "Week", Width: 8}, {Title: "Sessions", Width: 8}, {Title: "Focus Time", Width: 10}})
	if availableWidth < 34 {
		m.SetColumns([]table.Column{{Title: "Week", Width: 8}, {Title: "#", Width: 3}, {Title: "Time", Width: availableWidth - 17}})
	}
	m.SetWidth(availableWidth)
	m.SetHeight(len(weeks) + 1)
	m.SetRows(weeklyStatsRows(weeks))

	return m
}

func weeklyStatsRows(weeks []weeklyStat) []table.Row {
	rows := make([]table.Row, 0, len(weeks))
	for _, week := range weeks {
		weekYear := fmt.Sprintf("%04d-W%02d", week.year, week.week)
		rows = append(rows, table.Row{weekYear, strconv.Itoa(week.sessions), formatDuration(week.focusTime)})
	}

	return rows
}
