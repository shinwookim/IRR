package stream

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/shinwookim/irr/internal/database/sqlc"
)

var ErrNotFound = errors.New("station not found")

type Repository struct{ queries *sqlc.Queries }

func NewRepository(queries *sqlc.Queries) *Repository { return &Repository{queries: queries} }

type Input struct {
	Name      string `json:"name"`
	StreamURL string `json:"stream_url"`
}

func (r *Repository) List(ctx context.Context) ([]sqlc.Stream, error) {
	streams, err := r.queries.ListStreams(ctx)
	if err != nil {
		return nil, err
	}
	return streams, nil
}
func (r *Repository) Get(ctx context.Context, id int64) (sqlc.Stream, error) {
	stream, err := r.queries.GetStream(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.Stream{}, ErrNotFound
		}
		return sqlc.Stream{}, err
	}
	return stream, nil
}
func (r *Repository) Create(ctx context.Context, in Input) (sqlc.Stream, error) {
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
func (r *Repository) Update(ctx context.Context, id int64, in Input) (sqlc.Stream, error) {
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
func (r *Repository) Delete(ctx context.Context, id int64) error {
	rows, err := r.queries.DeleteStream(ctx, id)
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

var _ StreamRepository = (*Repository)(nil)
