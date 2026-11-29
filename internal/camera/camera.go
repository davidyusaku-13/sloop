// Package camera runs and supervises the ffmpeg process for each camera.
package camera

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/davidyusaku-13/sloop/internal/config"
	"github.com/davidyusaku-13/sloop/internal/live"
)

const (
	// stallTimeout restarts ffmpeg when no preview frame arrives for this
	// long, which catches streams that hang without closing.
	stallTimeout = 20 * time.Second
	maxBackoff   = 30 * time.Second
	// stableRun resets the restart backoff once ffmpeg has stayed up this long.
	stableRun = time.Minute
	// stopGrace is how long ffmpeg gets to finish the current segment on stop.
	stopGrace = 5 * time.Second
)

type Camera struct {
	Config    *config.Camera
	RecordDir string
	Live      *live.Broadcaster

	log      *slog.Logger
	restarts atomic.Int64
}

func New(cfg *config.Camera, storageRoot string, log *slog.Logger) *Camera {
	return &Camera{
		Config:    cfg,
		RecordDir: filepath.Join(storageRoot, cfg.Name),
		Live:      live.NewBroadcaster(),
		log:       log.With("camera", cfg.Name),
	}
}

// Restarts reports how many times ffmpeg has been restarted.
func (c *Camera) Restarts() int64 { return c.restarts.Load() }

// Run keeps ffmpeg running until ctx is canceled, restarting it with
// exponential backoff when it exits or stalls.
func (c *Camera) Run(ctx context.Context) {
	if err := os.MkdirAll(c.RecordDir, 0o755); err != nil {
		c.log.Error("cannot create recording folder", "path", c.RecordDir, "err", err)
		return
	}
	backoff := time.Second
	for {
		started := time.Now()
		c.log.Info("starting ffmpeg")
		err := c.runOnce(ctx)
		if ctx.Err() != nil {
			c.log.Info("stopped")
			return
		}
		if time.Since(started) > stableRun {
			backoff = time.Second
		}
		c.restarts.Add(1)
		c.log.Warn("ffmpeg exited, restarting", "err", err, "in", backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, maxBackoff)
	}
}

func (c *Camera) runOnce(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	cmd := exec.CommandContext(runCtx, "ffmpeg", ffmpegArgs(c.Config, c.RecordDir)...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	// Ask ffmpeg to quit with "q" so it finalizes the current MP4 segment.
	// If it hasn't exited after stopGrace, Go kills it.
	cmd.Cancel = func() error {
		_, err := io.WriteString(stdin, "q")
		return err
	}
	cmd.WaitDelay = stopGrace

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start ffmpeg: %w", err)
	}

	go c.logStderr(stderr)

	var lastFrame atomic.Int64
	lastFrame.Store(time.Now().UnixNano())
	go c.watchStall(runCtx, &lastFrame, cancel)

	readErr := live.ReadFrames(stdout, func(frame []byte) {
		lastFrame.Store(time.Now().UnixNano())
		c.Live.Publish(frame)
	})
	waitErr := cmd.Wait()
	if readErr != nil && !errors.Is(readErr, os.ErrClosed) {
		return readErr
	}
	return waitErr
}

func (c *Camera) watchStall(ctx context.Context, lastFrame *atomic.Int64, stop context.CancelFunc) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if since := time.Since(time.Unix(0, lastFrame.Load())); since > stallTimeout {
				c.log.Warn("no frames, restarting stream", "for", since.Round(time.Second))
				stop()
				return
			}
		}
	}
}

func (c *Camera) logStderr(r io.Reader) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		c.log.Warn("ffmpeg", "msg", scanner.Text())
	}
}
