// Command sloop runs the Sloop NVR.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/davidyusaku-13/sloop/internal/camera"
	"github.com/davidyusaku-13/sloop/internal/config"
	"github.com/davidyusaku-13/sloop/internal/record"
	"github.com/davidyusaku-13/sloop/internal/web"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "discover" {
		os.Exit(runDiscover(os.Args[2:]))
	}

	configPath := flag.String("config", "sloop.yml", "path to the config file")
	debug := flag.Bool("debug", false, "log debug messages")
	flag.Parse()

	level := slog.LevelInfo
	if *debug {
		level = slog.LevelDebug
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))

	if err := run(*configPath, log); err != nil {
		log.Error(err.Error())
		os.Exit(1)
	}
}

func run(configPath string, log *slog.Logger) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("load %s: %w", configPath, err)
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return errors.New("ffmpeg not found on PATH; install it (for example `winget install Gyan.FFmpeg`) and try again")
	}

	if err := os.MkdirAll(cfg.Storage.Path, 0o755); err != nil {
		return fmt.Errorf("create storage folder: %w", err)
	}
	janitor := record.NewJanitor(record.Policy{
		Root:             cfg.Storage.Path,
		RetainDays:       cfg.Storage.RetainDays,
		CameraRetainDays: cfg.CameraRetainDays(),
		MinFree:          cfg.Storage.MinFreeBytes(),
		MaxSize:          cfg.Storage.MaxSizeBytes(),
	}, log)
	// Clean up once before cameras start, in case the disk is already full.
	if err := janitor.RunOnce(time.Now()); err != nil {
		return fmt.Errorf("check storage: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup
	cams := make([]*camera.Camera, 0, len(cfg.Cameras))
	for _, cc := range cfg.CameraList() {
		cam := camera.New(cc, cfg.Storage.Path, log)
		cams = append(cams, cam)
		wg.Go(func() { cam.Run(ctx) })
	}
	wg.Go(func() { janitor.Run(ctx, time.Minute) })

	srv := &http.Server{
		Addr:              cfg.Server.Listen,
		Handler:           web.New(cams, janitor, log).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		// Requests share ctx, so live view streams end when Sloop stops.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()
	log.Info("sloop is running", "url", "http://"+cfg.Server.Listen, "cameras", len(cams))

	select {
	case <-ctx.Done():
		log.Info("shutting down")
	case err := <-serveErr:
		stop()
		wg.Wait()
		return fmt.Errorf("web server: %w", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		srv.Close()
	}
	wg.Wait()
	return nil
}
