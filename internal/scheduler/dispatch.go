package scheduler

import (
	"context"
	"errors"
	"time"
)

func (s *Scheduler) dispatch(ctx context.Context, t time.Time) error {
	ids, err := s.recordings.GetDueRecordings(ctx, t, s.dispatchLimit)
	if err != nil {
		return err
	}

	var dispatchErrors []error
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return errors.Join(append(dispatchErrors, err)...)
		}

		if _, err := s.recordings.Start(ctx, id); err != nil {
			s.logger.Error("failed to start recording", "recording_id", id, "error", err)
			continue
		}
		s.logger.Info("dispatched recording", "recording_id", id)
	}
	return errors.Join(dispatchErrors...)
}
