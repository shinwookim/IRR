package recording

import (
	"context"
	"time"
)

type updateInput struct {
	SetRecordingState RecordingState
	FileSize          int64
	FilePath          string
	Time              time.Time
	Error             string
}

type Repository interface {
	list(ctx context.Context) ([]Recording, error)
	listByStream(ctx context.Context, streamID int64) ([]Recording, error)
	listByStatus(ctx context.Context, status RecordingState) ([]Recording, error)
	get(ctx context.Context, id int64) (Recording, error)
	getByScheduleAndStart(ctx context.Context, scheduleID int64, scheduledStart time.Time) (Recording, error)
	getDueRecordingsIDs(ctx context.Context, now time.Time, limit int64) ([]int64, error)
	create(ctx context.Context, in RecordingInputParams) (Recording, error)
	delete(ctx context.Context, id int64) error
	claimRecording(ctx context.Context, id int64) error
	updateStatus(ctx context.Context, id int64, input updateInput) error
}
