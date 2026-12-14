package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shinwookim/irr/internal/config"
	"github.com/shinwookim/irr/internal/database"
	"github.com/shinwookim/irr/internal/database/sqlc"
	"github.com/shinwookim/irr/internal/schedule"
	"github.com/shinwookim/irr/internal/server"
	"github.com/shinwookim/irr/internal/stream"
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

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer func() {
		_ = db.Close()
	}()
	queries := sqlc.New(db)

	streamRepository := stream.NewSQLiteRepository(queries)
	streamService := stream.NewService(streamRepository, logger)
	streamHandler := stream.NewHandler(streamService)

	scheduleRepository := schedule.NewSQLiteRepository(queries)
	scheduleService := schedule.NewService(scheduleRepository, logger)
	scheduleHandler := schedule.NewHandler(scheduleService)

	api := server.New(server.APIHandlers{
		StreamHandler:   streamHandler,
		ScheduleHandler: scheduleHandler}, logger)
	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("IRR API server is listening", "addr", cfg.Addr, "database", cfg.DatabasePath)
		errCh <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		logger.Info("Stopping API server")
		return httpServer.Shutdown(shutdownCtx)
	}
}
