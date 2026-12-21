package app

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/app/layout"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/timer"
)

func (p projectPicker) View(terminalWidth int, canCancel bool, projects []project.Project) string {
	width := layout.PanelWidth(terminalWidth)
	content := p.selectionView(canCancel, layout.ContentWidth(width), projects)
	switch p.screen {
	case deleteConfirm:
		content = p.deleteConfirm()
	case creating:
		content = p.creationView()
	}

	view := layout.RenderPanel(content, width, timer.Focus)
	if terminalWidth > 0 {
		view = lipgloss.PlaceHorizontal(terminalWidth, lipgloss.Center, view)
	}

	return view
}

func (p projectPicker) deleteConfirm() string {
	if p.sessionCountPending {
		return fmt.Sprintf("%s will be deleted\nLoading session count...\n\n[Esc] Cancel", p.deleteProject.Name)
	}
	details := fmt.Sprintf("%s will be deleted\n%d sessions will be Unassigned", p.deleteProject.Name, p.sessionNumber)
	if p.deletionPending {
		return details + "\n\nDeleting project..."
	}
	selectedStyle := lipgloss.NewStyle().Bold(true).Foreground(layout.SessionColor(timer.Focus))
	cancelLabel := "  Cancel"
	deleteLabel := "  Delete"
	if p.selectedButton == escButton {
		cancelLabel = selectedStyle.Render("> Cancel")
	} else if p.selectedButton == deleteButton {
		deleteLabel = selectedStyle.Render("> Delete")
	}

	content := fmt.Sprintf("%s\n\n%s   %s", details, cancelLabel, deleteLabel)
	if p.err != nil {
		content += "\n\n" + lipgloss.NewStyle().Foreground(errorColor).Render(p.err.Error())
	}
	return content
}

func (p projectPicker) selectionView(canCancel bool, contentWidth int, projects []project.Project) string {
	rows := []string{lipgloss.NewStyle().Bold(true).Render("Select Project"), ""}
	if len(projects) == 0 {
		rows = append(rows, lipgloss.NewStyle().Foreground(layout.MutedColor()).Render("No projects yet."))
	} else {
		for index, project := range projects {
			prefix := "  "
			style := lipgloss.NewStyle()
			if index == p.cursor {
				prefix = "> "
				style = style.Bold(true).Foreground(layout.SessionColor(timer.Focus))
			}
			rows = append(rows, style.Render(prefix+project.Name))
		}
	}

	rows = append(rows, "")
	if p.deletionMessage != "" {
		rows = append(rows, p.deletionMessage, "")
	}
	if p.err != nil {
		rows = append(rows, lipgloss.NewStyle().Foreground(errorColor).Render(p.err.Error()), "")
	}

	controls := []string{"[n] New", "[Enter] Select", "[d] Delete", "[q] Quit"}
	if canCancel {
		controls = append(controls, "[Esc] Cancel")
	}
	rows = append(rows, lipgloss.NewStyle().Foreground(layout.MutedColor()).Render(layout.WrapControls(controls, contentWidth)))

	return strings.Join(rows, "\n")
}

func (p projectPicker) creationView() string {
	rows := []string{
		lipgloss.NewStyle().Bold(true).Render("New Project"),
		"",
		p.input.View(),
	}
	if p.err != nil {
		rows = append(rows, "", lipgloss.NewStyle().Foreground(errorColor).Render(p.err.Error()))
	}
	rows = append(rows, "", lipgloss.NewStyle().Foreground(layout.MutedColor()).Render("[Enter] Create   [Esc] Cancel"))

	return strings.Join(rows, "\n")
}
