package app

import tea "charm.land/bubbletea/v2"

func (m model) View() tea.View {
	switch m.page {
	case dashboardPage:
		return m.dashboardView()
	case sessionsPage:
		return m.sessionsView()
	case projectsPage:
		return m.projects.View(m.width, m.session.Kind())
	}
	return tea.NewView("")
}
