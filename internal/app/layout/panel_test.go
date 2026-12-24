package layout

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/timer"
)

func TestTitledBorderFitsPanelWidth(t *testing.T) {
	for _, tt := range []struct {
		width    int
		wantText string
	}{
		{width: 24, wantText: " SkyTUI Pomodoro "},
		{width: 12, wantText: " SkyTUI "},
		{width: 8, wantText: "┌──────┐"},
	} {
		border := titledBorder(tt.width, timer.Focus)
		if width := lipgloss.Width(border); width != tt.width {
			t.Errorf("border width = %d, want %d", width, tt.width)
		}
		if !strings.Contains(border, tt.wantText) {
			t.Errorf("border at width %d = %q, want it to contain %q", tt.width, border, tt.wantText)
		}
	}
}
