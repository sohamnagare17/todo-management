package config

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestLoadDefaults(t *testing.T) {
	c, err := Load(env(nil), false)
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != 8080 || c.LogLevel != slog.LevelInfo || c.ShutdownTimeout != 15*time.Second {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestLoadValues(t *testing.T) {
	c, err := Load(env(map[string]string{
		"PORT": "9000", "LOG_LEVEL": "debug", "SHUTDOWN_TIMEOUT": "5s",
		"SERVICE_SECRET": strings.Repeat("s", 32),
	}), true)
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != 9000 || c.LogLevel != slog.LevelDebug || c.ShutdownTimeout != 5*time.Second {
		t.Fatalf("unexpected config: %+v", c)
	}
}

func TestLoadErrors(t *testing.T) {
	cases := map[string]map[string]string{
		"bad port":       {"PORT": "x"},
		"port too large": {"PORT": "70000"},
		"bad level":      {"LOG_LEVEL": "loud"},
		"bad timeout":    {"SHUTDOWN_TIMEOUT": "-1s"},
	}
	for name, m := range cases {
		if _, err := Load(env(m), false); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestLoadRequiresSecret(t *testing.T) {
	if _, err := Load(env(map[string]string{"SERVICE_SECRET": "short"}), true); err == nil {
		t.Fatal("expected an error for a short secret")
	}
	if _, err := Load(env(nil), false); err != nil {
		t.Fatalf("secret must be optional when not required: %v", err)
	}
}
