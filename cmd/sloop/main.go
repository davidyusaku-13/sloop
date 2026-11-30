// Command sloop runs the Sloop NVR.
package main

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/davidyusaku-13/sloop/internal/auth"
	"github.com/davidyusaku-13/sloop/internal/camera"
	"github.com/davidyusaku-13/sloop/internal/catalog"
	"github.com/davidyusaku-13/sloop/internal/config"
	"github.com/davidyusaku-13/sloop/internal/detect"
	"github.com/davidyusaku-13/sloop/internal/events"
	"github.com/davidyusaku-13/sloop/internal/motion"
	"github.com/davidyusaku-13/sloop/internal/record"
	"github.com/davidyusaku-13/sloop/internal/review"
	"github.com/davidyusaku-13/sloop/internal/tlsutil"
	"github.com/davidyusaku-13/sloop/internal/web"
)

// version is set at build time by the release workflow:
// go build -ldflags "-X main.version=v0.1.0"
var version = "dev"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "version", "-version", "--version":
			fmt.Println("sloop", version)
			return
		case "discover":
			os.Exit(runDiscover(os.Args[2:]))
		case "user":
			os.Exit(runUser(os.Args[2:]))
		case "fetch":
			os.Exit(runFetch(os.Args[2:]))
		}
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
	bus := events.NewBus()

	// The recordings index lives next to the recordings. It's rebuilt from
	// the files when missing, so the first start after an upgrade may take
	// a moment on a large recordings folder.
	cat, err := catalog.Open(filepath.Join(cfg.Storage.Path, "sloop.db"), log, bus)
	if err != nil {
		return err
	}
	defer cat.Close()
	// Set before the first cleanup, so recordings of alerts and detections
	// are never deleted by age. It doesn't wait for the model: saved items
	// keep their recordings even when detection can't run.
	cat.SetEventRetention(eventRetention(cfg))

	// watchers is filled in as cameras are created, before the janitor's
	// Run starts, so it sees motion periods that haven't ended yet.
	watchers := map[string]*motion.Watcher{}
	janitor := record.NewJanitor(record.Policy{
		Root:             cfg.Storage.Path,
		RetainDays:       cfg.Storage.RetainDays,
		CameraRetainDays: cfg.CameraRetainDays(),
		MinFree:          cfg.Storage.MinFreeBytes(),
		MaxSize:          cfg.Storage.MaxSizeBytes(),
		ContinuousDays:   cfg.CameraContinuousDays(),
		MotionPeriods: func(camera string, from, to time.Time) ([]record.Period, error) {
			periods, err := cat.Motion(context.Background(), camera, from, to, 0)
			if err != nil {
				return nil, err
			}
			out := make([]record.Period, 0, len(periods)+1)
			for _, p := range periods {
				out = append(out, record.Period{Start: p.Start, End: p.End})
			}
			if w := watchers[camera]; w != nil {
				if active, since := w.Active(); active {
					out = append(out, record.Period{Start: since, End: time.Now()})
				}
			}
			return out, nil
		},
		EventSegments: func(camera string, before time.Time) (map[string]bool, error) {
			return cat.EventSegments(context.Background(), camera, before)
		},
	}, log, bus)
	// Clean up once before cameras start, in case the disk is already full.
	if err := janitor.RunOnce(time.Now()); err != nil {
		return fmt.Errorf("check storage: %w", err)
	}

	segLen := segmentLengths(cfg)
	if n, err := cat.Sync(context.Background(), cfg.Storage.Path, segLen); err != nil {
		return fmt.Errorf("index recordings: %w", err)
	} else if n > 0 {
		log.Info("indexed recordings", "added", n)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Object detection is optional: without ONNX Runtime or the model,
	// Sloop says what's missing and runs without it.
	var model *detect.Model
	if cfg.DetectsObjects() {
		if model, err = loadModel(cfg, log); err != nil {
			log.Warn(err.Error())
		}
	}

	var wg sync.WaitGroup
	cams := make([]*camera.Camera, 0, len(cfg.Cameras))
	for _, cc := range cfg.CameraList() {
		cam := camera.New(cc, cfg.Storage.Path, log, bus)
		cams = append(cams, cam)
		wg.Go(func() { cam.Run(ctx) })
		if cam.Motion != nil {
			name := cam.Config.Name
			cam.Motion.OnEnd = func(p motion.EndData) {
				// Not ctx: the period still open at shutdown is saved too.
				if err := cat.AddMotion(context.Background(), name, catalog.Period{Start: p.Start, End: p.End}); err != nil {
					log.Error("saving a motion period failed", "camera", name, "err", err)
				}
			}
			watchers[name] = cam.Motion
			wg.Go(func() { cam.Motion.Run(ctx) })
			if d := cc.Detect; model != nil && d.IsEnabled() {
				filters := map[string]detect.Filter{}
				for label, f := range d.Filters {
					filters[label] = detect.Filter{MinScore: f.MinScore, MinArea: f.MinArea, MaxArea: f.MaxArea}
				}
				cam.Objects = detect.NewWatcher(name, detect.Settings{
					FPS: d.FPS, Objects: d.Objects, MinScore: d.MinScore,
					OffDelay: time.Duration(d.OffDelay) * time.Second, Filters: filters,
					Zones: detectZones(cc),
				}, cam.Live, motionAreas{cam.Motion}, model, bus, log)
				recordDir := cam.RecordDir
				cam.Objects.OnEnd = func(p detect.EndData) {
					saved := false
					if p.Snapshot != nil {
						if err := record.SaveSnapshot(recordDir, p.ID, p.Snapshot); err != nil {
							log.Error("saving a snapshot failed", "camera", name, "id", p.ID, "err", err)
						} else {
							saved = true
						}
					}
					b := p.Best
					if err := cat.AddObject(context.Background(), name, catalog.ObjectPeriod{
						ID: p.ID, Label: p.Label, Start: p.Start, End: p.End, Score: b.Score,
						Box: &catalog.Box{X: b.X, Y: b.Y, W: b.W, H: b.H}, Snapshot: saved, Zones: p.Zones,
					}); err != nil {
						log.Error("saving a tracked object failed", "camera", name, "err", err)
					}
				}
				cam.Review = review.NewMaintainer(name, reviewRules(cc))
				saveReview := func(typ string) func(review.Item) {
					return func(it review.Item) {
						thumb := false
						if it.Thumb != nil {
							if err := record.SaveReviewThumb(recordDir, it.ID, it.Thumb); err != nil {
								log.Warn("saving a review thumbnail failed", "camera", name, "id", it.ID, "err", err)
							} else {
								thumb = true
							}
						}
						// Not ctx: the item still open at shutdown is saved too.
						if err := cat.SaveReview(context.Background(), it, thumb); err != nil {
							log.Error("saving a review item failed", "camera", name, "id", it.ID, "err", err)
						}
						switch typ {
						case events.ReviewStart:
							log.Info("review item started", "camera", name, "id", it.ID, "severity", it.Severity, "objects", it.Objects)
						case events.ReviewEnd:
							log.Info("review item ended", "camera", name, "id", it.ID, "severity", it.Severity, "objects", it.Objects)
						}
						it.Thumb = nil
						bus.Publish(events.Event{Type: typ, Camera: name, Time: time.Now(), Data: it})
					}
				}
				cam.Review.OnStart = saveReview(events.ReviewStart)
				cam.Review.OnUpdate = saveReview(events.ReviewUpdate)
				cam.Review.OnEnd = saveReview(events.ReviewEnd)
				cam.Objects.OnFrame = func(at time.Time, frame []byte, objs []detect.FrameObject) {
					list := make([]review.Object, len(objs))
					for i, o := range objs {
						list[i] = review.Object{ID: o.ID, Label: o.Label, Start: o.Start, Zones: o.Zones, Detected: o.Detected}
					}
					cam.Review.Frame(at, frame, list)
				}
				wg.Go(func() {
					cam.Objects.Run(ctx)
					cam.Review.Stop() // after the last frame
				})
			}
		}
	}
	wg.Go(func() { janitor.Run(ctx, time.Minute) })
	wg.Go(func() { cat.Run(ctx, cfg.Storage.Path, segLen, 15*time.Second) })

	webServer := web.New(cams, janitor, cat, bus, log)
	webServer.SetLoginEnabled(cfg.Auth.IsEnabled())
	handler := webServer.Handler()
	if cfg.Auth.IsEnabled() {
		guard, err := setupAuth(cfg.Auth.UsersFile, log, bus)
		if err != nil {
			stop()
			wg.Wait()
			return err
		}
		handler = guard.Protect(handler)
	} else if !config.IsLoopback(cfg.Server.Listen) {
		log.Warn("login is turned off and Sloop is open to your network: anyone on it can watch your cameras",
			"listen", cfg.Server.Listen)
	}

	srv := &http.Server{
		Addr:              cfg.Server.Listen,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		// Requests share ctx, so live view streams end when Sloop stops.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	ln, err := net.Listen("tcp", cfg.Server.Listen)
	if err != nil {
		stop()
		wg.Wait()
		return fmt.Errorf("listen on %s: %w", cfg.Server.Listen, err)
	}
	scheme := "http"
	if cfg.Server.TLSEnabled() {
		tlsCfg, err := setupTLS(cfg.Server.TLS, log)
		if err != nil {
			ln.Close()
			stop()
			wg.Wait()
			return err
		}
		ln = tlsutil.NewListener(ln, tlsCfg)
		scheme = "https"
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()
	log.Info("sloop is running", "version", version, "cameras", len(cams))
	for _, u := range openURLs(scheme, cfg.Server.Listen, ln.Addr()) {
		log.Info("open in a browser", "url", u)
	}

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

// setupAuth opens the users file and, on first start, creates an admin user
// with a random password that is printed once.
func setupAuth(usersFile string, log *slog.Logger, bus *events.Bus) (*auth.Auth, error) {
	store, err := auth.Open(usersFile)
	if err != nil {
		return nil, fmt.Errorf("open users file: %w", err)
	}
	if store.Len() == 0 {
		password := auth.GeneratePassword()
		if err := store.Add("admin", password, auth.RoleAdmin); err != nil {
			return nil, fmt.Errorf("create admin user: %w", err)
		}
		// Printed straight to the terminal instead of the log, so the password
		// doesn't end up in log files.
		fmt.Fprintf(os.Stderr, "\n  Created user \"admin\" with password: %s\n"+
			"  Save it now; it won't be shown again. Change it with: sloop.exe user passwd admin\n\n", password)
	}
	return auth.New(store, log, bus), nil
}

// setupTLS loads the user's certificate, or the self-signed one in
// sloop-tls/, creating it when needed.
func setupTLS(c config.TLS, log *slog.Logger) (*tls.Config, error) {
	var pair tls.Certificate
	var err error
	if c.CertFile != "" {
		pair, err = tlsutil.Load(c.CertFile, c.KeyFile)
	} else {
		var created bool
		pair, created, err = tlsutil.SelfSigned("sloop-tls", tlsutil.LocalHosts(), time.Now())
		if err == nil {
			if created {
				log.Info("created a self-signed HTTPS certificate", "folder", "sloop-tls")
			}
			// Browsers warn about self-signed certificates. Comparing this with
			// the fingerprint in the browser's certificate details confirms
			// you're talking to this Sloop.
			log.Info("HTTPS certificate", "sha256", tlsutil.Fingerprint(pair.Leaf))
		}
	}
	if err != nil {
		return nil, err
	}
	return &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12}, nil
}

// openURLs lists the addresses to open Sloop at. When Sloop listens on all
// adapters, that's localhost plus each IPv4 address, such as the one a phone
// on the same Wi-Fi uses.
func openURLs(scheme, listen string, addr net.Addr) []string {
	_, port, _ := net.SplitHostPort(addr.String())
	host, _, _ := net.SplitHostPort(listen)
	if ip := net.ParseIP(host); host != "" && (ip == nil || !ip.IsUnspecified()) {
		return []string{scheme + "://" + net.JoinHostPort(host, port)}
	}
	urls := []string{scheme + "://" + net.JoinHostPort("localhost", port)}
	for _, ip := range tlsutil.LocalIPs() {
		urls = append(urls, scheme+"://"+net.JoinHostPort(ip, port))
	}
	return urls
}

// segmentLengths returns each camera's segment length. Folders of cameras
// that are no longer in the config get the default.
func segmentLengths(cfg *config.Config) catalog.SegmentLength {
	return func(camera string) time.Duration {
		if c, ok := cfg.Cameras[camera]; ok {
			return time.Duration(c.Record.SegmentSeconds) * time.Second
		}
		return time.Minute
	}
}

// detectZones turns a camera's enabled zones into the detector's, in name
// order. loitering_time is counted in checked frames, as in Frigate.
func detectZones(cc *config.Camera) []detect.Zone {
	var out []detect.Zone
	for _, name := range slices.Sorted(maps.Keys(cc.Zones)) {
		z := cc.Zones[name]
		if z == nil || !z.IsEnabled() {
			continue
		}
		poly := make([]detect.Point, len(z.Coordinates))
		for i, p := range z.Coordinates {
			poly[i] = detect.Point{X: p.X, Y: p.Y}
		}
		out = append(out, detect.Zone{
			Name: name, Polygon: poly, Objects: z.Objects, Inertia: z.Inertia,
			LoiterFrames: z.LoiteringTime * cc.Detect.FPS,
		})
	}
	return out
}

// reviewRules turns a camera's review settings into the review package's.
func reviewRules(cc *config.Camera) review.Rules {
	level := func(l config.ReviewLevel) review.Level {
		var labels []string
		if l.Labels != nil {
			labels = append([]string{}, l.Labels...)
		}
		return review.Level{
			Enabled: l.IsEnabled(), Labels: labels, RequiredZones: append([]string{}, l.RequiredZones...),
			Cutoff: time.Duration(l.CutoffTime) * time.Second,
		}
	}
	return review.Rules{Alerts: level(cc.Review.Alerts), Detections: level(cc.Review.Detections)}
}

// eventRetention is, for each camera with object detection on, how long
// the recordings around its alerts and detections are kept.
func eventRetention(cfg *config.Config) map[string]catalog.EventRetention {
	keep := func(e config.EventRecord) catalog.EventKeep {
		return catalog.EventKeep{
			PreCapture:  time.Duration(*e.PreCapture) * time.Second,
			PostCapture: time.Duration(*e.PostCapture) * time.Second,
			Days:        *e.Retain.Days,
			Mode:        e.Retain.Mode,
		}
	}
	out := map[string]catalog.EventRetention{}
	for _, cc := range cfg.CameraList() {
		if cc.Detect.IsEnabled() && cc.Motion.IsEnabled() {
			out[cc.Name] = catalog.EventRetention{Alerts: keep(cc.Record.Alerts), Detections: keep(cc.Record.Detections)}
		}
	}
	return out
}

// motionAreas lets object detection read a camera's motion boxes.
type motionAreas struct{ *motion.Watcher }

func (m motionAreas) Areas() ([]detect.Area, time.Time) {
	areas, at := m.Watcher.Areas()
	out := make([]detect.Area, len(areas))
	for i, a := range areas {
		out[i] = detect.Area{X: a.X, Y: a.Y, W: a.W, H: a.H}
	}
	return out, at
}
