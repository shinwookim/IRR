package mocks

import (
	"context"
	"strings"

	"github.com/shinwookim/irr/internal/database/sqlc"
	"github.com/shinwookim/irr/internal/stream"
)

type MockStreamRepository struct {
	ListFunc   func(context.Context) ([]sqlc.Stream, error)
	GetFunc    func(context.Context, int64) (sqlc.Stream, error)
	CreateFunc func(context.Context, sqlc.CreateStreamParams) (sqlc.Stream, error)
	UpdateFunc func(context.Context, sqlc.UpdateStreamParams) (sqlc.Stream, error)
	DeleteFunc func(context.Context, int64) error
}

func (m *MockStreamRepository) List(ctx context.Context) ([]sqlc.Stream, error) {
	return m.ListFunc(ctx)
}

func (m *MockStreamRepository) Get(ctx context.Context, id int64) (sqlc.Stream, error) {
	return m.GetFunc(ctx, id)
}

func (m *MockStreamRepository) Create(ctx context.Context, in stream.Input) (sqlc.Stream, error) {
	return m.CreateFunc(ctx, sqlc.CreateStreamParams{
		Name:       strings.TrimSpace(in.Name),
		StreamUrl:  strings.TrimSpace(in.StreamURL),
		SourceType: "auto",
	})
}

func (m *MockStreamRepository) Update(ctx context.Context, id int64, in stream.Input) (sqlc.Stream, error) {
	return m.UpdateFunc(ctx, sqlc.UpdateStreamParams{
		ID:         id,
		Name:       strings.TrimSpace(in.Name),
		StreamUrl:  strings.TrimSpace(in.StreamURL),
		SourceType: "auto",
	})
}

func (m *MockStreamRepository) Delete(ctx context.Context, id int64) error {
	return m.DeleteFunc(ctx, id)
}

var _ stream.StreamRepository = (*MockStreamRepository)(nil)
