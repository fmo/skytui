package cmd

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/app"
	"github.com/fmo/skytui/internal/notifier"
	"github.com/fmo/skytui/internal/session"
	"github.com/fmo/skytui/internal/timer"
	"github.com/spf13/cobra"
)

func newRootCmd(
	sessionStore *session.Store,
	defaultFocusDuration,
	shortBreakDuration time.Duration,
	notificationsEnabled bool,
	notifier notifier.Notifier,
) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:     "skytui",
		Short:   "Execute SkyTUI Dashboard",
		Version: "v1.6.0",
		RunE: func(cmd *cobra.Command, args []string) error {
			focusDuration, err := cmd.Flags().GetDuration("duration")
			if err != nil {
				return err
			}

			if err := timer.ValidateDuration(focusDuration); err != nil {
				return fmt.Errorf("%w: %v", err, focusDuration)
			}

			m := app.New(sessionStore, focusDuration, shortBreakDuration, notificationsEnabled, notifier)
			p := tea.NewProgram(m)
			if _, err := p.Run(); err != nil {
				return err
			}

			return nil
		},
	}

	rootCmd.Flags().Duration("duration", defaultFocusDuration, "pomodoro focus duration")

	return rootCmd
}

func Exec(
	sessionStore *session.Store,
	defaultFocusDuration,
	shortBreakDuration time.Duration,
	notificationsEnabled bool,
	notifier notifier.Notifier,
) error {
	if err := newRootCmd(
		sessionStore,
		defaultFocusDuration,
		shortBreakDuration,
		notificationsEnabled,
		notifier).Execute(); err != nil {
		return err
	}

	return nil
}
