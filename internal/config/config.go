package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

type Config struct {
	Addr         string
	DatabasePath string
	StoragePath  string
	LogLevel     slog.Level
}

func Load() (Config, error) {
	logLevel, err := parseLogLevel(env("IRR_LOG_LEVEL", "info"))
	if err != nil {
		return Config{}, err
	}
	return Config{
		Addr:         env("IRR_ADDR", "localhost:8157"),
		DatabasePath: env("IRR_DB_PATH", "./data/irr.db"),
		StoragePath:  env("IRR_DATA_PATH", "./data/"),
		LogLevel:     logLevel,
	}, nil
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func parseLogLevel(value string) (slog.Level, error) {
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
		return -99, fmt.Errorf("invalid IRR_LOG_LEVEL %q", value)
	}
}
