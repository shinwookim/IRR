package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/shinwookim/irr/internal/database/sqlc"
	"github.com/shinwookim/irr/internal/stream"
	"github.com/shinwookim/irr/mocks"
)

func newTestServer(t *testing.T, repo stream.Repository) humatest.TestAPI {
	t.Helper()

	server := New(repo, slog.New(slog.NewTextHandler(io.Discard, nil)), 12*time.Second)
	_, api := humatest.New(t)

	server.registerRoutes(api)
	return api
}
func TestListStreams(t *testing.T) {
	tests := []struct {
		name       string
		streams    []sqlc.Stream
		err        error
		wantStatus int
		wantCount  int
	}{
		{
			name:       "success",
			streams:    []sqlc.Stream{{ID: 1, Name: "BBC Radio"}},
			wantStatus: http.StatusOK,
			wantCount:  1,
		},
		{
			name: "multiple streams",
			streams: []sqlc.Stream{
				{ID: 1, Name: "BBC Radio"},
				{ID: 2, Name: "Jazz FM"},
			},
			wantStatus: http.StatusOK,
			wantCount:  2,
		},
		{
			name:       "empty",
			streams:    []sqlc.Stream{},
			wantStatus: http.StatusOK,
			wantCount:  0,
		},
		{
			name:       "repository error",
			err:        errors.New("database error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mocks.MockStreamRepository{
				ListFunc: func(ctx context.Context) ([]sqlc.Stream, error) {
					return tt.streams, tt.err
				},
			}

			api := newTestServer(t, repo)
			result := api.Get("/api/v1/streams").Result()
			defer result.Body.Close()

			if result.StatusCode != tt.wantStatus {
				t.Fatalf("status code = %d, want %d", result.StatusCode, tt.wantStatus)
			}

			if tt.err != nil {
				return
			}

			var got struct {
				Streams []sqlc.Stream `json:"streams"`
			}
			if err := json.NewDecoder(result.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}

			if len(got.Streams) != tt.wantCount {
				t.Errorf("got %d streams, want %d", len(got.Streams), tt.wantCount)
			}
		})
	}
}

func TestGetStream(t *testing.T) {
	tm, err := time.Parse(time.RFC3339, "2026-12-10T16:51:20.311Z")
	if err != nil {
		t.Fatalf("%v", err)
	}
	tests := []struct {
		name       string
		ID         int64
		stream     sqlc.Stream
		err        error
		wantStatus int
	}{
		{
			ID:         3,
			name:       "Existing stream",
			stream:     sqlc.Stream{ID: 3, Name: "string", StreamUrl: "http://sds.com", SourceType: "auto", CreatedAt: tm, UpdatedAt: tm},
			wantStatus: http.StatusOK,
		},
		{
			ID:         1,
			name:       "empty",
			stream:     sqlc.Stream{},
			err:        stream.ErrNotFound,
			wantStatus: http.StatusNotFound,
		},
		{
			ID:         1,
			name:       "repository error",
			err:        errors.New("database error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mocks.MockStreamRepository{
				GetFunc: func(ctx context.Context, ID int64) (sqlc.Stream, error) {
					return tt.stream, tt.err
				},
			}
			api := newTestServer(t, repo)
			result := api.Get(fmt.Sprintf("%s/%d", "/api/v1/streams", tt.ID)).Result()
			defer result.Body.Close()

			if result.StatusCode != tt.wantStatus {
				t.Fatalf("status code = %d, want %d", result.StatusCode, tt.wantStatus)
			}

			if tt.err != nil {
				return
			}

			var got struct {
				Stream sqlc.Stream `json:"stream"`
			}

			if err := json.NewDecoder(result.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}

		})
	}
}
