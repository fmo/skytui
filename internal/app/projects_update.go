package app

import (
	"errors"
	"fmt"
	"slices"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
)

type projectCreateResultMsg struct {
	project project.Project
	err     error
}

type projectsLoadedMsg struct {
	projects []project.Project
	err      error
}

type activeProjectSetMsg struct {
	projectID string
	err       error
}

type projectSessionsMovedMsg struct {
	moved int
	err   error
}

type projectsSubpage int

const (
	projectsHome projectsSubpage = iota
	projectsAdd
	projectsMoveSource
	projectsMoveTarget
	projectsMoveConfirm
)

type projectsPageModel struct {
	subpage          projectsSubpage
	cursor           int
	moveSourceCursor int
	moveTargetCursor int
	moveSourceID     string
	moveTargetID     string
	nameInput        textinput.Model
	loading          bool
	saving           bool
	message          string
	loadErr          error
}

func (m model) openProjects() (model, tea.Cmd) {
	loading := m.projectPage.loading
	m.page = projectsPage
	m.projectPage = projectsPageModel{subpage: projectsHome, loading: true}
	if loading {
		return m, nil
	}
	return m, loadProjects(m.projectStore)
}

func (m model) updateProjects(msg tea.Msg) (model, tea.Cmd) {
	if m.projectPage.saving {
		return m, nil
	}
	switch m.projectPage.subpage {
	case projectsAdd:
		return m.updateAddProject(msg)
	case projectsMoveSource:
		return m.updateMoveSource(msg), nil
	case projectsMoveTarget:
		return m.updateMoveTarget(msg), nil
	case projectsMoveConfirm:
		return m.updateMoveConfirm(msg)
	}

	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "a":
			input := textinput.New()
			input.Prompt = "Project name: "
			cmd := input.Focus()
			m.projectPage.subpage = projectsAdd
			m.projectPage.nameInput = input
			m.projectPage.message = ""
			return m, cmd
		case "m":
			if !m.projectPage.loading && len(m.projects) > 0 {
				m.projectPage.subpage = projectsMoveSource
				m.projectPage.moveSourceCursor = m.projectPage.cursor
				m.projectPage.message = ""
			}
		case "up":
			m.projectPage.cursor = max(0, m.projectPage.cursor-1)
		case "down":
			m.projectPage.cursor = min(m.projectPage.cursor+1, max(0, len(m.projects)-1))
		case "enter":
			if m.projectPage.loading || len(m.projects) == 0 {
				return m, nil
			}
			selected := m.projects[m.projectPage.cursor]
			m.projectPage.saving = true
			m.projectPage.message = "Setting active project..."
			return m, setActiveProject(m.projectStore, selected.ID)
		case "esc":
			m.page = dashboardPage
		}
	}

	return m, nil
}

func (m model) updateMoveSource(msg tea.Msg) model {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m
	}

	switch key.String() {
	case "up":
		m.projectPage.moveSourceCursor = max(0, m.projectPage.moveSourceCursor-1)
	case "down":
		m.projectPage.moveSourceCursor = min(m.projectPage.moveSourceCursor+1, len(m.projects))
	case "enter":
		sourceID := session.UnassignedProjectID
		if m.projectPage.moveSourceCursor < len(m.projects) {
			sourceID = m.projects[m.projectPage.moveSourceCursor].ID
		}
		m.projectPage.moveSourceID = sourceID
		m.projectPage.moveTargetCursor = 0
		m.projectPage.subpage = projectsMoveTarget
	case "esc":
		m.projectPage.subpage = projectsHome
	}
	return m
}

func (m model) updateMoveTarget(msg tea.Msg) model {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m
	}

	switch key.String() {
	case "up":
		m.projectPage.moveTargetCursor = max(0, m.projectPage.moveTargetCursor-1)
	case "down":
		targets := moveTargets(m.projects, m.projectPage.moveSourceID)
		m.projectPage.moveTargetCursor = min(m.projectPage.moveTargetCursor+1, max(0, len(targets)-1))
	case "enter":
		targets := moveTargets(m.projects, m.projectPage.moveSourceID)
		if m.projectPage.moveTargetCursor < len(targets) {
			m.projectPage.moveTargetID = targets[m.projectPage.moveTargetCursor].ID
			m.projectPage.subpage = projectsMoveConfirm
		}
	case "esc":
		m.projectPage.subpage = projectsMoveSource
	}
	return m
}

func (m model) updateMoveConfirm(msg tea.Msg) (model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			m.projectPage.subpage = projectsMoveTarget
			m.projectPage.message = ""
		case "enter":
			m.projectPage.saving = true
			m.projectPage.message = "Moving sessions..."
			return m, moveProjectSessions(m.sessionStore, m.projectPage.moveSourceID, m.projectPage.moveTargetID)
		}
	}
	return m, nil
}

func moveTargets(projects []project.Project, sourceID string) []project.Project {
	return slices.DeleteFunc(slices.Clone(projects), func(p project.Project) bool {
		return p.ID == sourceID
	})
}

func moveProjectSessions(store *session.Store, sourceID, targetID string) tea.Cmd {
	return func() tea.Msg {
		if store == nil {
			return projectSessionsMovedMsg{err: errors.New("session store is unavailable")}
		}
		moved, err := store.MoveProjectSessions(sourceID, targetID)
		return projectSessionsMovedMsg{moved: moved, err: err}
	}
}

func (m model) applyProjectSessionsMoved(msg projectSessionsMovedMsg) model {
	m.projectPage.saving = false
	if msg.err != nil {
		m.projectPage.message = "Could not move sessions: " + msg.err.Error()
		return m
	}

	m.projectPage.subpage = projectsHome
	if msg.moved == 0 {
		m.projectPage.message = "No saved sessions to move."
	} else {
		m.projectPage.message = fmt.Sprintf("Sessions moved: %d", msg.moved)
	}
	return m
}

func (m model) updateAddProject(msg tea.Msg) (model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			m.projectPage.nameInput.Blur()
			return m.openProjects()
		case "enter":
			if m.projectPage.loading {
				return m, nil
			}
			name := m.projectPage.nameInput.Value()
			m.projectPage.nameInput.Blur()
			m.projectPage.saving = true
			m.projectPage.message = "Saving project..."
			return m, createProject(m.projectStore, name)
		}
	}

	var cmd tea.Cmd
	m.projectPage.nameInput, cmd = m.projectPage.nameInput.Update(msg)
	return m, cmd
}

func loadProjects(store *project.Store) tea.Cmd {
	return func() tea.Msg {
		if store == nil {
			return projectsLoadedMsg{err: errors.New("project store is unavailable")}
		}
		projects, err := store.Load()
		return projectsLoadedMsg{projects: projects, err: err}
	}
}

func (m model) applyProjectsLoaded(msg projectsLoadedMsg) model {
	m.projectPage.loading = false
	m.projectPage.loadErr = msg.err
	if msg.err == nil {
		m.projects = msg.projects
		m.projectPage.cursor = min(m.projectPage.cursor, max(0, len(m.projects)-1))
	}
	return m
}

func setActiveProject(store *project.Store, projectID string) tea.Cmd {
	return func() tea.Msg {
		if store == nil {
			return activeProjectSetMsg{err: errors.New("project store is unavailable")}
		}
		return activeProjectSetMsg{projectID: projectID, err: store.SetActive(projectID)}
	}
}

func (m model) applyActiveProjectSet(msg activeProjectSetMsg) model {
	m.projectPage.saving = false
	if msg.err != nil {
		m.projectPage.message = "Could not set active project: " + msg.err.Error()
		return m
	}

	m.projects = slices.Clone(m.projects)
	for i := range m.projects {
		m.projects[i].Active = m.projects[i].ID == msg.projectID
	}
	m.projectPage.message = ""
	return m
}

func (m model) activeProjectID() string {
	for _, project := range m.projects {
		if project.Active {
			return project.ID
		}
	}
	return ""
}

func createProject(store *project.Store, name string) tea.Cmd {
	return func() tea.Msg {
		if store == nil {
			return projectCreateResultMsg{err: errors.New("project store is unavailable")}
		}
		created, err := store.Create(name)
		return projectCreateResultMsg{project: created, err: err}
	}
}

func (m model) applyProjectCreateResult(msg projectCreateResultMsg) (model, tea.Cmd) {
	m.projectPage.saving = false
	if msg.err != nil {
		m.projectPage.message = msg.err.Error()
	} else {
		m.projectPage.nameInput.Reset()
		m.projectPage.message = "Created project: " + msg.project.Name
	}

	cmd := m.projectPage.nameInput.Focus()
	return m, cmd
}
