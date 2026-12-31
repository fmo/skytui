package timer

import (
	"testing"
	"time"
)

func TestShortBreakCountsDown(t *testing.T) {
	const breakDuration = 10 * time.Second
	start := time.Unix(0, 0)
	shortBreak := New(ShortBreak, breakDuration, start)

	shortBreak.Tick(start.Add(8 * time.Second))
	if remaining := shortBreak.Remaining(); remaining != 2*time.Second {
		t.Errorf("break remaining after 8s = %v, want 2s", remaining)
	}
}
