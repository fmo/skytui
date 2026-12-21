package app

import (
	"log/slog"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/session"
)

type historySubPage int

const (
	mainHistoryPage historySubPage = iota
	confirmHistoryPage
)

const (
	createdAtIndex int = iota
	durationIndex
	projectIDIndex
	recordIDIndex
)

type deleteRecord struct {
	deleteRecord string
}

type historyPage struct {
	deleteRecord   string
	table          table.Model
	records        []session.Record
	subpage        historySubPage
	selectedButton buttons
	deletionError  string
	backupStatus   backupStatus
	backupPath     string
	backupError    error
}

func NewHistoryPage(records []session.Record, width int) historyPage {
	var page historyPage
	page.refresh(records, width)
	return page
}

// refresh resets the table and confirmation while preserving backup progress and results.
func (h *historyPage) refresh(records []session.Record, width int) {
	h.records = records
	h.table = newHistoryTable(records, width)
	h.subpage = mainHistoryPage
	h.selectedButton = escButton
	h.deleteRecord = ""
	h.deletionError = ""
}

// updateHistory handles backups, deletion, and returning to the dashboard.
// It forwards the remaining messages to historyPage.Update.
func (m *model) updateHistory(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case deleteRecord:
		if err := m.sessionStore.Delete(msg.deleteRecord); err != nil {
			slog.Error("cant delete", "error", err, "delete record", msg.deleteRecord)
			m.historyPage.deletionError = "cant delete, try later"
			return nil
		}
		m.successMessage = "record has deleted"
		m.screen = dashboardScreen
		return tea.Batch(loadSessions(), clearSuccessMessageAfterDelay())
	case tea.KeyPressMsg:
		switch msg.String() {
		case "b":
			return m.historyPage.startBackup(m.sessionStore)
		case "esc":
			if m.historyPage.subpage == mainHistoryPage {
				m.screen = dashboardScreen
				return nil
			}
		}
	}

	var cmd tea.Cmd
	m.historyPage, cmd = m.historyPage.Update(msg)
	return cmd
}

// Update handles table navigation, resizing, and the confirmation dialog.
// Confirming deletion sends a deleteRecord message back to updateHistory.
func (h historyPage) Update(msg tea.Msg) (historyPage, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		columns, rows, width := historyTableData(h.records, msg.Width)
		h.table.SetWidth(width)
		h.table.SetRows(rows)
		h.table.SetColumns(columns)

		return h, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			if h.subpage == confirmHistoryPage {
				h.subpage = mainHistoryPage
			}
			h.deletionError = ""
			return h, nil
		case "d":
			if h.backupStatus == backupPending || h.table.SelectedRow() == nil {
				return h, nil
			}

			h.subpage = confirmHistoryPage
			h.selectedButton = escButton

			h.deleteRecord = h.table.SelectedRow()[recordIDIndex]

			return h, nil
		case "q":
			return h, tea.Quit
		case "right", "left":
			if h.subpage != confirmHistoryPage {
				return h, nil
			}
			if h.selectedButton == escButton {
				h.selectedButton = deleteButton
			} else {
				h.selectedButton = escButton
			}
			return h, nil
		case "enter":
			if h.subpage != confirmHistoryPage {
				return h, nil
			}

			if h.selectedButton == escButton {
				h.subpage = mainHistoryPage
				return h, nil
			}

			if h.table.SelectedRow() == nil {
				return h, nil
			}

			return h, func() tea.Msg {
				return deleteRecord{
					deleteRecord: h.deleteRecord,
				}
			}
		}

		if h.subpage == confirmHistoryPage {
			return h, nil
		}

		var cmd tea.Cmd
		h.table, cmd = h.table.Update(msg)

		return h, cmd
	}

	return h, nil
}
