package app

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

func TestSessionLabelsUseSummaryStyle(t *testing.T) {
	focus := topContent(25*time.Minute, 20*time.Minute, progress.New(), timer.Focus)
	shortBreak := topContent(5*time.Minute, 4*time.Minute, progress.New(), timer.ShortBreak)

	focusLabel := fmt.Sprintf("%-*s", summaryLabelWidth, "Focus Session")
	breakLabel := fmt.Sprintf("%-*s", summaryLabelWidth, "Short Break")
	if !strings.Contains(focus, focusLabel) {
		t.Fatal("focus view does not contain the focus label")
	}
	if !strings.Contains(shortBreak, breakLabel) {
		t.Fatal("break view does not contain the short-break label")
	}
}

func TestSessionAccentsUseDistinctColors(t *testing.T) {
	fr, fg, fb, fa := layout.SessionColor(timer.Focus).RGBA()
	br, bg, bb, ba := layout.SessionColor(timer.ShortBreak).RGBA()
	if fr == br && fg == bg && fb == bb && fa == ba {
		t.Fatal("focus and short-break colors must be distinct")
	}
}

func TestSessionProgressUsesItsAccentColor(t *testing.T) {
	m := New(&session.Store{}, 25*time.Minute, 5*time.Minute, true, &fakeNotifier{})
	fr, fg, fb, fa := m.progress.FullColor.RGBA()
	wantR, wantG, wantB, wantA := layout.SessionColor(timer.Focus).RGBA()
	if fr != wantR || fg != wantG || fb != wantB || fa != wantA {
		t.Fatal("focus progress does not use the focus color")
	}

	m.session = completedSession(timer.Focus, 25*time.Minute)
	m.startNextSession(time.Now())
	br, bg, bb, ba := m.progress.FullColor.RGBA()
	wantR, wantG, wantB, wantA = layout.SessionColor(timer.ShortBreak).RGBA()
	if br != wantR || bg != wantG || bb != wantB || ba != wantA {
		t.Fatal("short-break progress does not use the short-break color")
	}
}

func TestFooterControls(t *testing.T) {
	tests := []struct {
		name   string
		status timer.Status
		want   string
	}{
		{name: "running", status: timer.Running, want: "[q] Quit   [Space] Pause   [r] Reset   [s] Stats   [h] History"},
		{name: "paused", status: timer.Paused, want: "[q] Quit   [Space] Resume   [r] Reset   [s] Stats   [h] History"},
		{name: "completed", status: timer.Completed, want: "[q] Quit   [n] Next   [s] Stats   [d] Duration   [h] History"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := bottomContent(tt.status, 80); !strings.Contains(got, tt.want) {
				t.Fatalf("bottomContent(%v) does not contain %q", tt.status, tt.want)
			}
		})
	}
}

func TestCompletedFooterWrapsWithinNarrowWidth(t *testing.T) {
	content := bottomContent(timer.Completed, 48)

	if lipgloss.Height(content) < 2 {
		t.Fatalf("wrapping did not happen")
	}

	lines := strings.Split(content, "\n")

	for _, line := range lines {
		if lipgloss.Width(line) > 48 {
			t.Fatalf("wrapping did not work")
		}
	}

	if !strings.Contains(content, "[d] Duration") {
		t.Fatalf("duration is not there")
	}
}

func TestDashboardRendering(t *testing.T) {
	tests := []struct {
		name   string
		width  int
		height int
	}{
		{name: "standard", width: 80, height: 24},
		{name: "narrow", width: 48, height: 25},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Date(2026, time.August, 19, 12, 0, 0, 0, time.Local)
			m := model{
				session:  timer.New(timer.Focus, 25*time.Minute, now),
				progress: progress.New(progress.WithDefaultBlend()),
				totals: session.Totals{
					Today:     90 * time.Minute,
					ThisWeek:  4*time.Hour + 10*time.Minute,
					ThisMonth: 12 * time.Hour,
					AllTime:   24*time.Hour + 30*time.Minute,
				},
				sessions: []session.Record{
					{CompletedAt: now.AddDate(0, 0, -4), Duration: time.Minute},
					{CompletedAt: now.AddDate(0, 0, -3), Duration: 2 * time.Minute},
					{CompletedAt: now.AddDate(0, 0, -2), Duration: 3 * time.Minute},
					{CompletedAt: now.AddDate(0, 0, -1), Duration: 4 * time.Minute},
					{CompletedAt: now, Duration: 5 * time.Minute},
				},
			}

			updated, _ := m.Update(tea.WindowSizeMsg{Width: tt.width, Height: tt.height})
			content := updated.(model).View().Content

			want := []string{
				"SkyTUI Pomodoro",
				"┌─",
				"Focus Session",
				"0s / 25m",
				"Remaining     : 25m",
				"Today's       : 1h 30m",
				"This week     : 4h 10m",
				"This month    : 12h",
				"Total         : 24h 30m",
				"Wed Aug 19  5m",
				"[q] Quit",
				"[Space] Pause",
				"[r] Reset",
				"[s] Stats",
			}
			for _, value := range want {
				if !strings.Contains(content, value) {
					t.Errorf("dashboard does not contain %q", value)
				}
			}
			if strings.Contains(content, "│") || strings.Contains(content, "└") || strings.Contains(content, "┘") {
				t.Error("dashboard should not render side or bottom borders")
			}

			if !strings.Contains(content, strings.Repeat("─", layout.ContentWidth(layout.PanelWidth(tt.width)))) {
				t.Error("dashboard does not contain a full-width history divider")
			}
			for lineNumber, line := range strings.Split(content, "\n") {
				if width := lipgloss.Width(line); width > tt.width {
					t.Errorf("line %d has width %d, terminal width is %d", lineNumber+1, width, tt.width)
				}
			}
			if height := lipgloss.Height(content); height > tt.height {
				t.Errorf("dashboard height is %d, terminal height is %d", height, tt.height)
			}
		})
	}
}
