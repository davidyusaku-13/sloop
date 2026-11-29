package auth

import (
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/davidyusaku-13/sloop/internal/events"
)

const cookieName = "sloop_session"

// reloadEvery limits how often the users file is checked for changes.
const reloadEvery = 2 * time.Second

//go:embed login.html
var loginHTML string

var loginPage = template.Must(template.New("login").Parse(loginHTML))

type ctxKey struct{}

type identity struct {
	name, role string
}

// UserFrom returns the logged-in user of a request handled by Auth.Protect,
// or "" when login is turned off.
func UserFrom(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(identity)
	return id.name
}

// RoleFrom returns the logged-in user's role. Without a login (login turned
// off) everyone can do everything, so it returns RoleAdmin.
func RoleFrom(ctx context.Context) string {
	if id, ok := ctx.Value(ctxKey{}).(identity); ok {
		return id.role
	}
	return RoleAdmin
}

// WithIdentity returns ctx as if name had logged in with role. Protect does
// this for real requests; tests of other packages use it directly.
func WithIdentity(ctx context.Context, name, role string) context.Context {
	return context.WithValue(ctx, ctxKey{}, identity{name: name, role: role})
}

// RequireAdmin answers 403 unless the request's user is an admin.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if RoleFrom(r.Context()) != RoleAdmin {
			http.Error(w, "only admins can do this", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Auth serves the login page and guards every other route.
type Auth struct {
	store   *Store
	limiter *limiter
	log     *slog.Logger
	bus     *events.Bus
	now     func() time.Time

	reloadMu   sync.Mutex
	lastReload time.Time

	api http.Handler
}

// LoginData is the Data of auth.login and auth.login_failed events.
type LoginData struct {
	User string `json:"user"`
	IP   string `json:"ip"`
}

// New creates the login guard. bus may be nil.
func New(store *Store, log *slog.Logger, bus *events.Bus) *Auth {
	a := &Auth{store: store, limiter: newLimiter(), log: log, bus: bus, now: time.Now}
	a.api = a.apiHandler()
	return a
}

// Protect serves /login and /logout itself and passes every other request
// to next only when it carries a valid session. It also serves the users
// API (/api/users, /api/me/password).
//
// Requests that change something must come from Sloop's own pages: when the
// browser sends an Origin header, it has to match this server. Together with
// the SameSite session cookie, this stops other websites from acting with
// the user's login.
func (a *Auth) Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login":
			a.login(w, r)
			return
		case "/logout":
			a.logout(w, r)
			return
		}
		a.reloadUsers()
		if c, err := r.Cookie(cookieName); err == nil {
			if name, ok := a.store.verifyToken(c.Value, a.now()); ok {
				role, ok := a.store.Role(name)
				if !ok {
					http.Error(w, "login required", http.StatusUnauthorized)
					return
				}
				if !safeMethod(r.Method) && !sameOrigin(r) {
					http.Error(w, "request from another site refused", http.StatusForbidden)
					return
				}
				r = r.WithContext(WithIdentity(r.Context(), name, role))
				if isAPIPath(r.URL.Path) {
					a.api.ServeHTTP(w, r)
					return
				}
				next.ServeHTTP(w, r)
				return
			}
		}
		if strings.HasPrefix(r.URL.Path, "/api/") || r.Method != http.MethodGet {
			http.Error(w, "login required", http.StatusUnauthorized)
			return
		}
		http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
	})
}

func (a *Auth) reloadUsers() {
	a.reloadMu.Lock()
	defer a.reloadMu.Unlock()
	if a.now().Sub(a.lastReload) < reloadEvery {
		return
	}
	a.lastReload = a.now()
	if err := a.store.ReloadIfChanged(); err != nil {
		a.log.Error("cannot reload users file", "err", err)
	}
}

type loginView struct {
	Next  string
	User  string
	Error string
}

func (a *Auth) login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet:
		a.renderLogin(w, http.StatusOK, loginView{Next: safeNext(r.URL.Query().Get("next"))})
	case http.MethodPost:
		a.submitLogin(w, r)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *Auth) submitLogin(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	view := loginView{Next: safeNext(r.FormValue("next")), User: r.FormValue("user")}
	ip := clientIP(r)
	now := a.now()

	if wait, blocked := a.limiter.blocked(ip, now); blocked {
		view.Error = fmt.Sprintf("Too many failed attempts. Try again in %d minutes.", int(wait.Minutes())+1)
		a.renderLogin(w, http.StatusTooManyRequests, view)
		return
	}
	a.reloadUsers()
	version, err := a.store.Check(view.User, r.FormValue("password"))
	if err != nil {
		a.limiter.fail(ip, now)
		a.log.Warn("failed login", "user", view.User, "ip", ip)
		a.bus.Publish(events.Event{Type: events.LoginFailed, Data: LoginData{User: view.User, IP: ip}})
		view.Error = "Wrong username or password."
		a.renderLogin(w, http.StatusUnauthorized, view)
		return
	}
	a.limiter.succeed(ip)
	a.log.Info("login", "user", view.User, "ip", ip)
	a.bus.Publish(events.Event{Type: events.Login, Data: LoginData{User: view.User, IP: ip}})
	a.setSession(w, r, view.User, version)
	http.Redirect(w, r, view.Next, http.StatusSeeOther)
}

func (a *Auth) setSession(w http.ResponseWriter, r *http.Request, name string, version int) {
	now := a.now()
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    a.store.newToken(name, version, now),
		Path:     "/",
		Expires:  now.Add(SessionLength),
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
}

func safeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions
}

// sameOrigin reports whether a request's Origin header, if any, names this
// server. Browsers send Origin on every cross-site request that changes
// something; curl and scripts usually send none.
func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	return err == nil && u.Host == r.Host
}

func (a *Auth) logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (a *Auth) renderLogin(w http.ResponseWriter, status int, v loginView) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := loginPage.Execute(w, v); err != nil {
		a.log.Error("render login page", "err", err)
	}
}

// safeNext only allows redirects to a path on this server.
func safeNext(next string) string {
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.HasPrefix(next, "/\\") ||
		strings.HasPrefix(next, "/login") || strings.HasPrefix(next, "/logout") {
		return "/"
	}
	return next
}

// clientIP uses the connection's address. Headers like X-Forwarded-For are
// ignored, because anyone can send them.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
