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
func (s *Service) GetStreamURL(ctx context.Context, streamID int64) (string, error) {
	stream, err := s.get(ctx, streamID)
	if err != nil {
		s.logger.Error("get stream URL:", slog.Int64("id", streamID), slog.Any("error", err))
		return "", err
	}
	return stream.StreamUrl, nil
}

func (s *Service) list(ctx context.Context) ([]Stream, error) {
	streams, err := s.repository.list(ctx)
	if err != nil {
		s.logger.Error("list streams:", slog.Any("error", err))
	}
	return streams, err
}
func (s *Service) get(ctx context.Context, id int64) (Stream, error) {
	stream, err := s.repository.get(ctx, id)
	if err != nil {
		s.logger.Error("get stream:", slog.Int64("id", id), slog.Any("error", err))
	}
	return stream, err
}
func (s *Service) create(ctx context.Context, in StreamInputParams) (Stream, error) {
	if err := validateURL(in.StreamUrl); err != nil {
		s.logger.Info("create stream(invalid URL):", slog.Any("error", err))
		return Stream{}, ErrInvalidInput
	}
	stream, err := s.repository.create(ctx, in)
	if err != nil {
		s.logger.Error("create streams:", slog.Any("error", err))
	}
	return stream, err
}
func (s *Service) update(ctx context.Context, id int64, in UpdateStreamInputParams) (Stream, error) {
	stream, err := s.repository.get(ctx, id)
	if err != nil {
		s.logger.Error("update stream:", slog.Int64("id", id), slog.Any("error", err))
		return Stream{}, err
	}

	input := StreamInputParams{
		Name:      stream.Name,
		StreamUrl: stream.StreamUrl,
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

	stream, err = s.repository.update(ctx, id, input)
	if err != nil {
		s.logger.Error("update stream:", slog.Int64("id", id), slog.Any("error", err))
	}

	return stream, err
}

func (s *Service) delete(ctx context.Context, id int64) error {
	err := s.repository.delete(ctx, id)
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
