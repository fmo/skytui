package main

import (
	"log"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/fmo/skytui/v2/cmd"
	"github.com/fmo/skytui/v2/internal/apppaths"
	"github.com/fmo/skytui/v2/internal/config"
	"github.com/fmo/skytui/v2/internal/notifier"
)

func main() {
	paths, err := apppaths.Resolve()
	if err != nil {
		log.Fatalf("cant resolve application paths: %v", err)
	}

	if err := os.MkdirAll(filepath.Dir(paths.LogFile), 0o700); err != nil {
		log.Fatalf("cant create logs directory: %v", err)
	}

	logFile, err := os.OpenFile(paths.LogFile, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		log.Fatalf("cant open log file: %v", err)
	}
	defer logFile.Close()

	logger := slog.New(slog.NewTextHandler(logFile, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelDebug,
	}))
	slog.SetDefault(logger)
	logger.Info("starting SkyTUI application")

	configDir := filepath.Dir(paths.ConfigFile)
	for _, dir := range []string{configDir, filepath.Dir(paths.DatabaseFile)} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			logger.Error("cant create application directory", "path", dir, "err", err)
			os.Exit(1)
		}
	}

	cfg, err := config.New(configDir)
	if err != nil {
		logger.Error("cant load configuration", "err", err)
		os.Exit(1)
	}

	defaultFocusDuration, err := cfg.LoadDefaultFocusDuration()
	if err != nil {
		logger.Error("cant load configuration", "err", err)
		os.Exit(1)
	}

	shortBreakDuration, err := cfg.LoadShortBreakDuration()
	if err != nil {
		logger.Error("cant load configuration", "err", err)
		os.Exit(1)
	}
	longBreakDuration, err := cfg.LoadLongBreakDuration()
	if err != nil {
		logger.Error("cant load configuration", "err", err)
		os.Exit(1)
	}
	pomodorosPerCycle, err := cfg.LoadPomodorosPerCycle()
	if err != nil {
		logger.Error("cant load configuration", "err", err)
		os.Exit(1)
	}
	notificationsEnabled := cfg.LoadNotificationsEnabled()

	rootCmd := cmd.NewRootCommand(paths.DatabaseFile, defaultFocusDuration, shortBreakDuration, longBreakDuration, pomodorosPerCycle, notificationsEnabled, notifier.New())
	if err := rootCmd.Execute(); err != nil {
		logFile.Close()
		log.Fatalf("cant run the command: %v", err)
	}
}
