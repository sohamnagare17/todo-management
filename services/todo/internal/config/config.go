// Package config loads service settings from environment variables, which
// Kubernetes fills from ConfigMaps and Secrets (ARC-12).
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds the settings every service needs.
type Config struct {
	Port            int
	LogLevel        slog.Level
	ShutdownTimeout time.Duration
	// DBPath is the SQLite file (ARC-7); empty means the service default.
	DBPath string
	// ValkeyAddr (host:port) and ValkeyPassword reach Valkey (ARC-8). The password is never logged.
	ValkeyAddr     string
	ValkeyPassword string
	// ServiceSecret authenticates internal cluster-only calls (ARC-4). Never logged.
	ServiceSecret string
}

// Load reads the configuration from the environment. requireSecret makes
// SERVICE_SECRET mandatory for services that receive internal calls.
func Load(getenv func(string) string, requireSecret bool) (Config, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	c := Config{Port: 8080, LogLevel: slog.LevelInfo, ShutdownTimeout: 15 * time.Second}

	if v := getenv("PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			return Config{}, fmt.Errorf("PORT must be a number between 1 and 65535, got %q", v)
		}
		c.Port = p
	}
	if v := getenv("LOG_LEVEL"); v != "" {
		if err := c.LogLevel.UnmarshalText([]byte(strings.ToUpper(v))); err != nil {
			return Config{}, fmt.Errorf("LOG_LEVEL must be debug, info, warn or error, got %q", v)
		}
	}
	if v := getenv("SHUTDOWN_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT must be a positive duration such as 15s, got %q", v)
		}
		c.ShutdownTimeout = d
	}
	c.DBPath = getenv("DB_PATH")
	c.ValkeyAddr = getenv("VALKEY_ADDR")
	if c.ValkeyAddr == "" {
		c.ValkeyAddr = "localhost:6379"
	}
	c.ValkeyPassword = getenv("VALKEY_PASSWORD")
	c.ServiceSecret = getenv("SERVICE_SECRET")
	if requireSecret && len(c.ServiceSecret) < 32 {
		return Config{}, fmt.Errorf("SERVICE_SECRET must be set and at least 32 characters")
	}
	return c, nil
}
