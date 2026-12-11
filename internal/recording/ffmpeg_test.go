package recording

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/shinwookim/irr/internal/database/sqlc"
)

func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}

	mode := os.Getenv("FAKE_FFMPEG_MODE")
	output := os.Args[len(os.Args)-1]

	switch mode {
	case "success":
		if err := os.WriteFile(output, []byte("audio data"), 0644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	case "empty":
		if err := os.WriteFile(output, nil, 0644); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	case "failure":
		fmt.Fprintln(os.Stderr, "simulated FFmpeg failure")
		os.Exit(1)
	case "wait":
		time.Sleep(30 * time.Second)
		os.Exit(0)

	default:
		fmt.Fprintln(os.Stderr, "unknown fake FFmpeg mode")
		os.Exit(1)
	}
}

func newTestRecorder(t *testing.T, mode string) *FFmpegRecorder {
	t.Helper()

	return &FFmpegRecorder{
		binary: "ffmpeg",
		command: func(ctx context.Context, name string, args ...string) *exec.Cmd {
			output := args[len(args)-1]
			cmd := exec.CommandContext(
				ctx,
				os.Args[0],
				"-test.run=^TestHelperProcess$",
				"--",
				output,
			)
			cmd.Env = append(
				os.Environ(),
				"GO_WANT_HELPER_PROCESS=1",
				"FAKE_FFMPEG_MODE="+mode,
			)

			return cmd
		},
	}
}
func TestFFmpegRecorder_RecordSuccess(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "recording.mp3")

	recorder := newTestRecorder(t, "success")

	err := recorder.Record(
		context.Background(),
		sqlc.Stream{
			Name:      "Test Radio",
			StreamUrl: "https://example.com/radio.mp3",
		},
		time.Minute,
		dest,
	)
	if err != nil {
		t.Fatalf("Record() error = %v", err)
	}

	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	if string(got) != "audio data" {
		t.Errorf("file contents = %q, want %q", got, "audio data")
	}
}
func TestFFmpegRecorder_RecordValidation(t *testing.T) {
	tests := []struct {
		name     string
		stream   sqlc.Stream
		duration time.Duration
		dest     string
	}{
		{
			name:     "missing URL",
			stream:   sqlc.Stream{Name: "Test Radio"},
			duration: time.Minute,
			dest:     "recording.mp3",
		},
		{
			name:     "zero duration",
			stream:   sqlc.Stream{StreamUrl: "https://example.com/radio.mp3"},
			duration: 0,
			dest:     "recording.mp3",
		},
		{
			name:     "negative duration",
			stream:   sqlc.Stream{StreamUrl: "https://example.com/radio.mp3"},
			duration: -time.Minute,
			dest:     "recording.mp3",
		},
		{
			name:     "missing destination",
			stream:   sqlc.Stream{StreamUrl: "https://example.com/radio.mp3"},
			duration: time.Minute,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := newTestRecorder(t, "success")

			err := recorder.Record(
				context.Background(),
				tt.stream,
				tt.duration,
				tt.dest,
			)

			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
func TestFFmpegRecorder_RecordFailure(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "recording.mp3")

	recorder := newTestRecorder(t, "failure")

	err := recorder.Record(
		context.Background(),
		sqlc.Stream{
			Name:      "Test Radio",
			StreamUrl: "https://example.com/radio.mp3",
		},
		time.Minute,
		dest,
	)

	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "simulated FFmpeg failure") {
		t.Errorf("unexpected error: %v", err)
	}

	if _, err := os.Stat(dest); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("destination should not exist after failure")
	}
}
func TestFFmpegRecorder_RecordEmptyOutput(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "recording.mp3")

	recorder := newTestRecorder(t, "empty")

	err := recorder.Record(
		context.Background(),
		sqlc.Stream{
			Name:      "Test Radio",
			StreamUrl: "https://example.com/radio.mp3",
		},
		time.Minute,
		dest,
	)

	if err == nil {
		t.Fatal("expected empty output error")
	}
}
func TestFFmpegRecorder_RecordCanceled(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "recording.mp3")

	recorder := newTestRecorder(t, "wait")

	ctx, cancel := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancel()

	err := recorder.Record(
		ctx,
		sqlc.Stream{
			Name:      "Test Radio",
			StreamUrl: "https://example.com/radio.mp3",
		},
		time.Minute,
		dest,
	)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context deadline exceeded, got %v", err)
	}
}
