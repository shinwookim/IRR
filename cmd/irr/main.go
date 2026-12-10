package main

import (
	"log/slog"
	"os"

	"github.com/shinwookim/irr/internal/config"
)

func main() {
	if err := run(); err != nil {
		slog.Error("IRR stopped due to an error", slog.Any("error", err))
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	logger.Info("IRR is listening", "addr", cfg.Addr, "database", cfg.DatabasePath)
	return nil
}
