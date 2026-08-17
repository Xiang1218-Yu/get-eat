package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// --- ID & token generation ---

// newID returns a random 16-byte hex ID prefixed with the given tag.
func newID(prefix string) string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand failing is catastrophic; panic so we don't emit empty IDs.
		panic(err)
	}
	return prefix + "_" + hex.EncodeToString(b)
}

// newToken returns a random 32-byte hex session token.
func newToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// hashPassword returns a bcrypt hash of the password.
func hashPassword(pw string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(h), err
}

// checkPassword reports whether pw matches the stored bcrypt hash.
func checkPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

// --- Session management ---

// Session is a logged-in user's server-side session.
type Session struct {
	Token     string
	UserID    string
	Role      Role
	CreatedAt time.Time
}

// SessionStore is an in-memory session store keyed by token.
type SessionStore struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

func NewSessionStore() *SessionStore {
	return &SessionStore{sessions: make(map[string]*Session)}
}

func (ss *SessionStore) Put(s *Session) {
	ss.mu.Lock()
	ss.sessions[s.Token] = s
	ss.mu.Unlock()
}

func (ss *SessionStore) Get(token string) (*Session, bool) {
	ss.mu.RLock()
	s, ok := ss.sessions[token]
	ss.mu.RUnlock()
	return s, ok
}

func (ss *SessionStore) Delete(token string) {
	ss.mu.Lock()
	delete(ss.sessions, token)
	ss.mu.Unlock()
}

// sessionCookieName is the cookie holding the session token.
const sessionCookieName = "session"

// currentUser extracts the session from the request cookie, if any.
func (a *App) currentUser(r *http.Request) (*Session, *User, bool) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		return nil, nil, false
	}
	s, ok := a.sessions.Get(c.Value)
	if !ok {
		return nil, nil, false
	}
	u, ok := a.store.User(s.UserID)
	if !ok {
		return nil, nil, false
	}
	return s, &u, true
}

// requireAuth is middleware that 401s unauthenticated requests.
func (a *App) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _, ok := a.currentUser(r)
		if !ok {
			writeJSONError(w, http.StatusUnauthorized, "未登录")
			return
		}
		next(w, r)
	}
}

// requireMerchant is middleware that 401s non-merchant users.
func (a *App) requireMerchant(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, u, ok := a.currentUser(r)
		if !ok || u.Role != RoleMerchant {
			writeJSONError(w, http.StatusForbidden, "需要商家权限")
			return
		}
		next(w, r)
	}
}
