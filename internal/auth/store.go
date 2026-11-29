// Package auth handles Sloop's users, logins, and sessions.
package auth

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// MinPasswordLength is the shortest password Sloop accepts.
const MinPasswordLength = 8

// Roles. An admin can do everything; a viewer watches cameras and
// recordings and changes their own password.
const (
	RoleAdmin  = "admin"
	RoleViewer = "viewer"
)

var (
	ErrUserExists   = errors.New("user already exists")
	ErrUserNotFound = errors.New("user not found")
	ErrBadPassword  = errors.New("wrong username or password")
	ErrLastAdmin    = errors.New("Sloop needs at least one admin: make another user an admin first")
	userName        = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,31}$`)
)

type User struct {
	// PasswordHash is a bcrypt hash.
	PasswordHash string `json:"password_hash"`
	// Role is RoleAdmin or RoleViewer. Users saved before roles existed
	// have none and count as admins, since every user could do everything then.
	Role string `json:"role,omitempty"`
	// Version changes with every password change, which ends older sessions.
	Version int       `json:"version"`
	Created time.Time `json:"created"`
}

func (u *User) role() string {
	if u.Role == "" {
		return RoleAdmin
	}
	return u.Role
}

// UserInfo is what the users list shows: no password hash.
type UserInfo struct {
	Name    string    `json:"name"`
	Role    string    `json:"role"`
	Created time.Time `json:"created"`
}

func ValidateRole(role string) error {
	if role != RoleAdmin && role != RoleViewer {
		return fmt.Errorf("role must be %q or %q", RoleAdmin, RoleViewer)
	}
	return nil
}

type fileData struct {
	// Secret signs session cookies. Replacing it signs everyone out.
	Secret string           `json:"secret"`
	Users  map[string]*User `json:"users"`
}

// Store keeps users in a JSON file. Changes are written to disk right away.
type Store struct {
	path string
	mu   sync.RWMutex
	data fileData
	// modTime is the file's modification time when it was last read or written.
	modTime time.Time
}

// Open loads the users file at path, creating an empty one if it doesn't exist.
func Open(path string) (*Store, error) {
	s := &Store{path: path}
	raw, err := os.ReadFile(path)
	switch {
	case os.IsNotExist(err):
		secret := make([]byte, 32)
		rand.Read(secret)
		s.data = fileData{Secret: base64.RawStdEncoding.EncodeToString(secret), Users: map[string]*User{}}
		return s, s.save()
	case err != nil:
		return nil, err
	}
	if err := json.Unmarshal(raw, &s.data); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if s.data.Users == nil {
		s.data.Users = map[string]*User{}
	}
	if len(s.secret()) < 32 {
		return nil, fmt.Errorf("read %s: secret is missing or too short", path)
	}
	s.modTime = fileModTime(path)
	return s, nil
}

func fileModTime(path string) time.Time {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

func (s *Store) secret() []byte {
	b, _ := base64.RawStdEncoding.DecodeString(s.data.Secret)
	return b
}

// save writes the file atomically, readable only by the current user.
func (s *Store) save() error {
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	if dir := filepath.Dir(s.path); dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return err
	}
	s.modTime = fileModTime(s.path)
	return nil
}

// Names returns the user names, sorted.
func (s *Store) Names() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	names := make([]string, 0, len(s.data.Users))
	for name := range s.data.Users {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data.Users)
}

func ValidateName(name string) error {
	if !userName.MatchString(name) {
		return errors.New("user names are 1 to 32 lowercase letters, digits, '.', '-' or '_'")
	}
	return nil
}

func ValidatePassword(password string) error {
	if len(password) < MinPasswordLength {
		return fmt.Errorf("passwords need at least %d characters", MinPasswordLength)
	}
	if len(password) > 72 {
		return errors.New("passwords can be at most 72 bytes")
	}
	return nil
}

func hash(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(h), err
}

func (s *Store) Add(name, password, role string) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	if err := ValidatePassword(password); err != nil {
		return err
	}
	if err := ValidateRole(role); err != nil {
		return err
	}
	h, err := hash(password)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.refreshLocked(); err != nil {
		return err
	}
	if _, ok := s.data.Users[name]; ok {
		return ErrUserExists
	}
	s.data.Users[name] = &User{PasswordHash: h, Role: role, Version: 1, Created: time.Now().UTC()}
	return s.save()
}

// Users returns every user, sorted by name.
func (s *Store) Users() []UserInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]UserInfo, 0, len(s.data.Users))
	for name, u := range s.data.Users {
		out = append(out, UserInfo{Name: name, Role: u.role(), Created: u.Created})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Role returns a user's role, or false if the user doesn't exist.
func (s *Store) Role(name string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.data.Users[name]
	if !ok {
		return "", false
	}
	return u.role(), true
}

// SetRole changes a user's role. It refuses to demote the last admin.
func (s *Store) SetRole(name, role string) error {
	if err := ValidateRole(role); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.refreshLocked(); err != nil {
		return err
	}
	u, ok := s.data.Users[name]
	if !ok {
		return ErrUserNotFound
	}
	if u.role() == RoleAdmin && role != RoleAdmin && s.admins() == 1 {
		return ErrLastAdmin
	}
	u.Role = role
	return s.save()
}

// admins counts admins. The caller holds s.mu.
func (s *Store) admins() int {
	n := 0
	for _, u := range s.data.Users {
		if u.role() == RoleAdmin {
			n++
		}
	}
	return n
}

// SetPassword changes a password and signs the user out everywhere.
func (s *Store) SetPassword(name, password string) error {
	if err := ValidatePassword(password); err != nil {
		return err
	}
	h, err := hash(password)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.refreshLocked(); err != nil {
		return err
	}
	u, ok := s.data.Users[name]
	if !ok {
		return ErrUserNotFound
	}
	u.PasswordHash = h
	u.Version++
	return s.save()
}

// Remove deletes a user. It refuses to remove the last admin while other
// users remain, so there's always someone who can manage users.
func (s *Store) Remove(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.refreshLocked(); err != nil {
		return err
	}
	u, ok := s.data.Users[name]
	if !ok {
		return ErrUserNotFound
	}
	if u.role() == RoleAdmin && s.admins() == 1 && len(s.data.Users) > 1 {
		return ErrLastAdmin
	}
	delete(s.data.Users, name)
	return s.save()
}

// dummyHash makes a check for an unknown user take as long as for a known
// one, so response times don't reveal which user names exist.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("sloop-dummy-password"), bcrypt.DefaultCost)

// Check verifies a password and returns the user's session version.
func (s *Store) Check(name, password string) (int, error) {
	s.mu.RLock()
	u, ok := s.data.Users[name]
	var h []byte
	version := 0
	if ok {
		h, version = []byte(u.PasswordHash), u.Version
	}
	s.mu.RUnlock()
	if !ok {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return 0, ErrBadPassword
	}
	if bcrypt.CompareHashAndPassword(h, []byte(password)) != nil {
		return 0, ErrBadPassword
	}
	return version, nil
}

// version returns the user's current session version, or false if the
// user no longer exists.
func (s *Store) version(name string) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.data.Users[name]
	if !ok {
		return 0, false
	}
	return u.Version, true
}

// ReloadIfChanged reads the file again if it changed on disk, which picks
// up changes made by "sloop user" while the server runs.
func (s *Store) ReloadIfChanged() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.refreshLocked()
}

// refreshLocked re-reads the file if another process (such as "sloop user")
// changed it since this store last read or wrote it. Every change calls it
// first, so saving never overwrites someone else's newer edit with a stale
// copy. The caller holds s.mu for writing.
func (s *Store) refreshLocked() error {
	if fileModTime(s.path).Equal(s.modTime) {
		return nil
	}
	fresh, err := Open(s.path)
	if err != nil {
		return err
	}
	s.data, s.modTime = fresh.data, fresh.modTime
	return nil
}

// GeneratePassword returns a random 26-character password (130 bits).
func GeneratePassword() string { return rand.Text() }
