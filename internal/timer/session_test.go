package timer

import (
	"testing"
	"time"
)

func TestNextStartsBreakAfterFocusCompletes(t *testing.T) {
	const focusDuration = 22 * time.Minute
	const breakDuration = 10 * time.Second
	start := time.Unix(0, 0)
	focus := New(Focus, focusDuration, start)

	if next := focus.Next(focusDuration, breakDuration, start); next != nil {
		t.Fatal("Next started a session while focus was still running")
	}

	end := start.Add(focusDuration)
	focus.Tick(end)
	next := focus.Next(focusDuration, breakDuration, end)
	if next == nil {
		t.Fatal("Next did not start a session after focus completed")
	}
	if kind := next.Kind(); kind != ShortBreak {
		t.Fatalf("next session kind = %v, want %v", kind, ShortBreak)
	}

	next.Tick(end.Add(8 * time.Second))
	if remaining := next.Remaining(); remaining != 2*time.Second {
		t.Errorf("break remaining after 8s = %v, want 2s", remaining)
	}
}
