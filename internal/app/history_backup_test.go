package app

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/session"
)

func TestManualBackupSuccess(t *testing.T) {
	// Keep the displayed backup path short enough to fit on one line.
	t.Chdir(t.TempDir())
	store := session.NewStore("sessions.csv")
	if err := store.Append(time.Now(), 25*time.Minute, "project-1"); err != nil {
		t.Fatalf("save session: %v", err)
	}
	records, err := store.Load()
	if err != nil {
		t.Fatalf("load sessions: %v", err)
	}
	m := model{
		screen:       historyScreen,
		width:        80,
		sessionStore: store,
		sessions:     records,
		historyPage:  newHistoryPage(records, 80, historyBackup{}),
	}
	if !strings.Contains(m.View().Content, "[b] Backup") {
		t.Fatal("History should show the backup shortcut")
	}

	updated, backup := m.Update(tea.KeyPressMsg{Code: 'b'})
	if backup == nil || !strings.Contains(updated.View().Content, "Backing up history...") {
		t.Fatal("pressing b should start a backup and show progress")
	}

	updated, _ = updated.Update(backup())
	got := updated.(model)
	path := got.historyPage.backupPath
	if got.historyPage.backupStatus != backupSucceeded || path == "" {
		t.Fatalf("expected a saved backup, got error %v", got.historyPage.backupError)
	}
	content := got.View().Content
	if !strings.Contains(content, "Backup saved:") || !strings.Contains(content, path) {
		t.Errorf("History should display the saved backup path %q", path)
	}
}

func TestManualBackupFailure(t *testing.T) {
	pending := historyBackup{backupStatus: backupPending}
	m := model{
		screen:       historyScreen,
		width:        80,
		sessionStore: session.NewStore(filepath.Join(t.TempDir(), "sessions.csv")),
		historyPage:  newHistoryPage(nil, 80, pending),
	}

	updated, _ := m.Update(historyBackupResultMsg{err: errors.New("disk full")})
	if !strings.Contains(updated.View().Content, "Backup failed: disk full") {
		t.Fatal("History should explain why the backup failed")
	}

	updated, retry := updated.Update(tea.KeyPressMsg{Code: 'b'})
	if retry == nil || updated.(model).historyPage.backupStatus != backupPending {
		t.Error("pressing b after a failure should start a new backup")
	}
}

func TestManualBackupEmptyHistory(t *testing.T) {
	m := model{
		screen:       historyScreen,
		width:        80,
		sessionStore: session.NewStore(filepath.Join(t.TempDir(), "sessions.csv")),
		historyPage:  newHistoryPage(nil, 80, historyBackup{}),
	}

	updated, backup := m.Update(tea.KeyPressMsg{Code: 'b'})
	if backup == nil {
		t.Fatal("pressing b should request a backup")
	}

	updated, _ = updated.Update(backup())
	if !strings.Contains(updated.View().Content, "No history to back up") {
		t.Error("History should explain that there are no saved sessions")
	}
}

func TestManualBackupBlocksConflictingActions(t *testing.T) {
	records := []session.Record{{ProjectID: "project-1", Duration: 25 * time.Minute}}
	pending := historyBackup{backupStatus: backupPending}
	m := model{
		screen:      historyScreen,
		sessions:    records,
		historyPage: newHistoryPage(records, 80, pending),
	}

	for _, key := range []rune{'b', 'd'} {
		updated, cmd := m.Update(tea.KeyPressMsg{Code: key})
		page := updated.(model).historyPage
		if cmd != nil || page.state != historyBrowsing || page.backupStatus != backupPending {
			t.Errorf("pressing %q should leave the pending backup and table unchanged", key)
		}
	}
}
