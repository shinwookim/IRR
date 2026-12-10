package server

import (
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"github.com/shinwookim/irr/internal/stream"
)

func (s *Server) repositoryError(err error) error {
	switch {
	case errors.Is(err, stream.ErrNotFound):
		return huma.Error404NotFound("station not found")

	default:
		s.logger.Error("repository operation failed", "error", err)
		return huma.Error500InternalServerError(
			"internal server error",
		)
	}
}
