package cmd

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/app"
	"github.com/fmo/skytui/internal/notifier"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
	"github.com/spf13/cobra"
)

func NewRootCommand(sessionStore *session.Store, projectStore *project.Store, defaultFocusDuration, shortBreakDuration time.Duration, notificationsEnabled bool, notifier notifier.Notifier) *cobra.Command {
	var focusDuration time.Duration

	rootCmd := &cobra.Command{
		Use:     "skytui",
		Short:   "Execute SkyTUI Dashboard",
		Version: "v2.0.0",
		RunE: func(*cobra.Command, []string) error {
			if err := timer.ValidateDuration(focusDuration); err != nil {
				return fmt.Errorf("%w: %v", err, focusDuration)
			}

			m := app.New(sessionStore, projectStore, focusDuration, shortBreakDuration, notificationsEnabled, notifier)
			_, err := tea.NewProgram(m).Run()
			return err
		},
	}

	rootCmd.Flags().DurationVar(&focusDuration, "duration", defaultFocusDuration, "pomodoro focus duration")
	return rootCmd
}
