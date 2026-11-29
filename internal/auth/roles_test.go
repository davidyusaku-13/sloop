package auth

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/davidyusaku-13/sloop/internal/events"
)

func TestOldUsersFileMeansAdmin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "users.json")
	// A file written before roles existed: no "role" field.
	old := `{"secret":"` + strings.Repeat("A", 43) + `","users":{"david":{"password_hash":"x","version":1}}}`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if role, _ := s.Role("david"); role != RoleAdmin {
		t.Errorf("user from before roles has role %q, want admin", role)
	}
}

func TestChangeDoesNotEraseAnotherProcessesEdit(t *testing.T) {
	server, path := newStore(t)
	cli, err := Open(path) // "sloop user" running while the server is up
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond) // make sure the modification time moves
	if err := cli.Add("bob", "bob-password", RoleViewer); err != nil {
		t.Fatal(err)
	}
	// The server hasn't reloaded yet and saves a change of its own.
	if err := server.Add("carol", "carol-password", RoleViewer); err != nil {
		t.Fatal(err)
	}
	again, _ := Open(path)
	if !slices.Equal(again.Names(), []string{"admin", "bob", "carol"}) {
		t.Errorf("users on disk = %v; bob, added by the other process, must survive", again.Names())
	}
}

func TestLastAdminIsProtected(t *testing.T) {
	s, _ := newStore(t) // admin "admin"
	if err := s.Add("bob", "password1", RoleViewer); err != nil {
		t.Fatal(err)
	}
	if err := s.SetRole("admin", RoleViewer); err != ErrLastAdmin {
		t.Errorf("demoting the last admin: got %v", err)
	}
	if err := s.Remove("admin"); err != ErrLastAdmin {
		t.Errorf("removing the last admin while bob remains: got %v", err)
	}
	if err := s.SetRole("bob", RoleAdmin); err != nil {
		t.Fatal(err)
	}
	if err := s.SetRole("admin", RoleViewer); err != nil {
		t.Errorf("demoting one of two admins should work: %v", err)
	}
	if err := s.SetRole("bob", "superuser"); err == nil {
		t.Error("unknown role accepted")
	}
}

// client is a logged-in user of a test server.
type client struct {
	t    *testing.T
	base string
	http *http.Client
}

func login(t *testing.T, base, user, password string) *client {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: base, http: &http.Client{
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	resp, err := c.http.PostForm(base+"/login", url.Values{"user": {user}, "password": {password}})
	if err != nil || resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("login %s: %v %v", user, err, resp)
	}
	return c
}

func (c *client) do(method, path, body string, headers ...string) (int, string) {
	c.t.Helper()
	req, _ := http.NewRequest(method, c.base+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func newAPIServer(t *testing.T) (*httptest.Server, *Store, *events.Subscription) {
	t.Helper()
	s, _ := newStore(t)
	bus := events.NewBus()
	sub := bus.Subscribe(64)
	t.Cleanup(sub.Close)
	app := RequireAdmin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "admin page") }))
	srv := httptest.NewServer(New(s, quiet, bus).Protect(app))
	t.Cleanup(srv.Close)
	return srv, s, sub
}

func TestUsersAPIPermissions(t *testing.T) {
	srv, store, sub := newAPIServer(t)
	admin := login(t, srv.URL, "admin", "correct horse")

	if code, body := admin.do("POST", "/api/users", `{"name":"bob","password":"bob-password"}`); code != http.StatusCreated {
		t.Fatalf("create bob: %d %s", code, body)
	}
	if role, _ := store.Role("bob"); role != RoleViewer {
		t.Errorf("new users default to %q, want viewer", role)
	}
	bob := login(t, srv.URL, "bob", "bob-password")

	// A viewer can't use the users API or admin pages.
	for _, req := range [][3]string{
		{"GET", "/api/users", ""},
		{"POST", "/api/users", `{"name":"eve","password":"eve-password","role":"admin"}`},
		{"PUT", "/api/users/admin/role", `{"role":"viewer"}`},
		{"DELETE", "/api/users/admin", ""},
		{"GET", "/", ""}, // the test app is admin-only
	} {
		if code, _ := bob.do(req[0], req[1], req[2]); code != http.StatusForbidden {
			t.Errorf("viewer %s %s: got %d, want 403", req[0], req[1], code)
		}
	}

	// Promotion works right away, without logging in again.
	if code, body := admin.do("PUT", "/api/users/bob/role", `{"role":"admin"}`); code != http.StatusNoContent {
		t.Fatalf("promote bob: %d %s", code, body)
	}
	if code, _ := bob.do("GET", "/api/users", ""); code != http.StatusOK {
		t.Errorf("bob after promotion: got %d, want 200", code)
	}
	var list []UserInfo
	_, body := admin.do("GET", "/api/users", "")
	json.Unmarshal([]byte(body), &list)
	if len(list) != 2 || list[1].Name != "bob" || list[1].Role != RoleAdmin || strings.Contains(body, "hash") {
		t.Errorf("users list = %s", body)
	}

	// The change was announced so open WebSockets can start over.
	found := false
	for len(sub.C()) > 0 {
		if e := <-sub.C(); e.Type == events.UserChanged && e.Data.(UserChangedData).User == "bob" {
			found = true
		}
	}
	if !found {
		t.Error("no auth.user_changed event for bob")
	}
}

func TestUsersAPISafeguards(t *testing.T) {
	srv, _, _ := newAPIServer(t)
	admin := login(t, srv.URL, "admin", "correct horse")

	cases := []struct {
		name, method, path, body string
		headers                  []string
		want                     int
	}{
		{"remove yourself", "DELETE", "/api/users/admin", "", nil, http.StatusBadRequest},
		{"demote the last admin", "PUT", "/api/users/admin/role", `{"role":"viewer"}`, nil, http.StatusConflict},
		{"reset your own password here", "PUT", "/api/users/admin/password", `{"password":"another-one"}`, nil, http.StatusBadRequest},
		{"unknown user", "DELETE", "/api/users/nobody", "", nil, http.StatusNotFound},
		{"bad role", "POST", "/api/users", `{"name":"x1","password":"password1","role":"root"}`, nil, http.StatusBadRequest},
		{"duplicate", "POST", "/api/users", `{"name":"admin","password":"password1"}`, nil, http.StatusConflict},
		{"unknown field", "POST", "/api/users", `{"name":"x2","password":"password1","is_admin":true}`, nil, http.StatusBadRequest},
		{"form instead of JSON", "POST", "/api/users", "name=x3&password=password1", []string{"Content-Type", "application/x-www-form-urlencoded"}, http.StatusUnsupportedMediaType},
		{"another site", "POST", "/api/users", `{"name":"x4","password":"password1"}`, []string{"Origin", "https://evil.example"}, http.StatusForbidden},
	}
	for _, tc := range cases {
		if code, body := admin.do(tc.method, tc.path, tc.body, tc.headers...); code != tc.want {
			t.Errorf("%s: got %d %s, want %d", tc.name, code, body, tc.want)
		}
	}
	// Same-origin requests from Sloop's own pages pass the Origin check.
	if code, body := admin.do("POST", "/api/users", `{"name":"x5","password":"password1"}`, "Origin", srv.URL); code != http.StatusCreated {
		t.Errorf("same origin: got %d %s", code, body)
	}
}

func TestChangeOwnPasswordKeepsThisSession(t *testing.T) {
	srv, _, _ := newAPIServer(t)
	laptop := login(t, srv.URL, "admin", "correct horse")
	phone := login(t, srv.URL, "admin", "correct horse")

	if code, _ := laptop.do("POST", "/api/me/password", `{"current":"wrong","new":"new-password-1"}`); code != http.StatusForbidden {
		t.Errorf("wrong current password: got %d, want 403", code)
	}
	if code, body := laptop.do("POST", "/api/me/password", `{"current":"correct horse","new":"short"}`); code != http.StatusBadRequest {
		t.Errorf("short new password: got %d %s, want 400", code, body)
	}
	if code, body := laptop.do("POST", "/api/me/password", `{"current":"correct horse","new":"new-password-1"}`); code != http.StatusNoContent {
		t.Fatalf("change: %d %s", code, body)
	}
	if code, _ := laptop.do("GET", "/api/users", ""); code != http.StatusOK {
		t.Errorf("the browser that changed the password should stay logged in, got %d", code)
	}
	if code, _ := phone.do("GET", "/api/users", ""); code != http.StatusUnauthorized {
		t.Errorf("other sessions should be signed out, got %d", code)
	}
	login(t, srv.URL, "admin", "new-password-1")
}

func TestRemovedUserIsLoggedOutAtOnce(t *testing.T) {
	srv, _, _ := newAPIServer(t)
	admin := login(t, srv.URL, "admin", "correct horse")
	admin.do("POST", "/api/users", `{"name":"carol","password":"carol-password","role":"admin"}`)
	carol := login(t, srv.URL, "carol", "carol-password")

	if code, _ := admin.do("DELETE", "/api/users/carol", ""); code != http.StatusNoContent {
		t.Fatalf("remove carol: %d", code)
	}
	if code, _ := carol.do("GET", "/api/users", ""); code != http.StatusUnauthorized {
		t.Errorf("removed user: got %d, want 401", code)
	}
}
