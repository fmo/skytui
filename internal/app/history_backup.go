package app

import (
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

type historyBackupResult struct {
	path string
	err  error
}

func backupHistory(store *session.Store) tea.Cmd {
	return func() tea.Msg {
		path, err := store.Backup()
		return historyBackupResult{path: path, err: err}
	}
}

func (m *model) applyHistoryBackupResult(result historyBackupResult) {
	m.backupPath = ""
	m.backupError = result.err
	switch {
	case result.err != nil:
		m.backupStatus = backupFailed
	case result.path != "":
		m.backupStatus = backupSucceeded
		m.backupPath = result.path
	default:
		m.backupStatus = backupEmpty
	}
}
