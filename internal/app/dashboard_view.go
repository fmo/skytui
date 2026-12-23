package app

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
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

func sessionList(sessions []session.Record) string {
	recent := session.Recent(sessions, sessionsLimit)
	rows := make([]string, 0, len(recent))

	for _, record := range recent {
		rows = append(rows, record.CompletedAt.Format("Mon Jan 02")+"  "+formatDuration(record.Duration))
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
	duration time.Duration,
	remaining time.Duration,
	progress progress.Model,
	sessionType timer.Kind,
) string {
	elapsed := duration - remaining
	return lipgloss.JoinVertical(
		lipgloss.Left,
		sessionRow(sessionType, fmt.Sprintf("%s / %s", formatDuration(elapsed), formatDuration(duration))),
		"",
		progress.View(),
		"",
		summaryRow("Remaining", formatDuration(remaining)),
	)
}

func statsContent(
	todaysTotal time.Duration,
	thisWeek time.Duration,
	thisMonth time.Duration,
	allTime time.Duration,
) string {
	return lipgloss.JoinVertical(
		lipgloss.Left,
		summaryRow("Today's", formatDuration(todaysTotal)),
		summaryRow("This week", formatDuration(thisWeek)),

		summaryRow("This month", formatDuration(thisMonth)),
		summaryRow("Total", formatDuration(allTime)),
	)
}

func bottomContent(status timer.Status, availableWidth int) string {
	controls := []string{"[q] Quit", "[Space] Pause", "[r] Reset", "[s] Stats", "[h] History"}
	if status == timer.Paused {
		controls[1] = "[Space] Resume"
	}
	if status == timer.Completed {
		controls = []string{"[q] Quit", "[n] Next", "[s] Stats", "[d] Duration", "[h] History"}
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

	var contentRows []string

	if m.successMessage != "" {
		contentRows = append(contentRows, lipgloss.NewStyle().Foreground(successColor).Render(layout.Truncate(m.successMessage, contentWidth)), "")
	}

	contentRows = append(contentRows,
		topContent(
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
		statsContent(m.todaysTotal, m.thisWeek, m.thisMonth, m.allTime),
		"",
		sessionList(m.sessions),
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
