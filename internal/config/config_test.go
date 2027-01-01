package config

import (
	"testing"
	"time"
)

func TestDefaultLongBreakDuration(t *testing.T) {
	cfg, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("create config: %v", err)
	}

	const want = 15 * time.Minute
	got, err := cfg.LoadLongBreakDuration()
	if err != nil {
		t.Fatalf("load long-break-duration: %v", err)
	}
	if got != want {
		t.Errorf("default long-break-duration = %s, want %s", got, want)
	}
}
