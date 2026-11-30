package web

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/davidyusaku-13/sloop/internal/camera"
	"github.com/davidyusaku-13/sloop/internal/catalog"
	"github.com/davidyusaku-13/sloop/internal/config"
	"github.com/davidyusaku-13/sloop/internal/events"
	"github.com/davidyusaku-13/sloop/internal/record"
)

func get(t *testing.T, u string) (int, []byte) {
	t.Helper()
	resp, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

func TestRecordingsAPI(t *testing.T) {
	root := t.TempDir()
	bus := events.NewBus()
	cam := camera.New(&config.Camera{Name: "phone", URL: "rtsp://x"}, root, quiet, bus)

	// Three finished one-minute segments from an hour ago, as dummy files.
	start := time.Now().Add(-time.Hour).Truncate(time.Minute)
	for i := range 3 {
		s := start.Add(time.Duration(i) * time.Minute)
		path := filepath.Join(root, "phone", s.Format("20060102-150405")+".mp4")
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, make([]byte, 1000), 0o644)
		e := s.Add(time.Minute)
		os.Chtimes(path, e, e)
	}
	srv, _, cat := newTestServerWithCatalog(t, bus, cam, root)
	if _, err := cat.Sync(context.Background(), root, func(string) time.Duration { return time.Minute }); err != nil {
		t.Fatal(err)
	}
	base := srv.URL + "/api/cameras/phone/recordings"

	code, body := get(t, base)
	var all []catalog.Segment
	json.Unmarshal(body, &all)
	if code != 200 || len(all) != 3 || !all[0].Start.After(all[2].Start) {
		t.Fatalf("list: %d %s", code, body)
	}

	// A range covering only the middle segment.
	from := start.Add(70 * time.Second).Format(time.RFC3339)
	to := start.Add(110 * time.Second).Format(time.RFC3339)
	code, body = get(t, base+"?from="+url.QueryEscape(from)+"&to="+url.QueryEscape(to))
	var mid []catalog.Segment
	json.Unmarshal(body, &mid)
	if code != 200 || len(mid) != 1 || !mid[0].Start.Equal(start.Add(time.Minute)) {
		t.Errorf("range: %d %s", code, body)
	}

	code, body = get(t, base+"/days")
	var days []catalog.Day
	json.Unmarshal(body, &days)
	total := 0
	for _, d := range days {
		total += d.Segments
	}
	if code != 200 || total != 3 {
		t.Errorf("days: %d %s", code, body)
	}

	for _, bad := range []string{"?from=yesterday", "?limit=0", "?limit=99999"} {
		if code, _ := get(t, base+bad); code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", bad, code)
		}
	}
	if code, _ := get(t, srv.URL+"/api/cameras/nope/recordings"); code != http.StatusNotFound {
		t.Errorf("unknown camera: got %d, want 404", code)
	}
}

func TestLatencyPage(t *testing.T) {
	srv, _ := newTestServer(t)
	res, err := http.Get(srv.URL + "/latency")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK || !strings.Contains(string(body), "Delay test") {
		t.Fatalf("GET /latency = %d, want the delay test page", res.StatusCode)
	}
}

func TestMotionEndpoint(t *testing.T) {
	bus := events.NewBus()
	cam := camera.New(&config.Camera{Name: "phone", URL: "rtsp://x"}, t.TempDir(), quiet, bus)
	srv, _, cat := newTestServerWithCatalog(t, bus, cam, t.TempDir())
	start := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	cat.AddMotion(context.Background(), "phone", catalog.Period{Start: start, End: start.Add(time.Minute)})

	res, err := http.Get(srv.URL + "/api/cameras/phone/motion?from=" + url.QueryEscape(start.Add(30*time.Second).Format(time.RFC3339)))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var periods []catalog.Period
	if err := json.NewDecoder(res.Body).Decode(&periods); err != nil || len(periods) != 1 || !periods[0].Start.Equal(start) {
		t.Fatalf("periods = %+v, err %v", periods, err)
	}
	if res, _ := http.Get(srv.URL + "/api/cameras/phone/motion?limit=nope"); res.StatusCode != http.StatusBadRequest {
		t.Errorf("bad limit: status %d, want 400", res.StatusCode)
	}
}

func TestMasksPageAndStatus(t *testing.T) {
	bus := events.NewBus()
	on := true
	cfg := &config.Camera{Name: "phone", URL: "rtsp://x", Motion: config.Motion{
		FPS: 5, Threshold: 30, ContourArea: 10, FrameHeight: 100, FrameAlpha: 0.01, LightningThreshold: 0.8, OffDelay: 30,
		Mask: map[string]*config.MotionMask{"monitor": {Enabled: &on, Coordinates: config.Polygons{{{X: 0.5, Y: 0.25}, {X: 0.7, Y: 0.25}, {X: 0.7, Y: 0.5}}}}},
	}, Zones: map[string]*config.Zone{
		"doorway": {FriendlyName: "Front door", Coordinates: config.ZonePolygon{{X: 0, Y: 0.5}, {X: 0.5, Y: 0.5}, {X: 0.5, Y: 1}}, Objects: config.Labels{"person"}},
	}}
	cam := camera.New(cfg, t.TempDir(), quiet, bus)
	srv, _, _ := newTestServerWithCatalog(t, bus, cam, t.TempDir())

	res, err := http.Get(srv.URL + "/masks")
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("GET /masks: %v %v", res.StatusCode, err)
	}
	res.Body.Close()

	res, err = http.Get(srv.URL + "/api/cameras")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var cams []struct {
		Zones []struct {
			Name         string
			FriendlyName string `json:"friendly_name"`
			Enabled      bool
			Polygon      []struct{ X, Y float64 }
			Objects      []string
		}
		Motion struct {
			Masks []struct {
				Name     string
				Enabled  bool
				Polygons [][]struct{ X, Y float64 }
			}
		}
	}
	if err := json.NewDecoder(res.Body).Decode(&cams); err != nil {
		t.Fatal(err)
	}
	m := cams[0].Motion.Masks
	if len(m) != 1 || m[0].Name != "monitor" || !m[0].Enabled || len(m[0].Polygons[0]) != 3 || m[0].Polygons[0][1].X != 0.7 {
		t.Fatalf("masks = %+v", m)
	}
	z := cams[0].Zones
	if len(z) != 1 || z[0].Name != "doorway" || z[0].FriendlyName != "Front door" || !z[0].Enabled || len(z[0].Polygon) != 3 || z[0].Objects[0] != "person" {
		t.Fatalf("zones = %+v", z)
	}
}

func TestObjectsAndSnapshots(t *testing.T) {
	root := t.TempDir()
	bus := events.NewBus()
	cam := camera.New(&config.Camera{Name: "phone", URL: "rtsp://x"}, root, quiet, bus)
	srv, _, cat := newTestServerWithCatalog(t, bus, cam, root)
	id := "20261130-091502-3f9a1c"
	jpeg := []byte{0xFF, 0xD8, 0xFF, 0xD9}
	if err := record.SaveSnapshot(cam.RecordDir, id, jpeg); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 11, 30, 9, 15, 2, 0, time.Local)
	cat.AddObject(context.Background(), "phone", catalog.ObjectPeriod{
		ID: id, Label: "person", Start: start, End: start.Add(time.Minute), Score: 0.9,
		Box: &catalog.Box{X: 0.1, Y: 0.2, W: 0.3, H: 0.4}, Snapshot: true,
	})

	code, body := get(t, srv.URL+"/api/cameras/phone/objects")
	var objs []catalog.ObjectPeriod
	json.Unmarshal(body, &objs)
	if code != 200 || len(objs) != 1 || objs[0].ID != id || objs[0].Box == nil || !objs[0].Snapshot {
		t.Fatalf("objects: %d %s", code, body)
	}

	base := srv.URL + "/api/cameras/phone/objects/"
	if code, body := get(t, base+id+"/snapshot.jpg"); code != 200 || string(body) != string(jpeg) {
		t.Errorf("snapshot: %d %q", code, body)
	}
	if code, _ := get(t, base+"20261130-091502-000000/snapshot.jpg"); code != http.StatusNotFound {
		t.Errorf("missing snapshot: got %d, want 404", code)
	}
	for _, bad := range []string{"..%2F..%2Fsloop.db", "abc"} {
		if code, _ := get(t, base+bad+"/snapshot.jpg"); code != http.StatusBadRequest {
			t.Errorf("id %q: got %d, want 400", bad, code)
		}
	}
}

func TestShellPages(t *testing.T) {
	srv, _ := newTestServer(t)
	for path, want := range map[string]string{
		"/":             "/cams.js",
		"/camera/phone": "/cams.js",
		"/events":       "<h1>Events</h1>",
		"/cams.js":      "window.Sloop",
		"/nav.js":       "buildShell",
	} {
		code, body := get(t, srv.URL+path)
		if code != http.StatusOK || !strings.Contains(string(body), want) {
			t.Errorf("GET %s = %d, want it to contain %q", path, code, want)
		}
	}
	if code, _ := get(t, srv.URL+"/camera/nope"); code != http.StatusNotFound {
		t.Errorf("GET /camera/nope = %d, want 404", code)
	}
}
