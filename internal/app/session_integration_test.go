package app

import (
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

func TestSessionCycle(t *testing.T) {
	store := session.NewStore(filepath.Join(t.TempDir(), "sessions.csv"))
	if err := store.Append(time.Now(), 25*time.Minute, "project-1"); err != nil {
		t.Fatalf("save previous session: %v", err)
	}

	synctest.Test(t, func(t *testing.T) {
		m := New(store, 2*time.Second, time.Second, false, nil)
		if m.screen != dashboardScreen || m.session.Kind() != timer.Focus || m.session.Status() != timer.Running {
			t.Fatal("the dashboard should open with a running focus session")
		}

		// Run the initial history load and first tick on the test clock.
		for _, msg := range runTestCommands(m.Init()) {
			updated, _ := m.Update(msg)
			m = updated.(model)
		}
		if m.totals.AllTime != 25*time.Minute || m.session.Remaining() != time.Second {
			t.Fatal("startup should load previous sessions and start the countdown")
		}

		time.Sleep(time.Second)
		updated, _ := m.Update(tickMsg{})
		updated, _ = updated.Update(tea.KeyPressMsg{Code: 'n'})
		if updated.(model).session.Kind() != timer.ShortBreak {
			t.Fatal("a completed focus session should advance to a break")
		}

		time.Sleep(time.Second)
		updated, _ = updated.Update(tickMsg{})
		updated, _ = updated.Update(tea.KeyPressMsg{Code: 'n'})
		if updated.(model).session.Kind() != timer.Focus {
			t.Fatal("a completed break should advance to focus")
		}
	})

	records, err := store.Load()
	if err != nil {
		t.Fatalf("load sessions: %v", err)
	}
	if len(records) != 2 || records[0].ProjectID != "project-1" || records[1].ProjectID != "Unassigned" {
		t.Fatalf("expected the original session and one new unassigned focus session, got %v", records)
	}
}
