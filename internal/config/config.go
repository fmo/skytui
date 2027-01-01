package config

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/fmo/skytui/v2/internal/timer"
	"github.com/spf13/viper"
)

const (
	defaultFocusDuration      = 25 * time.Minute
	defaultShortBreakDuration = 5 * time.Minute
	defaultLongBreakDuration  = 15 * time.Minute
)

type Config struct {
	viper *viper.Viper
	path  string
}

func New(appDir string) (*Config, error) {
	config := viper.New()
	config.SetConfigName("config")
	config.SetConfigType("yaml")
	config.AddConfigPath(appDir)

	config.SetDefault("default-duration", defaultFocusDuration.String())
	config.SetDefault("short-break-duration", defaultShortBreakDuration.String())
	config.SetDefault("long-break-duration", defaultLongBreakDuration.String())
	config.SetDefault("active-project-id", "")
	config.SetDefault("notifications-enabled", true)
	configPath := filepath.Join(appDir, "config.yaml")

	if err := config.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return nil, fmt.Errorf("read config: %w", err)
		}

		if err := config.SafeWriteConfigAs(configPath); err != nil {
			return nil, fmt.Errorf("create config: %w", err)
		}
	}

	return &Config{viper: config, path: configPath}, nil
}

func (c *Config) LoadActiveProjectID() string {
	return c.viper.GetString("active-project-id")
}

func (c *Config) LoadNotificationsEnabled() bool {
	return c.viper.GetBool("notifications-enabled")
}

func (c *Config) SaveActiveProjectID(id string) error {
	c.viper.Set("active-project-id", id)
	if err := c.viper.WriteConfigAs(c.path); err != nil {
		return fmt.Errorf("save active-project-id: %w", err)
	}

	return nil
}

func (c *Config) LoadDefaultFocusDuration() (time.Duration, error) {
	return c.loadDuration("default-duration")
}

func (c *Config) LoadShortBreakDuration() (time.Duration, error) {
	return c.loadDuration("short-break-duration")
}

func (c *Config) LoadLongBreakDuration() (time.Duration, error) {
	return c.loadDuration("long-break-duration")
}

func (c *Config) loadDuration(key string) (time.Duration, error) {
	duration, err := time.ParseDuration(c.viper.GetString(key))
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}

	if err := timer.ValidateDuration(duration); err != nil {
		return 0, fmt.Errorf("%s %v: %w", key, duration, err)
	}

	return duration, nil
}
