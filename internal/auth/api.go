package auth

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"strings"

	"github.com/davidyusaku-13/sloop/internal/events"
)

// UserChangedData is the Data of an auth.user_changed event.
type UserChangedData struct {
	User string `json:"user"`
	// Removed is true when the user was deleted.
	Removed bool `json:"removed,omitempty"`
}

func isAPIPath(path string) bool {
	return path == "/api/me/password" || path == "/api/users" || strings.HasPrefix(path, "/api/users/")
}

func (a *Auth) apiHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/me/password", a.changeOwnPassword)

	admin := http.NewServeMux()
	admin.HandleFunc("GET /api/users", a.listUsers)
	admin.HandleFunc("POST /api/users", a.createUser)
	admin.HandleFunc("PUT /api/users/{name}/role", a.setRole)
	admin.HandleFunc("PUT /api/users/{name}/password", a.resetPassword)
	admin.HandleFunc("DELETE /api/users/{name}", a.deleteUser)
	mux.Handle("/api/users", RequireAdmin(admin))
	mux.Handle("/api/users/", RequireAdmin(admin))
	return mux
}

// readJSON decodes a small JSON body. Requiring a JSON content type also
// means a plain HTML form on another site can't send these requests.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		apiError(w, http.StatusUnsupportedMediaType, "send JSON with Content-Type: application/json")
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		apiError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func apiError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// storeError maps store errors to HTTP answers. Validation messages are
// written for people, so they're passed on as they are.
func storeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrUserNotFound):
		apiError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrUserExists), errors.Is(err, ErrLastAdmin):
		apiError(w, http.StatusConflict, err.Error())
	default:
		apiError(w, http.StatusBadRequest, err.Error())
	}
}

func (a *Auth) changed(name string, removed bool) {
	a.bus.Publish(events.Event{Type: events.UserChanged, Data: UserChangedData{User: name, Removed: removed}})
}

func (a *Auth) changeOwnPassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	name := UserFrom(r.Context())
	ip := clientIP(r)
	// Wrong current passwords count toward the same block as failed logins,
	// so a stolen session can't be used to guess the password.
	if _, blocked := a.limiter.blocked(ip, a.now()); blocked {
		apiError(w, http.StatusTooManyRequests, "too many wrong passwords; try again later")
		return
	}
	if _, err := a.store.Check(name, body.Current); err != nil {
		a.limiter.fail(ip, a.now())
		apiError(w, http.StatusForbidden, "your current password is wrong")
		return
	}
	if err := a.store.SetPassword(name, body.New); err != nil {
		storeError(w, err)
		return
	}
	// The change ends every session of this user. Give this one a new
	// cookie, so only the user's other browsers are signed out.
	if version, err := a.store.Check(name, body.New); err == nil {
		a.setSession(w, r, name, version)
	}
	a.log.Info("password changed", "user", name)
	a.changed(name, false)
	w.WriteHeader(http.StatusNoContent)
}

func (a *Auth) listUsers(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, a.store.Users())
}

func (a *Auth) createUser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string `json:"name"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if body.Role == "" {
		body.Role = RoleViewer
	}
	if err := a.store.Add(body.Name, body.Password, body.Role); err != nil {
		storeError(w, err)
		return
	}
	a.log.Info("user created", "user", body.Name, "role", body.Role, "by", UserFrom(r.Context()))
	w.WriteHeader(http.StatusCreated)
}

func (a *Auth) setRole(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Role string `json:"role"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	name := r.PathValue("name")
	if err := a.store.SetRole(name, body.Role); err != nil {
		storeError(w, err)
		return
	}
	a.log.Info("role changed", "user", name, "role", body.Role, "by", UserFrom(r.Context()))
	a.changed(name, false)
	w.WriteHeader(http.StatusNoContent)
}

func (a *Auth) resetPassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	name := r.PathValue("name")
	if name == UserFrom(r.Context()) {
		apiError(w, http.StatusBadRequest, "change your own password on the Account page, which asks for the current one")
		return
	}
	if err := a.store.SetPassword(name, body.Password); err != nil {
		storeError(w, err)
		return
	}
	a.log.Info("password reset", "user", name, "by", UserFrom(r.Context()))
	a.changed(name, false)
	w.WriteHeader(http.StatusNoContent)
}

func (a *Auth) deleteUser(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == UserFrom(r.Context()) {
		apiError(w, http.StatusBadRequest, "you can't remove yourself; ask another admin")
		return
	}
	if err := a.store.Remove(name); err != nil {
		storeError(w, err)
		return
	}
	a.log.Info("user removed", "user", name, "by", UserFrom(r.Context()))
	a.changed(name, true)
	w.WriteHeader(http.StatusNoContent)
}
