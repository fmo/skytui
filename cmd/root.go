package cmd

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/app"
	"github.com/fmo/skytui/v2/internal/notifier"
	"github.com/fmo/skytui/v2/internal/project"
	"github.com/fmo/skytui/v2/internal/session"
	"github.com/fmo/skytui/v2/internal/storage"
	"github.com/spf13/cobra"
)

func NewRootCommand(databasePath string, defaultFocusDuration, shortBreakDuration, longBreakDuration time.Duration, pomodorosPerCycle int, notificationsEnabled bool, notifier notifier.Notifier) *cobra.Command {
	return &cobra.Command{
		Use:     "skytui",
		Short:   "Execute SkyTUI Dashboard",
		Version: "v2.4.0",
		RunE: func(*cobra.Command, []string) error {
			db, err := storage.Open(databasePath)
			if err != nil {
				return err
			}
			defer db.Close()

			m := app.New(
				session.NewStore(db),
				project.NewStore(db),
				storage.NewTimerStateStore(db),
				defaultFocusDuration,
				shortBreakDuration,
				longBreakDuration,
				pomodorosPerCycle,
				notificationsEnabled,
				notifier,
			)
			_, err = tea.NewProgram(m).Run()
			return err
		},
	}
}
