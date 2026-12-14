package stream

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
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
		s.logger.Error("list streams:", slog.Any("error", err))
	}
	return streams, err
}
func (s *Service) Get(ctx context.Context, id int64) (Stream, error) {
	stream, err := s.repository.Get(ctx, id)
	if err != nil {
		s.logger.Error("get stream:", slog.Int64("id", id), slog.Any("error", err))
	}
	return stream, err
}
func (s *Service) Create(ctx context.Context, in StreamInputParams) (Stream, error) {
	if err := validateURL(in.StreamUrl); err != nil {
		s.logger.Info("create stream(invalid URL):", slog.Any("error", err))
		return Stream{}, ErrInvalidInput
	}
	stream, err := s.repository.Create(ctx, in)
	if err != nil {
		s.logger.Error("create streams:", slog.Any("error", err))
	}
	return stream, err
}
func (s *Service) Update(ctx context.Context, id int64, in UpdateStreamInputParams) (Stream, error) {
	stream, err := s.repository.Get(ctx, id)
	input := StreamInputParams{
		Name:      stream.Name,
		StreamUrl: stream.StreamUrl,
	}

	if err != nil {
		s.logger.Error("update stream:", slog.Int64("id", id), slog.Any("error", err))
		return Stream{}, err
	}

	if in.Name != nil {
		input.Name = *in.Name
	}

	if in.StreamUrl != nil {
		if err := validateURL(*in.StreamUrl); err != nil {
			s.logger.Info("create stream(invalid URL):", slog.Any("error", err))
			return Stream{}, ErrInvalidInput
		}
		input.StreamUrl = *in.StreamUrl
	}

	stream, err = s.repository.Update(ctx, id, input)
	if err != nil {
		s.logger.Error("update stream:", slog.Int64("id", id), slog.Any("error", err))
	}

	return stream, err
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	err := s.repository.Delete(ctx, id)
	if err != nil {
		s.logger.Error("delete streams:", slog.Any("error", err))
	}
	return err
}

func validateURL(streamURL string) error {
	u, err := url.ParseRequestURI(streamURL)
	if err != nil {
		return fmt.Errorf("invalid stream_url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("stream_url must use http or https")
	}
	if u.Host == "" {
		return fmt.Errorf("stream_url must include a host")
	}

	return nil
}
