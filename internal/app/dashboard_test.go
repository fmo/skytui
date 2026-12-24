package app

import (
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

func TestDashboardShowsRecentSessionAndTotal(t *testing.T) {
	const focusTime = 22 * time.Minute
	m := New(nil, 25*time.Minute, 5*time.Minute, false, nil)
	m.sessions = []session.Record{
		{CompletedAt: time.Date(2026, time.August, 19, 12, 0, 0, 0, time.UTC), Duration: focusTime},
	}
	m.totals = session.Totals{AllTime: focusTime}

	content := m.View().Content
	for _, want := range []string{"Wed Aug 19  22m", "Total         : 22m"} {
		if !strings.Contains(content, want) {
			t.Errorf("dashboard does not show %q", want)
		}
	}
}

func TestDashboardSpacePausesAndResumesTimer(t *testing.T) {
	m := New(nil, 10*time.Minute, 5*time.Minute, false, nil)
	space := tea.KeyPressMsg{Code: tea.KeySpace}

	updated, _ := m.Update(space)
	paused := updated.(model)
	if status := paused.session.Status(); status != timer.Paused {
		t.Fatalf("after first Space, session status = %v, want %v", status, timer.Paused)
	}

	updated, _ = paused.Update(space)
	resumed := updated.(model)
	if status := resumed.session.Status(); status != timer.Running {
		t.Errorf("after second Space, session status = %v, want %v", status, timer.Running)
	}
}

func TestDashboardNStartsNextSession(t *testing.T) {
	const focusDuration = 25 * time.Minute
	m := New(nil, focusDuration, 5*time.Minute, false, nil)
	m.session.Tick(time.Now().Add(focusDuration))

	updated, cmd := m.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
	next := updated.(model).session

	if next == nil || next.Kind() != timer.ShortBreak || next.Status() != timer.Running {
		t.Errorf("pressing n should start a running short break, got %+v", next)
	}
	if cmd == nil {
		t.Error("pressing n should return a command to continue ticking")
	}
}

func TestDashboardFitsTerminalAfterResize(t *testing.T) {
	m := New(nil, 25*time.Minute, 5*time.Minute, false, nil)
	sizes := []tea.WindowSizeMsg{
		{Width: 80, Height: 24},
		{Width: 40, Height: 24},
	}

	for _, size := range sizes {
		updated, _ := m.Update(size)
		m = updated.(model)
		content := m.View().Content

		width, height := lipgloss.Size(content)
		if width > size.Width || height > size.Height {
			t.Errorf("dashboard is %dx%d, want it to fit within %dx%d", width, height, size.Width, size.Height)
		}
	}
}

func TestTimerContentShowsElapsedAndRemainingTime(t *testing.T) {
	content := timerContent(25*time.Minute, 18*time.Minute, progress.New(), timer.Focus)
	text := strings.Join(strings.Fields(content), " ")

	for _, want := range []string{"Focus Session : 7m / 25m", "Remaining : 18m"} {
		if !strings.Contains(text, want) {
			t.Errorf("timer does not show %q", want)
		}
	}
}
