package app

import (
	"fmt"
	"log/slog"
	"slices"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/config"
	"github.com/fmo/skytui/internal/notifier"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
)

type screen int

const (
	dashboardScreen screen = iota
	projectScreen
	projectFilterScreen
	statsScreenWeekly
	statsScreenMonthly
	durationEditorScreen
	historyScreen
)

type model struct {
	settings             *config.Config
	notifier             notifier.Notifier
	progress             progress.Model
	sessionStore         *session.Store
	session              *timer.Session
	notificationsEnabled bool
	projects             []project.Project
	activeProject        project.Project
	sessionProjectID     string
	screen               screen
	width, height        int
	shortBreakDuration   time.Duration
	focusDuration        time.Duration
	successMessage       string
	sessions             []session.Record
	todaysTotal          time.Duration
	thisWeek             time.Duration
	thisMonth            time.Duration
	allTime              time.Duration
	projectFilter        session.Filter
	projectPicker        projectPicker
	projectFilterPicker  projectFilterPicker
	statsPage            statsPage
	durationEditor       durationEditor
	historyPage          historyPage
	backupStatus         backupStatus
	backupPath           string
	backupError          error
}

func New(
	sessionStore *session.Store,
	projectStore *project.Store,
	settings *config.Config,
	focusDuration,
	shortBreakDuration time.Duration,
	notificationsEnabled bool,
	notifier notifier.Notifier,
) (model, error) {
	selectedProjectID := ""
	if settings != nil {
		selectedProjectID = settings.LoadActiveProjectID()
	}

	var projects []project.Project
	if projectStore != nil {
		var err error
		projects, err = projectStore.Load()
		if err != nil {
			return model{}, err
		}
	}

	return model{
		projects:             projects,
		projectPicker:        newProjectPicker(projectStore, projects, selectedProjectID),
		settings:             settings,
		screen:               projectScreen,
		sessionStore:         sessionStore,
		projectFilter:        session.Filter{Mode: session.AllProjects},
		progress:             progress.New(progress.WithColors(sessionColor(timer.Focus))),
		focusDuration:        focusDuration,
		shortBreakDuration:   shortBreakDuration,
		notificationsEnabled: notificationsEnabled,
		notifier:             notifier,
	}, nil
}

func (m *model) startFocusSession(selected project.Project, now time.Time) tea.Cmd {
	m.activeProject = selected
	m.sessionProjectID = selected.ID
	m.session = timer.New(timer.Focus, m.focusDuration, now)
	m.progress.FullColor = sessionColor(timer.Focus)
	m.screen = dashboardScreen
	slog.Info("countdown starts", "session duration", m.session.Duration().String(), "project", selected.Name)

	return tea.Batch(m.progress.SetPercent(0), tickTime(), loadSessions())
}

func (m *model) startNextSession(now time.Time) tea.Cmd {
	kind := timer.ShortBreak
	duration := m.shortBreakDuration

	if m.session.Kind() == timer.ShortBreak {
		kind = timer.Focus
		duration = m.focusDuration
	}

	m.session = timer.New(kind, duration, now)
	if kind == timer.Focus {
		m.sessionProjectID = m.activeProject.ID
	} else {
		m.sessionProjectID = ""
	}
	m.progress.FullColor = sessionColor(kind)
	return tea.Batch(m.progress.SetPercent(0), tickTime())
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if request, ok := msg.(projectSessionCountRequested); ok {
		if !m.projectPicker.awaitingSessionCount(request.projectID) {
			return m, nil
		}
		return m, loadProjectSessionCount(m.sessionStore, request)
	}
	if result, ok := msg.(projectSessionCountResult); ok {
		picker := &m.projectPicker
		if !picker.awaitingSessionCount(result.projectID) {
			return m, nil
		}
		picker.sessionCountPending = false
		if result.err != nil {
			picker.screen = projectPickerHome
			picker.deleteProject = nil
			picker.err = fmt.Errorf("Load sessions before project deletion: %w", result.err)
		} else {
			picker.sessionNumber = result.count
		}
		return m, nil
	}

	if result, ok := msg.(projectDeletionResult); ok {
		picker := &m.projectPicker
		if !picker.deletionPending || picker.deleteProject == nil || picker.deleteProject.ID != result.projectID {
			return m, nil
		}
		picker.deletionPending = false
		if result.err != nil {
			picker.err = fmt.Errorf("Project deletion failed: %w", result.err)
			if result.historyReassigned {
				picker.err = fmt.Errorf("Sessions are now Unassigned, but project deletion failed: %w", result.err)
				return m, func() tea.Msg { return loadType{refreshHistory: true} }
			}
			return m, nil
		}
		name := picker.deleteProject.Name
		projects, err := picker.store.Load()
		if err != nil {
			projects = slices.DeleteFunc(slices.Clone(m.projects), func(p project.Project) bool { return p.ID == result.projectID })
		}
		m.projects = projects
		m.projectPicker = newProjectPicker(picker.store, m.projects, m.activeProject.ID)
		m.projectPicker.deletionMessage = fmt.Sprintf("Deleted %s. Saved sessions are Unassigned.", name)
		if err != nil {
			m.projectPicker.err = fmt.Errorf("reload projects after deletion: %w", err)
		}
		if m.projectFilter.Mode == session.OneProject && m.projectFilter.ProjectID == result.projectID {
			m.projectFilter = session.Filter{Mode: session.AllProjects}
		}
		m.projectFilterPicker = newProjectFilterPicker(m.projects, m.projectFilter, m.projectFilterPicker.returnScreen)
		return m, func() tea.Msg { return loadType{refreshHistory: true} }
	}

	if result, ok := msg.(historyBackupResult); ok {
		if result.err != nil {
			m.backupStatus = backupFailed
			m.backupPath = ""
			m.backupError = result.err
		} else if result.path != "" {
			m.backupStatus = backupSucceeded
			m.backupPath = result.path
			m.backupError = nil
		} else {
			m.backupStatus = backupEmpty
			m.backupPath = ""
			m.backupError = nil
		}
		return m, nil
	}

	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.height = size.Height
		m.width = size.Width
		contentWidth := dashboardContentWidth(dashboardWidth(m.width))
		m.progress.SetWidth(min(max(1, contentWidth-progressLabelWidth), maxProgressWidth))
	}

	if m.screen == historyScreen {
		switch msg := msg.(type) {
		case deleteRecord:
			err := m.sessionStore.Delete(msg.deleteRecord)
			if err != nil {
				slog.Error("cant delete", "error", err, "delete record", msg.deleteRecord)
				m.historyPage.deletionError = "cant delete, try later"
				return m, nil
			}
			m.successMessage = "record has deleted"
			m.screen = dashboardScreen
			return m, tea.Batch(loadSessions(), tea.Tick(time.Second*2, func(t time.Time) tea.Msg {
				return clearMsg()
			}))
		case tea.WindowSizeMsg:
			var cmd tea.Cmd
			m.historyPage, cmd = m.historyPage.Update(msg)
			return m, cmd
		case tea.KeyPressMsg:
			switch msg.String() {
			case "b":
				if m.historyPage.subpage != mainHistoryPage || m.backupStatus == backupPending {
					return m, nil
				}
				m.backupStatus = backupPending
				m.backupPath = ""
				m.backupError = nil
				return m, backupHistory(m.sessionStore)
			case "d":
				if m.backupStatus == backupPending {
					return m, nil
				}
			case "esc":
				if m.historyPage.subpage == mainHistoryPage {
					m.screen = dashboardScreen
					return m, nil
				}
			}
			var cmd tea.Cmd
			m.historyPage, cmd = m.historyPage.Update(msg)

			return m, cmd
		}
	}

	_, isKeyPress := msg.(tea.KeyPressMsg)
	_, isSessionLoad := msg.(loadType)
	if m.screen == projectScreen && (isKeyPress || (m.projectPicker.screen == creating && !isSessionLoad)) {
		if key, ok := msg.(tea.KeyPressMsg); ok {
			if m.projectPicker.deletionPending {
				return m, nil
			}
			switch key.String() {
			case "enter":
				picker := &m.projectPicker
				if picker.screen == deleteConfirm && picker.selectedButton == deleteButton && picker.deleteProject != nil {
					if picker.sessionCountPending {
						return m, nil
					}
					if m.session != nil && m.session.Status() != timer.Completed && m.sessionProjectID == picker.deleteProject.ID {
						picker.err = fmt.Errorf("Cannot delete the project of a running or paused session")
						return m, nil
					}
					configuredProject := m.settings != nil && m.settings.LoadActiveProjectID() == picker.deleteProject.ID
					if m.activeProject.ID == picker.deleteProject.ID || configuredProject {
						picker.err = fmt.Errorf("Select another project before deleting this one.")
						return m, nil
					}
					picker.deletionPending = true
					picker.err = nil
					return m, deleteProject(m.sessionStore, picker.store, picker.deleteProject.ID)
				}
			case "esc":
				if m.session != nil && m.session.Status() == timer.Completed && m.projectPicker.screen == projectPickerHome {
					m.screen = dashboardScreen

					return m, nil
				}
			}
		}

		wasCreating := m.projectPicker.screen == creating
		picker, selected, cmd := m.projectPicker.Update(msg, m.projects)
		m.projectPicker = picker

		if selected == nil {
			return m, cmd
		}

		if wasCreating {
			m.projects = append(slices.Clone(m.projects), *selected)
			m.projectPicker.cursor = len(m.projects) - 1
		}

		if m.settings != nil {
			if err := m.settings.SaveActiveProjectID(selected.ID); err != nil {
				m.projectPicker.err = err
				return m, nil
			}
		}

		if m.session != nil && m.session.Status() == timer.Completed {
			m.activeProject = *selected
			m.screen = dashboardScreen
			return m, nil
		}

		return m, m.startFocusSession(*selected, time.Now())
	}

	if m.screen == durationEditorScreen {
		if key, ok := msg.(tea.KeyPressMsg); ok {
			switch key.String() {
			case "esc":
				m.screen = dashboardScreen

				return m, nil
			}
		}

		var cmd tea.Cmd
		var focusDuration *time.Duration

		m.durationEditor, focusDuration, cmd = m.durationEditor.Update(msg)

		if focusDuration != nil {
			m.focusDuration = *focusDuration
			m.screen = dashboardScreen
			m.successMessage = fmt.Sprintf("Focus duration changed to %s", formatDuration(m.focusDuration))
			cmd = tea.Tick(time.Second*2, func(t time.Time) tea.Msg {
				return clearMsg()
			})
		}

		return m, cmd
	}

	if m.screen == projectFilterScreen {
		if key, ok := msg.(tea.KeyPressMsg); ok {
			switch key.String() {
			case "esc":
				m.screen = m.projectFilterPicker.returnScreen
				return m, nil
			case "q":
				slog.Info("closing the application")
				return m, tea.Quit
			}

			picker, selected := m.projectFilterPicker.Update(msg)
			m.projectFilterPicker = picker
			if selected != nil {
				m.projectFilter = *selected
				m.screen = picker.returnScreen
				return m, loadSessions()
			}

			return m, nil
		}
	}

	if m.screen == statsScreenWeekly || m.screen == statsScreenMonthly {
		if key, ok := msg.(tea.KeyPressMsg); ok {
			switch key.String() {
			case "esc":
				m.screen = dashboardScreen
				return m, nil
			case "m":
				m.screen = statsScreenMonthly
				return m, nil
			case "f":
				m.projectFilterPicker = newProjectFilterPicker(m.projects, m.projectFilter, m.screen)
				m.screen = projectFilterScreen
				return m, nil
			case "w":
				m.screen = statsScreenWeekly
				return m, nil
			case "q":
				slog.Info("closing the application")
				return m, tea.Quit
			}

			return m, nil
		}
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "h":
			m.screen = historyScreen
			m.historyPage = NewHistoryPage(m.sessions, m.width)
		case "d":
			if m.session.Status() != timer.Completed {
				return m, nil
			}

			m.screen = durationEditorScreen
			m.durationEditor = newDurationEditor(m.focusDuration)

			return m, m.durationEditor.input.Focus()
		case "f":
			m.projectFilterPicker = newProjectFilterPicker(m.projects, m.projectFilter, m.screen)
			m.screen = projectFilterScreen
			return m, nil
		case "n":
			if m.session.Status() != timer.Completed {
				return m, nil
			}

			cmd := m.startNextSession(time.Now())
			return m, cmd
		case "p":
			if m.session.Status() != timer.Completed {
				return m, nil
			}

			m.screen = projectScreen
		case "q":
			slog.Info("closing the application")
			return m, tea.Quit
		case "s":
			filterLabel := projectFilterLabel(m.projectFilter, m.projects)
			m.statsPage = newStatsPage(filterLabel, m.sessions, time.Now())
			m.screen = statsScreenWeekly
			return m, nil
		case "r":
			m.session.Reset(time.Now())
			cmd := m.progress.SetPercent(0.0)

			return m, cmd
		case "space":
			if m.session.Status() == timer.Completed {
				return m, nil
			}

			now := time.Now()

			if m.session.Status() == timer.Paused {
				slog.Info("starting the session again", "remaining", m.session.Remaining().String())
				m.session.Resume(now)
			} else {
				slog.Info("pausing the session", "remaining", m.session.Remaining().String())
				m.session.Pause(now)
			}
		}
	case loadType:
		records, err := m.sessionStore.Load()
		if err != nil {
			slog.Error("cant load sessions", "err", err)
			if msg.refreshHistory {
				if m.projectPicker.err != nil {
					m.projectPicker.err = fmt.Errorf("%w; reload sessions: %w", m.projectPicker.err, err)
				} else {
					m.projectPicker.err = fmt.Errorf("Reload sessions after project deletion: %w", err)
				}
				return m, nil
			}
		}
		filteredRecords := session.FilterRecords(records, m.projectFilter)
		filterLabel := projectFilterLabel(m.projectFilter, m.projects)
		m.statsPage = newStatsPage(filterLabel, filteredRecords, time.Now())
		m.sessions = filteredRecords

		m.todaysTotal = session.TodaysTotal(m.sessions)
		m.thisWeek = session.ThisWeek(m.sessions)
		m.thisMonth = session.ThisMonth(m.sessions)
		m.allTime = session.AllTime(m.sessions)
		if msg.refreshHistory {
			m.historyPage = NewHistoryPage(m.sessions, m.width)
		}
	case notificationResult:
		if msg.err != nil {
			slog.Error("cant notify", "err", msg.err)
		}
	case clearMsgType:
		m.successMessage = ""
	case tickType:
		if m.session.Status() == timer.Completed {
			return m, nil
		}

		if m.session.Status() == timer.Paused {
			return m, tickTime()
		}

		m.session.Tick(time.Now())

		if m.session.Status() == timer.Completed {
			slog.Info("countdown ends")
			cmd := m.progress.SetPercent(1)
			if m.session.Kind() == timer.Focus {
				if err := m.sessionStore.Append(time.Now(), m.session.Duration(), m.sessionProjectID); err != nil {
					slog.Error("cant append the session", "err", err)
				}
			}

			commands := []tea.Cmd{cmd, loadSessions()}
			if m.notificationsEnabled {
				commands = append(commands, notifySessionCompletion(m.notifier, m.session.Kind()))
			}

			return m, tea.Batch(commands...)
		}

		cmd := m.progress.SetPercent(m.session.Progress())

		return m, tea.Batch(cmd, tickTime())
	case progress.FrameMsg:
		var cmd tea.Cmd
		m.progress, cmd = m.progress.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m model) View() tea.View {
	if m.screen == projectScreen {
		return tea.NewView(m.projectPicker.View(m.width, m.session != nil && m.session.Status() == timer.Completed, m.projects))
	}
	if m.screen == projectFilterScreen {
		return tea.NewView(m.projectFilterPicker.View(m.width, m.session.Kind()))
	}
	if m.screen == statsScreenWeekly {
		return tea.NewView(m.statsPage.ViewWeekly(m.width))
	}
	if m.screen == statsScreenMonthly {
		return tea.NewView(m.statsPage.ViewMonthly(m.width))
	}
	if m.screen == durationEditorScreen {
		return tea.NewView(m.durationEditor.View(m.width))
	}
	if m.screen == historyScreen {
		return tea.NewView(m.historyPage.View(m.width, m.manualBackupMessage()))
	}

	return m.dashboardView()
}

type clearMsgType struct{}

type tickType struct{}

type loadType struct {
	refreshHistory bool
}

func clearMsg() tea.Msg {
	return clearMsgType(struct{}{})
}

func tickTime() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickType(struct{}{})
	})
}

func loadSessions() tea.Cmd {
	return func() tea.Msg {
		return loadType{}
	}
}
