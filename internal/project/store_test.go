package project

import (
	"path/filepath"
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
