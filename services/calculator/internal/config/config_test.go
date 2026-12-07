package config

import (
	"log/slog"
	"testing"
	"time"
)

func env(vars map[string]string) func(string) string {
	return func(key string) string { return vars[key] }
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(env(nil))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg != Default() {
		t.Errorf("Load() = %+v, want defaults %+v", cfg, Default())
	}
}

func TestLoadOverrides(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"PORT":              "9090",
		"LOG_LEVEL":         "debug",
		"REQUEST_TIMEOUT":   "2s",
		"SHUTDOWN_TIMEOUT":  "1m",
		"MAX_REQUEST_BYTES": "1024",

		"PRECISION":             "16",
		"MAX_EXPRESSION_LENGTH": "200",
		"MAX_NESTING_DEPTH":     "20",
	}))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := Config{
		Port:            9090,
		LogLevel:        slog.LevelDebug,
		RequestTimeout:  2 * time.Second,
		ShutdownTimeout: time.Minute,
		MaxRequestBytes: 1024,

		Precision:           16,
		MaxExpressionLength: 200,
		MaxNestingDepth:     20,
	}
	if cfg != want {
		t.Errorf("Load() = %+v, want %+v", cfg, want)
	}
}

func TestLoadInvalid(t *testing.T) {
	tests := []struct {
		name string
		key  string
		val  string
	}{
		{"port not a number", "PORT", "abc"},
		{"port out of range", "PORT", "70000"},
		{"unknown log level", "LOG_LEVEL", "verbose"},
		{"bad request timeout", "REQUEST_TIMEOUT", "soon"},
		{"zero shutdown timeout", "SHUTDOWN_TIMEOUT", "0s"},
		{"negative body limit", "MAX_REQUEST_BYTES", "-1"},
		{"zero precision", "PRECISION", "0"},
		{"precision too large", "PRECISION", "5000"},
		{"expression length not a number", "MAX_EXPRESSION_LENGTH", "long"},
		{"zero nesting depth", "MAX_NESTING_DEPTH", "0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Load(env(map[string]string{tt.key: tt.val})); err == nil {
				t.Errorf("Load(%s=%q) error = nil, want error", tt.key, tt.val)
			}
		})
	}
}
