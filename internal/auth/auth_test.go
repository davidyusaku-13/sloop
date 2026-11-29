package auth

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func newStore(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "users.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Add("admin", "correct horse", RoleAdmin); err != nil {
		t.Fatal(err)
	}
	return s, path
}

func TestStorePersistsAndChecksPasswords(t *testing.T) {
	s, path := newStore(t)
	again, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := again.Check("admin", "correct horse"); err != nil {
		t.Errorf("right password rejected: %v", err)
	}
	if _, err := again.Check("admin", "wrong"); err != ErrBadPassword {
		t.Errorf("wrong password: got %v", err)
	}
	if _, err := again.Check("nobody", "correct horse"); err != ErrBadPassword {
		t.Errorf("unknown user: got %v", err)
	}
	if err := s.Add("admin", "another one", RoleAdmin); err != ErrUserExists {
		t.Errorf("duplicate add: got %v", err)
	}
	if err := s.Add("Bad Name", "password1", RoleViewer); err == nil {
		t.Error("invalid user name accepted")
	}
	if err := s.Add("bob", "short", RoleViewer); err == nil {
		t.Error("short password accepted")
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), "correct horse") {
		t.Error("users file contains a plain-text password")
	}
}

func TestTokens(t *testing.T) {
	s, _ := newStore(t)
	now := time.Now()
	version, _ := s.Check("admin", "correct horse")
	token := s.newToken("admin", version, now)

	if name, ok := s.verifyToken(token, now); !ok || name != "admin" {
		t.Fatalf("valid token rejected")
	}
	if _, ok := s.verifyToken(token, now.Add(SessionLength+time.Second)); ok {
		t.Error("expired token accepted")
	}
	payload, sig, _ := strings.Cut(token, ".")
	forged := encode([]byte("root|1|9999999999")) + "." + sig
	if _, ok := s.verifyToken(forged, now); ok {
		t.Error("token with a changed payload accepted")
	}
	if _, ok := s.verifyToken(payload+".AAAA", now); ok {
		t.Error("token with a bad signature accepted")
	}

	if err := s.SetPassword("admin", "new password"); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.verifyToken(token, now); ok {
		t.Error("token still valid after a password change")
	}
}

func TestReloadIfChangedSeesOtherProcess(t *testing.T) {
	s, path := newStore(t)
	other, err := Open(path) // stands in for "sloop user add" in another process
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond) // make sure the modification time moves
	if err := other.Add("bob", "password1", RoleViewer); err != nil {
		t.Fatal(err)
	}
	if err := s.ReloadIfChanged(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Check("bob", "password1"); err != nil {
		t.Errorf("user added by another process not seen: %v", err)
	}
}

func TestLimiterBlocksAfterFailures(t *testing.T) {
	l := newLimiter()
	now := time.Now()
	for range maxFailures - 1 {
		l.fail("1.2.3.4", now)
	}
	if _, blocked := l.blocked("1.2.3.4", now); blocked {
		t.Fatal("blocked too early")
	}
	l.fail("1.2.3.4", now)
	if _, blocked := l.blocked("1.2.3.4", now); !blocked {
		t.Fatal("not blocked after max failures")
	}
	if _, blocked := l.blocked("5.6.7.8", now); blocked {
		t.Error("other IPs must not be blocked")
	}
	if _, blocked := l.blocked("1.2.3.4", now.Add(blockFor+time.Second)); blocked {
		t.Error("block should expire")
	}
}

func TestSafeNext(t *testing.T) {
	for in, want := range map[string]string{
		"/live/phone":      "/live/phone",
		"":                 "/",
		"https://evil.com": "/",
		"//evil.com":       "/",
		`/\evil.com`:       "/",
		"/login":           "/",
	} {
		if got := safeNext(in); got != want {
			t.Errorf("safeNext(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestProtectFlow(t *testing.T) {
	s, _ := newStore(t)
	a := New(s, quiet, nil)
	app := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "hello "+UserFrom(r.Context()))
	})
	srv := httptest.NewServer(a.Protect(app))
	defer srv.Close()
	noRedirect := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	// Pages redirect to the login page; the API answers 401.
	resp, _ := noRedirect.Get(srv.URL + "/live/phone")
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/login?next=%2Flive%2Fphone" {
		t.Fatalf("page without login: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}
	resp, _ = noRedirect.Get(srv.URL + "/api/cameras")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("api without login: %d", resp.StatusCode)
	}

	// Wrong password, then the right one.
	resp, _ = noRedirect.PostForm(srv.URL+"/login", url.Values{"user": {"admin"}, "password": {"nope"}})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong password: %d", resp.StatusCode)
	}
	resp, _ = noRedirect.PostForm(srv.URL+"/login", url.Values{"user": {"admin"}, "password": {"correct horse"}, "next": {"/live/phone"}})
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/live/phone" {
		t.Fatalf("login: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}
	var session *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == cookieName {
			session = c
		}
	}
	if session == nil || !session.HttpOnly || session.SameSite != http.SameSiteLaxMode {
		t.Fatalf("session cookie missing or not HttpOnly/SameSite: %+v", session)
	}

	req, _ := http.NewRequest("GET", srv.URL+"/api/cameras", nil)
	req.AddCookie(session)
	resp, _ = noRedirect.Do(req)
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || string(body) != "hello admin" {
		t.Fatalf("with session: %d %q", resp.StatusCode, body)
	}
}

func TestProtectBlocksBruteForce(t *testing.T) {
	s, _ := newStore(t)
	srv := httptest.NewServer(New(s, quiet, nil).Protect(http.NotFoundHandler()))
	defer srv.Close()
	for range maxFailures {
		http.PostForm(srv.URL+"/login", url.Values{"user": {"admin"}, "password": {"guess"}})
	}
	// Even the right password is refused while the IP is blocked.
	resp, _ := http.PostForm(srv.URL+"/login", url.Values{"user": {"admin"}, "password": {"correct horse"}})
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("got %d, want 429", resp.StatusCode)
	}
}
