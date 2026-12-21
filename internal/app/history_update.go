package app

import (
	"log/slog"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/session"
)

type historyState int

const (
	historyBrowsing historyState = iota
	historyConfirmingDelete
	historyDeleting
	historyDeleteFailed
)

const (
	createdAtIndex int = iota
	durationIndex
	projectIDIndex
	recordIDIndex
)

type historyDeletionResult struct {
	recordID string
	err      error
}

type historyPage struct {
	deleteRecordID string
	table          table.Model
	records        []session.Record
	state          historyState
	selectedButton buttons
	historyBackup
}

func newHistoryPage(records []session.Record, width int) historyPage {
	var page historyPage
	page.setRecords(records, width)
	return page
}

func (m *model) openHistory() {
	page := newHistoryPage(m.sessions, m.width)
	page.historyBackup = m.historyPage.historyBackup
	m.historyPage = page
	m.screen = historyScreen
}

func (h *historyPage) setRecords(records []session.Record, width int) {
	h.records = records
	h.table = newHistoryTable(records, width)
	h.showTable()
}

func (h *historyPage) showTable() {
	h.state = historyBrowsing
	h.selectedButton = escButton
	h.deleteRecordID = ""
}

func (m *model) updateHistory(msg tea.Msg) tea.Cmd {
	h := &m.historyPage
	switch msg := msg.(type) {
	case historyDeletionResult:
		return m.applyHistoryDeletionResult(msg)
	case tea.WindowSizeMsg:
		columns, rows, width := historyTableData(h.records, msg.Width)
		h.table.SetWidth(width)
		h.table.SetRows(rows)
		h.table.SetColumns(columns)
	case tea.KeyPressMsg:
		if h.state == historyDeleting {
			return nil
		}
		switch msg.String() {
		case "q":
			return tea.Quit
		case "esc":
			if h.state == historyBrowsing {
				m.screen = dashboardScreen
			} else {
				h.showTable()
			}
			return nil
		}

		switch h.state {
		case historyBrowsing:
			return h.updateTable(msg, m.sessionStore)
		case historyConfirmingDelete:
			return h.updateDeleteConfirmation(msg, m.sessionStore)
		case historyDeleteFailed:
			return nil
		}
	}
	return nil
}

func (h *historyPage) updateTable(key tea.KeyPressMsg, store *session.Store) tea.Cmd {
	switch key.String() {
	case "b":
		return h.startBackup(store)
	case "d":
		row := h.table.SelectedRow()
		if h.backupStatus == backupPending || row == nil {
			return nil
		}
		h.deleteRecordID = row[recordIDIndex]
		h.selectedButton = escButton
		h.state = historyConfirmingDelete
		return nil
	}

	var cmd tea.Cmd
	h.table, cmd = h.table.Update(key)
	return cmd
}

func (h *historyPage) updateDeleteConfirmation(key tea.KeyPressMsg, store *session.Store) tea.Cmd {
	switch key.String() {
	case "right", "left":
		if h.selectedButton == escButton {
			h.selectedButton = deleteButton
		} else {
			h.selectedButton = escButton
		}
	case "enter":
		if h.selectedButton == escButton {
			h.showTable()
			return nil
		}

		h.state = historyDeleting
		recordID := h.deleteRecordID
		return func() tea.Msg {
			return historyDeletionResult{recordID: recordID, err: store.Delete(recordID)}
		}
	}
	return nil
}

func (m *model) applyHistoryDeletionResult(result historyDeletionResult) tea.Cmd {
	h := &m.historyPage
	if h.state != historyDeleting || result.recordID != h.deleteRecordID {
		return nil
	}
	if result.err != nil {
		slog.Error("delete history record", "error", result.err, "record ID", result.recordID)
		h.state = historyDeleteFailed
		return nil
	}

	h.showTable()
	m.successMessage = "Session deleted"
	m.screen = dashboardScreen
	return tea.Batch(loadSessions(), clearSuccessMessageAfterDelay())
}
