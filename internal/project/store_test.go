package project

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCreateSavesProject(t *testing.T) {
	const name = "Project A"
	store := NewStore(filepath.Join(t.TempDir(), "projects.csv"))

	created, err := store.Create(name)
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	if created.ID == "" {
		t.Fatal("created project should have an ID")
	}

	projects, err := store.Load()
	if err != nil {
		t.Fatalf("load projects: %v", err)
	}
	if len(projects) != 1 {
		t.Fatalf("got %d projects, want 1", len(projects))
	}

	if got := projects[0]; got.ID != created.ID || got.Name != name {
		t.Errorf("saved project = %+v, want ID %q and name %q", got, created.ID, name)
	}
}

func TestSetActiveSwitchesProject(t *testing.T) {
	path := filepath.Join(t.TempDir(), "projects.csv")
	original := "project-a,Project A,true\nproject-b,Project B,false\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatalf("write projects CSV: %v", err)
	}

	store := NewStore(path)
	if err := store.SetActive("project-b"); err != nil {
		t.Fatalf("set active project: %v", err)
	}

	projects, err := store.Load()
	if err != nil {
		t.Fatalf("reload projects: %v", err)
	}
	want := []Project{
		{ID: "project-a", Name: "Project A", Active: false},
		{ID: "project-b", Name: "Project B", Active: true},
	}
	if !slices.Equal(projects, want) {
		t.Errorf("saved projects = %+v, want %+v", projects, want)
	}
}
