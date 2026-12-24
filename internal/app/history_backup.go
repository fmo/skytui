package app

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/session"
)

type backupStatus int

const (
	backupIdle backupStatus = iota
	backupPending
	backupSucceeded
	backupFailed
	backupEmpty
)

type historyBackup struct {
	backupStatus backupStatus
	backupPath   string
	backupError  error
}

type historyBackupResultMsg struct {
	path string
	err  error
}

func (h *historyPage) startBackup(store *session.Store) tea.Cmd {
	if h.state != historyBrowsing || h.backupStatus == backupPending {
		return nil
	}
	h.backupStatus = backupPending
	h.backupPath = ""
	h.backupError = nil

	return func() tea.Msg {
		path, err := store.Backup()
		return historyBackupResultMsg{path: path, err: err}
	}
}

func (h *historyPage) applyHistoryBackupResult(result historyBackupResultMsg) {
	h.backupPath = ""
	h.backupError = result.err
	switch {
	case result.err != nil:
		h.backupStatus = backupFailed
	case result.path != "":
		h.backupStatus = backupSucceeded
		h.backupPath = result.path
	default:
		h.backupStatus = backupEmpty
	}
}

func (h historyPage) manualBackupMessage() string {
	switch h.backupStatus {
	case backupPending:
		return "Backing up history..."
	case backupSucceeded:
		return "Backup saved:\n" + h.backupPath
	case backupFailed:
		return fmt.Sprintf("Backup failed: %v", h.backupError)
	case backupEmpty:
		return "No history to back up"
	default:
		return ""
	}
}
