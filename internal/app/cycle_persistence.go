package app

import (
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/storage"
)

type cyclePersistence struct {
	ready             bool
	saving            bool
	savedState        storage.TimerState
	session           storage.SessionSnapshot
	pendingCompletion storage.SessionSnapshot
	quitAfterSave     bool
	err               error
}

type cycleLoadedMsg struct {
	state storage.TimerState
	now   time.Time
	err   error
}

type cycleSavedMsg struct {
	state           storage.TimerState
	savedCompletion bool
	err             error
}

func loadCycleProgress(store *storage.TimerStateStore) tea.Cmd {
	if store == nil {
		return nil
	}
	return func() tea.Msg {
		now := time.Now()
		state, err := store.LoadForStartup(now)
		return cycleLoadedMsg{state: state, now: now, err: err}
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
	m.cyclePersistence.session = msg.state.Session
	m.cyclePersistence.ready = true
	return m.restoreSession(msg.state.Session, msg.now)
}

func (m *model) saveTimerState() tea.Cmd {
	state := &m.cyclePersistence
	store := m.timerStateStore
	snapshot := storage.TimerState{
		CompletedPomodoros: m.completedPomodoros,
		Session:            state.session,
	}
	completed := state.pendingCompletion
	previous := state.savedState
	if store == nil || !state.ready || state.saving {
		return nil
	}
	if completed.Duration == 0 && snapshot == state.savedState {
		return nil
	}

	state.saving = true
	return func() tea.Msg {
		if completed.Duration > 0 {
			return cycleSavedMsg{state: snapshot, savedCompletion: true, err: store.SaveCompletedFocus(previous, snapshot, completed)}
		}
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
		if msg.savedCompletion {
			state.pendingCompletion = storage.SessionSnapshot{}
		}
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
