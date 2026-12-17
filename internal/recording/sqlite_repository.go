package recording

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/shinwookim/irr/internal/database/sqlc"
)

type SQLiteRepository struct{ queries *sqlc.Queries }

func NewSQLiteRepository(queries *sqlc.Queries) *SQLiteRepository {
	return &SQLiteRepository{queries: queries}
}

func (r *SQLiteRepository) list(ctx context.Context) ([]Recording, error) {
	rows, err := r.queries.ListRecordings(ctx)
	recordings := make([]Recording, 0, len(rows))
	if err != nil {
		return recordings, err
	}

	for _, row := range rows {
		recordings = append(recordings, toModel(row))
	}
	return recordings, nil
}

func (r *SQLiteRepository) listByStream(ctx context.Context, streamID int64) ([]Recording, error) {
	rows, err := r.queries.ListRecordingsByStream(ctx, streamID)
	recordings := make([]Recording, 0, len(rows))
	if err != nil {
		return recordings, err
	}

	for _, row := range rows {
		recordings = append(recordings, toModel(row))
	}
	return recordings, nil
}

func (r *SQLiteRepository) listByStatus(ctx context.Context, status RecordingState) ([]Recording, error) {
	rows, err := r.queries.ListRecordingsByStatus(ctx, string(status))
	recordings := make([]Recording, 0, len(rows))
	if err != nil {
		return recordings, err
	}

	for _, row := range rows {
		recordings = append(recordings, toModel(row))
	}
	return recordings, nil
}

func (r *SQLiteRepository) get(ctx context.Context, id int64) (Recording, error) {
	item, err := r.queries.GetRecording(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Recording{}, ErrNotFound
		}
		return Recording{}, err
	}
	return toModel(item), nil
}
func (r *SQLiteRepository) getByScheduleAndStart(ctx context.Context, scheduleID int64, scheduledStart time.Time) (Recording, error) {
	item, err := r.queries.GetRecordingByScheduleAndStart(ctx, sqlc.GetRecordingByScheduleAndStartParams{
		ScheduleID:     scheduleID,
		ScheduledStart: scheduledStart,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Recording{}, ErrNotFound
		}
		return Recording{}, err
	}
	return toModel(item), nil
}

func (r *SQLiteRepository) create(ctx context.Context, in RecordingInputParams) (Recording, error) {
	item, err := r.queries.CreateScheduledRecording(ctx, sqlc.CreateScheduledRecordingParams{
		Name:           strings.TrimSpace(in.Name),
		StreamID:       in.StreamID,
		ScheduleID:     in.ScheduleID,
		Timezone:       in.Timezone,
		ScheduledStart: in.ScheduledStart,
		ScheduledEnd:   in.ScheduledEnd,
	})
	if err != nil {
		return Recording{}, err
	}
	return toModel(item), nil
}

func (r *SQLiteRepository) delete(ctx context.Context, id int64) error {
	rows, err := r.queries.DeleteRecording(ctx, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func toModel(r sqlc.Recording) Recording {
	return Recording{
		ID:             r.ID,
		Name:           r.Name,
		StreamID:       r.StreamID,
		ScheduleID:     r.ScheduleID,
		Status:         parseStatus(r.Status),
		ScheduledStart: r.ScheduledStart,
		ScheduledEnd:   r.ScheduledEnd,
		ActualStart:    r.ActualStart,
		ActualEnd:      r.ActualEnd,
		FilePath:       r.FilePath,
		FileSize:       r.FileSize,
		Error:          r.Error,
		CreatedAt:      r.CreatedAt,
		UpdatedAt:      r.UpdatedAt,
	}
}

func parseStatus(s string) RecordingState {
	status := RecordingState(s)
	switch status {
	case StatusScheduled, StatusStarted, StatusRecording, StatusFailed, StatusCompleted:
		return status
	default:
		return StatusFailed
	}
}
