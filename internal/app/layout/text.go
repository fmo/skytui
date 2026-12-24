package layout

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
)

// FormatDuration formats a duration in whole seconds for display.
func FormatDuration(duration time.Duration) string {
	if duration <= 0 {
		return "0s"
	}

	totalSeconds := int64(duration / time.Second)
	if totalSeconds == 0 {
		return "0s"
	}

	hours := totalSeconds / 3600
	minutes := totalSeconds % 3600 / 60
	seconds := totalSeconds % 60

	parts := make([]string, 0, 3)
	if hours > 0 {
		parts = append(parts, fmt.Sprintf("%dh", hours))
	}
	if minutes > 0 {
		if hours > 0 {
			parts = append(parts, fmt.Sprintf("%02dm", minutes))
		} else {
			parts = append(parts, fmt.Sprintf("%dm", minutes))
		}
	}
	if seconds > 0 {
		if hours > 0 || minutes > 0 {
			parts = append(parts, fmt.Sprintf("%02ds", seconds))
		} else {
			parts = append(parts, fmt.Sprintf("%ds", seconds))
		}
	}

	return strings.Join(parts, " ")
}

// Truncate shortens text to fit the given terminal width.
func Truncate(value string, width int) string {
	if lipgloss.Width(value) <= width {
		return value
	}
	if width <= 1 {
		return "…"
	}

	var truncated strings.Builder
	for _, character := range value {
		if lipgloss.Width(truncated.String()+string(character)+"…") > width {
			break
		}
		truncated.WriteRune(character)
	}

	return truncated.String() + "…"
}

// WrapControls keeps each control together when wrapping to another line.
func WrapControls(controls []string, availableWidth int) string {
	const separator = "   "
	lines := make([]string, 0, len(controls))
	line := ""
	for _, control := range controls {
		control = Truncate(control, availableWidth)
		candidate := control
		if line != "" {
			candidate = line + separator + control
		}
		if line != "" && lipgloss.Width(candidate) > availableWidth {
			lines = append(lines, line)
			line = control
			continue
		}
		line = candidate
	}
	if line != "" {
		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}
