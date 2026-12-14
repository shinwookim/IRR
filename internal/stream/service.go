package stream

import (
	"context"
	"log/slog"
)

type Service struct {
	repository Repository
	logger     *slog.Logger
}

func NewService(repository Repository, logger *slog.Logger) *Service {
	return &Service{repository: repository, logger: logger}
}

func (s *Service) List(ctx context.Context) ([]Stream, error) {
	streams, err := s.repository.List(ctx)
	if err != nil {
		s.logger.Error("listing streams:", slog.Any("error", err))
	}
	return streams, err
}
func (s *Service) Get(ctx context.Context, id int64) (Stream, error) {
	stream, err := s.repository.Get(ctx, id)
	if err != nil {
		s.logger.Error("listing streams:", slog.Any("error", err))
	}
	return stream, err
}
func (s *Service) Create(ctx context.Context, in StreamInputParams) (Stream, error) {
	stream, err := s.repository.Create(ctx, in)
	if err != nil {
		s.logger.Error("listing streams:", slog.Any("error", err))
	}
	return stream, err
}
func (s *Service) Update(ctx context.Context, id int64, in StreamInputParams) (Stream, error) {
	stream, err := s.repository.Update(ctx, id, in)
	if err != nil {
		s.logger.Error("listing streams:", slog.Any("error", err))
	}
	return stream, err
}
func (s *Service) Delete(ctx context.Context, id int64) error {
	err := s.repository.Delete(ctx, id)
	if err != nil {
		s.logger.Error("listing streams:", slog.Any("error", err))
	}
	return err
}
