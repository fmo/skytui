package cmd

import (
	"strings"
	"testing"
	"time"

	"github.com/fmo/skytui/internal/session"
)

func TestRootCommandRejectsFractionalSeconds(t *testing.T) {
	cmd := newRootCmd(nil, nil, nil, 25*time.Minute, 5*time.Minute, false, nil)
	cmd.SetArgs([]string{"--duration", "1.5s"})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "whole seconds") {
		t.Fatalf("expected a whole-second duration error, got %v", err)
	}
}

func TestRootCommandVersion(t *testing.T) {
	cmd := newRootCmd(&session.Store{}, nil, nil, 25*time.Minute, 5*time.Minute, true, nil)

	if cmd.Version != "v1.6.0" {
		t.Fatalf("got version %q, want %q", cmd.Version, "v1.6.0")
	}
}
