package cmd

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/v2/internal/app"
	"github.com/fmo/skytui/v2/internal/notifier"
	"github.com/fmo/skytui/v2/internal/project"
	"github.com/fmo/skytui/v2/internal/session"
	"github.com/fmo/skytui/v2/internal/storage"
	"github.com/fmo/skytui/v2/internal/timer"
	"github.com/spf13/cobra"
)

func NewRootCommand(databasePath string, defaultFocusDuration, shortBreakDuration time.Duration, notificationsEnabled bool, notifier notifier.Notifier) *cobra.Command {
	var focusDuration time.Duration

	rootCmd := &cobra.Command{
		Use:     "skytui",
		Short:   "Execute SkyTUI Dashboard",
		Version: "v2.0.2",
		RunE: func(*cobra.Command, []string) error {
			if err := timer.ValidateDuration(focusDuration); err != nil {
				return fmt.Errorf("%w: %v", err, focusDuration)
			}

			db, err := storage.Open(databasePath)
			if err != nil {
				return err
			}
			defer db.Close()

			m := app.New(session.NewStore(db), project.NewStore(db), focusDuration, shortBreakDuration, notificationsEnabled, notifier)
			_, err = tea.NewProgram(m).Run()
			return err
		},
	}

	rootCmd.Flags().DurationVar(&focusDuration, "duration", defaultFocusDuration, "pomodoro focus duration")
	rootCmd.AddCommand(newImportCSVCommand(databasePath))
	return rootCmd
}
