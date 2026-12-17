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
)

type FFmpegRecorder struct {
	binary  string
	command func(ctx context.Context, name string, args ...string) *exec.Cmd
}

func NewFFMpegRecorder() *FFmpegRecorder {
	return &FFmpegRecorder{binary: "ffmpeg", command: exec.CommandContext}
}

func (r *FFmpegRecorder) Record(ctx context.Context, streamURL string, duration int64, destPath string) error {
	if streamURL == "" {
		return fmt.Errorf("stream URL cannot be empty")
	}

	if duration <= 0 {
		return fmt.Errorf("recording duration is invalid (must be positive)")
	}

	if destPath == "" {
		return fmt.Errorf("destination cannot be empty")
	}

	if !isInstalled("ffmpeg") {
		return fmt.Errorf("ffmpeg is not installed")
	}

	// TODO: check if destination exists

	dir := filepath.Dir(destPath)
	ext := filepath.Ext(destPath)
	base := strings.TrimSuffix(filepath.Base(destPath), ext)

	tmp, err := os.CreateTemp(dir, "."+base+"-tmp"+ext)
	if err != nil {
		return fmt.Errorf("create temporary recording: %w", err)
	}

	tmpPath := tmp.Name()
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temporary file: %w", err)
	}
	defer func() { _ = os.Remove(tmpPath) }()

	var stderr bytes.Buffer
	args := []string{
		"-hide_banner",
		"-nostdin",
		"-y",
		"-i", streamURL,
		"-t", strconv.FormatInt(duration, 10),
		"-vn",
		"-c:a", "libmp3lame", "-q:a", "2",
		tmpPath,
	}

	cmd := r.command(ctx, r.binary, args...)
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("recording %w", ctx.Err())
		}
		return fmt.Errorf("record  %w: %s", err, strings.TrimSpace(stderr.String()))
	}

	info, err := os.Stat(tmpPath)
	if err != nil {
		return fmt.Errorf("inspect recording: %w", err)
	}

	if info.Size() == 0 {
		return fmt.Errorf("recording produced an empty file")
	}

	if err := os.Rename(tmpPath, destPath); err != nil {
		return fmt.Errorf("finalize recording: %w", err)
	}

	return nil
}

func isInstalled(binary string) bool {
	_, err := exec.LookPath(binary)
	return err == nil
}
