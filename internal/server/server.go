package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/shinwookim/irr/internal/stream"
	"github.com/shinwookim/irr/internal/version"
)

type Server struct {
	streamHandler *stream.Handler
	logger        *slog.Logger
}

func New(streamHandler *stream.Handler, logger *slog.Logger) *Server {
	return &Server{
		streamHandler: streamHandler,
		logger:        logger,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig(version.AppName, version.Version))

	s.registerRoutes(api)

	return requestLogger(s.logger, recoverer(s.logger, mux))
}

func (s *Server) registerRoutes(api huma.API) {
	huma.Get(api, "/healthz", func(ctx context.Context, in *struct{}) (*HealthStatus, error) {
		resp := &HealthStatus{}
		resp.Body.Status = "ok"
		return resp, nil
	})

	group := huma.NewGroup(api, "/api/v1")
	s.streamHandler.RegisterRoutes(group)

}

func requestLogger(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("HTTP Request", "Method", r.Method, "Path", r.URL.Path, "duration", time.Since(t))
	})
}

func recoverer(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				logger.Error("Panic Resolved", "panic", v)
				http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
