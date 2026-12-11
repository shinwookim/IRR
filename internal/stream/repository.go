package stream

import (
	"context"

	"github.com/shinwookim/irr/internal/database/sqlc"
)

type Repository interface {
	List(ctx context.Context) ([]sqlc.Stream, error)
	Get(ctx context.Context, id int64) (sqlc.Stream, error)
	Create(ctx context.Context, in Input) (sqlc.Stream, error)
	Update(ctx context.Context, id int64, in Input) (sqlc.Stream, error)
	Delete(ctx context.Context, id int64) error
}

type StreamRepository struct{ queries *sqlc.Queries }
