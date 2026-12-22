package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

func TestManualBackupStartsAsCommand(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "sessions.csv")
	const original = "2026-11-12T10:00:00Z,25m0s,project-1,550e8400-e29b-41d4-a716-446655440000\n"
	if err := os.WriteFile(sourcePath, []byte(original), 0o600); err != nil {
		t.Fatalf("write original history: %v", err)
	}
	store := session.NewStore(sourcePath)
	records, err := store.Load()
	if err != nil {
		t.Fatalf("load history: %v", err)
	}
	m := model{
		screen:       historyScreen,
		sessionStore: store,
		historyPage:  newHistoryPage(records, 80, historyBackup{}),
		sessions:     records,
		session:      timer.New(timer.Focus, 25*time.Minute, time.Now()),
		width:        80,
	}

	updated, cmd := m.Update(tea.KeyPressMsg{Code: 'b'})
	got := updated.(model)
	if got.historyPage.backupStatus != backupPending {
		t.Error("pressing b should mark the manual backup as pending")
	}
	if cmd == nil {
		t.Fatal("pressing b should return a command to perform the backup")
	}

	// Before executing cmd, Update itself must not create a backup.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("list history directory: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "sessions.csv" {
		t.Errorf("Update created files before the command ran: %v", entries)
	}
	contents, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatalf("read original history: %v", err)
	}
	if string(contents) != original {
		t.Errorf("Update changed original history: got %q, want %q", contents, original)
	}

	msg := cmd()
	result, ok := msg.(historyBackupResult)
	if !ok {
		t.Fatalf("command returned %T, want historyBackupResult", msg)
	}
	if result.err != nil {
		t.Fatalf("backup command failed: %v", result.err)
	}
	if result.path == "" || filepath.Clean(result.path) == sourcePath {
		t.Fatalf("backup result path = %q, want a separate backup file", result.path)
	}
	backup, err := os.ReadFile(result.path)
	if err != nil {
		t.Fatalf("read command-created backup: %v", err)
	}
	if string(backup) != original {
		t.Errorf("backup contents = %q, want %q", backup, original)
	}
}

func TestManualBackupResultHandledAfterLeavingHistory(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "sessions.csv")
	const original = "2026-11-12T10:00:00Z,25m0s,project-1,550e8400-e29b-41d4-a716-446655440000\n"
	if err := os.WriteFile(sourcePath, []byte(original), 0o600); err != nil {
		t.Fatalf("write original history: %v", err)
	}
	store := session.NewStore(sourcePath)
	records, err := store.Load()
	if err != nil {
		t.Fatalf("load history: %v", err)
	}
	m := model{
		screen:       historyScreen,
		sessionStore: store,
		historyPage:  newHistoryPage(records, 80, historyBackup{}),
		sessions:     records,
		session:      timer.New(timer.Focus, 25*time.Minute, time.Now()),
		width:        80,
	}

	updated, backupCmd := m.Update(tea.KeyPressMsg{Code: 'b'})
	got := updated.(model)
	if backupCmd == nil || got.historyPage.backupStatus != backupPending {
		t.Fatal("backup should be pending with a command to execute")
	}

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	got = updated.(model)
	if got.screen != dashboardScreen {
		t.Fatalf("Esc left screen = %v, want dashboard", got.screen)
	}
	if got.historyPage.backupStatus != backupPending {
		t.Fatal("leaving History should not clear the pending backup")
	}

	// Finish the command only after leaving History, making the order explicit.
	msg := backupCmd()
	result, ok := msg.(historyBackupResult)
	if !ok {
		t.Fatalf("command returned %T, want historyBackupResult", msg)
	}
	if result.err != nil || result.path == "" {
		t.Fatalf("backup command returned path %q and error %v, want success", result.path, result.err)
	}
	updated, _ = got.Update(result)
	got = updated.(model)

	if got.historyPage.backupStatus != backupSucceeded {
		t.Error("successful result should mark the backup as succeeded after leaving History")
	}
	if got.historyPage.backupPath != result.path {
		t.Errorf("saved backup path = %q, want %q", got.historyPage.backupPath, result.path)
	}
	if got.screen != dashboardScreen {
		t.Errorf("backup completion changed screen to %v, want dashboard", got.screen)
	}

	updated, _ = got.Update(tea.KeyPressMsg{Code: 'h'})
	got = updated.(model)
	if got.historyPage.backupStatus != backupSucceeded || got.historyPage.backupPath != result.path {
		t.Fatal("reopening History lost the completed backup")
	}
}

func TestManualBackupFailureClearsPending(t *testing.T) {
	failure := errors.New("backup write failed")
	m := model{
		screen:       historyScreen,
		sessionStore: session.NewStore(filepath.Join(t.TempDir(), "sessions.csv")),
		historyPage:  newHistoryPage(nil, 80, historyBackup{}),
		session:      timer.New(timer.Focus, 25*time.Minute, time.Now()),
	}
	m.historyPage.backupStatus = backupPending

	updated, cmd := m.Update(historyBackupResult{err: failure})
	got := updated.(model)
	if got.historyPage.backupStatus != backupFailed {
		t.Error("failed result should change backup status from pending to failed")
	}
	if !errors.Is(got.historyPage.backupError, failure) {
		t.Errorf("stored backup error = %v, want %v", got.historyPage.backupError, failure)
	}
	if got.historyPage.backupPath != "" {
		t.Errorf("backup path = %q, want empty after failure", got.historyPage.backupPath)
	}
	if got.screen != historyScreen {
		t.Errorf("failed result changed screen to %v, want History", got.screen)
	}
	if cmd != nil {
		t.Error("handling failure should not start another command")
	}

	updated, retryCmd := got.Update(tea.KeyPressMsg{Code: 'b'})
	got = updated.(model)
	if retryCmd == nil || got.historyPage.backupStatus != backupPending {
		t.Error("pressing b after failure should start a new pending backup")
	}
	if got.historyPage.backupError != nil {
		t.Errorf("retry should clear the previous backup error, got %v", got.historyPage.backupError)
	}
}

func TestManualBackupEmptyResultClearsPending(t *testing.T) {
	m := model{
		screen:       historyScreen,
		sessionStore: session.NewStore(filepath.Join(t.TempDir(), "sessions.csv")),
		historyPage:  newHistoryPage(nil, 80, historyBackup{}),
		session:      timer.New(timer.Focus, 25*time.Minute, time.Now()),
	}
	m.historyPage.backupStatus = backupPending

	updated, cmd := m.Update(historyBackupResult{})
	got := updated.(model)
	if got.historyPage.backupStatus != backupEmpty {
		t.Error("empty result should change backup status from pending to empty")
	}
	if got.historyPage.backupPath != "" || got.historyPage.backupError != nil {
		t.Errorf("empty result stored path %q and error %v, want neither", got.historyPage.backupPath, got.historyPage.backupError)
	}
	if got.screen != historyScreen {
		t.Errorf("empty result changed screen to %v, want History", got.screen)
	}
	if cmd != nil {
		t.Error("handling empty history should not start another command")
	}

	updated, retryCmd := got.Update(tea.KeyPressMsg{Code: 'b'})
	got = updated.(model)
	if retryCmd == nil || got.historyPage.backupStatus != backupPending {
		t.Error("pressing b after an empty result should start a new pending backup")
	}
}

func TestManualBackupPendingBlocksConflictingActions(t *testing.T) {
	tests := []struct {
		name string
		key  rune
	}{
		{name: "duplicate backup", key: 'b'},
		{name: "delete", key: 'd'},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			// A nonempty table ensures the deletion guard, not an empty selection,
			// prevents confirmation from opening.
			records := []session.Record{{CompletedAt: now, Duration: 25 * time.Minute, ProjectID: "project-1"}}
			m := model{
				screen:       historyScreen,
				sessionStore: session.NewStore(filepath.Join(t.TempDir(), "sessions.csv")),
				historyPage:  newHistoryPage(records, 80, historyBackup{}),
				sessions:     records,
				session:      timer.New(timer.Focus, time.Hour, now),
			}
			updated, _ := m.Update(tea.KeyPressMsg{Code: 'b'})
			updated, _ = updated.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
			updated, _ = updated.Update(tea.KeyPressMsg{Code: 'h'})
			updated, cmd := updated.Update(tea.KeyPressMsg{Code: tt.key})
			got := updated.(model)
			if cmd != nil {
				t.Error("conflicting input should not start another command while backup is pending")
			}
			if got.historyPage.backupStatus != backupPending {
				t.Error("conflicting input should preserve the pending backup")
			}
			if got.screen != historyScreen || got.historyPage.state != historyBrowsing {
				t.Error("conflicting input should leave the main History table open")
			}
		})
	}
}

func TestManualBackupPendingAllowsTimerTicks(t *testing.T) {
	now := time.Now()
	m := model{
		screen:      historyScreen,
		historyPage: newHistoryPage(nil, 80, historyBackup{}),
		session:     timer.New(timer.Focus, time.Hour, now.Add(-10*time.Minute)),
		progress:    progress.New(),
	}
	m.historyPage.backupStatus = backupPending
	remaining := m.session.Remaining()

	updated, cmd := m.Update(tickType{})
	got := updated.(model)
	if got.session.Remaining() >= remaining {
		t.Error("timer tick should advance the countdown while backup is pending")
	}
	if cmd == nil {
		t.Error("a running countdown should continue scheduling commands")
	}
	if got.historyPage.backupStatus != backupPending || got.screen != historyScreen {
		t.Error("timer tick should preserve the pending backup and current screen")
	}
}
