package recording

import (
	"github.com/shinwookim/irr/internal/database/sqlc"
)

type Service struct {
	recorder FFmpegRecorder
	queries  *sqlc.Queries
}
