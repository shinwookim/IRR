package stream

import "context"

type Repository interface {
	List(ctx context.Context) ([]Stream, error)
	Get(ctx context.Context, id int64) (Stream, error)
	Create(ctx context.Context, input StreamInputParams) (Stream, error)
	Update(ctx context.Context, id int64, input StreamInputParams) (Stream, error)
	Delete(ctx context.Context, id int64) error
}
