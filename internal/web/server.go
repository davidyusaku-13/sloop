// Package web serves Sloop's HTTP API, live view and recordings.
package web

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/davidyusaku-13/sloop/internal/auth"
	"github.com/davidyusaku-13/sloop/internal/camera"
	"github.com/davidyusaku-13/sloop/internal/catalog"
	"github.com/davidyusaku-13/sloop/internal/config"
	"github.com/davidyusaku-13/sloop/internal/detect"
	"github.com/davidyusaku-13/sloop/internal/events"
	"github.com/davidyusaku-13/sloop/internal/record"
	"github.com/davidyusaku-13/sloop/internal/review"
)

//go:embed index.html
var indexHTML []byte

//go:embed account.html
var accountHTML []byte

//go:embed users.html
var usersHTML []byte

//go:embed latency.html
var latencyHTML []byte

//go:embed masks.html
var masksHTML []byte

//go:embed camera.html
var cameraHTML []byte

//go:embed events.html
var eventsHTML []byte

//go:embed review.html
var reviewHTML []byte

//go:embed cams.js
var camsJS []byte

//go:embed style.css
var styleCSS []byte

//go:embed nav.js
var navJS []byte

type Server struct {
	// loginEnabled is false when auth.enabled is off in the config.
	loginEnabled bool
	bus          *events.Bus
	janitor      *record.Janitor
	catalog      *catalog.Catalog
	cameras      map[string]*camera.Camera
	order        []string
	log          *slog.Logger
}

func New(cams []*camera.Camera, janitor *record.Janitor, cat *catalog.Catalog, bus *events.Bus, log *slog.Logger) *Server {
	s := &Server{cameras: make(map[string]*camera.Camera), janitor: janitor, catalog: cat, bus: bus, log: log}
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
	mux.HandleFunc("GET /latency", page(latencyHTML))
	mux.HandleFunc("GET /masks", page(masksHTML))
	mux.HandleFunc("GET /events", page(eventsHTML))
	mux.HandleFunc("GET /review", page(reviewHTML))
	mux.HandleFunc("GET /camera/{name}", s.cameraPage)
	mux.HandleFunc("GET /style.css", asset("text/css; charset=utf-8", styleCSS))
	mux.HandleFunc("GET /nav.js", asset("text/javascript; charset=utf-8", navJS))
	mux.HandleFunc("GET /cams.js", asset("text/javascript; charset=utf-8", camsJS))
	mux.HandleFunc("GET /api/cameras", s.listCameras)
	mux.HandleFunc("GET /api/cameras/{name}/recordings", s.listRecordings)
	mux.HandleFunc("GET /api/cameras/{name}/recordings/days", s.recordingDays)
	mux.HandleFunc("GET /api/cameras/{name}/motion", s.listMotion)
	mux.HandleFunc("GET /api/cameras/{name}/objects", s.listObjects)
	mux.HandleFunc("GET /api/cameras/{name}/objects/{id}/snapshot.jpg", s.objectSnapshot)
	mux.HandleFunc("GET /api/review", s.listReviews)
	mux.HandleFunc("POST /api/review/reviewed", s.markReviewed)
	mux.HandleFunc("GET /api/cameras/{name}/review/{id}/thumbnail.jpg", s.reviewThumb)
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

// cameraPage shows one camera: its live view, events and recordings.
func (s *Server) cameraPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.camera(w, r); !ok {
		return
	}
	page(cameraHTML)(w, r)
}

type cameraStatus struct {
	Name      string     `json:"name"`
	Online    bool       `json:"online"`
	LastFrame *time.Time `json:"last_frame,omitempty"`
	Restarts  int64      `json:"restarts"`
	Recording bool       `json:"recording"`
	// Motion is null when motion detection is off for the camera.
	Motion *motionStatus `json:"motion"`
	// Objects is null when object detection is off or unavailable.
	Objects *objectStatus `json:"objects"`
	Zones   []zoneStatus  `json:"zones"`
}

type objectStatus struct {
	Labels []string      `json:"labels"` // what's looked for
	Seen   []detect.Seen `json:"seen"`   // what's in view now
}

type zoneStatus struct {
	Name         string         `json:"name"`
	FriendlyName string         `json:"friendly_name,omitempty"`
	Enabled      bool           `json:"enabled"`
	Polygon      []config.Point `json:"polygon"`
	Objects      []string       `json:"objects"` // empty means all
}

type motionStatus struct {
	Active bool         `json:"active"`
	Since  *time.Time   `json:"since,omitempty"`
	Masks  []maskStatus `json:"masks"`
}

type maskStatus struct {
	Name         string           `json:"name"`
	FriendlyName string           `json:"friendly_name,omitempty"`
	Enabled      bool             `json:"enabled"`
	Polygons     [][]config.Point `json:"polygons"`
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
		if c.Motion != nil {
			active, since := c.Motion.Active()
			st.Motion = &motionStatus{Active: active, Masks: []maskStatus{}}
			masks := c.Config.Motion.Mask
			names := make([]string, 0, len(masks))
			for name := range masks {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				m := masks[name]
				st.Motion.Masks = append(st.Motion.Masks, maskStatus{
					Name: name, FriendlyName: m.FriendlyName, Enabled: m.IsEnabled(), Polygons: m.Coordinates,
				})
			}
			if active {
				st.Motion.Since = &since
			}
		}
		if c.Objects != nil {
			seen := c.Objects.Seen()
			if seen == nil {
				seen = []detect.Seen{}
			}
			st.Objects = &objectStatus{Labels: c.Config.Detect.Objects, Seen: seen}
		}
		st.Zones = []zoneStatus{}
		for _, name := range slices.Sorted(maps.Keys(c.Config.Zones)) {
			if z := c.Config.Zones[name]; z != nil {
				st.Zones = append(st.Zones, zoneStatus{
					Name: name, FriendlyName: z.FriendlyName, Enabled: z.IsEnabled(),
					Polygon: z.Coordinates, Objects: append([]string{}, z.Objects...),
				})
			}
		}
		out = append(out, st)
	}
	return out
}

// listRecordings returns a camera's finished segments, newest first.
// Optional query parameters: from and to (RFC 3339 times; segments that
// overlap the range), and limit (default 500, at most 5000).
func (s *Server) listRecordings(w http.ResponseWriter, r *http.Request) {
	c, ok := s.camera(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	from, err1 := parseTime(q.Get("from"))
	to, err2 := parseTime(q.Get("to"))
	limit, err3 := parseLimit(q.Get("limit"))
	if err := errors.Join(err1, err2, err3); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	segments, err := s.catalog.List(r.Context(), c.Config.Name, from, to, limit)
	if err != nil {
		s.log.Error("list recordings", "camera", c.Config.Name, "err", err)
		http.Error(w, "cannot list recordings", http.StatusInternalServerError)
		return
	}
	writeJSON(w, segments)
}

// listMotion returns a camera's motion periods, newest first, with the same
// from, to and limit parameters as listRecordings.
func (s *Server) listMotion(w http.ResponseWriter, r *http.Request) {
	c, ok := s.camera(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	from, err1 := parseTime(q.Get("from"))
	to, err2 := parseTime(q.Get("to"))
	limit, err3 := parseLimit(q.Get("limit"))
	if err := errors.Join(err1, err2, err3); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	periods, err := s.catalog.Motion(r.Context(), c.Config.Name, from, to, limit)
	if err != nil {
		s.log.Error("list motion", "camera", c.Config.Name, "err", err)
		http.Error(w, "cannot list motion", http.StatusInternalServerError)
		return
	}
	writeJSON(w, periods)
}

// listObjects returns a camera's object periods, newest first, with the
// same from, to and limit parameters as listRecordings.
func (s *Server) listObjects(w http.ResponseWriter, r *http.Request) {
	c, ok := s.camera(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	from, err1 := parseTime(q.Get("from"))
	to, err2 := parseTime(q.Get("to"))
	limit, err3 := parseLimit(q.Get("limit"))
	if err := errors.Join(err1, err2, err3); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	periods, err := s.catalog.Objects(r.Context(), c.Config.Name, from, to, limit)
	if err != nil {
		s.log.Error("list objects", "camera", c.Config.Name, "err", err)
		http.Error(w, "cannot list objects", http.StatusInternalServerError)
		return
	}
	writeJSON(w, periods)
}

// recordingDays returns one entry per local day with recordings, newest first.
func (s *Server) recordingDays(w http.ResponseWriter, r *http.Request) {
	c, ok := s.camera(w, r)
	if !ok {
		return
	}
	days, err := s.catalog.Days(r.Context(), c.Config.Name)
	if err != nil {
		s.log.Error("list recording days", "camera", c.Config.Name, "err", err)
		http.Error(w, "cannot list recordings", http.StatusInternalServerError)
		return
	}
	writeJSON(w, days)
}

func parseTime(v string) (time.Time, error) {
	if v == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}, fmt.Errorf("times must look like 2026-11-29T08:00:00+07:00: %q", v)
	}
	return t, nil
}

func parseLimit(v string) (int, error) {
	if v == "" {
		return 500, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > 5000 {
		return 0, fmt.Errorf("limit must be between 1 and 5000: %q", v)
	}
	return n, nil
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

	// Browsers show a part only once the next boundary arrives, so each
	// frame is followed by its closing boundary right away rather than
	// waiting for the next frame to bring it.
	send := func(frame []byte) error {
		if _, err := fmt.Fprintf(w, "Content-Type: image/jpeg\r\nContent-Length: %d\r\n\r\n", len(frame)); err != nil {
			return err
		}
		// frame is shared with other viewers, so it is never appended to.
		if _, err := w.Write(frame); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "\r\n--%s\r\n", boundary); err != nil {
			return err
		}
		return rc.Flush()
	}

	if _, err := fmt.Fprintf(w, "--%s\r\n", boundary); err != nil {
		return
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

// objectSnapshot serves the saved snapshot of a tracked object: the clean
// preview frame. The box is in the object's box field, for the page to draw.
func (s *Server) objectSnapshot(w http.ResponseWriter, r *http.Request) {
	c, ok := s.camera(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if !record.IsEventID(id) {
		http.Error(w, "invalid object id", http.StatusBadRequest)
		return
	}
	// Snapshots never change, so the browser may keep them.
	w.Header().Set("Cache-Control", "private, max-age=86400")
	http.ServeFile(w, r, record.SnapshotPath(c.RecordDir, id))
}

// listReviews returns review items, newest first, with whether the user
// asking has reviewed each. Optional query parameters: cameras (comma
// separated), severity (alert or detection), reviewed (true or false), from
// and to (as for listRecordings, and an item in progress overlaps any time
// after its start), and limit (default 500, at most 5000).
func (s *Server) listReviews(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	from, err1 := parseTime(q.Get("from"))
	to, err2 := parseTime(q.Get("to"))
	limit, err3 := parseLimit(q.Get("limit"))
	var err4 error
	sev := review.Severity(q.Get("severity"))
	if sev != "" && sev != review.Alert && sev != review.Detection {
		err4 = fmt.Errorf("severity must be alert or detection: %q", sev)
	}
	var reviewed *bool
	if v := q.Get("reviewed"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			err4 = errors.Join(err4, fmt.Errorf("reviewed must be true or false: %q", v))
		}
		reviewed = &b
	}
	if err := errors.Join(err1, err2, err3, err4); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var cams []string
	if v := q.Get("cameras"); v != "" {
		cams = strings.Split(v, ",")
	}
	items, err := s.catalog.Reviews(r.Context(), catalog.ReviewQuery{
		Cameras: cams, Severity: sev, From: from, To: to, User: auth.UserFrom(r.Context()), Reviewed: reviewed, Limit: limit,
	})
	if err != nil {
		s.log.Error("list review items", "err", err)
		http.Error(w, "cannot list review items", http.StatusInternalServerError)
		return
	}
	writeJSON(w, items)
}

// markReviewed marks review items as reviewed, or not, for the user asking.
// The body is {"items": [{"camera": "phone", "id": "..."}], "reviewed": true};
// reviewed defaults to true.
func (s *Server) markReviewed(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Items    []catalog.ReviewRef `json:"items"`
		Reviewed *bool               `json:"reviewed"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		jsonError(w, "the body must be JSON with an items list", http.StatusBadRequest)
		return
	}
	if len(body.Items) == 0 || len(body.Items) > 5000 {
		jsonError(w, "items must list 1 to 5000 review items", http.StatusBadRequest)
		return
	}
	for _, it := range body.Items {
		if _, ok := s.cameras[it.Camera]; !ok || !record.IsEventID(it.ID) {
			jsonError(w, fmt.Sprintf("unknown review item %q on camera %q", it.ID, it.Camera), http.StatusBadRequest)
			return
		}
	}
	reviewed := body.Reviewed == nil || *body.Reviewed
	if err := s.catalog.SetReviewed(r.Context(), auth.UserFrom(r.Context()), body.Items, reviewed); err != nil {
		s.log.Error("mark review items", "err", err)
		jsonError(w, "cannot save that", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// reviewThumb serves a review item's thumbnail. It changes while the item
// is in progress, so the browser checks for a newer one each time.
func (s *Server) reviewThumb(w http.ResponseWriter, r *http.Request) {
	c, ok := s.camera(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if !record.IsEventID(id) {
		http.Error(w, "invalid review id", http.StatusBadRequest)
		return
	}
	w.Header().Set("Cache-Control", "private, no-cache")
	http.ServeFile(w, r, record.ReviewThumbPath(c.RecordDir, id))
}

func jsonError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
