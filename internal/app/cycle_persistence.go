package app

import (
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/storage"
)

type cyclePersistence struct {
	ready         bool
	saving        bool
	savedState    storage.TimerState
	pausedFocus   storage.PausedFocus
	quitAfterSave bool
	err           error
}

type cycleLoadedMsg struct {
	state storage.TimerState
	err   error
}

type cycleSavedMsg struct {
	state storage.TimerState
	err   error
}

func loadCycleProgress(store *storage.TimerStateStore) tea.Cmd {
	if store == nil {
		return nil
	}
	return func() tea.Msg {
		state, err := store.Load()
		return cycleLoadedMsg{state: state, err: err}
	}
}

func (m *model) applyCycleLoaded(msg cycleLoadedMsg) tea.Cmd {
	m.cyclePersistence.err = msg.err
	if msg.err != nil {
		slog.Error("load timer state", "err", msg.err)
		return nil
	}
	m.completedPomodoros = msg.state.CompletedPomodoros
	m.cyclePersistence.savedState = msg.state
	m.cyclePersistence.pausedFocus = msg.state.PausedFocus
	m.cyclePersistence.ready = true
	return m.restorePausedFocus(msg.state.PausedFocus, time.Now())
}

func (m *model) saveTimerState() tea.Cmd {
	state := &m.cyclePersistence
	store := m.timerStateStore
	snapshot := storage.TimerState{
		CompletedPomodoros: m.completedPomodoros,
		PausedFocus:        state.pausedFocus,
	}
	if store == nil || !state.ready || state.saving || snapshot == state.savedState {
		return nil
	}

	state.saving = true
	return func() tea.Msg {
		return cycleSavedMsg{state: snapshot, err: store.Save(snapshot)}
	}
}

func (m *model) applyCycleSaved(msg cycleSavedMsg) tea.Cmd {
	state := &m.cyclePersistence
	state.saving = false
	state.err = msg.err
	if msg.err != nil {
		slog.Error("save timer state", "err", msg.err)
	} else {
		state.savedState = msg.state
		// A new snapshot can be waiting while a write is in progress.
		if cmd := m.saveTimerState(); cmd != nil {
			return cmd
		}
	}
	if state.quitAfterSave {
		return tea.Quit
	}
	return nil
}

func (m *model) quitAfterSavingTimerState() tea.Cmd {
	cmd := m.saveTimerState()
	if !m.cyclePersistence.saving {
		return tea.Quit
	}
	m.cyclePersistence.quitAfterSave = true
	return cmd
}
