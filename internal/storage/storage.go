package storage

import "time"

type Storage interface {
	CreateRecordingPath(recordingStartTime time.Time, recordingID int64, ext string) (string, error)
}
