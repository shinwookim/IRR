package recording

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

type StreamProvider interface {
	GetStreamURL(ctx context.Context, streamID int64) (string, error)
}

type Service struct {
	repository Repository
	streams    StreamProvider
	logger     *slog.Logger
}

func NewService(repository Repository, streamProvider StreamProvider, logger *slog.Logger) *Service {
	return &Service{repository: repository, streams: streamProvider, logger: logger}
}

func (s *Service) ScheduleRecording(ctx context.Context, input RecordingInputParams) (Recording, error) {
	item, err := s.repository.create(ctx, input)
	if err != nil {
		s.logger.Error("create recording:", slog.Any("error", err))
		return Recording{}, fmt.Errorf("create recording: %w", err)
	}
	return item, nil
}

func (s *Service) RecordingExists(ctx context.Context, scheduleID int64, scheduleStart time.Time) bool {
	if _, err := s.repository.getByScheduleAndStart(ctx, scheduleID, scheduleStart); err != nil && errors.Is(ErrNotFound, err) {
		return false
	}
	return true
}
