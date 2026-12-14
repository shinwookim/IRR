package schedule

import (
	"errors"
	"time"
)

type Frequency string

const (
	FrequencyOnce   Frequency = "once"
	FrequencyDaily  Frequency = "daily"
	FrequencyWeekly Frequency = "weekly"
)

type Recurrence struct {
	Frequency Frequency      `json:"frequency"`
	Weekdays  []time.Weekday `json:"freq_days"`
}

type Schedule struct {
	ID          int64          `json:"id"`
	Name        string         `json:"name"`
	StreamID    int64          `json:"stream_id"`
	StartDate   time.Time      `json:"start_date"`
	EndDate     time.Time      `json:"end_date"`
	Recurrence  Recurrence     `json:"recurrence"`
	Timezone    *time.Location `json:"timezone"`
	StartTime   time.Time      `json:"start_time"`
	EndTime     time.Time      `json:"end_time"`
	Enabled     bool           `json:"enabled"`
	PrePadding  time.Duration  `json:"pre_padding"`
	PostPadding time.Duration  `json:"post_padding"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

type ScheduleInputParams struct {
	Name        string     `json:"name"`
	StreamID    int64      `json:"stream_id"`
	StartDate   string     `json:"start_date" format:"date"`
	EndDate     string     `json:"end_date" format:"date"`
	Recurrence  Recurrence `json:"recurrence"`
	Timezone    string     `json:"timezone" example:"America/New_York"`
	StartTime   string     `json:"start_time" pattern:"^([01]\\d|2[0-3]):[0-5]\\d(:[0-5]\\d)?$" example:"14:30:00" doc:"24-hour time (HH:MM or HH:MM:SS)"`
	EndTime     string     `json:"end_time" pattern:"^([01]\\d|2[0-3]):[0-5]\\d(:[0-5]\\d)?$" example:"15:30:00" doc:"24-hour time (HH:MM or HH:MM:SS)"`
	Enabled     bool       `json:"enabled"`
	PrePadding  int64      `json:"pre_padding"`
	PostPadding int64      `json:"post_padding"`
}

type UpdateScheduleInputParams struct {
	Name        *string     `json:"name,omitempty"`
	StreamID    *int64      `json:"stream_id,omitempty"`
	StartDate   *string     `json:"start_date,omitempty" format:"date"`
	EndDate     *string     `json:"end_date,omitempty" format:"date"`
	Recurrence  *Recurrence `json:"recurrence,omitempty"`
	Timezone    *string     `json:"timezone,omitempty" example:"America/New_York"`
	StartTime   *string     `json:"start_time,omitempty" pattern:"^([01]\\d|2[0-3]):[0-5]\\d(:[0-5]\\d)?$" example:"14:30:00" doc:"24-hour time (HH:MM or HH:MM:SS)"`
	EndTime     *string     `json:"end_time,omitempty" pattern:"^([01]\\d|2[0-3]):[0-5]\\d(:[0-5]\\d)?$" example:"15:30:00" doc:"24-hour time (HH:MM or HH:MM:SS)"`
	Enabled     *bool       `json:"enabled,omitempty"`
	PrePadding  *int64      `json:"pre_padding,omitempty"`
	PostPadding *int64      `json:"post_padding,omitempty"`
}

var ErrNotFound = errors.New("schedule not found")
var ErrInvalidInput = errors.New("invalid input")
