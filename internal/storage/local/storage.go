package localstorage

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Local struct {
	root string
}

func New(root string) (*Local, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(abs, 0755); err != nil {
		return nil, err
	}

	return &Local{root: abs}, nil
}

func (l *Local) CreateRecordingPath(recordTime time.Time, recordingID int64, ext string) (string, error) {
	dir := filepath.Join(
		l.root,
		recordTime.Format("2006"),
		recordTime.Format("01"),
		recordTime.Format("02"),
	)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	filename := fmt.Sprintf(
		"recording-%d.%s",
		recordingID, ext,
	)
	return filepath.Join(dir, filename), nil
}
