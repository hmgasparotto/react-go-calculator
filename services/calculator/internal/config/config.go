// Package config loads the service configuration from environment variables.
// It is the only place that reads the environment.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"
)

// Config is the complete service configuration.
type Config struct {
	// Port the HTTP server listens on. Env: PORT (default 8080).
	Port int
	// LogLevel is the minimum log level. Env: LOG_LEVEL (debug|info|warn|error, default info).
	LogLevel slog.Level
	// RequestTimeout bounds the handling time of a single request.
	// Env: REQUEST_TIMEOUT (Go duration, default 5s).
	RequestTimeout time.Duration
	// ShutdownTimeout bounds graceful shutdown. Env: SHUTDOWN_TIMEOUT (default 10s).
	ShutdownTimeout time.Duration
	// MaxRequestBytes limits the request body size. Env: MAX_REQUEST_BYTES (default 65536).
	MaxRequestBytes int64
}

// Default returns the configuration used when no environment variable is set.
func Default() Config {
	return Config{
		Port:            8080,
		LogLevel:        slog.LevelInfo,
		RequestTimeout:  5 * time.Second,
		ShutdownTimeout: 10 * time.Second,
		MaxRequestBytes: 64 << 10,
	}
}

// Load builds a Config from the given environment lookup function
// (typically os.Getenv), starting from Default. It reports every invalid
// variable at once.
func Load(getenv func(string) string) (Config, error) {
	cfg := Default()
	var errs []error

	if v := getenv("PORT"); v != "" {
		port, err := strconv.Atoi(v)
		if err != nil || port < 1 || port > 65535 {
			errs = append(errs, fmt.Errorf("PORT: must be an integer between 1 and 65535, got %q", v))
		} else {
			cfg.Port = port
		}
	}

	if v := getenv("LOG_LEVEL"); v != "" {
		if err := cfg.LogLevel.UnmarshalText([]byte(v)); err != nil {
			errs = append(errs, fmt.Errorf("LOG_LEVEL: must be debug, info, warn or error, got %q", v))
		}
	}

	if v := getenv("REQUEST_TIMEOUT"); v != "" {
		d, err := parsePositiveDuration(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("REQUEST_TIMEOUT: %w", err))
		} else {
			cfg.RequestTimeout = d
		}
	}

	if v := getenv("SHUTDOWN_TIMEOUT"); v != "" {
		d, err := parsePositiveDuration(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT: %w", err))
		} else {
			cfg.ShutdownTimeout = d
		}
	}

	if v := getenv("MAX_REQUEST_BYTES"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 1 {
			errs = append(errs, fmt.Errorf("MAX_REQUEST_BYTES: must be a positive integer, got %q", v))
		} else {
			cfg.MaxRequestBytes = n
		}
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}
	return cfg, nil
}

func parsePositiveDuration(v string) (time.Duration, error) {
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("must be a positive duration such as 5s, got %q", v)
	}
	return d, nil
}
