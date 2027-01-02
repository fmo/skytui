package app

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/v2/internal/app/layout"
	"github.com/fmo/skytui/v2/internal/project"
	"github.com/fmo/skytui/v2/internal/session"
	"github.com/fmo/skytui/v2/internal/timer"
)

const sessionsListLimit = 20

func (m model) sessionsView() tea.View {
	kind := timer.Focus
	if m.session != nil {
		kind = m.session.Kind()
	}
	heading := lipgloss.NewStyle().Bold(true)
	dayHeading := heading.
		Foreground(layout.SessionColor(kind)).
		Background(lipgloss.Color("#173331")).
		Padding(0, 1).
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		BorderForeground(layout.MutedColor())
	rows := []string{heading.Render("Sessions")}
	now := time.Now()
	days := []struct {
		label string
		date  time.Time
	}{
		{"Today", now},
		{"Yesterday", now.AddDate(0, 0, -1)},
	}

	nameFor := project.ProjectNameLookup(m.projects)
	remaining := sessionsListLimit
	for _, day := range days {
		records, total := sessionsOnDay(m.sessions, day.date)
		label := day.label + "  " + layout.FormatDuration(total)
		rows = append(rows, "", dayHeading.Render(label))

		recent := session.Recent(records, remaining)
		remaining -= len(recent)
		for _, record := range recent {
			completedAt := record.CompletedAt.In(now.Location()).Format("02/01/2006 15:04")
			duration := layout.FormatDuration(record.Duration)
			name, found := nameFor(record.ProjectID)
			if record.ProjectID == "" {
				name = "Unassigned"
			} else if !found {
				name = "Unknown project"
			}
			rows = append(rows, completedAt+"  "+duration+"  "+name)
		}
	}

	controls := []string{"[Esc] Back"}
	if m.sessionsLoading {
		rows = append(rows, "", "Loading sessions...")
	} else {
		controls = []string{"[a] Add", "[Esc] Back"}
	}
	return tea.NewView(layout.RenderPage(strings.Join(rows, "\n"), controls, m.width, kind))
}

func sessionsOnDay(records []session.Record, day time.Time) ([]session.Record, time.Duration) {
	year, month, date := day.Date()
	start := time.Date(year, month, date, 0, 0, 0, 0, day.Location())
	end := start.AddDate(0, 0, 1)

	var matching []session.Record
	var total time.Duration
	for _, record := range records {
		if record.CompletedAt.Before(start) || !record.CompletedAt.Before(end) {
			continue
		}
		matching = append(matching, record)
		total += record.Duration
	}
	return matching, total
}
