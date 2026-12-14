package schedule

import (
	"encoding/json"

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
