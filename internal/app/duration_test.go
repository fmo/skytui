package app

import (
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/progress"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

func TestTopContentFormatsDurations(t *testing.T) {
	content := topContent(
		25*time.Minute,
		time.Minute+5*time.Second,
		progress.New(progress.WithDefaultBlend()),
		timer.Focus,
	) + "\n" + statsContent(session.Totals{
		Today:    4*time.Hour + 10*time.Minute,
		ThisWeek: time.Minute + 5*time.Second,
		AllTime:  time.Hour + 2*time.Minute + 3*time.Second,
	})

	want := []string{
		"Focus Session",
		"23m 55s / 25m",
		"Remaining     : 1m 05s",
		"Today's       : 4h 10m",
		"This week     : 1m 05s",
		"This month    : 0s",
		"Total         : 1h 02m 03s",
	}
	for _, value := range want {
		if !strings.Contains(content, value) {
			t.Errorf("top content does not contain %q", value)
		}
	}
}
