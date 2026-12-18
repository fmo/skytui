package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

func TestProjectFiltersRecentSessionsAndTotals(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sessions.csv")
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, now.Location())
	legacyRow := today.Add(-3*time.Minute).Format(time.RFC3339Nano) + ",10m0s\n"
	if err := os.WriteFile(path, []byte(legacyRow), 0o600); err != nil {
		t.Fatalf("write legacy session: %v", err)
	}
	store := session.NewStore(path)
	if err := store.Append(today.Add(-2*time.Minute), 20*time.Minute, "project-1"); err != nil {
		t.Fatalf("append first project session: %v", err)
	}
	if err := store.Append(today.Add(-time.Minute), 30*time.Minute, "project-10"); err != nil {
		t.Fatalf("append second project session: %v", err)
	}

	tests := []struct {
		name         string
		filter       session.Filter
		wantIDs      []string
		wantDuration time.Duration
	}{
		{
			name:         "all projects",
			filter:       session.Filter{Mode: session.AllProjects},
			wantIDs:      []string{"Unassigned", "project-1", "project-10"},
			wantDuration: time.Hour,
		},
		{
			name:         "one project",
			filter:       session.Filter{Mode: session.OneProject, ProjectID: "project-1"},
			wantIDs:      []string{"project-1"},
			wantDuration: 20 * time.Minute,
		},
		{
			name:         "unassigned",
			filter:       session.Filter{Mode: session.Unassigned},
			wantIDs:      []string{"Unassigned"},
			wantDuration: 10 * time.Minute,
		},
		{
			name:         "empty project",
			filter:       session.Filter{Mode: session.OneProject, ProjectID: "missing"},
			wantIDs:      []string{},
			wantDuration: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := model{historyStore: store, projectFilter: tt.filter}
			updated, _ := m.Update(loadType{})
			got := updated.(model)

			gotIDs := make([]string, len(got.sessions))
			for index, record := range got.sessions {
				gotIDs[index] = record.ProjectID
			}
			if !slices.Equal(gotIDs, tt.wantIDs) {
				t.Fatalf("got recent-session project IDs %#v, want %#v", gotIDs, tt.wantIDs)
			}
			if got.todaysTotal != tt.wantDuration || got.thisWeek != tt.wantDuration || got.thisMonth != tt.wantDuration || got.allTime != tt.wantDuration {
				t.Fatalf(
					"got totals today=%v week=%v month=%v all=%v, want %v",
					got.todaysTotal,
					got.thisWeek,
					got.thisMonth,
					got.allTime,
					tt.wantDuration,
				)
			}
		})
	}
}

func TestSimilarProjectNamesSelectExactProjectFilter(t *testing.T) {
	activeProject := project.Project{ID: "project-1", Name: "SkyTUI"}
	otherProject := project.Project{ID: "project-2", Name: "SkyTUI Outreach"}
	activeSession := timer.New(timer.Focus, time.Minute, time.Now())
	m := model{
		screen:           dashboardScreen,
		session:          activeSession,
		activeProject:    activeProject,
		sessionProjectID: activeProject.ID,
		projectPicker: projectPicker{projects: []project.Project{
			activeProject,
			otherProject,
		}},
		projectFilter: session.Filter{Mode: session.AllProjects},
		progress:      progress.New(progress.WithDefaultBlend()),
	}

	updated, _ := m.Update(tea.KeyPressMsg{Text: "f", Code: 'f'})
	got := updated.(model)
	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	got = updated.(model)
	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	got = updated.(model)
	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got = updated.(model)

	wantFilter := session.Filter{Mode: session.OneProject, ProjectID: otherProject.ID}
	if got.projectFilter != wantFilter {
		t.Fatalf("got filter %#v, want %#v", got.projectFilter, wantFilter)
	}
	if got.activeProject != activeProject || got.sessionProjectID != activeProject.ID || got.session != activeSession {
		t.Fatal("changing to a similarly named project filter changed the active session")
	}
}

func TestProjectFilterPickerViewFitsNarrowTerminal(t *testing.T) {
	picker := newProjectFilterPicker(
		[]project.Project{{ID: "project-1", Name: "A project with a name that is too long for the terminal"}},
		session.Filter{Mode: session.Unassigned},
		dashboardScreen,
	)
	view := picker.View(48, timer.Focus)

	for _, value := range []string{"Filter Project", "All Projects", "Unassigned", "[Enter] Apply", "[Esc] Cancel", "[q] Quit"} {
		if !strings.Contains(view, value) {
			t.Fatalf("filter picker does not contain %q", value)
		}
	}
	for lineNumber, line := range strings.Split(view, "\n") {
		if width := lipgloss.Width(line); width > 48 {
			t.Fatalf("line %d has width %d, terminal width is 48", lineNumber+1, width)
		}
	}
}

func TestProjectFilterPickerAppliesProjectWithoutChangingSession(t *testing.T) {
	activeProject := project.Project{ID: "project-1", Name: "SkyTUI"}
	activeSession := timer.New(timer.Focus, time.Minute, time.Now())
	m := model{
		screen:           dashboardScreen,
		session:          activeSession,
		activeProject:    activeProject,
		sessionProjectID: activeProject.ID,
		projectPicker: projectPicker{projects: []project.Project{
			activeProject,
			{ID: "project-2", Name: "Outreach"},
		}},
		projectFilter: session.Filter{Mode: session.AllProjects},
		historyStore:  session.NewStore(filepath.Join(t.TempDir(), "sessions.csv")),
		progress:      progress.New(progress.WithDefaultBlend()),
	}

	updated, _ := m.Update(tea.KeyPressMsg{Text: "f", Code: 'f'})
	got := updated.(model)
	if got.screen != projectFilterScreen {
		t.Fatal("filter control should open the project filter screen")
	}

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	got = updated.(model)
	updated, cmd := got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got = updated.(model)

	wantFilter := session.Filter{Mode: session.OneProject, ProjectID: activeProject.ID}
	if got.projectFilter != wantFilter {
		t.Fatalf("got filter %#v, want %#v", got.projectFilter, wantFilter)
	}
	if got.screen != dashboardScreen {
		t.Fatal("applying a filter should return to the dashboard")
	}
	if got.activeProject != activeProject || got.sessionProjectID != activeProject.ID || got.session != activeSession {
		t.Fatal("applying a project filter changed the active session")
	}
	if cmd == nil {
		t.Fatal("applying a filter should reload history")
	}
}

func TestProjectFilterPickerCancelPreservesFilter(t *testing.T) {
	current := session.Filter{Mode: session.Unassigned}
	m := model{
		screen:        dashboardScreen,
		session:       timer.New(timer.Focus, time.Minute, time.Now()),
		projectFilter: current,
		projectPicker: projectPicker{projects: []project.Project{{ID: "project-1", Name: "SkyTUI"}}},
		progress:      progress.New(progress.WithDefaultBlend()),
	}

	updated, _ := m.Update(tea.KeyPressMsg{Text: "f", Code: 'f'})
	got := updated.(model)
	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	got = updated.(model)

	if got.screen != dashboardScreen {
		t.Fatal("canceling the filter should return to the dashboard")
	}
	if got.projectFilter != current {
		t.Fatalf("got filter %#v, want unchanged filter %#v", got.projectFilter, current)
	}
}

func TestTimerContinuesWhileProjectFilterIsOpen(t *testing.T) {
	now := time.Now()
	m := model{
		screen:        projectFilterScreen,
		session:       timer.New(timer.Focus, time.Minute, now.Add(-15*time.Second)),
		projectFilter: session.Filter{Mode: session.AllProjects},
		progress:      progress.New(progress.WithDefaultBlend()),
	}

	updated, cmd := m.Update(tickType{})
	got := updated.(model)

	if got.screen != projectFilterScreen {
		t.Fatal("timer tick should not close the project filter")
	}
	if got.session.Remaining() != 45*time.Second {
		t.Fatalf("got remaining %v, want 45s", got.session.Remaining())
	}
	if cmd == nil {
		t.Fatal("timer should schedule another tick while the filter is open")
	}
}

func TestProjectFilterOpensFromWeeklyStats(t *testing.T) {
	m := model{
		screen: statsScreenWeekly,
		projectPicker: projectPicker{
			projects: []project.Project{
				{ID: "skytui", Name: "SkyTUI"},
			},
		},
		projectFilter: session.Filter{
			Mode: session.AllProjects,
		},
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'f'})

	got := updated.(model)

	if got.screen != projectFilterScreen {
		t.Fatal("project filter should open from weekly statistics")
	}

	if len(got.projectFilterPicker.options) != 3 {
		t.Fatalf("expected project length: %d, got: %d", 3, len(got.projectFilterPicker.options))
	}
}

func TestProjectFilterApplyReturnsToWeeklyStats(t *testing.T) {
	m := model{
		screen: statsScreenWeekly,
		projectPicker: projectPicker{
			projects: []project.Project{
				{ID: "skytui", Name: "SkyTUI"},
			},
		},
		projectFilter: session.Filter{Mode: session.AllProjects},
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'f'})

	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyDown})

	got = updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	got = updated.(model)

	if got.screen != statsScreenWeekly {
		t.Fatal("applying project filter should return to weekly statistics")
	}
}

func TestProjectFilterCancelReturnsToWeeklyStats(t *testing.T) {
	m := model{
		screen:        statsScreenWeekly,
		projectFilter: session.Filter{Mode: session.AllProjects},
		projectPicker: projectPicker{
			projects: []project.Project{
				{ID: "skytui", Name: "SkyTUI"},
			}},
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'f'})

	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyDown})

	got = updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEsc})

	got = updated.(model)

	if got.screen != statsScreenWeekly {
		t.Fatalf("escaping filter should go back to weekly stats, but the screen is: %d", got.screen)
	}

	if got.projectFilter.Mode != session.AllProjects {
		t.Fatal("filter should be unchanged")
	}
}

func TestProjectFilterApplyReturnsToMonthlyStats(t *testing.T) {
	m := model{
		screen:        statsScreenMonthly,
		projectFilter: session.Filter{Mode: session.AllProjects},
		projectPicker: projectPicker{
			projects: []project.Project{
				{ID: "skytui", Name: "SkyTUI"},
			},
		},
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'f'})
	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	got = updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got = updated.(model)

	if got.screen != statsScreenMonthly {
		t.Fatal("expected screen should be monthly")
	}

	want := session.Filter{
		Mode:      session.OneProject,
		ProjectID: "skytui",
	}

	if got.projectFilter != want {
		t.Fatalf("project filter expected: %#v got: %#v", want, got.projectFilter)
	}
}

func TestProjectFilterCancelReturnsToMonthlyStats(t *testing.T) {
	m := model{
		screen: statsScreenMonthly,
		projectPicker: projectPicker{
			projects: []project.Project{
				{ID: "skytui", Name: "SkyTUI"},
				{ID: "project-2", Name: "Project 2"},
			},
		},
		projectFilter: session.Filter{
			Mode:      session.OneProject,
			ProjectID: "skytui",
		},
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'f'})
	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyDown})

	got = updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEsc})

	got = updated.(model)

	if got.screen != statsScreenMonthly {
		t.Fatalf("expected screen: %v, got: %v", statsScreenMonthly, got.screen)
	}

	want := session.Filter{
		Mode:      session.OneProject,
		ProjectID: "skytui",
	}

	if got.projectFilter != want {
		t.Fatalf("expected project: %#v, got: %#v", want, got.projectFilter)
	}
}
