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
