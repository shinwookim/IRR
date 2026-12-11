package recording

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/shinwookim/irr/internal/database/sqlc"
)

func NewService(recorder FFmpegRecorder, queries *sqlc.Queries) *Service {
	return &Service{
		recorder: recorder,
		queries:  queries,
	}
}

func (s *Service) BeginRecording(ctx context.Context, input struct {
	Name     string
	StreamID int64
	Filepath string
	Duration time.Duration
}) (sqlc.Recording, error) {

	// TODO: check stream is valid
	//

	recording, err := s.queries.CreateRecording(ctx, sqlc.CreateRecordingParams{
		StreamID: input.StreamID,
		Name:     input.Name,
		FilePath: input.Filepath,
	})
	if err != nil {
		return sqlc.Recording{}, fmt.Errorf("create recording: %w", err)

	}

	stream, err := s.queries.GetStream(ctx, input.StreamID)
	if err != nil {
		return sqlc.Recording{}, fmt.Errorf("get stream to record: %w", err)
	}

	startedAt := time.Now().UTC()
	if err := s.queries.StartRecording(ctx, sqlc.StartRecordingParams{
		ID: recording.ID,
		StartedAt: sql.NullTime{
			Time:  startedAt,
			Valid: true,
		},
	}); err != nil {
		return recording, fmt.Errorf("mark stream as recording: %w", err)
	}
	if err := s.recorder.Record(ctx, stream, input.Duration, input.Filepath); err != nil {
		_ = s.queries.FailRecording(context.WithoutCancel(ctx), sqlc.FailRecordingParams{ID: recording.ID, Error: sql.NullString{String: err.Error(), Valid: true}})
		return recording, fmt.Errorf("record audio: %w", err)
	}

	info, err := os.Stat(input.Filepath)
	if err != nil {
		_ = s.queries.FailRecording(context.WithoutCancel(ctx), sqlc.FailRecordingParams{ID: recording.ID, Error: sql.NullString{String: err.Error(), Valid: true}})
		return recording, fmt.Errorf("record audio: %w", err)
	}

	if err := s.queries.CompleteRecording(ctx, sqlc.CompleteRecordingParams{
		ID:          recording.ID,
		CompletedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true},
		FileSize:    sql.NullInt64{Int64: info.Size(), Valid: true},
	}); err != nil {
		return recording, fmt.Errorf("complete recording: %w", err)
	}

	return recording, nil
}
