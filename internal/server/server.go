package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

type Server struct {
	logger            *slog.Logger
	streamTestTimeout time.Duration
}

func New(logger *slog.Logger, streamTestTimeout time.Duration) *Server {
	return &Server{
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
