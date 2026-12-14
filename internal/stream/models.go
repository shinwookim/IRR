package stream

import (
	"errors"
	"time"
)

type Stream struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	StreamUrl string    `json:"stream_url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type StreamInputParams struct {
	Name      string `json:"name"`
	StreamUrl string `json:"stream_url"`
}

type UpdateStreamInputParams struct {
	Name      *string `json:"name,omitempty"`
	StreamUrl *string `json:"stream_url,omitempty"`
}

var ErrNotFound = errors.New("stream not found")
var ErrInvalidInput = errors.New("invalid input")
