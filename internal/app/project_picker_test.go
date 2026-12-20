package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/config"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

func loadTestProjects(t *testing.T, store *project.Store) []project.Project {
	t.Helper()
	projects, err := store.Load()
	if err != nil {
		t.Fatalf("load projects: %v", err)
	}
	return projects
}

func TestProjectDeleteConfirmationShowsSelectedProjectSessionCount(t *testing.T) {
	dir := t.TempDir()
	projects := project.NewStore(filepath.Join(dir, "projects.csv"))
	other, err := projects.Create("Other project")
	if err != nil {
		t.Fatalf("create other project: %v", err)
	}
	selected, err := projects.Create("SkyTUI")
	if err != nil {
		t.Fatalf("create selected project: %v", err)
	}

	sessions := session.NewStore(filepath.Join(dir, "sessions.csv"))
	now := time.Date(2026, time.November, 27, 12, 0, 0, 0, time.UTC)
	for index, projectID := range []string{other.ID, selected.ID, selected.ID} {
		if err := sessions.Append(now.Add(time.Duration(index)*time.Hour), 25*time.Minute, projectID); err != nil {
			t.Fatalf("append session: %v", err)
		}
	}

	projectList := []project.Project{other, selected}
	m := model{
		screen:        projectScreen,
		width:         80,
		session:       completedSession(timer.Focus, time.Minute),
		sessionStore:  sessions,
		projects:      projectList,
		projectPicker: newProjectPicker(projectList, selected.ID),
		projectFilter: session.Filter{Mode: session.OneProject, ProjectID: other.ID},
	}

	updated, request := m.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	got := updated.(model)
	got = finishProjectSessionCount(t, got, request)
	if got.screen != projectScreen || got.projectPicker.screen != deleteConfirm {
		t.Fatal("pressing d should open project deletion confirmation")
	}
	content := got.View().Content
	if !strings.Contains(content, selected.Name) {
		t.Fatalf("confirmation should show selected project %q, got %q", selected.Name, content)
	}
	if !strings.Contains(content, "2 sessions will be Unassigned") {
		t.Fatalf("confirmation should count only the selected project's saved sessions, got %q", content)
	}
}

func TestProjectDeleteConfirmationDefaultsToCancel(t *testing.T) {
	projects := []project.Project{{ID: "skytui", Name: "SkyTUI"}}
	picker := projectPicker{
		selectedButton: deleteButton,
	}

	picker, selected, _ := picker.Update(tea.KeyPressMsg{Code: 'd', Text: "d"}, projects)
	if picker.screen != deleteConfirm {
		t.Fatal("pressing d should open deletion confirmation")
	}
	if picker.selectedButton != escButton {
		t.Fatal("opening deletion confirmation should select Cancel, even after Delete was previously selected")
	}
	if selected != nil {
		t.Fatal("opening deletion confirmation should not select a project for a session")
	}
}

func TestProjectDeleteConfirmationHighlightsSelectedButton(t *testing.T) {
	for _, tt := range []struct {
		name     string
		button   buttons
		selected string
		other    string
	}{
		{name: "cancel", button: escButton, selected: "Cancel", other: "Delete"},
		{name: "delete", button: deleteButton, selected: "Delete", other: "Cancel"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			picker := projectPicker{
				screen:         deleteConfirm,
				deleteProject:  &project.Project{ID: "skytui", Name: "SkyTUI"},
				selectedButton: tt.button,
			}
			content := picker.View(80, true, nil)
			if !strings.Contains(content, "> "+tt.selected) {
				t.Fatalf("confirmation should highlight %s, got %q", tt.selected, content)
			}
			if !strings.Contains(content, tt.other) || strings.Contains(content, "> "+tt.other) {
				t.Fatalf("confirmation should show %s without highlighting it, got %q", tt.other, content)
			}
		})
	}
}

func TestProjectDeleteConfirmationArrowKeysSelectButtons(t *testing.T) {
	projects := []project.Project{
		{ID: "other", Name: "Other project"},
		{ID: "skytui", Name: "SkyTUI"},
	}
	picker := projectPicker{
		cursor:         1,
		screen:         deleteConfirm,
		deleteProject:  &projects[1],
		selectedButton: escButton,
	}
	for _, step := range []struct {
		key  tea.KeyPressMsg
		want buttons
	}{
		{key: tea.KeyPressMsg{Code: tea.KeyRight}, want: deleteButton},
		{key: tea.KeyPressMsg{Code: tea.KeyRight}, want: deleteButton},
		{key: tea.KeyPressMsg{Code: tea.KeyLeft}, want: escButton},
		{key: tea.KeyPressMsg{Code: tea.KeyLeft}, want: escButton},
	} {
		updated, selected, cmd := picker.Update(step.key, projects)
		picker = updated
		if picker.selectedButton != step.want {
			t.Fatalf("after %s: got button %v, want %v", step.key.String(), picker.selectedButton, step.want)
		}
		if picker.screen != deleteConfirm || picker.cursor != 1 || picker.deleteProject != &projects[1] {
			t.Fatal("arrow keys should preserve the confirmation and selected project")
		}
		if selected != nil || cmd != nil {
			t.Fatal("arrow keys should not select a session project or issue a command")
		}
	}
}

func TestCancelProjectDeletionWithoutChangingFiles(t *testing.T) {
	for _, tt := range []struct {
		name      string
		key       tea.KeyPressMsg
		completed bool
	}{
		{name: "Esc at startup", key: tea.KeyPressMsg{Code: tea.KeyEsc}},
		{name: "Esc after completion", key: tea.KeyPressMsg{Code: tea.KeyEsc}, completed: true},
		{name: "Enter on Cancel at startup", key: tea.KeyPressMsg{Code: tea.KeyEnter}},
		{name: "Enter on Cancel after completion", key: tea.KeyPressMsg{Code: tea.KeyEnter}, completed: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			projectPath := filepath.Join(dir, "projects.csv")
			historyPath := filepath.Join(dir, "sessions.csv")
			projects := project.NewStore(projectPath)
			selected, err := projects.Create("SkyTUI")
			if err != nil {
				t.Fatalf("create project: %v", err)
			}
			sessions := session.NewStore(historyPath)
			if err := sessions.Append(time.Now(), 25*time.Minute, selected.ID); err != nil {
				t.Fatalf("append session: %v", err)
			}
			original := make(map[string][]byte)
			for _, path := range []string{projectPath, historyPath} {
				original[path], err = os.ReadFile(path)
				if err != nil {
					t.Fatalf("read original file: %v", err)
				}
			}
			projectList := []project.Project{selected}
			m := model{
				screen:        projectScreen,
				projects:      projectList,
				projectPicker: newProjectPicker(projectList, selected.ID),
				sessionStore:  sessions,
				activeProject: selected,
			}
			if tt.completed {
				m.session = completedSession(timer.Focus, time.Minute)
			}
			updated, _ := m.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
			got := updated.(model)
			if got.projectPicker.screen != deleteConfirm {
				t.Fatal("expected deletion confirmation before cancellation")
			}

			updated, cmd := got.Update(tt.key)
			got = updated.(model)
			if got.screen != projectScreen || got.projectPicker.screen != projectPickerHome {
				t.Fatal("canceling should return to the project list, not the dashboard")
			}
			if got.projectPicker.deleteProject != nil || cmd != nil {
				t.Fatal("canceling should clear the deletion request without issuing a command")
			}
			if got.session != m.session || got.activeProject != m.activeProject {
				t.Fatal("canceling deletion should preserve the session and active project")
			}
			for path, before := range original {
				after, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("read file after cancellation: %v", err)
				}
				if !bytes.Equal(before, after) {
					t.Errorf("canceling deletion changed %s", path)
				}
			}
		})
	}
}

func TestCreateProjectFromPicker(t *testing.T) {
	store := project.NewStore(filepath.Join(t.TempDir(), "projects.csv"))
	m, err := New(nil, store, nil, time.Minute, time.Minute, false, nil)
	if err != nil {
		t.Fatalf("initialize app: %v", err)
	}

	updated, _ := m.Update(tea.KeyPressMsg{Text: "n", Code: 'n'})
	m = updated.(model)
	m.projectPicker.input.SetValue("SkyTUI")
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = updated.(model)

	if m.activeProject.Name != "SkyTUI" {
		t.Fatalf("got active project %#v, want SkyTUI", m.activeProject)
	}
	if m.projectPicker.screen == creating {
		t.Fatal("picker should leave creation mode after creating a project")
	}
	if got := loadTestProjects(t, store); len(got) != 1 || got[0] != m.activeProject {
		t.Fatalf("got projects %#v, want created project", got)
	}
}

func TestProjectPickerShowsValidationError(t *testing.T) {
	store := project.NewStore(filepath.Join(t.TempDir(), "projects.csv"))
	m := model{
		screen:        projectScreen,
		projectStore:  store,
		projectPicker: newProjectPicker(nil, ""),
	}
	m.projectPicker.screen = creating

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = updated.(model)

	if m.activeProject.ID != "" {
		t.Fatalf("got active project %#v, want none", m.activeProject)
	}
	if !errors.Is(m.projectPicker.err, project.ErrNameRequired) {
		t.Fatalf("got error %v, want %v", m.projectPicker.err, project.ErrNameRequired)
	}
	if !strings.Contains(m.View().Content, project.ErrNameRequired.Error()) {
		t.Fatal("picker does not render the project validation error")
	}
}

func TestProjectPickerShowsCancelOnlyWhenAllowed(t *testing.T) {
	store := project.NewStore(filepath.Join(t.TempDir(), "projects.csv"))

	project1, err := store.Create("SkyTUI")
	if err != nil {
		t.Fatalf("error occurred: %v", err)
	}

	projects := []project.Project{project1}
	tests := []struct {
		name      string
		canCancel bool
	}{
		{name: "cancel allowed", canCancel: true},
		{name: "cancel not allowed", canCancel: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			picker := newProjectPicker(projects, project1.ID)

			content := picker.View(80, tt.canCancel, projects)

			hasCancel := strings.Contains(content, "[Esc] Cancel")

			if hasCancel != tt.canCancel {
				t.Fatalf("cancel visibility = %v, want %v", hasCancel, tt.canCancel)
			}
		})
	}

}

func TestProjectPickerShowsDuplicateNameError(t *testing.T) {
	store := project.NewStore(filepath.Join(t.TempDir(), "projects.csv"))
	if _, err := store.Create("SkyTUI"); err != nil {
		t.Fatalf("create existing project: %v", err)
	}
	projects := loadTestProjects(t, store)
	m := model{
		screen:        projectScreen,
		projectStore:  store,
		projects:      projects,
		projectPicker: newProjectPicker(projects, ""),
	}

	updated, _ := m.Update(tea.KeyPressMsg{Text: "n", Code: 'n'})
	m = updated.(model)
	m.projectPicker.input.SetValue("  skytui  ")
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = updated.(model)

	if m.activeProject.ID != "" {
		t.Fatalf("got active project %#v, want none", m.activeProject)
	}
	if m.projectPicker.screen != creating {
		t.Fatal("picker should remain in creation mode after a duplicate name")
	}
	if !errors.Is(m.projectPicker.err, project.ErrNameExists) {
		t.Fatalf("got error %v, want %v", m.projectPicker.err, project.ErrNameExists)
	}
}

func TestRememberedProjectIsPreselected(t *testing.T) {
	store := project.NewStore(filepath.Join(t.TempDir(), "projects.csv"))
	if _, err := store.Create("First"); err != nil {
		t.Fatalf("create first project: %v", err)
	}
	second, err := store.Create("Second")
	if err != nil {
		t.Fatalf("create second project: %v", err)
	}

	projects := loadTestProjects(t, store)
	picker := newProjectPicker(projects, second.ID)
	_, selected, _ := picker.Update(tea.KeyPressMsg{Code: tea.KeyEnter}, projects)

	if selected == nil || selected.ID != second.ID {
		t.Fatalf("got selected project %#v, want %#v", selected, second)
	}
}

func TestSelectingProjectStartsFocusSession(t *testing.T) {
	dir := t.TempDir()
	projectStore := project.NewStore(filepath.Join(dir, "projects.csv"))
	selected, err := projectStore.Create("SkyTUI")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	settings, err := config.New(dir)
	if err != nil {
		t.Fatalf("create config: %v", err)
	}

	m, err := New(session.NewStore(filepath.Join(dir, "sessions.csv")), projectStore, settings, time.Minute, 5*time.Minute, true, &fakeNotifier{})
	if err != nil {
		t.Fatalf("initialize app: %v", err)
	}
	if m.session != nil {
		t.Fatal("timer should not start before project selection")
	}
	if m.Init() != nil {
		t.Fatal("picker should not schedule timer commands")
	}

	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)

	if got.screen != dashboardScreen {
		t.Fatal("project selection should open the dashboard")
	}
	if got.session == nil || got.session.Kind() != timer.Focus || got.session.Status() != timer.Running {
		t.Fatalf("got session %#v, want a running focus session", got.session)
	}
	if got.activeProject != selected || got.sessionProjectID != selected.ID {
		t.Fatalf("got active project %#v and session project %q, want %#v", got.activeProject, got.sessionProjectID, selected)
	}
	if settings.LoadActiveProjectID() != selected.ID {
		t.Fatalf("got remembered project ID %q, want %q", settings.LoadActiveProjectID(), selected.ID)
	}
	if cmd == nil {
		t.Fatal("starting focus should schedule commands")
	}
	if !strings.Contains(got.View().Content, "Project       : SkyTUI") {
		t.Fatal("dashboard does not show the active project")
	}
}

func TestRememberedProjectSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	projectPath := filepath.Join(dir, "projects.csv")
	projectStore := project.NewStore(projectPath)
	first, err := projectStore.Create("First")
	if err != nil {
		t.Fatalf("create first project: %v", err)
	}
	second, err := projectStore.Create("Second")
	if err != nil {
		t.Fatalf("create second project: %v", err)
	}
	settings, err := config.New(dir)
	if err != nil {
		t.Fatalf("create config: %v", err)
	}
	if err := settings.SaveActiveProjectID(second.ID); err != nil {
		t.Fatalf("save active project: %v", err)
	}

	reopenedStore := project.NewStore(projectPath)
	reloadedSettings, err := config.New(dir)
	if err != nil {
		t.Fatalf("reload config: %v", err)
	}
	m, err := New(session.NewStore(filepath.Join(dir, "sessions.csv")), reopenedStore, reloadedSettings, time.Minute, 5*time.Minute, true, &fakeNotifier{})
	if err != nil {
		t.Fatalf("initialize app: %v", err)
	}

	if m.projectPicker.cursor != 1 {
		t.Fatalf("got picker cursor %d, want remembered project at index 1", m.projectPicker.cursor)
	}
	if got := m.projects; len(got) != 2 || got[0] != first || got[1] != second {
		t.Fatalf("got projects %#v after restart, want %#v and %#v", got, first, second)
	}
}

func TestProjectControlOnlyOpensAfterCompletion(t *testing.T) {
	pausedSession := timer.New(timer.Focus, time.Minute, time.Now())
	pausedSession.Pause(time.Now())

	tests := []struct {
		name    string
		session *timer.Session
		screen  screen
	}{
		{
			name:    "running session",
			session: timer.New(timer.Focus, time.Minute, time.Now()),
			screen:  dashboardScreen,
		},
		{
			name:    "paused session",
			session: pausedSession,
			screen:  dashboardScreen,
		},
		{
			name:    "completed session",
			session: completedSession(timer.Focus, time.Minute),
			screen:  projectScreen,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := model{
				screen:  dashboardScreen,
				session: tt.session,
			}

			updated, _ := m.Update(tea.KeyPressMsg{Code: 'p'})

			got := updated.(model)

			if got.screen != tt.screen {
				t.Fatalf("wanted screen: %v, gotten screen: %v", tt.screen, got.screen)
			}
		})
	}
}

func TestSwitchProjectWithoutStartingANewSession(t *testing.T) {
	store := project.NewStore(filepath.Join(t.TempDir(), "projects.csv"))

	project1, err := store.Create("SkyTUI")
	if err != nil {
		t.Fatalf("err: %v", err)
	}

	project2, err := store.Create("Spreadlane")
	if err != nil {
		t.Fatalf("err: %v", err)
	}

	originalSession := completedSession(timer.Focus, time.Minute)

	projects := []project.Project{project1, project2}
	m := model{
		projects:      projects,
		projectPicker: newProjectPicker(projects, project1.ID),
		activeProject: project1,
		session:       originalSession,
		screen:        dashboardScreen,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'p'})
	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	got = updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got = updated.(model)

	if got.session.Status() != timer.Completed {
		t.Fatalf("session should be: %v, got: %v", timer.Completed, got.session.Status())
	}

	if got.session != originalSession {
		t.Fatalf("session should not change")
	}
	if got.screen != dashboardScreen {
		t.Fatalf("screen should be dashboard")
	}
	if got.activeProject != project2 {
		t.Fatalf("wrong project is active")
	}
}

func TestCancelProjectSwitchReturnsToDashboard(t *testing.T) {
	store := project.NewStore(filepath.Join(t.TempDir(), "projects.csv"))

	project1, err := store.Create("SkyTUI")
	if err != nil {
		t.Fatalf("error occurred: %v", err)
	}

	project2, err := store.Create("Spreadlane")
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	projects := []project.Project{project1, project2}
	m := model{
		projects:      projects,
		projectPicker: newProjectPicker(projects, project2.ID),
		session:       completedSession(timer.Focus, time.Minute),
		activeProject: project1,
		screen:        dashboardScreen,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'p'})
	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	got = updated.(model)

	if got.screen != dashboardScreen {
		t.Fatalf("screen should be dashboard got: %v", got.screen)
	}
}

func TestProjectSwitchPersistsActiveProject(t *testing.T) {
	settings, err := config.New(t.TempDir())
	if err != nil {
		t.Fatalf("error occurred: %v", err)
	}

	store := project.NewStore(filepath.Join(t.TempDir(), "projects.csv"))
	project1, err := store.Create("Spreadlane")
	if err != nil {
		t.Fatalf("error occurred: %v", err)
	}

	project2, err := store.Create("SkyTUI")
	if err != nil {
		t.Fatalf("error occurred: %v", err)
	}

	projects := []project.Project{project1, project2}
	m := model{
		activeProject: project1,
		settings:      settings,
		projects:      projects,
		projectPicker: newProjectPicker(projects, project1.ID),
		screen:        dashboardScreen,
		session:       completedSession(timer.Focus, time.Minute),
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'p'})

	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyDown})

	got = updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	got = updated.(model)

	if got.settings.LoadActiveProjectID() != project2.ID {
		t.Fatalf("expected: %s, got: %s", project2.ID, got.settings.LoadActiveProjectID())
	}
}

func TestNextFocusSessionUsesSwitchedProject(t *testing.T) {
	store := project.NewStore(filepath.Join(t.TempDir(), "projects.csv"))

	project1, err := store.Create("SkyTUI")
	if err != nil {
		t.Fatalf("err occurred: %v", err)
	}

	project2, err := store.Create("Spreadlane")
	if err != nil {
		t.Fatalf("err occurred: %v", err)
	}

	projects := []project.Project{project1, project2}
	m := model{
		session:            completedSession(timer.Focus, time.Minute),
		projects:           projects,
		projectPicker:      newProjectPicker(projects, project1.ID),
		activeProject:      project1,
		focusDuration:      time.Second * 10,
		shortBreakDuration: time.Second * 10,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'p'})

	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyDown})

	got = updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	got = updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: 'n'})

	got = updated.(model)

	if got.session.Kind() != timer.ShortBreak {
		t.Fatalf("expected kind: %v, got: %v", timer.ShortBreak, got.session.Kind())
	}

	got.session = completedSession(timer.ShortBreak, time.Second)

	updated, _ = got.Update(tea.KeyPressMsg{Code: 'n'})

	got = updated.(model)

	if got.session.Kind() != timer.Focus {
		t.Fatalf("expected kind: %v, got: %v", timer.Focus, got.session.Kind())
	}

	if got.sessionProjectID != project2.ID {
		t.Fatalf("sessionProjectID: %v, project: %v", got.sessionProjectID, project2.ID)
	}
}

func TestCreatingProjectAfterCompletionSwitchesWithoutStartingSession(t *testing.T) {
	store := project.NewStore(filepath.Join(t.TempDir(), "projects.csv"))

	project1, err := store.Create("SkyTUI")
	if err != nil {
		t.Fatalf("error occurred: %v", err)
	}

	originalSession := completedSession(timer.Focus, time.Minute)
	projects := []project.Project{project1}
	m := model{
		projectStore:  store,
		projects:      projects,
		projectPicker: newProjectPicker(projects, project1.ID),
		session:       originalSession,
		screen:        dashboardScreen,
		activeProject: project1,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'p'})

	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: 'n'})

	got = updated.(model)

	got.projectPicker.input.SetValue("Spreadlane")

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	got = updated.(model)

	if got.screen != dashboardScreen {
		t.Fatalf("expected to be seen dashboard")
	}

	if got.session != originalSession {
		t.Fatalf("original session should not change")
	}

	if got.activeProject.Name != "Spreadlane" {
		t.Fatalf("active project should change")
	}
	if len(got.projects) != 2 || got.projects[0] != project1 || got.projects[1] != got.activeProject {
		t.Fatalf("app projects = %#v, want the original and newly created project", got.projects)
	}
}
