// Package web serves Sloop's HTTP API, live view and recordings.
package web

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"time"

	"github.com/davidyusaku-13/sloop/internal/auth"
	"github.com/davidyusaku-13/sloop/internal/camera"
	"github.com/davidyusaku-13/sloop/internal/events"
	"github.com/davidyusaku-13/sloop/internal/record"
)

//go:embed index.html
var indexHTML []byte

//go:embed account.html
var accountHTML []byte

//go:embed users.html
var usersHTML []byte

//go:embed style.css
var styleCSS []byte

//go:embed nav.js
var navJS []byte

type Server struct {
	// loginEnabled is false when auth.enabled is off in the config.
	loginEnabled bool
	bus          *events.Bus
	janitor      *record.Janitor
	cameras      map[string]*camera.Camera
	order        []string
	log          *slog.Logger
}

func New(cams []*camera.Camera, janitor *record.Janitor, bus *events.Bus, log *slog.Logger) *Server {
	s := &Server{cameras: make(map[string]*camera.Camera), janitor: janitor, bus: bus, log: log}
	for _, c := range cams {
		s.cameras[c.Config.Name] = c
		s.order = append(s.order, c.Config.Name)
	}
	return s
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.index)
	mux.HandleFunc("GET /account", page(accountHTML))
	mux.Handle("GET /users", auth.RequireAdmin(page(usersHTML)))
	mux.HandleFunc("GET /style.css", asset("text/css; charset=utf-8", styleCSS))
	mux.HandleFunc("GET /nav.js", asset("text/javascript; charset=utf-8", navJS))
	mux.HandleFunc("GET /api/cameras", s.listCameras)
	mux.HandleFunc("GET /api/cameras/{name}/recordings", s.listRecordings)
	mux.HandleFunc("GET /api/storage", s.storage)
	mux.HandleFunc("GET /api/me", s.me)
	mux.HandleFunc("GET /api/ws", s.websocket)
	mux.HandleFunc("GET /live/{name}", s.liveStream)
	mux.HandleFunc("GET /snapshot/{name}", s.snapshot)
	mux.HandleFunc("GET /recordings/{name}/{file}", s.recording)
	return mux
}

func (s *Server) camera(w http.ResponseWriter, r *http.Request) (*camera.Camera, bool) {
	c, ok := s.cameras[r.PathValue("name")]
	if !ok {
		http.Error(w, "camera not found", http.StatusNotFound)
	}
	return c, ok
}

func (s *Server) index(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(indexHTML)
}

type cameraStatus struct {
	Name      string     `json:"name"`
	Online    bool       `json:"online"`
	LastFrame *time.Time `json:"last_frame,omitempty"`
	Restarts  int64      `json:"restarts"`
	Recording bool       `json:"recording"`
}

func (s *Server) listCameras(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, s.cameraStatuses())
}

func (s *Server) cameraStatuses() []cameraStatus {
	out := make([]cameraStatus, 0, len(s.order))
	for _, name := range s.order {
		c := s.cameras[name]
		st := cameraStatus{Name: name, Online: c.Online(), Restarts: c.Restarts(), Recording: c.Config.Record.IsEnabled()}
		if frame, at := c.Live.Latest(); frame != nil {
			st.LastFrame = &at
		}
		out = append(out, st)
	}
	return out
}

func (s *Server) listRecordings(w http.ResponseWriter, r *http.Request) {
	c, ok := s.camera(w, r)
	if !ok {
		return
	}
	segments, err := record.List(c.RecordDir)
	if err != nil {
		s.log.Error("list recordings", "camera", c.Config.Name, "err", err)
		http.Error(w, "cannot list recordings", http.StatusInternalServerError)
		return
	}
	writeJSON(w, segments)
}

// me returns the logged-in user; the name is empty when login is turned off.
func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"user": auth.UserFrom(r.Context()),
		"role": auth.RoleFrom(r.Context()),
		// Without a users file (login turned off) there's nothing to manage.
		"login": s.loginEnabled,
	})
}

func (s *Server) storage(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, s.janitor.Status())
}

func (s *Server) snapshot(w http.ResponseWriter, r *http.Request) {
	c, ok := s.camera(w, r)
	if !ok {
		return
	}
	frame, _ := c.Live.Latest()
	if frame == nil {
		http.Error(w, "no frame yet", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(frame)
}

// liveStream sends preview frames as multipart MJPEG, which every browser
// can show in a plain <img> tag.
func (s *Server) liveStream(w http.ResponseWriter, r *http.Request) {
	c, ok := s.camera(w, r)
	if !ok {
		return
	}
	frames, unsubscribe := c.Live.Subscribe()
	defer unsubscribe()

	const boundary = "sloopframe"
	w.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary="+boundary)
	w.Header().Set("Cache-Control", "no-store")
	rc := http.NewResponseController(w)

	send := func(frame []byte) error {
		if _, err := fmt.Fprintf(w, "--%s\r\nContent-Type: image/jpeg\r\nContent-Length: %d\r\n\r\n", boundary, len(frame)); err != nil {
			return err
		}
		// frame is shared with other viewers, so it is never appended to.
		if _, err := w.Write(frame); err != nil {
			return err
		}
		if _, err := w.Write([]byte("\r\n")); err != nil {
			return err
		}
		return rc.Flush()
	}

	if frame, _ := c.Live.Latest(); frame != nil {
		if send(frame) != nil {
			return
		}
	}
	for {
		select {
		case <-r.Context().Done():
			return
		case frame := <-frames:
			if send(frame) != nil {
				return
			}
		}
	}
}

func (s *Server) recording(w http.ResponseWriter, r *http.Request) {
	c, ok := s.camera(w, r)
	if !ok {
		return
	}
	file := r.PathValue("file")
	if !record.IsSegmentName(file) {
		http.Error(w, "invalid file name", http.StatusBadRequest)
		return
	}
	http.ServeFile(w, r, filepath.Join(c.RecordDir, file))
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func page(html []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(html)
	}
}

func asset(contentType string, body []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.Write(body)
	}
}

// SetLoginEnabled tells the server whether login is on, which the pages use
// to show or hide account features.
func (s *Server) SetLoginEnabled(on bool) { s.loginEnabled = on }
