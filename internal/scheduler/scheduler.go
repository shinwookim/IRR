package scheduler

import (
	"context"
	"log/slog"
	"time"

	"github.com/shinwookim/irr/internal/recording"
	"github.com/shinwookim/irr/internal/schedule"
)

type Scheduler struct {
	schedules  *schedule.Service
	recordings *recording.Service

	interval      time.Duration
	logger        *slog.Logger
	dispatchLimit int64

	lookback time.Duration
	horizon  time.Duration
}

func New(scheduleService *schedule.Service, recordingService *recording.Service, intervalSecs int64, dispatchLimit int64, logger *slog.Logger) *Scheduler {
	return &Scheduler{
		schedules:     scheduleService,
		recordings:    recordingService,
		interval:      time.Duration(intervalSecs) * time.Second,
		logger:        logger,
		dispatchLimit: dispatchLimit,
		horizon:       7 * 24 * time.Hour,
		lookback:      5 * time.Minute,
	}
}

func (s *Scheduler) Run(ctx context.Context) error {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := s.reconcile(ctx); err != nil {
				s.logger.Error("reconciliation failed", slog.Any("error", err))
			}
		}
	}
}

func (s *Scheduler) reconcile(ctx context.Context) error {
	if err := s.materialize(ctx, time.Now()); err != nil {
		s.logger.Error("error during materialization: ", slog.Any("error", err))
		return err
	}
	if err := s.dispatch(ctx, time.Now()); err != nil {
		s.logger.Error("error during dispatch: ", slog.Any("error", err))
		return err
	}
	return nil
}
