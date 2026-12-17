package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/shinwookim/irr/internal/recording"
	"github.com/shinwookim/irr/internal/schedule"
)

func (s *Scheduler) materialize(ctx context.Context, t time.Time) error {
	s.logger.Info("scheduler began materialization")

	schedules, err := s.schedules.ListEnabled(ctx)
	if err != nil {
		slog.Error("getting enabled schedules", slog.Any("error", err))
		return fmt.Errorf("list enabled schedules: %w", err)
	}

	from := t.Add(-1 * s.lookback)
	until := t.Add(s.horizon)
	for _, sch := range schedules {
		if err := s.materializeSchedule(ctx, sch, from, until); err != nil {
			slog.Error("getting enabled schedules id", slog.Any("id", sch.ID), slog.Any("error", err))
			return fmt.Errorf("materialize schedule %d: %w", sch.ID, err)
		}
	}
	return nil
}

func (s *Scheduler) materializeSchedule(ctx context.Context, sch schedule.Schedule, from time.Time, until time.Time) error {
	loc := sch.Timezone
	from = from.In(loc)
	until = until.In(loc)

	for t := from; !t.After(until); t = t.AddDate(0, 0, 1) {
		if err := ctx.Err(); err != nil {
			return err
		}

		occurs, err := schedule.OccursOn(sch, t)
		if err != nil {
			return err
		}

		if !occurs {
			continue
		}

		scheduledStartTime := sch.StartTime.Add(-time.Duration(sch.PrePadding) * time.Second)
		scheduledEndTime := sch.EndTime.Add(time.Duration(sch.PostPadding) * time.Second)

		scheduledStart := time.Date(t.Year(), t.Month(), t.Day(), scheduledStartTime.Hour(), scheduledStartTime.Minute(), scheduledStartTime.Second(), 0, loc)
		scheduledEnd := time.Date(t.Year(), t.Month(), t.Day(), scheduledEndTime.Hour(), scheduledEndTime.Minute(), scheduledEndTime.Second(), 0, loc)

		if time.Now().In(loc).After(scheduledEnd) {
			continue
		}

		if s.recordings.RecordingExists(ctx, sch.ID, scheduledStart) {
			continue
		}

		// special case: recording cross mid night
		if !scheduledEnd.After(scheduledStart) {
			scheduledEnd = scheduledEnd.AddDate(0, 0, 1)
		}

		if _, err := s.recordings.ScheduleRecording(ctx, recording.RecordingInputParams{
			Name:           fmt.Sprintf("[%s] %s", t.Format(time.DateOnly), sch.Name),
			StreamID:       sch.StreamID,
			ScheduleID:     sch.ID,
			ScheduledStart: scheduledStart,
			ScheduledEnd:   scheduledEnd,
			Timezone:       sch.Timezone.String(),
		}); err != nil {
			return err
		}
	}
	return nil
}
