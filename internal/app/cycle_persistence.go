package app

import (
	"log/slog"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/storage"
)

type cyclePersistence struct {
	ready         bool
	saving        bool
	savedCount    int
	quitAfterSave bool
	err           error
}

type cycleLoadedMsg struct {
	count int
	err   error
}

type cycleSavedMsg struct {
	count int
	err   error
}

func loadCycleProgress(store *storage.TimerStateStore) tea.Cmd {
	if store == nil {
		return nil
	}
	return func() tea.Msg {
		count, err := store.LoadCompletedPomodoros()
		return cycleLoadedMsg{count: count, err: err}
	}
}

func (m *model) applyCycleLoaded(msg cycleLoadedMsg) {
	m.cyclePersistence.err = msg.err
	if msg.err != nil {
		slog.Error("load cycle progress", "err", msg.err)
		return
	}
	m.completedPomodoros = msg.count
	m.cyclePersistence.savedCount = msg.count
	m.cyclePersistence.ready = true
}

func (m *model) saveCycleProgress() tea.Cmd {
	state := &m.cyclePersistence
	store, count := m.timerStateStore, m.completedPomodoros
	if store == nil || !state.ready || state.saving || count == state.savedCount {
		return nil
	}

	state.saving = true
	return func() tea.Msg {
		return cycleSavedMsg{count: count, err: store.SaveCompletedPomodoros(count)}
	}
}

func (m *model) applyCycleSaved(msg cycleSavedMsg) tea.Cmd {
	state := &m.cyclePersistence
	state.saving = false
	state.err = msg.err
	if msg.err != nil {
		slog.Error("save cycle progress", "err", msg.err)
	} else {
		state.savedCount = msg.count
		// The count can change while a write is in progress.
		if cmd := m.saveCycleProgress(); cmd != nil {
			return cmd
		}
	}
	if state.quitAfterSave {
		return tea.Quit
	}
	return nil
}

func (m *model) quitAfterSavingCycle() tea.Cmd {
	cmd := m.saveCycleProgress()
	if !m.cyclePersistence.saving {
		return tea.Quit
	}
	m.cyclePersistence.quitAfterSave = true
	return cmd
}
