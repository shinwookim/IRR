package recording

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/shinwookim/irr/internal/database/sqlc"
)

type FFmpegRecorder struct {
	binary  string
	command func(ctx context.Context, name string, args ...string) *exec.Cmd
}

func NewFFmpegRecorder() *FFmpegRecorder {
	return &FFmpegRecorder{
		binary:  "ffmpeg",
		command: exec.CommandContext,
	}
}

func (r *FFmpegRecorder) Record(
	ctx context.Context,
	stream sqlc.Stream,
	duration time.Duration,
	dest string,
) error {
	if strings.TrimSpace(stream.StreamUrl) == "" {
		return fmt.Errorf("stream URL cannot be empty")
	}
	if duration <= 0 {
		return fmt.Errorf("recording duration is invalid (must be positive)")
	}

	if strings.TrimSpace(dest) == "" {
		return fmt.Errorf("destination cannot be empty")
	}

	dir := filepath.Dir(dest)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create destination directory: %w", err)
	}

	ext := filepath.Ext(dest)
	base := strings.TrimSuffix(filepath.Base(dest), ext)

	tmp, err := os.CreateTemp(dir, "."+base+"-*.tmp"+ext)
	if err != nil {
		return fmt.Errorf("create temporary recording: %w", err)
	}

	tmpPath := tmp.Name()
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("close temporary file: %w", err)
	}

	defer os.Remove(tmpPath)

	var stderr bytes.Buffer

	args := []string{
		"-hide_banner",
		"-nostdin",
		"-y",
		"-i", stream.StreamUrl,
		"-t", strconv.FormatFloat(duration.Seconds(), 'f', 3, 64),
		"-vn",
		"-c:a", "libmp3lame", "-q:a", "2",
		tmpPath,
	}

	cmd := r.command(ctx, r.binary, args...)
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("record %q: %w", stream.Name, ctx.Err())
		}

		return fmt.Errorf("record %q: %w: %s", stream.Name, err, strings.TrimSpace(stderr.String()))
	}

	info, err := os.Stat(tmpPath)
	if err != nil {
		return fmt.Errorf("inspect recording: %w", err)
	}

	if info.Size() == 0 {
		return fmt.Errorf("recording produced an empty file")
	}

	if err := os.Rename(tmpPath, dest); err != nil {
		return fmt.Errorf("finalize recording: %w", err)
	}

	return nil
}
