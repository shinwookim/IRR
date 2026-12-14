package schedule

import (
	"context"
)

type Repository interface {
	list(ctx context.Context) ([]Schedule, error)
	listEnabled(ctx context.Context) ([]Schedule, error)
	get(ctx context.Context, id int64) (Schedule, error)
	create(ctx context.Context, input ScheduleInputParams) (Schedule, error)
	update(ctx context.Context, id int64, input ScheduleInputParams) (Schedule, error)
	delete(ctx context.Context, id int64) error
}
