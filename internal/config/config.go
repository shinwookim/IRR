package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"
)

type Config struct {
	Addr              string
	DatabasePath      string
	LogLevel          slog.Level
	StreamTestTimeout time.Duration
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func logLevel(value string) (slog.Level, error) {
	switch value {
	case "debug":
		return slog.LevelDebug, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	case "info":
		return slog.LevelInfo, nil
	default:
		return -99, fmt.Errorf("invalid RADIO_DVR_LOG_LEVEL %q", value)
	}
}

func Load() (Config, error) {

	timeout, err := time.ParseDuration(env("IRR_STREAM_TEST_TIMEOUT", "12s"))
	if err != nil {
		return Config{}, fmt.Errorf("Invalid IRR_STREAM_TEST_TIMEOUT; requires positive duration")
	}

	logLevel, err := logLevel(strings.ToLower(env("IRR_LOG_LEVEL", "info")))
	if err != nil {
		return Config{}, err
	}
	return Config{
		Addr:              env("IRR_ADDR", ":8157"),
		DatabasePath:      env("IRR_DB_PATH", "./data/irr.db"),
		StreamTestTimeout: timeout,
		LogLevel:          logLevel,
	}, nil
}
