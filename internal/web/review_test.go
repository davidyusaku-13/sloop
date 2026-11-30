package web

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/davidyusaku-13/sloop/internal/camera"
	"github.com/davidyusaku-13/sloop/internal/catalog"
	"github.com/davidyusaku-13/sloop/internal/config"
	"github.com/davidyusaku-13/sloop/internal/events"
	"github.com/davidyusaku-13/sloop/internal/record"
	"github.com/davidyusaku-13/sloop/internal/review"
)

func TestReviewAPI(t *testing.T) {
	root := t.TempDir()
	bus := events.NewBus()
	cam := camera.New(&config.Camera{Name: "phone", URL: "rtsp://x"}, root, quiet, bus)
	srv, _, cat := newTestServerWithCatalog(t, bus, cam, root)
	start := time.Date(2026, 11, 30, 9, 15, 2, 0, time.Local)
	end := start.Add(time.Minute)
	alert, det := "20261130-091502-aaaaaa", "20261130-092000-bbbbbb"
	cat.SaveReview(context.Background(), review.Item{ID: alert, Camera: "phone", Severity: review.Alert, Start: start, End: &end,
		Objects: []string{"person"}, Detections: []string{}, Zones: []string{"door"}}, true)
	cat.SaveReview(context.Background(), review.Item{ID: det, Camera: "phone", Severity: review.Detection, Start: start.Add(5 * time.Minute),
		Objects: []string{"dog"}, Detections: []string{}, Zones: []string{}}, false)
	jpeg := []byte{0xFF, 0xD8, 0xFF, 0xD9}
	record.SaveReviewThumb(cam.RecordDir, alert, jpeg)

	list := func(user, query string) []catalog.ReviewItem {
		t.Helper()
		req, _ := http.NewRequest("GET", srv.URL+"/api/review"+query, nil)
		req.Header.Set("X-Test-User", user)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var items []catalog.ReviewItem
		if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&items) != nil {
			t.Fatalf("GET /api/review%s = %d", query, res.StatusCode)
		}
		return items
	}
	post := func(user, body string) int {
		t.Helper()
		req, _ := http.NewRequest("POST", srv.URL+"/api/review/reviewed", bytes.NewBufferString(body))
		req.Header.Set("X-Test-User", user)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}

	if got := list("ann", ""); len(got) != 2 || got[0].ID != det || got[0].End != nil || got[1].ID != alert || !got[1].Thumbnail {
		t.Fatalf("all = %+v", got)
	}
	if got := list("ann", "?severity=alert&cameras=phone"); len(got) != 1 || got[0].ID != alert {
		t.Errorf("alerts = %+v", got)
	}
	if code := post("ann", `{"items": [{"camera": "phone", "id": "`+alert+`"}]}`); code != http.StatusNoContent {
		t.Fatalf("mark reviewed = %d", code)
	}
	if got := list("ann", "?reviewed=false"); len(got) != 1 || got[0].ID != det {
		t.Errorf("ann's unreviewed = %+v, want only the detection", got)
	}
	if got := list("bob", "?reviewed=false"); len(got) != 2 {
		t.Errorf("bob's unreviewed = %d items, want 2: marks are per user", len(got))
	}
	post("ann", `{"items": [{"camera": "phone", "id": "`+alert+`"}], "reviewed": false}`)
	if got := list("ann", "?reviewed=false"); len(got) != 2 {
		t.Errorf("after unmarking, ann has %d unreviewed, want 2", len(got))
	}

	for _, body := range []string{
		`{"items": []}`,
		`{"items": [{"camera": "yard", "id": "` + alert + `"}]}`,
		`{"items": [{"camera": "phone", "id": "../../sloop.db"}]}`,
		`not json`,
	} {
		if code := post("ann", body); code != http.StatusBadRequest {
			t.Errorf("POST %s = %d, want 400", body, code)
		}
	}
	for _, q := range []string{"?severity=loud", "?reviewed=maybe", "?limit=0"} {
		if code, _ := get(t, srv.URL+"/api/review"+q); code != http.StatusBadRequest {
			t.Errorf("GET /api/review%s = %d, want 400", q, code)
		}
	}

	base := srv.URL + "/api/cameras/phone/review/"
	if code, body := get(t, base+alert+"/thumbnail.jpg"); code != 200 || string(body) != string(jpeg) {
		t.Errorf("thumbnail: %d %q", code, body)
	}
	if code, _ := get(t, base+det+"/thumbnail.jpg"); code != http.StatusNotFound {
		t.Errorf("missing thumbnail: got %d, want 404", code)
	}
	if code, _ := get(t, base+"..%2F..%2Fsloop.db/thumbnail.jpg"); code != http.StatusBadRequest {
		t.Errorf("bad id: got %d, want 400", code)
	}
	if code, body := get(t, srv.URL+"/review"); code != 200 || !bytes.Contains(body, []byte("Mark these as reviewed")) {
		t.Errorf("GET /review = %d", code)
	}
}
