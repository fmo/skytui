package layout

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/v2/internal/timer"
)

const (
	defaultPanelWidth = 64
	maxPanelWidth     = 72
)

var (
	focusColor = lipgloss.Color("#4FB6A6")
	breakColor = lipgloss.Color("#D6A14A")
	mutedColor = lipgloss.Color("#7C8791")
)

// PanelWidth fits the panel within the terminal's horizontal space.
func PanelWidth(terminalWidth int) int {
	if terminalWidth <= 0 {
		return defaultPanelWidth
	}

	return min(maxPanelWidth, max(1, terminalWidth-2))
}

func panelPadding(width int) int {
	if width < 40 {
		return 1
	}

	return 2
}

// ContentWidth returns the panel width available after horizontal padding.
// For a centered panel in an 80-column terminal:
//
//	4 margin + [2 padding + 68 content + 2 padding] + 4 margin
//	           <-------- 72-column panel --------->
//
// The view centers the panel. RenderPanel adds the padding inside it.
func ContentWidth(width int) int {
	return max(1, width-(2*panelPadding(width)))
}

// SessionColor returns the accent color for the session kind.
func SessionColor(kind timer.Kind) color.Color {
	if kind == timer.ShortBreak || kind == timer.LongBreak {
		return breakColor
	}

	return focusColor
}

// MutedColor returns the color used for borders and secondary text.
func MutedColor() color.Color {
	return mutedColor
}

func titledBorder(width int, kind timer.Kind) string {
	borderStyle := lipgloss.NewStyle().Foreground(mutedColor)
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(SessionColor(kind))
	prefix, rightCorner := "┌─", "┐"
	titleSpace := width - lipgloss.Width(prefix) - lipgloss.Width(rightCorner)

	title := " SkyTUI Pomodoro "
	titleWidth := lipgloss.Width(title)

	if titleWidth > titleSpace {
		title = " SkyTUI "
		titleWidth = lipgloss.Width(title)
	}
	if titleWidth > titleSpace {
		return borderStyle.Render("┌" + strings.Repeat("─", max(0, width-2)) + rightCorner)
	}

	fillerWidth := titleSpace - titleWidth
	return borderStyle.Render(prefix) +
		titleStyle.Render(title) +
		borderStyle.Render(strings.Repeat("─", fillerWidth)+rightCorner)
}

// RenderPanel adds the SkyTUI title border and horizontal padding.
func RenderPanel(content string, width int, kind timer.Kind) string {
	padding := panelPadding(width)
	body := lipgloss.NewStyle().
		Width(width).
		PaddingLeft(padding).
		PaddingRight(padding).
		Render(content)

	return titledBorder(width, kind) + "\n\n" + body
}

// RenderPage places the panel and its optional controls together in the terminal.
func RenderPage(content string, controls []string, terminalWidth int, kind timer.Kind) string {
	width := PanelWidth(terminalWidth)
	page := RenderPanel(content, width, kind)
	if len(controls) > 0 {
		footer := lipgloss.NewStyle().Foreground(MutedColor()).Render(WrapControls(controls, width))
		page = lipgloss.JoinVertical(lipgloss.Left, page, "", footer)
	}
	if terminalWidth > 0 {
		page = lipgloss.PlaceHorizontal(terminalWidth, lipgloss.Center, page)
	}
	return page
}
