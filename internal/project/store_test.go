package project

import (
	"database/sql"
	"path/filepath"
	"slices"
	"testing"

	"github.com/fmo/skytui/v2/internal/storage"
)

func TestCreateSavesProject(t *testing.T) {
	const name = "Project A"
	store := NewStore(openTestDatabase(t))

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
	db := openTestDatabase(t)
	const projectAID = "eac427f4-027a-4ab3-809a-e106680fbced"
	const projectBID = "c5b3a9e6-b62e-4f51-9cf4-fb1dc4237a36"
	if _, err := db.Exec("INSERT INTO projects (id, name, active) VALUES (?, 'Project A', 1), (?, 'Project B', 0)", projectAID, projectBID); err != nil {
		t.Fatalf("save initial projects: %v", err)
	}

	store := NewStore(db)
	if err := store.SetActive(projectBID); err != nil {
		t.Fatalf("set active project: %v", err)
	}

	projects, err := store.Load()
	if err != nil {
		t.Fatalf("reload projects: %v", err)
	}
	want := []Project{
		{ID: projectAID, Name: "Project A", Active: false},
		{ID: projectBID, Name: "Project B", Active: true},
	}
	if !slices.Equal(projects, want) {
		t.Errorf("saved projects = %+v, want %+v", projects, want)
	}
}

func TestLoadRejectsInvalidProjectID(t *testing.T) {
	db := openTestDatabase(t)
	if _, err := db.Exec("INSERT INTO projects (id, name) VALUES ('project-a', 'Project A')"); err != nil {
		t.Fatalf("save invalid project: %v", err)
	}
	if _, err := NewStore(db).Load(); err == nil {
		t.Error("loading a project with a non-UUID ID should fail")
	}
}

func openTestDatabase(t *testing.T) *sql.DB {
	t.Helper()
	db, err := storage.Open(filepath.Join(t.TempDir(), "skytui.db"))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
