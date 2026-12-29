package app

import tea "charm.land/bubbletea/v2"

func (m model) View() tea.View {
	switch m.page {
	case dashboardPage:
		return m.dashboardView()
	case sessionsPage:
		return m.sessionsView()
	case projectsPage:
		return m.projectPage.View(m.width, m.projects)
	case statsPage:
		return m.statsPage.View(m.width)
	case durationEditorPage:
		return m.durationEditorPage.View(m.width)
	}
	return tea.NewView("")
}
