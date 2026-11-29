package web

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/davidyusaku-13/sloop/internal/auth"
	"github.com/davidyusaku-13/sloop/internal/camera"
	"github.com/davidyusaku-13/sloop/internal/catalog"
	"github.com/davidyusaku-13/sloop/internal/config"
	"github.com/davidyusaku-13/sloop/internal/events"
	"github.com/davidyusaku-13/sloop/internal/record"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func newTestServer(t *testing.T) (*httptest.Server, *events.Bus) {
	t.Helper()
	bus := events.NewBus()
	cam := camera.New(&config.Camera{Name: "phone", URL: "rtsp://x"}, t.TempDir(), quiet, bus)
	srv, bus, _ := newTestServerWithCatalog(t, bus, cam, t.TempDir())
	return srv, bus
}

// newTestServerWithCatalog serves cam with a catalog of the recordings
// under root.
func newTestServerWithCatalog(t *testing.T, bus *events.Bus, cam *camera.Camera, root string) (*httptest.Server, *events.Bus, *catalog.Catalog) {
	t.Helper()
	janitor := record.NewJanitor(record.Policy{Root: root}, quiet, bus)
	cat, err := catalog.Open(filepath.Join(t.TempDir(), "sloop.db"), quiet, bus)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cat.Close() })
	h := New([]*camera.Camera{cam}, janitor, cat, bus, quiet).Handler()
	// Act as the user named in the X-Test-User header, with the role in
	// X-Test-Role, the way auth.Protect does for real logins.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u := r.Header.Get("X-Test-User"); u != "" {
			r = r.WithContext(auth.WithIdentity(r.Context(), u, r.Header.Get("X-Test-Role")))
		}
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, bus, cat
}

func dial(t *testing.T, srv *httptest.Server) *websocket.Conn {
	t.Helper()
	return dialAs(t, srv, "", "")
}

func dialAs(t *testing.T, srv *httptest.Server, user, role string) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var opts *websocket.DialOptions
	if user != "" {
		opts = &websocket.DialOptions{HTTPHeader: http.Header{"X-Test-User": {user}, "X-Test-Role": {role}}}
	}
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/api/ws", opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	return conn
}

type message struct {
	Type   string          `json:"type"`
	Camera string          `json:"camera"`
	Data   json.RawMessage `json:"data"`
}

func read(t *testing.T, conn *websocket.Conn) message {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, raw, err := conn.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var m message
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestWebSocketSnapshotThenEvents(t *testing.T) {
	srv, bus := newTestServer(t)
	conn := dial(t, srv)

	first := read(t, conn)
	if first.Type != snapshotType {
		t.Fatalf("first message = %s, want snapshot", first.Type)
	}
	var snap struct {
		Cameras []cameraStatus `json:"cameras"`
	}
	json.Unmarshal(first.Data, &snap)
	if len(snap.Cameras) != 1 || snap.Cameras[0].Name != "phone" || snap.Cameras[0].Online {
		t.Errorf("snapshot cameras = %+v", snap.Cameras)
	}

	bus.Publish(events.Event{Type: events.CameraOnline, Camera: "phone"})
	if m := read(t, conn); m.Type != events.CameraOnline || m.Camera != "phone" {
		t.Errorf("got %+v, want camera.online for phone", m)
	}
}

func TestWebSocketLoginEventsForAdminsOnly(t *testing.T) {
	srv, bus := newTestServer(t)
	admin := dialAs(t, srv, "david", auth.RoleAdmin)
	viewer := dialAs(t, srv, "mom", auth.RoleViewer)
	read(t, admin)
	read(t, viewer)

	bus.Publish(events.Event{Type: events.LoginFailed, Data: auth.LoginData{User: "x", IP: "1.2.3.4"}})
	bus.Publish(events.Event{Type: events.CameraOnline, Camera: "phone"})

	if m := read(t, admin); m.Type != events.LoginFailed {
		t.Errorf("admin: got %s, want auth.login_failed first", m.Type)
	}
	if m := read(t, viewer); m.Type != events.CameraOnline {
		t.Errorf("viewer: got %s, want camera.online (no login events)", m.Type)
	}
}

func TestWebSocketClosesWhenTheUserChanges(t *testing.T) {
	srv, bus := newTestServer(t)
	mom := dialAs(t, srv, "mom", auth.RoleAdmin)
	dad := dialAs(t, srv, "dad", auth.RoleAdmin)
	read(t, mom)
	read(t, dad)

	bus.Publish(events.Event{Type: events.UserChanged, Data: auth.UserChangedData{User: "mom"}})
	bus.Publish(events.Event{Type: events.CameraOnline, Camera: "phone"})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, _, err := mom.Read(ctx); websocket.CloseStatus(err) != websocket.StatusPolicyViolation {
		t.Errorf("mom's socket: got %v, want it closed so the page reconnects", err)
	}
	if m := read(t, dad); m.Type != events.CameraOnline {
		t.Errorf("dad's socket should stay open, got %s", m.Type)
	}
}

func TestWebSocketDropsClientThatFallsBehind(t *testing.T) {
	srv, bus := newTestServer(t)
	conn := dial(t, srv)
	read(t, conn) // snapshot

	// Publish far more than the buffer while the client reads nothing.
	for range wsBuffer * 20 {
		bus.Publish(events.Event{Type: events.StorageStatus, Data: strings.Repeat("x", 4096)})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for {
		if _, _, err := conn.Read(ctx); err != nil {
			if websocket.CloseStatus(err) != websocket.StatusTryAgainLater {
				t.Fatalf("closed with %v, want StatusTryAgainLater", err)
			}
			return
		}
	}
}

func TestWebSocketRejectsOtherOrigins(t *testing.T) {
	srv, _ := newTestServer(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, resp, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/api/ws", &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": {"https://evil.example"}},
	})
	if err == nil {
		t.Fatal("a page on another site could open the socket")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Errorf("got %v, want 403", resp)
	}
}
