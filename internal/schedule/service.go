package schedule

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

type Service struct {
	repository Repository
	logger     *slog.Logger
}

func NewService(repository Repository, logger *slog.Logger) *Service {
	return &Service{repository: repository, logger: logger}
}

func (s *Service) list(ctx context.Context) ([]Schedule, error) {
	schedules, err := s.repository.list(ctx)
	if err != nil {
		s.logger.Error("list schedules:", slog.Any("error", err))
	}
	return schedules, err
}

func (s *Service) listEnabled(ctx context.Context) ([]Schedule, error) {
	schedules, err := s.repository.listEnabled(ctx)
	if err != nil {
		s.logger.Error("list schedules:", slog.Any("error", err))
	}
	return schedules, err
}

func (s *Service) get(ctx context.Context, id int64) (Schedule, error) {
	schedule, err := s.repository.get(ctx, id)
	if err != nil {
		s.logger.Error("get schedule:", slog.Int64("id", id), slog.Any("error", err))
	}
	return schedule, err
}

func (s *Service) create(ctx context.Context, in ScheduleInputParams) (Schedule, error) {
	if err := s.validateInput(in); err != nil {
		return Schedule{}, err
	}

	schedule, err := s.repository.create(ctx, in)
	if err != nil {
		s.logger.Error("create schedules:", slog.Any("error", err))
	}
	return schedule, err
}
func (s *Service) update(ctx context.Context, id int64, in UpdateScheduleInputParams) (Schedule, error) {
	schedule, err := s.repository.get(ctx, id)
	if err != nil {
		s.logger.Error("update stream:", slog.Int64("id", id), slog.Any("error", err))
		return Schedule{}, err
	}

	input := ScheduleInputParams{
		Name:        schedule.Name,
		StreamID:    schedule.StreamID,
		StartDate:   schedule.StartDate.Format(time.DateOnly),
		EndDate:     schedule.EndDate.Format(time.DateOnly),
		Recurrence:  schedule.Recurrence,
		Timezone:    schedule.Timezone.String(),
		StartTime:   schedule.StartDate.Format(time.TimeOnly),
		EndTime:     schedule.EndDate.Format(time.TimeOnly),
		Enabled:     schedule.Enabled,
		PrePadding:  int64(schedule.PrePadding / time.Second),
		PostPadding: int64(schedule.PostPadding / time.Second),
	}

	if in.Name != nil {
		input.Name = *in.Name
	}

	if in.StreamID != nil {
		input.StreamID = *in.StreamID
	}

	if in.StartDate != nil {
		input.StartDate = *in.StartDate
	}

	if in.EndDate != nil {
		input.EndDate = *in.EndDate
	}

	if in.Recurrence != nil {
		input.Recurrence = *in.Recurrence
	}

	if in.Timezone != nil {
		input.Timezone = *in.Timezone
	}

	if in.StartTime != nil {
		input.StartTime = *in.StartTime
	}

	if in.EndTime != nil {
		input.EndTime = *in.EndTime
	}

	if in.Enabled != nil {
		input.Enabled = *in.Enabled
	}

	if in.PrePadding != nil {
		input.PrePadding = *in.PrePadding
	}

	if in.PostPadding != nil {
		input.PostPadding = *in.PostPadding
	}

	schedule, err = s.repository.update(ctx, id, input)
	if err != nil {
		s.logger.Error("update stream:", slog.Int64("id", id), slog.Any("error", err))
	}

	return schedule, err
}

func (s *Service) delete(ctx context.Context, id int64) error {
	err := s.repository.delete(ctx, id)
	if err != nil {
		s.logger.Error("delete schedules:", slog.Any("error", err))
	}
	return err
}

func (s *Service) validateInput(in ScheduleInputParams) error {
	var errs []error

	if strings.TrimSpace(in.Name) == "" {
		s.logger.Info("create schedule(invalid name): name many not be empty")
		errs = append(errs, fmt.Errorf("invalid name: name many not be empty: %w", ErrInvalidInput))
	}

	if _, err := time.Parse(time.DateOnly, in.StartDate); err != nil {
		s.logger.Info("create schedule(invalid start date)")
		errs = append(errs, fmt.Errorf("invalid start date: %w", ErrInvalidInput))
	}

	if _, err := time.Parse(time.DateOnly, in.EndDate); err != nil {
		s.logger.Info("create schedule(invalid end date)")
		errs = append(errs, fmt.Errorf("invalid end date: %w", ErrInvalidInput))
	}

	if _, err := time.LoadLocation(in.Timezone); err != nil {
		s.logger.Info("create schedule(invalid timezone)")
		errs = append(errs, fmt.Errorf("invalid timezone: %w", ErrInvalidInput))
	}

	if _, err := time.Parse(time.TimeOnly, in.StartTime); err != nil {
		s.logger.Info("create schedule(invalid start time)")
		errs = append(errs, fmt.Errorf("invalid start time: %w", ErrInvalidInput))
	}

	if _, err := time.Parse(time.TimeOnly, in.EndTime); err != nil {
		s.logger.Info("create schedule(invalid end time)")
		errs = append(errs, fmt.Errorf("invalid end time: %w", ErrInvalidInput))
	}

	return errors.Join(errs...)
}
