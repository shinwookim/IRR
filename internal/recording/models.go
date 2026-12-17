package recording

import (
	"errors"
	"time"
)

type RecordingState string

const (
	StatusScheduled RecordingState = "scheduled"
	StatusStarting  RecordingState = "starting"
	StatusRecording RecordingState = "recording"
	StatusFailed    RecordingState = "failed"
	StatusCompleted RecordingState = "completed"
)

type Recording struct {
	ID             int64          `json:"id"`
	Name           string         `json:"name"`
	StreamID       int64          `json:"stream_id"`
	ScheduleID     int64          `json:"schedule_id"`
	Status         RecordingState `json:"status"`
	ScheduledStart time.Time      `json:"scheduled_start"`
	ScheduledEnd   time.Time      `json:"scheduled_start_end"`
	ActualStart    *time.Time     `json:"actual_start"`
	ActualEnd      *time.Time     `json:"actual_end"`
	FilePath       *string        `json:"file_path"`
	FileSize       *int64         `json:"file_size"`
	Error          *string        `json:"error"`
	DurationSecs   int64          `json:"duration_secs"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

type RecordingInputParams struct {
	Name           string    `json:"name"`
	StreamID       int64     `json:"stream_id"`
	ScheduleID     int64     `json:"schedule_id"`
	ScheduledStart time.Time `json:"sch_start"`
	ScheduledEnd   time.Time `json:"sch_end"`
	Timezone       string    `json:"timezone"`
}

var ErrNotFound = errors.New("recording not found")
var ErrInvalidInput = errors.New("invalid input")
var ErrRecordingAlreadyClaimed = errors.New("recording already claimed")
