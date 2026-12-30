package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/fmo/skytui/v2/internal/project"
)

const (
	projectAID = "eac427f4-027a-4ab3-809a-e106680fbced"
	projectBID = "c5b3a9e6-b62e-4f51-9cf4-fb1dc4237a36"
)

func TestFirstFocusSessionUsesSavedActiveProject(t *testing.T) {
	path := filepath.Join(t.TempDir(), "projects.csv")
	const savedProjects = projectAID + ",Project A,false\n" + projectBID + ",Project B,true\n"
	if err := os.WriteFile(path, []byte(savedProjects), 0o600); err != nil {
		t.Fatalf("write projects CSV: %v", err)
	}
	m := New(nil, project.NewStore(path), 25*time.Minute, 5*time.Minute, false, nil)

	startup := m.Init()
	if startup == nil {
		t.Fatal("the app should return a startup command")
	}
	updated, _ := m.Update(startup())

	if got := updated.(model).sessionProjectID; got != projectBID {
		t.Fatalf("first session project ID = %q, want %q", got, projectBID)
	}
}
