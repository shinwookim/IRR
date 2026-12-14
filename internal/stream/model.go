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

var ErrNotFound = errors.New("stream not found")
