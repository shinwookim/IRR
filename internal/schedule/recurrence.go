package schedule

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

func (r Recurrence) string() string {
	data, err := json.Marshal(r)
	if err != nil {
		return ""
	}
	return string(data)
}

func parseRecurrence(data string) (Recurrence, error) {
	var r Recurrence
	err := json.Unmarshal([]byte(data), &r)
	return r, err
}

func (f Frequency) Schema(r huma.Registry) *huma.Schema {
	return &huma.Schema{
		Type: huma.TypeString,
		Enum: []any{
			string(FrequencyOnce),
			string(FrequencyDaily),
			string(FrequencyWeekly),
		},
	}
}

func OccursOn(s Schedule, t time.Time) (bool, error) {
	loc := s.Timezone

	checkDate := t.In(loc).Format(time.DateOnly)
	startDate := s.StartDate.In(loc).Format(time.DateOnly)
	endDate := s.EndDate.In(loc).Format(time.DateOnly)

	if checkDate < startDate || checkDate > endDate {
		return false, nil
	}

	switch s.Recurrence.Frequency {
	case FrequencyOnce:
		return checkDate == startDate, nil
	case FrequencyDaily:
		return true, nil
	case FrequencyWeekly:
		for _, weekday := range s.Recurrence.Weekdays {
			if t.In(loc).Weekday() == weekday {
				return true, nil
			}
		}
		return false, nil
	default:
		return false, fmt.Errorf("unsupported recurrence frequency: %q", s.Recurrence.Frequency)
	}
}
