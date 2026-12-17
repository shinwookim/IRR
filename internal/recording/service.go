package recording

import (
	"context"
	"fmt"
	"log/slog"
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
