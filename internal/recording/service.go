package recording

import (
	"context"
)

func BeginRecording(r Recording) error {
	recorder := NewFFmpegRecorder()

	err := recorder.Record(
		context.Background(),
		r.Stream,
		r.Duration,
		r.DestPath,
	)
	return err

}
