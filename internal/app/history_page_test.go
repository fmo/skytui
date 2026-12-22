package app

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

func TestHistoryTableNarrowWidth(t *testing.T) {
	projectStore := project.NewStore(filepath.Join(t.TempDir(), "projects.csv"))

	project, err := projectStore.Create("project1")
	if err != nil {
		t.Errorf("cant create the project: %v", err)
	}

	store := session.NewStore(filepath.Join(t.TempDir(), "records.csv"))
	store.Append(time.Now(), time.Minute, project.ID)

	records, err := store.Load()
	if err != nil {
		t.Errorf("cant load records: %v", err)
	}

	m := model{
		sessions: records,
		width:    40,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'h'})

	got := updated.(model)

	table := got.historyPage.table

	if lipgloss.Width(table.View()) != 37 || lipgloss.Width(got.View().Content) != 40 {
		t.Errorf("table width is not matching, table: %d, whole: %d", lipgloss.Width(table.View()), lipgloss.Width(got.View().Content))
	}
}

func TestHistoryTableWideWith(t *testing.T) {
	projectStore := project.NewStore(filepath.Join(t.TempDir(), "projects.csv"))

	project, err := projectStore.Create("project1")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	store := session.NewStore(filepath.Join(t.TempDir(), "records.csv"))
	err = store.Append(time.Now(), time.Minute, project.ID)
	if err != nil {
		t.Errorf("cant append the record: %v", err)
	}

	records, err := store.Load()
	if err != nil {
		t.Errorf("cant get records")
	}

	m := model{
		sessions: records,
		width:    60,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'h'})

	got := updated.(model)

	slog.Info("sizes", "content", lipgloss.Width(got.View().Content), "table", lipgloss.Width(got.historyPage.table.View()))

	if lipgloss.Width(got.View().Content)-lipgloss.Width(got.historyPage.table.View()) != 7 {
		t.Errorf("difference should be 3")
	}

}

func TestHistoryPageEscReturnsDashboard(t *testing.T) {
	m := model{
		screen: dashboardScreen,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'h'})

	got := updated.(model)

	if got.screen != historyScreen {
		t.Errorf("history screen should be opened")
	}

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEsc})

	got = updated.(model)

	if got.screen != dashboardScreen {
		t.Errorf("it should be back to dashboardScreen")
	}
}

func TestShouldBackToHistoryTable(t *testing.T) {
	projectStore := project.NewStore(filepath.Join(t.TempDir(), "projects.csv"))

	project, err := projectStore.Create("project1")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	store := session.NewStore(filepath.Join(t.TempDir(), "records.csv"))
	err = store.Append(time.Now(), time.Minute, project.ID)
	if err != nil {
		t.Errorf("cant append the record: %v", err)
	}

	records, err := store.Load()
	if err != nil {
		t.Errorf("cant get records")
	}

	m := model{
		screen:   dashboardScreen,
		sessions: records,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'h'})
	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: 'd'})
	got = updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	got = updated.(model)

	if got.screen != historyScreen || got.historyPage.state != historyBrowsing {
		t.Errorf("escape did not work properly")
	}

}

func TestResizeTable(t *testing.T) {
	records := []session.Record{
		{ProjectID: "first", Duration: 25 * time.Minute},
		{ProjectID: "second", Duration: 10 * time.Minute},
	}
	m := model{sessions: records, screen: historyScreen, historyPage: newHistoryPage(records, 80, historyBackup{})}
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})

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
		page := updated.(model).historyPage
		fresh := newHistoryPage(records, tt.terminalWidth, historyBackup{})
		fresh.table.SetCursor(1)

		if width := lipgloss.Width(page.table.View()); width != tt.tableWidth {
			t.Errorf("terminal width %d: got table width %d, want %d", tt.terminalWidth, width, tt.tableWidth)
		}
		if page.table.View() != fresh.table.View() {
			t.Errorf("terminal width %d: resized table differs from a freshly opened table", tt.terminalWidth)
		}
		row := page.table.SelectedRow()
		if row[projectIDIndex] != "first" || row[durationIndex] != "25m" {
			t.Errorf("terminal width %d: expected first project and 25m, got %v", tt.terminalWidth, row)
		}
	}
}

func TestResizeRows(t *testing.T) {
	var sessions []session.Record

	dir := t.TempDir()

	now := time.Now()

	rows := now.Format(time.RFC3339Nano) + ",22m10s,project-1\n"
	rows += now.Add(-5*time.Minute).Format(time.RFC3339Nano) + ",10m0s,project-1\n"

	if err := os.WriteFile(filepath.Join(dir, "sessions.csv"), []byte(rows), 0o600); err != nil {
		t.Errorf("cant write to file: %v", err)
	}

	store := session.NewStore(filepath.Join(dir, "sessions.csv"))
	sessions, err := store.Load()
	if err != nil {
		t.Errorf("cant load sessions: %v", err)
	}

	m := model{
		width:    30,
		sessions: sessions,
		screen:   dashboardScreen,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'h'})
	got := updated.(model)

	updated, _ = got.Update(tea.WindowSizeMsg{Width: 50})
	got = updated.(model)

	tableRows := got.historyPage.table.Rows()
	if len(tableRows) != len(sessions) {
		t.Fatalf("got %d rows after resize, want %d", len(tableRows), len(sessions))
	}
	for index, row := range tableRows {
		if len(row) != 4 {
			t.Fatalf("row %d has %d columns, want 4", index, len(row))
		}
		if row[recordIDIndex] != sessions[len(sessions)-1-index].RecordID.String() {
			t.Errorf("row %d is out of order after resize", index)
		}
	}
}

func TestDeletingEmptyTable(t *testing.T) {
	dir := t.TempDir()

	rows := ""

	if err := os.WriteFile(filepath.Join(dir, "sessions.csv"), []byte(rows), 0o600); err != nil {
		t.Errorf("cant create csv")
	}

	store := session.NewStore(filepath.Join(dir, "sessions.csv"))
	sessions, err := store.Load()
	if err != nil {
		t.Errorf("cant load csv: %v", err)
	}

	m := model{
		sessions: sessions,
		screen:   dashboardScreen,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'h'})
	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: 'd'})
	got = updated.(model)

	if !strings.Contains(got.View().Content, "Created At") {
		t.Error("cant get warning message")
	}
}

func TestDeleteFails(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "sessions.csv")

	rows := time.Now().Format(time.RFC3339Nano) + ",22m0s,project1\n"

	if err := os.WriteFile(file, []byte(rows), 0o600); err != nil {
		t.Errorf("cant write file: %v", err)
	}

	store := session.NewStore(file)
	sessions, err := store.Load()
	if err != nil {
		t.Errorf("cant load: %v", err)
	}

	m := model{
		sessions:     sessions,
		screen:       dashboardScreen,
		sessionStore: store,
		session:      timer.New(timer.Focus, time.Minute, time.Now()),
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'h'})
	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: 'd'})
	got = updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	got = updated.(model)

	if err := store.Delete(got.historyPage.deleteRecordID); err != nil {
		t.Errorf("cant delete the record: %v", err)
	}

	updated, cmd := got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("confirming deletion should start a command")
	}
	updated, _ = updated.Update(cmd())
	got = updated.(model)
	if got.screen != historyScreen || got.successMessage != "" || got.historyPage.state != historyDeleteFailed {
		t.Fatal("failed deletion should show the failure state in History")
	}
	if !strings.Contains(got.View().Content, "Could not delete session") {
		t.Fatal("failed deletion should display an error")
	}
	for _, key := range []rune{tea.KeyEnter, tea.KeyRight, 'd', 'b'} {
		updated, cmd = got.Update(tea.KeyPressMsg{Code: key})
		got = updated.(model)
		if cmd != nil || got.historyPage.state != historyDeleteFailed {
			t.Fatalf("key %q triggered an action on the error screen", key)
		}
	}

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	got = updated.(model)
	if got.screen != historyScreen || got.historyPage.state != historyBrowsing {
		t.Fatal("Esc should dismiss the error and return to the table")
	}
	updated, _ = got.Update(tea.KeyPressMsg{Code: 'd'})
	got = updated.(model)
	if got.historyPage.state != historyConfirmingDelete || got.historyPage.selectedButton != escButton {
		t.Fatal("retry should require a fresh confirmation with Cancel selected")
	}
	updated, cmd = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd != nil || updated.(model).historyPage.state != historyBrowsing {
		t.Fatal("Enter on Cancel should return to the table without deleting")
	}
}

func TestHistoryDeletionKeepsSelectionAndBlocksDuplicateInput(t *testing.T) {
	dir := t.TempDir()
	sesssionsFile := filepath.Join(dir, "sessions.csv")

	rows := time.Now().Format(time.RFC3339Nano) + ",22m0s,project-1\n"
	rows += time.Now().Add(-10*time.Hour).Format(time.RFC3339Nano) + ",30m0s,project-1\n"

	if err := os.WriteFile(sesssionsFile, []byte(rows), 0o600); err != nil {
		t.Errorf("cant create session file: %v", err)
	}

	store := session.NewStore(sesssionsFile)
	sessions, err := store.Load()
	if err != nil {
		t.Errorf("cant load sessions: %v", err)
	}

	m := model{
		screen:       dashboardScreen,
		sessionStore: store,
		sessions:     sessions,
		session:      timer.New(timer.Focus, time.Minute, time.Now()),
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'h'})
	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: 'd'})
	got = updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	got = updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	got = updated.(model)

	updated, deleteCmd := got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got = updated.(model)
	if deleteCmd == nil || got.historyPage.state != historyDeleting {
		t.Fatal("confirming deletion should enter the deleting state")
	}
	if !strings.Contains(got.View().Content, "Deleting session") {
		t.Fatal("pending deletion should display progress")
	}
	if records, err := store.Load(); err != nil || len(records) != 2 {
		t.Fatalf("history changed before the deletion command ran: %v, %v", records, err)
	}
	for _, key := range []rune{tea.KeyEnter, tea.KeyEsc, tea.KeyDown, 'd', 'b'} {
		updated, cmd := got.Update(tea.KeyPressMsg{Code: key})
		got = updated.(model)
		if cmd != nil || got.screen != historyScreen || got.historyPage.state != historyDeleting {
			t.Fatalf("key %q interrupted or repeated a pending deletion", key)
		}
	}
	updated, _ = got.Update(deleteCmd())
	if updated.(model).screen != dashboardScreen {
		t.Fatal("the pending deletion should finish on the dashboard")
	}

	deletedSessions, err := store.Load()
	if err != nil {
		t.Fatalf("load remaining sessions: %v", err)
	}

	if len(deletedSessions) != 1 || deletedSessions[0].RecordID != sessions[0].RecordID {
		t.Errorf("remaining sessions = %v, want only %v", deletedSessions, sessions[0])
	}
}

func TestDeletedSessionNoLongerListed(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "sessions.csv")

	rows := time.Now().Add(-5*time.Hour).Format(time.RFC3339Nano) + ",22m0s,project1"

	if err := os.WriteFile(file, []byte(rows), 0o600); err != nil {
		t.Errorf("cant write the file: %v", err)
	}

	store := session.NewStore(file)

	sessions, err := store.Load()
	if err != nil {
		t.Errorf("cant load sessions: %v", err)
	}

	m := model{
		sessionStore: store,
		session:      timer.New(timer.Focus, time.Minute, time.Now().Add(-10*time.Second)),
		sessions:     sessions,
	}

	updated, _ := m.Update(tickType{})
	got := updated.(model)

	updated, _ = m.Update(tea.KeyPressMsg{Code: 'h'})
	got = updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: 'd'})
	got = updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	got = updated.(model)

	updated, deleteRecordCmd := got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got = updated.(model)
	deleteRecordMsg := deleteRecordCmd()

	updated, batchCmds := got.Update(deleteRecordMsg)
	got = updated.(model)

	if got.screen != dashboardScreen || got.successMessage == "" || batchCmds == nil {
		t.Fatal("successful deletion should return to the dashboard and request a refresh")
	}
	batchMsgs := runTestCommands(batchCmds)

	updated, _ = got.Update(batchMsgs[0])
	got = updated.(model)

	if strings.Contains(got.View().Content, "22m") {
		t.Errorf("content should not have the record")
	}
}

func TestEnterWorksFine(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "sessions.csv")
	now := time.Now()

	rows := now.Add(-1*time.Hour).Format(time.RFC3339Nano) + ",22m0s,project-1\n"
	rows += now.Add(-3*time.Hour).Format(time.RFC3339Nano) + ",23m10s,project-1\n"

	if err := os.WriteFile(file, []byte(rows), 0o600); err != nil {
		t.Errorf("cant write file: %v", err)
	}

	store := session.NewStore(file)
	sessions, err := store.Load()
	if err != nil {
		t.Errorf("cant load sessions: %v", err)
	}

	m := model{
		screen:       dashboardScreen,
		sessions:     sessions,
		sessionStore: store,
		session:      timer.New(timer.Focus, time.Hour, time.Now()),
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'h'})
	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	got = updated.(model)

	updated, deleteCmd := got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got = updated.(model)

	if deleteCmd != nil {
		t.Error("key enter should return nil")
	}
}
