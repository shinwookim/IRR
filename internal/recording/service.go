package recording

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/shinwookim/irr/internal/storage"
)

type StreamProvider interface {
	GetStreamURL(ctx context.Context, streamID int64) (string, error)
}

type Recorder interface {
	Record(ctx context.Context, streamURL string, duration int64, destPath string) error
}

type Service struct {
	repository Repository
	streams    StreamProvider
	recorder   Recorder
	storage    storage.Storage
	logger     *slog.Logger
}

func NewService(
	repository Repository,
	streamProvider StreamProvider,
	recorder Recorder,
	storage storage.Storage,
	logger *slog.Logger,
) *Service {
	return &Service{
		repository: repository,
		streams:    streamProvider,
		recorder:   recorder,
		storage:    storage,
		logger:     logger}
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

func (s *Service) list(ctx context.Context) ([]Recording, error) {
	recordings, err := s.repository.list(ctx)
	if err != nil {
		s.logger.Error("list recordings:", slog.Any("error", err))
	}
	return recordings, err
}

func (s *Service) listByStatus(ctx context.Context, status RecordingState) ([]Recording, error) {
	recordings, err := s.repository.listByStatus(ctx, status)
	if err != nil {
		s.logger.Error("list recordings:", slog.Any("error", err))
	}
	return recordings, err
}

func (s *Service) get(ctx context.Context, id int64) (Recording, error) {
	schedule, err := s.repository.get(ctx, id)
	if err != nil {
		s.logger.Error("get schedule:", slog.Int64("id", id), slog.Any("error", err))
	}
	return schedule, err
}

func (s *Service) GetDueRecordings(ctx context.Context, now time.Time, limit int64) ([]int64, error) {
	return s.repository.getDueRecordingsIDs(ctx, now, limit)
}

func (s *Service) Start(ctx context.Context, id int64) (Recording, error) {
	recording, err := s.repository.get(ctx, id)
	if err != nil {
		s.logger.Error("get recording:", slog.Int64("id", id), slog.Any("error", err))
		return Recording{}, fmt.Errorf("get recording: %w", err)
	}

	if err := s.repository.claimRecording(ctx, id); err != nil {
		s.logger.Error("claim recording:", slog.Int64("id", id), slog.Any("error", err))
		return Recording{}, fmt.Errorf("get recording: %w", err)
	}

	streamURL, err := s.streams.GetStreamURL(ctx, recording.StreamID)
	if err != nil {
		s.logger.Error("get stream url:", slog.Int64("id", recording.StreamID), slog.Any("error", err))
		return recording, fmt.Errorf("get url for stream to record: %w", err)
	}

	path, err := s.storage.CreateRecordingPath(recording.ScheduledStart, recording.ID, "mp3")
	if err != nil {
		return recording, err
	}

	startedAt := time.Now().UTC()

	if err := s.repository.updateStatus(ctx, recording.ID, updateInput{SetRecordingState: StatusRecording, Time: startedAt, FilePath: path}); err != nil {
		return recording, fmt.Errorf("update stream state to `started`: %w", err)
	}

	if err := s.recorder.Record(ctx, streamURL, recording.DurationSecs, path); err != nil {
		if logErr := s.repository.updateStatus(ctx, recording.ID, updateInput{SetRecordingState: StatusFailed, Error: fmt.Errorf("record audio: %w", err).Error()}); logErr != nil {
			return recording, errors.Join(fmt.Errorf("record audio: %w", err), fmt.Errorf("mark stream as recording: %w", err))
		}
		return recording, fmt.Errorf("record audio: %w", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		if logErr := s.repository.updateStatus(ctx, recording.ID, updateInput{SetRecordingState: StatusFailed, Error: fmt.Errorf("record audio: %w", err).Error()}); logErr != nil {
			return recording, errors.Join(fmt.Errorf("record audio: %w", err), fmt.Errorf("mark stream as recording: %w", err))
		}
		return recording, fmt.Errorf("record audio: %w", err)
	}

	if err := s.repository.updateStatus(ctx, id, updateInput{SetRecordingState: StatusCompleted, Time: time.Now(), FileSize: info.Size()}); err != nil {
		return recording, fmt.Errorf("complete recording: %w", err)
	}

	return recording, nil
}
