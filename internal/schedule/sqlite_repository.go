package schedule

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shinwookim/irr/internal/database/sqlc"
	sqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type SQLiteRepository struct{ queries *sqlc.Queries }

func NewSQLiteRepository(queries *sqlc.Queries) *SQLiteRepository {
	return &SQLiteRepository{queries: queries}
}

func (r *SQLiteRepository) list(ctx context.Context) ([]Schedule, error) {
	rows, err := r.queries.ListSchedules(ctx)
	schedules := make([]Schedule, 0, len(rows))
	if err != nil {
		return schedules, err
	}

	for _, row := range rows {
		schedule, err := toModel(row)
		if err != nil {
			return make([]Schedule, 0), err
		}
		schedules = append(schedules, schedule)
	}
	return schedules, nil
}

func (r *SQLiteRepository) listEnabled(ctx context.Context) ([]Schedule, error) {
	rows, err := r.queries.ListEnabledSchedules(ctx)
	schedules := make([]Schedule, 0, len(rows))
	if err != nil {
		return schedules, err
	}

	for _, row := range rows {
		schedule, err := toModel(row)
		if err != nil {
			return make([]Schedule, 0), err
		}
		schedules = append(schedules, schedule)
	}
	return schedules, nil
}

func (r *SQLiteRepository) get(ctx context.Context, id int64) (Schedule, error) {
	item, err := r.queries.GetSchedule(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Schedule{}, ErrNotFound
		}
		return Schedule{}, err
	}
	schedule, err := toModel(item)
	if err != nil {
		return Schedule{}, err
	}
	return schedule, nil
}

func (r *SQLiteRepository) create(ctx context.Context, input ScheduleInputParams) (Schedule, error) {
	item, err := r.queries.CreateSchedule(ctx, sqlc.CreateScheduleParams{
		Name:            input.Name,
		StreamID:        input.StreamID,
		Recurrence:      input.Recurrence.string(),
		StartTime:       input.StartTime,
		EndTime:         input.EndTime,
		Timezone:        input.Timezone,
		StartDate:       input.StartDate,
		EndDate:         input.EndDate,
		Enabled:         input.Enabled,
		PrePaddingSecs:  input.PrePadding,
		PostPaddingSecs: input.PostPadding,
	})
	if err != nil {
		if isForeignKeyViolation(err) {
			return Schedule{}, fmt.Errorf("%w: referenced resource does not exist", ErrInvalidInput)
		}
		return Schedule{}, err
	}
	schedule, err := toModel(item)
	if err != nil {
		return Schedule{}, err
	}
	return schedule, nil
}

func (r *SQLiteRepository) update(ctx context.Context, id int64, input ScheduleInputParams) (Schedule, error) {
	item, err := r.queries.UpdateSchedule(ctx, sqlc.UpdateScheduleParams{
		Name:            strings.TrimSpace(input.Name),
		StreamID:        input.StreamID,
		Recurrence:      input.Recurrence.string(),
		StartTime:       input.StartTime,
		EndTime:         input.EndTime,
		Timezone:        input.Timezone,
		StartDate:       input.StartDate,
		EndDate:         input.EndDate,
		Enabled:         input.Enabled,
		PrePaddingSecs:  input.PrePadding,
		PostPaddingSecs: input.PostPadding,
		ID:              id,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Schedule{}, ErrNotFound
		}
		return Schedule{}, err
	}
	schedule, err := toModel(item)
	if err != nil {
		return Schedule{}, err
	}
	return schedule, nil
}

func (r *SQLiteRepository) delete(ctx context.Context, id int64) error {
	rows, err := r.queries.DeleteSchedule(ctx, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func toModel(s sqlc.Schedule) (Schedule, error) {
	startDate, err := time.Parse(time.DateOnly, s.StartDate)
	if err != nil {
		return Schedule{}, fmt.Errorf("parse start date: %w", err)
	}

	endDate, err := time.Parse(time.DateOnly, s.EndDate)
	if err != nil {
		return Schedule{}, fmt.Errorf("parse start date: %w", err)
	}

	recurrence, err := parseRecurrence(s.Recurrence)
	if err != nil {
		return Schedule{}, fmt.Errorf("parse recurrence: %w", err)
	}

	timezone, err := time.LoadLocation(s.Timezone)
	if err != nil {
		return Schedule{}, fmt.Errorf("load timezone: %w", err)
	}

	startTime, err := time.Parse(time.TimeOnly, s.StartTime)
	if err != nil {
		return Schedule{}, fmt.Errorf("parse start time: %w", err)
	}

	endTime, err := time.Parse(time.TimeOnly, s.StartTime)
	if err != nil {
		return Schedule{}, fmt.Errorf("parse end time: %w", err)
	}

	return Schedule{
		ID:          s.ID,
		Name:        s.Name,
		StreamID:    s.StreamID,
		StartDate:   startDate,
		EndDate:     endDate,
		Recurrence:  recurrence,
		Timezone:    timezone,
		StartTime:   startTime,
		EndTime:     endTime,
		Enabled:     s.Enabled,
		PrePadding:  time.Duration(s.PostPaddingSecs) * time.Second,
		PostPadding: time.Duration(s.PostPaddingSecs) * time.Second,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}, nil

}

func isForeignKeyViolation(err error) bool {
	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) {
		return sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY
	}
	return false
}
