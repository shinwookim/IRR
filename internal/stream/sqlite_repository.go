package stream

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/shinwookim/irr/internal/database/sqlc"
)

type SQLiteRepository struct{ queries *sqlc.Queries }

func NewSQLiteRepository(queries *sqlc.Queries) *SQLiteRepository {
	return &SQLiteRepository{queries: queries}
}

func (r *SQLiteRepository) List(ctx context.Context) ([]Stream, error) {
	rows, err := r.queries.ListStreams(ctx)
	streams := make([]Stream, 0, len(rows))
	if err != nil {
		return streams, err
	}

	for _, row := range rows {
		streams = append(streams, toModel(row))
	}
	return streams, nil
}

func (r *SQLiteRepository) Get(ctx context.Context, id int64) (Stream, error) {
	item, err := r.queries.GetStream(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Stream{}, ErrNotFound
		}
		return Stream{}, err
	}
	return toModel(item), nil
}
func (r *SQLiteRepository) Create(ctx context.Context, in StreamInputParams) (Stream, error) {
	item, err := r.queries.CreateStream(ctx, sqlc.CreateStreamParams{
		Name:      strings.TrimSpace(in.Name),
		StreamUrl: strings.TrimSpace(in.StreamUrl),
	})
	if err != nil {
		return Stream{}, err
	}
	return toModel(item), nil
}
func (r *SQLiteRepository) Update(ctx context.Context, id int64, in StreamInputParams) (Stream, error) {
	item, err := r.queries.UpdateStream(ctx, sqlc.UpdateStreamParams{
		ID:        id,
		Name:      strings.TrimSpace(in.Name),
		StreamUrl: strings.TrimSpace(in.StreamUrl),
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Stream{}, ErrNotFound
		}
		return Stream{}, err
	}
	return toModel(item), nil
}
func (r *SQLiteRepository) Delete(ctx context.Context, id int64) error {
	rows, err := r.queries.DeleteStream(ctx, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func toModel(s sqlc.Stream) Stream {
	return Stream{
		ID:        s.ID,
		Name:      s.Name,
		StreamUrl: s.StreamUrl,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}
