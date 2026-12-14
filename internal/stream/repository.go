package stream

import "context"

type Repository interface {
	list(ctx context.Context) ([]Stream, error)
	get(ctx context.Context, id int64) (Stream, error)
	create(ctx context.Context, input StreamInputParams) (Stream, error)
	update(ctx context.Context, id int64, input StreamInputParams) (Stream, error)
	delete(ctx context.Context, id int64) error
}
