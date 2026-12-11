package recording

import (
	"time"
)

type Stream struct {
	Name string
	URL  string
}

type Recording struct {
	Stream   Stream
	Duration time.Duration
	DestPath string
}
