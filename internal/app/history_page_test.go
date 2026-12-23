package app

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/session"
)

func TestHistoryTableResize(t *testing.T) {
	records := []session.Record{
		{RecordID: uuid.New(), Duration: 25 * time.Minute},
		{RecordID: uuid.New(), Duration: 10 * time.Minute},
	}
	m := model{screen: dashboardScreen, sessions: records, width: 80}
	updated, _ := m.Update(tea.KeyPressMsg{Code: 'h'})
	updated, _ = updated.Update(tea.KeyPressMsg{Code: tea.KeyDown})

	for _, tt := range []struct {
		terminalWidth int
		tableWidth    int
	}{
		{40, 37},
		{50, 42},
		{80, 53},
		{40, 37},
	} {
		updated, _ = updated.Update(tea.WindowSizeMsg{Width: tt.terminalWidth})
		table := updated.(model).historyPage.table
		if width := lipgloss.Width(table.View()); width != tt.tableWidth {
			t.Errorf("terminal width %d: got table width %d, want %d", tt.terminalWidth, width, tt.tableWidth)
		}
		rows := table.Rows()
		if len(rows) != len(records) {
			t.Fatalf("terminal width %d: got %d rows, want %d", tt.terminalWidth, len(rows), len(records))
		}
		for i, row := range rows {
			want := records[len(records)-1-i].RecordID.String()
			if len(row) != 3 || row[recordIDIndex] != want {
				t.Errorf("terminal width %d: row %d should show session %s, got %v", tt.terminalWidth, i, want, row)
			}
		}
		if table.Cursor() != 1 {
			t.Errorf("terminal width %d: resize lost the selected row", tt.terminalWidth)
		}
	}
}

func TestDeleteSession(t *testing.T) {
	m := startTestDeletion(t)
	wantRemaining := m.sessions[1].RecordID

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	updated, deleteCmd := updated.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if deleteCmd == nil {
		t.Fatal("confirming deletion should start a command")
	}

	updated, batch := updated.Update(deleteCmd())
	for _, msg := range runTestCommands(batch) {
		if _, ok := msg.(loadSessionsMsg); ok {
			updated, _ = updated.Update(msg)
		}
	}
	got := updated.(model)
	if got.screen != dashboardScreen || got.successMessage == "" {
		t.Fatal("successful deletion should return to the dashboard with confirmation")
	}
	if len(got.sessions) != 1 || got.sessions[0].RecordID != wantRemaining {
		t.Fatalf("dashboard should show only the unselected session, got %v", got.sessions)
	}
}

func TestDeleteSessionFailure(t *testing.T) {
	m := startTestDeletion(t)
	// The selected session disappears before the user confirms.
	if err := m.sessionStore.Delete(m.historyPage.deleteRecordID); err != nil {
		t.Fatalf("remove selected session: %v", err)
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	updated, deleteCmd := updated.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if deleteCmd == nil {
		t.Fatal("confirming deletion should start a command")
	}

	updated, _ = updated.Update(deleteCmd())
	got := updated.(model)
	if got.screen != historyScreen || got.historyPage.state != historyDeleteFailed || got.successMessage != "" {
		t.Fatal("failed deletion should leave History open without a success message")
	}
	if !strings.Contains(got.View().Content, "Could not delete session") {
		t.Error("History should display the deletion error")
	}
}

func TestCancelSessionDeletion(t *testing.T) {
	m := startTestDeletion(t)
	if m.historyPage.selectedButton != escButton {
		t.Fatal("Cancel should be selected by default")
	}
	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	got := updated.(model)
	if cmd != nil || got.screen != historyScreen || got.historyPage.state != historyBrowsing {
		t.Fatal("Esc should return to the history table without starting a command")
	}
	records, err := m.sessionStore.Load()
	if err != nil {
		t.Fatalf("load sessions after cancellation: %v", err)
	}
	if !slices.Equal(records, m.sessions) {
		t.Error("cancelling deletion changed the saved sessions")
	}
}

func startTestDeletion(t *testing.T) model {
	t.Helper()
	store := session.NewStore(filepath.Join(t.TempDir(), "sessions.csv"))
	now := time.Now()
	for _, at := range []time.Time{now.Add(-time.Hour), now} {
		if err := store.Append(at, 25*time.Minute, "project-1"); err != nil {
			t.Fatalf("save session: %v", err)
		}
	}
	records, err := store.Load()
	if err != nil {
		t.Fatalf("load sessions: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("got %d saved sessions, want 2", len(records))
	}

	m := model{screen: dashboardScreen, sessionStore: store, sessions: records, width: 80}
	updated, _ := m.Update(tea.KeyPressMsg{Code: 'h'})
	updated, _ = updated.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	updated, _ = updated.Update(tea.KeyPressMsg{Code: 'd'})
	got := updated.(model)
	if got.historyPage.state != historyConfirmingDelete || got.historyPage.deleteRecordID != records[0].RecordID.String() {
		t.Fatal("pressing d should open confirmation for the selected session")
	}
	return got
}
