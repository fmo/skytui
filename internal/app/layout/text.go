package layout

import (
	"strings"

	"charm.land/lipgloss/v2"
)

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
