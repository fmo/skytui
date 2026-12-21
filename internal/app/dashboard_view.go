package app

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

const (
	maxProgressWidth   = 60
	progressLabelWidth = 4
	summaryLabelWidth  = 13
	sessionsLimit      = 4
)

var successColor = lipgloss.Color("#0DFF00")

func sessionLabel(kind timer.Kind) string {
	if kind == timer.ShortBreak {
		return "Short Break"
	}

	return "Focus Session"
}

func sessionList(sessions []session.Record, projects []project.Project, availableWidth int) string {
	recent := slices.Clone(sessions)
	slices.Reverse(recent)
	recent = recent[:min(len(recent), sessionsLimit)]
	rows := make([]string, 0, len(recent))

	durationWidth := 0
	for _, record := range recent {
		durationWidth = max(durationWidth, lipgloss.Width(formatDuration(record.Duration)))
	}
	const dateWidth = 10
	projectWidth := max(1, availableWidth-dateWidth-durationWidth-4)

	nameFor := project.ProjectNameLookup(projects)

	for _, record := range recent {
		projectName, ok := nameFor(record.ProjectID)
		if !ok {
			projectName = "Unknown project"
		}

		rows = append(rows, fmt.Sprintf(
			"%-*s  %-*s  %s",
			dateWidth,
			record.CompletedAt.Format("Mon Jan 02"),
			durationWidth,
			formatDuration(record.Duration),
			layout.Truncate(projectName, projectWidth),
		))
	}

	return strings.Join(rows, "\n")
}

func summaryRow(label, value string) string {
	return fmt.Sprintf("%-*s : %s", summaryLabelWidth, label, value)
}

func sessionRow(kind timer.Kind, value string) string {
	label := fmt.Sprintf("%-*s", summaryLabelWidth, sessionLabel(kind))
	return fmt.Sprintf("%s : %s", label, value)
}

func topContent(
	projectName string,
	duration time.Duration,
	remaining time.Duration,
	progress progress.Model,
	sessionType timer.Kind,
) string {
	elapsed := duration - remaining
	rows := make([]string, 0, 11)
	if sessionType == timer.Focus && projectName != "" {
		rows = append(rows, summaryRow("Project", projectName))
	}
	rows = append(rows,
		sessionRow(sessionType, fmt.Sprintf("%s / %s", formatDuration(elapsed), formatDuration(duration))),
		"",
		progress.View(),
		"",
		summaryRow("Remaining", formatDuration(remaining)),
	)

	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

func statsContent(
	filterLabel string,
	todaysTotal time.Duration,
	thisWeek time.Duration,
	thisMonth time.Duration,
	allTime time.Duration,
) string {
	return lipgloss.JoinVertical(
		lipgloss.Left,
		lipgloss.NewStyle().Bold(true).Render(filterLabel),
		"",
		summaryRow("Today's", formatDuration(todaysTotal)),
		summaryRow("This week", formatDuration(thisWeek)),

		summaryRow("This month", formatDuration(thisMonth)),
		summaryRow("Total", formatDuration(allTime)),
	)
}

func bottomContent(status timer.Status, availableWidth int) string {
	controls := []string{"[q] Quit", "[Space] Pause", "[r] Reset", "[f] Filter", "[s] Stats", "[h] History"}
	if status == timer.Paused {
		controls[1] = "[Space] Resume"
	}
	if status == timer.Completed {
		controls = []string{"[q] Quit", "[n] Next", "[f] Filter", "[s] Stats", "[p] Project", "[d] Duration", "[h] History"}
	}

	separator := "   "
	if lipgloss.Width(strings.Join(controls, separator)) > availableWidth {
		separator = "  "
	}
	if lipgloss.Width(strings.Join(controls, separator)) > availableWidth {
		return lipgloss.NewStyle().Foreground(layout.MutedColor()).Render(layout.WrapControls(controls, availableWidth))
	}

	return lipgloss.NewStyle().Foreground(layout.MutedColor()).Render(strings.Join(controls, separator))
}

func (m model) dashboardView() tea.View {
	width := layout.PanelWidth(m.width)
	contentWidth := layout.ContentWidth(width)
	filterLabel := layout.Truncate(
		projectFilterLabel(m.projectFilter, m.projects),
		contentWidth,
	)

	var contentRows []string

	if m.successMessage != "" {
		contentRows = append(contentRows, lipgloss.NewStyle().Foreground(successColor).Render(layout.Truncate(m.successMessage, contentWidth)), "")
	}

	contentRows = append(contentRows,
		topContent(
			m.activeProject.Name,
			m.session.Duration(),
			m.session.Remaining(),
			m.progress,
			m.session.Kind(),
		))

	divider := lipgloss.NewStyle().Foreground(layout.MutedColor()).Render(strings.Repeat("─", contentWidth))
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		strings.Join(contentRows, "\n"),
		"",
		divider,
		"",
		statsContent(filterLabel, m.todaysTotal, m.thisWeek, m.thisMonth, m.allTime),
		"",
		sessionList(m.sessions, m.projects, contentWidth),
	)

	footer := bottomContent(m.session.Status(), width)
	dashboardRows := []string{layout.RenderPanel(content, width, m.session.Kind())}
	dashboardRows = append(dashboardRows, "")
	dashboardRows = append(dashboardRows, footer)
	dashboard := lipgloss.JoinVertical(lipgloss.Left, dashboardRows...)

	if m.width > 0 {
		dashboard = lipgloss.PlaceHorizontal(m.width, lipgloss.Center, dashboard)
	}

	return tea.NewView(dashboard)
}
