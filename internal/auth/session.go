package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"strings"
	"time"
)

// SessionLength is how long a login lasts.
const SessionLength = 30 * 24 * time.Hour

// newToken returns a signed session token: "name|version|expiry" and an
// HMAC-SHA256 of it, both base64url encoded. User names can't contain "|".
func (s *Store) newToken(name string, version int, now time.Time) string {
	payload := name + "|" + strconv.Itoa(version) + "|" + strconv.FormatInt(now.Add(SessionLength).Unix(), 10)
	return encode([]byte(payload)) + "." + encode(s.sign(payload))
}

// verifyToken returns the user a token belongs to, if the signature is
// valid, it hasn't expired, and the password hasn't changed since.
func (s *Store) verifyToken(token string, now time.Time) (string, bool) {
	payloadB64, sigB64, ok := strings.Cut(token, ".")
	if !ok {
		return "", false
	}
	payload, err1 := base64.RawURLEncoding.DecodeString(payloadB64)
	sig, err2 := base64.RawURLEncoding.DecodeString(sigB64)
	if err1 != nil || err2 != nil || !hmac.Equal(sig, s.sign(string(payload))) {
		return "", false
	}
	parts := strings.Split(string(payload), "|")
	if len(parts) != 3 {
		return "", false
	}
	version, err1 := strconv.Atoi(parts[1])
	expiry, err2 := strconv.ParseInt(parts[2], 10, 64)
	if err1 != nil || err2 != nil || now.Unix() >= expiry {
		return "", false
	}
	current, ok := s.version(parts[0])
	if !ok || current != version {
		return "", false
	}
	return parts[0], true
}

func (s *Store) sign(payload string) []byte {
	s.mu.RLock()
	key := s.secret()
	s.mu.RUnlock()
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(payload))
	return mac.Sum(nil)
}

func encode(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
