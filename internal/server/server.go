package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/shinwookim/irr/internal/database/sqlc"
	"github.com/shinwookim/irr/internal/stream"
)

type Server struct {
	streams           stream.StreamRepository
	logger            *slog.Logger
	streamTestTimeout time.Duration
}

func New(streams stream.StreamRepository, logger *slog.Logger, streamTestTimeout time.Duration) *Server {
	return &Server{
		streams:           streams,
		logger:            logger,
		streamTestTimeout: streamTestTimeout,
	}
}

func (s *Server) registerRoutes(api huma.API) {
	huma.Get(api, "/healthz", func(ctx context.Context, input *struct{}) (*struct {
		Body struct {
			Status string `json:"status"`
		}
	}, error) {
		resp := &struct {
			Body struct {
				Status string `json:"status"`
			}
		}{}
		resp.Body.Status = "ok"
		return nil, nil
	})

	group := huma.NewGroup(api, "/api/v1")

	huma.Register(group, huma.Operation{
		OperationID: "list-streams",
		Method:      http.MethodGet,
		Path:        "/streams",
		Summary:     "List available streams",
		Tags:        []string{"Streams"},
	}, func(ctx context.Context, input *struct{}) (*struct {
		Body struct {
			Streams []sqlc.Stream `json:"streams"`
		}
	}, error) {
		items, err := s.streams.List(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("Failed to list Stream", err)
		}
		resp := &struct {
			Body struct {
				Streams []sqlc.Stream `json:"streams"`
			}
		}{}
		resp.Body.Streams = items
		return resp, nil
	})

	huma.Register(group, huma.Operation{
		OperationID:   "create-stream",
		Method:        http.MethodPost,
		Path:          "/streams",
		Summary:       "Create a stream",
		Tags:          []string{"Streams"},
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, input *struct {
		Body struct {
			Name      string `json:"name"`
			StreamURL string `json:"stream_url"`
		}
	}) (*struct {
		Body struct {
			Stream sqlc.Stream `json:"stream"`
		}
	}, error) {
		if err := stream.ValidateURL(input.Body.StreamURL); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		item, err := s.streams.Create(ctx, input.Body)
		if err != nil {
			return nil, s.repositoryError(err)
		}
		resp := &struct {
			Body struct {
				Stream sqlc.Stream `json:"stream"`
			}
		}{}
		resp.Body.Stream = item
		return resp, nil
	})

	huma.Register(group, huma.Operation{
		OperationID: "get-stream",
		Method:      http.MethodGet,
		Path:        "/streams/{id}",
		Summary:     "Get a stream",
		Tags:        []string{"Streams"},
	}, func(ctx context.Context, input *struct {
		ID int64 `path:"id" minimum:"1"`
	}) (*struct {
		Body struct {
			Stream sqlc.Stream `json:"stream"`
		}
	}, error) {
		item, err := s.streams.Get(ctx, input.ID)
		if err != nil {
			return nil, s.repositoryError(err)
		}
		resp := &struct {
			Body struct {
				Stream sqlc.Stream `json:"stream"`
			}
		}{}
		resp.Body.Stream = item
		return resp, nil
	})

	huma.Register(group, huma.Operation{
		OperationID: "update-stream",
		Method:      http.MethodPatch,
		Path:        "/streams/{id}",
		Summary:     "Update a stream",
		Tags:        []string{"Streams"},
	}, func(ctx context.Context, input *struct {
		ID   int64 `path:"id" minimum:"1"`
		Body struct {
			Name      string `json:"name"`
			StreamURL string `json:"stream_url"`
		}
	}) (*struct {
		Body struct {
			Stream sqlc.Stream `json:"stream"`
		}
	}, error) {
		if err := stream.ValidateURL(input.Body.StreamURL); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		item, err := s.streams.Update(ctx, input.ID, input.Body)
		if err != nil {
			return nil, s.repositoryError(err)
		}
		resp := &struct {
			Body struct {
				Stream sqlc.Stream `json:"stream"`
			}
		}{}
		resp.Body.Stream = item
		return resp, nil
	})

	huma.Register(group, huma.Operation{
		OperationID: "delete-stream",
		Method:      http.MethodDelete,
		Path:        "/streams/{id}",
		Summary:     "Delete a stream",
		Tags:        []string{"Streams"},
	}, func(ctx context.Context, input *struct {
		ID int64 `path:"id" minimum:"1"`
	}) (*struct {
		Status int
	}, error) {
		err := s.streams.Delete(ctx, input.ID)
		if err != nil {
			return nil, s.repositoryError(err)
		}
		return &struct {
			Status int
		}{
			Status: http.StatusNoContent,
		}, nil
	})
}

func requestLogger(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		logger.Info(
			"HTTP Request",
			"Method", r.Method,
			"Path", r.URL.Path,
			"duration", time.Since(start),
		)
	})
}

func recoverer(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				logger.Error("Panic Resolved", "panic", v)
				http.Error(
					w,
					`{"error":"internal server error"}`,
					http.StatusInternalServerError,
				)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("Internet Radio Recorder API", "1.0.0"))

	s.registerRoutes(api)

	return requestLogger(s.logger, recoverer(s.logger, mux))

}
