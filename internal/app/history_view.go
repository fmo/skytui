package app

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

const tableWidth = 53

const (
	createdAtFullLabel string = "Created At"
	durationFullLabel  string = "Duration"
	projectIDFullLabel string = "Project ID"
	recordIDFullLabel  string = "Record ID"
)

func (h historyPage) View(terminalWidth int, backupMessage string) string {
	width := layout.PanelWidth(terminalWidth)

	view := h.table.View()

	if h.subpage == confirmHistoryPage {
		rows := []string{}

		deleteButtonStyle := lipgloss.
			NewStyle().
			Background(lipgloss.Black).
			Padding(0, 2).
			Margin(1)

		escButtonStyle := lipgloss.
			NewStyle().
			Background(lipgloss.Blue).
			Padding(0, 2).
			Margin(1)

		if h.selectedButton == deleteButton {
			deleteButtonStyle = deleteButtonStyle.
				Underline(true)
		}

		if h.selectedButton == escButton {
			escButtonStyle = escButtonStyle.
				Underline(true)
		}

		buttonSet := lipgloss.JoinHorizontal(
			lipgloss.Bottom,
			deleteButtonStyle.Render("Delete"), escButtonStyle.Render("Esc"),
		)

		var record *session.Record
		for _, r := range h.records {
			if r.RecordID.String() == h.deleteRecord {
				record = &r
			}
		}
		if record != nil {
			recordDetails := fmt.Sprintf("created at: %v\nduration: %v\nproject: %v", record.CompletedAt.String(), record.Duration.String(), record.ProjectID)
			rows = append(rows, "do you want to delete the record \n\n"+recordDetails)
			rows = append(rows, buttonSet)
		} else {
			rows = append(rows, "record cant found\n")
		}

		if h.deletionError != "" {
			rows = rows[:0]
			rows = append(rows, h.deletionError+"\n\n")
		}

		view = strings.Join(rows, "\n")
	}

	if h.subpage == mainHistoryPage && backupMessage != "" {
		view = lipgloss.JoinVertical(lipgloss.Left, view, "", backupMessage)
	}

	view = layout.RenderPanel(view, width, timer.Focus)

	navList := []string{"[Esc] Back"}

	if h.subpage == mainHistoryPage {
		navList = append(navList, "[d] Delete", "[b] Backup")
	}

	nav := lipgloss.
		NewStyle().
		Foreground(layout.MutedColor()).
		Render(layout.WrapControls(navList, width))

	view = lipgloss.JoinVertical(lipgloss.Left, view, "", nav)

	return lipgloss.PlaceHorizontal(terminalWidth, lipgloss.Center, view)
}

func (m model) manualBackupMessage() string {
	switch m.backupStatus {
	case backupPending:
		return "Backing up history..."
	case backupSucceeded:
		return "Backup saved:\n" + m.backupPath
	case backupFailed:
		return fmt.Sprintf("Backup failed: %v", m.backupError)
	case backupEmpty:
		return "No history to back up"
	default:
		return ""
	}
}

func newHistoryTable(records []session.Record, terminalWidth int) table.Model {
	columns := fullHistoryColumns()
	createdAtFormat := "2006 02 Jan"
	width := tableWidth

	panelWidth := layout.PanelWidth(terminalWidth)
	contentWidth := layout.ContentWidth(panelWidth)

	if contentWidth < tableWidth {
		columns = []table.Column{
			{Title: "Cre.", Width: 8},
			{Title: "Dur.", Width: 8},
			{Title: "Pro.", Width: 5},
			{Title: "RID", Width: 8},
		}
		createdAtFormat = "02/Jan"
		width = 37
	}

	rows := []table.Row{}

	for _, record := range records {
		rows = append(rows, table.Row{
			record.CompletedAt.Format(createdAtFormat),
			formatDuration(record.Duration),
			record.ProjectID,
			record.RecordID.String(),
		})
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithHeight(15),
		table.WithWidth(width),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57"))

	t.SetStyles(s)
	t.Focus()

	return t
}

func fullHistoryColumns() []table.Column {
	return []table.Column{
		{Title: createdAtFullLabel, Width: 15},
		{Title: durationFullLabel, Width: 10},
		{Title: projectIDFullLabel, Width: 10},
		{Title: recordIDFullLabel, Width: 10},
	}
}

func resizedHistoryTable(records []session.Record, terminalWidth int) ([]table.Column, []table.Row, int) {
	columns := fullHistoryColumns()
	dateFormat := "2006 02 Jan"
	width := tableWidth
	if layout.ContentWidth(layout.PanelWidth(terminalWidth)) < tableWidth {
		columns = []table.Column{
			{Title: "Cre.", Width: 10},
			{Title: "Dur.", Width: 8},
			{Title: "Pro.", Width: 8},
			{Title: "RID", Width: 8},
		}
		dateFormat = "02/Jan"
		width = 42
	}

	rows := make([]table.Row, 0, len(records))
	for _, record := range records {
		rows = append(rows, table.Row{
			record.CompletedAt.Format(dateFormat),
			record.Duration.String(),
			record.ProjectID,
			record.RecordID.String(),
		})
	}
	return columns, rows, width
}
