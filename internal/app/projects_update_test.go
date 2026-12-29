package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
)

func TestProjectsPageSavesProjectOnEnter(t *testing.T) {
	const name = "Project A"
	store := project.NewStore(filepath.Join(t.TempDir(), "projects.csv"))
	m := New(nil, store, 25*time.Minute, 5*time.Minute, false, nil)

	started, _ := m.Update(m.Init()())
	updated, load := started.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	updated, _ = updated.Update(load())
	updated, _ = updated.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	editing := updated.(model)
	editing.projectPage.nameInput.SetValue(name)

	updated, cmd := editing.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("pressing Enter should return a project save command")
	}
	updated, _ = updated.Update(cmd())

	projects, err := store.Load()
	if err != nil {
		t.Fatalf("load saved projects: %v", err)
	}
	if len(projects) != 1 {
		t.Fatalf("got %d saved projects, want 1", len(projects))
	}
	if got := projects[0].Name; got != name {
		t.Errorf("saved project name = %q, want %q", got, name)
	}

	if want := "Created project: " + name; !strings.Contains(updated.View().Content, want) {
		t.Errorf("project page should show %q after saving", want)
	}
}

func TestProjectsPageIgnoresEnterWhileSaving(t *testing.T) {
	store := project.NewStore(filepath.Join(t.TempDir(), "projects.csv"))
	m := New(nil, store, 25*time.Minute, 5*time.Minute, false, nil)

	started, _ := m.Update(m.Init()())
	updated, load := started.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	updated, _ = updated.Update(load())
	updated, _ = updated.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	editing := updated.(model)
	editing.projectPage.nameInput.SetValue("Project A")
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}

	saving, cmd := editing.Update(enter)
	if cmd == nil || !saving.(model).projectPage.saving {
		t.Fatal("the first Enter should start saving")
	}
	if !strings.Contains(saving.View().Content, "Saving project...") {
		t.Error("the Projects page should show the saving message while the save is pending")
	}

	_, cmd = saving.Update(enter)
	if cmd != nil {
		t.Error("pressing Enter while a save is pending should return no command")
	}
}

func TestProjectsPageSwitchesActiveProjectOnEnter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "projects.csv")
	const initialProjects = "project-a,Project A,true\nproject-b,Project B,false\n"
	if err := os.WriteFile(path, []byte(initialProjects), 0o600); err != nil {
		t.Fatalf("write projects CSV: %v", err)
	}
	m := New(nil, project.NewStore(path), 25*time.Minute, 5*time.Minute, false, nil)

	started, _ := m.Update(m.Init()())
	updated, load := started.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	if load == nil {
		t.Fatal("opening Projects should return a load command")
	}
	updated, _ = updated.Update(load())
	updated, _ = updated.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	updated, activate := updated.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if activate == nil {
		t.Fatal("pressing Enter should return a project activation command")
	}
	updated, _ = updated.Update(activate())

	projects := updated.(model).projects
	if len(projects) != 2 {
		t.Fatalf("got %d projects, want 2", len(projects))
	}
	if projects[0].Active || !projects[1].Active {
		t.Errorf("active flags = [%t, %t], want [false, true]", projects[0].Active, projects[1].Active)
	}
}

func TestProjectsPageMovesSavedSessions(t *testing.T) {
	dir := t.TempDir()
	sessionsStore := session.NewStore(filepath.Join(dir, "sessions.csv"))
	for _, duration := range []time.Duration{22 * time.Minute, 33 * time.Minute} {
		if err := sessionsStore.Append(time.Unix(0, 0), duration, "001"); err != nil {
			t.Fatalf("save source session: %v", err)
		}
	}

	projectsPath := filepath.Join(dir, "projects.csv")
	const projects = "001,project-1,false\n002,project-2,false\n003,project-3,true\n"
	if err := os.WriteFile(projectsPath, []byte(projects), 0o600); err != nil {
		t.Fatalf("write projects CSV: %v", err)
	}
	m := New(sessionsStore, project.NewStore(projectsPath), 10*time.Minute, 2*time.Minute, false, nil)

	started, _ := m.Update(m.Init()())
	updated, load := started.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	if load == nil {
		t.Fatal("opening Projects should return a load command")
	}
	updated, _ = updated.Update(load())
	updated, _ = updated.Update(tea.KeyPressMsg{Code: 'm', Text: "m"})
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	updated, _ = updated.Update(enter) // Select project-1 as the source.
	updated, _ = updated.Update(enter) // Select project-2 as the destination.
	if content := updated.View().Content; !strings.Contains(content, "From: project-1") || !strings.Contains(content, "To: project-2") {
		t.Fatalf("move preview should show project-1 and project-2, got:\n%s", content)
	}

	updated, move := updated.Update(enter)
	if move == nil {
		t.Fatal("confirming the move should return a command")
	}
	updated, _ = updated.Update(move())
	if !strings.Contains(updated.View().Content, "Sessions moved: 2") {
		t.Error("Projects page should report that two sessions moved")
	}

	sessions, err := sessionsStore.Load()
	if err != nil {
		t.Fatalf("load moved sessions: %v", err)
	}
	if len(sessions) != 2 {
		t.Fatalf("got %d saved sessions, want 2", len(sessions))
	}
	for _, record := range sessions {
		if record.ProjectID != "002" {
			t.Errorf("session %s project ID = %q, want %q", record.RecordID, record.ProjectID, "002")
		}
	}
}
