package stream

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/shinwookim/irr/internal/database/sqlc"
)

var ErrNotFound = errors.New("station not found")

type Input struct {
	Name      string `json:"name"`
	StreamURL string `json:"stream_url"`
}

func NewRepository(queries *sqlc.Queries) *StreamRepository {
	return &StreamRepository{queries: queries}
}

func (r *StreamRepository) List(ctx context.Context) ([]sqlc.Stream, error) {
	streams, err := r.queries.ListStreams(ctx)
	if err != nil {
		return nil, err
	}
	return streams, nil
}
func (r *StreamRepository) Get(ctx context.Context, id int64) (sqlc.Stream, error) {
	stream, err := r.queries.GetStream(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.Stream{}, ErrNotFound
		}
		return sqlc.Stream{}, err
	}
	return stream, nil
}
func (r *StreamRepository) Create(ctx context.Context, in Input) (sqlc.Stream, error) {
	stream, err := r.queries.CreateStream(ctx, sqlc.CreateStreamParams{
		Name:       strings.TrimSpace(in.Name),
		StreamUrl:  strings.TrimSpace(in.StreamURL),
		SourceType: "auto",
	})
	if err != nil {
		return sqlc.Stream{}, err
	}
	return stream, nil
}
func (r *StreamRepository) Update(ctx context.Context, id int64, in Input) (sqlc.Stream, error) {
	stream, err := r.queries.UpdateStream(ctx, sqlc.UpdateStreamParams{
		ID:         id,
		Name:       strings.TrimSpace(in.Name),
		StreamUrl:  strings.TrimSpace(in.StreamURL),
		SourceType: "auto",
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.Stream{}, ErrNotFound
		}
		return sqlc.Stream{}, err
	}
	return stream, nil
}
func (r *StreamRepository) Delete(ctx context.Context, id int64) error {
	rows, err := r.queries.DeleteStream(ctx, id)
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

var _ Repository = (*StreamRepository)(nil)
