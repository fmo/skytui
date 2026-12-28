package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/fmo/skytui/internal/project"
)

func TestFirstFocusSessionUsesSavedActiveProject(t *testing.T) {
	path := filepath.Join(t.TempDir(), "projects.csv")
	const savedProjects = "project-a,Project A,false\nproject-b,Project B,true\n"
	if err := os.WriteFile(path, []byte(savedProjects), 0o600); err != nil {
		t.Fatalf("write projects CSV: %v", err)
	}
	m := New(nil, project.NewStore(path), 25*time.Minute, 5*time.Minute, false, nil)

	startup := m.Init()
	if startup == nil {
		t.Fatal("the app should return a startup command")
	}
	updated, _ := m.Update(startup())

	if got := updated.(model).sessionProjectID; got != "project-b" {
		t.Fatalf("first session project ID = %q, want %q", got, "project-b")
	}
}
