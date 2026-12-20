package cmd

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fmo/skytui/internal/app"
	"github.com/fmo/skytui/internal/config"
	"github.com/fmo/skytui/internal/notifier"
	"github.com/fmo/skytui/internal/project"
	"github.com/fmo/skytui/internal/session"
	"github.com/spf13/cobra"
)

func newRootCmd(
	sessionStore *session.Store,
	projectStore *project.Store,
	settings *config.Config,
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

			if focusDuration < time.Second || focusDuration%time.Second != 0 {
				return fmt.Errorf("duration should be at least 1 second and use whole seconds: %v", focusDuration)
			}

			m, err := app.New(sessionStore, projectStore, settings, focusDuration, shortBreakDuration, notificationsEnabled, notifier)
			if err != nil {
				return fmt.Errorf("load projects: %w", err)
			}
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
	projectStore *project.Store,
	settings *config.Config,
	defaultFocusDuration,
	shortBreakDuration time.Duration,
	notificationsEnabled bool,
	notifier notifier.Notifier,
) error {
	if err := newRootCmd(
		sessionStore,
		projectStore,
		settings,
		defaultFocusDuration,
		shortBreakDuration,
		notificationsEnabled,
		notifier).Execute(); err != nil {
		return err
	}

	return nil
}
