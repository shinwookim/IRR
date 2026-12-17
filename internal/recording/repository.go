package recording

import (
	"context"
	"time"
)

type Repository interface {
	create(ctx context.Context, in RecordingInputParams) (Recording, error)
	getByScheduleAndStart(ctx context.Context, scheduleID int64, scheduledStart time.Time) (Recording, error)
}
