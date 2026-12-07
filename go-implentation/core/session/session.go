// Package session is Drupal\Core\Session: the session of a request, kept in the sessions
// table (SessionHandler's schema) and identified by a cookie, with the CSRF token generator.
//
// The session column holds JSON, not PHP's session_encode() format, so a Gopal and a Drupal
// site cannot share sessions. Anonymous users get a session only once something is stored
// in it (Drupal's lazy session start).
package session

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Session is one request's session.
type Session struct {
	mu        sync.Mutex
	id        string
	oldID     string
	data      map[string]json.RawMessage
	changed   bool
	destroyed bool
}

var _ sdk.Session = (*Session)(nil)

// ID is getId(): "" until the session is started.
func (s *Session) ID() string { return s.id }

// Get decodes the value stored under key into v; false when there is none.
func (s *Session) Get(key string, v any) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, ok := s.data[key]
	if !ok {
		return false
	}
	return json.Unmarshal(raw, v) == nil
}

// Has is has().
func (s *Session) Has(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.data[key]
	return ok
}

// Set is set().
func (s *Session) Set(key string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data == nil {
		s.data = map[string]json.RawMessage{}
	}
	s.data[key] = raw
	s.changed = true
	return nil
}

// Remove is remove().
func (s *Session) Remove(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[key]; ok {
		delete(s.data, key)
		s.changed = true
	}
}

// Migrate is migrate(): a new session ID for the same data (session fixation protection).
func (s *Session) Migrate() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.oldID == "" {
		s.oldID = s.id
	}
	s.id = ""
	s.changed = true
}

// Invalidate is invalidate(): the data cleared and the session destroyed.
func (s *Session) Invalidate() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = map[string]json.RawMessage{}
	s.destroyed = true
	s.changed = true
}

// Manager loads and saves sessions.
type Manager struct {
	DB *db.Connection
	// CookieName is the session cookie's name (SessionConfiguration::getName()).
	CookieName string
	// Lifetime is the cookie lifetime (session.storage.options cookie_lifetime).
	Lifetime time.Duration
	Now      func() time.Time
}

// CookieNameFor is SessionConfiguration::getName() for a host with the default options:
// "SESS" (or "SSESS" on HTTPS) and the first 32 hex characters of the SHA-256 of the host
// without its port (Symfony's getHost(), which keeps an IPv6 address's brackets).
func CookieNameFor(host string, https bool) string {
	r := &http.Request{Host: host}
	if https {
		r.URL = &url.URL{Scheme: "https"}
	}
	return NewSessionConfiguration(nil).Name(r)
}

// Schema is SessionHandler::schemaDefinition().
func Schema() *phparray.Array {
	return phparray.Of(
		"fields", phparray.Of(
			"uid", phparray.Of("type", "int", "unsigned", true, "not null", true),
			"sid", phparray.Of("type", "varchar_ascii", "length", int64(128), "not null", true),
			"hostname", phparray.Of("type", "varchar_ascii", "length", int64(128), "not null", true, "default", ""),
			"timestamp", phparray.Of("type", "int", "not null", true, "default", int64(0), "size", "big"),
			"session", phparray.Of("type", "blob", "not null", false, "size", "big"),
		),
		"primary key", phparray.List("sid"),
		"indexes", phparray.Of("timestamp", phparray.List("timestamp"), "uid", phparray.List("uid")),
	)
}

// Install creates the sessions table when missing.
func (m *Manager) Install(ctx context.Context) error {
	exists, err := m.DB.Schema().TableExists(ctx, "sessions", true)
	if err != nil || exists {
		return err
	}
	return m.DB.Schema().CreateTable(ctx, "sessions", Schema())
}

func (m *Manager) now() time.Time {
	if m.Now != nil {
		return m.Now()
	}
	return time.Now()
}

// Load is the session of the request: the stored one its cookie names, or a new empty one.
func (m *Manager) Load(ctx context.Context, r *http.Request) (*Session, error) {
	s := &Session{data: map[string]json.RawMessage{}}
	c, err := r.Cookie(m.CookieName)
	if err != nil || c.Value == "" {
		return s, nil
	}
	st, err := m.DB.Query(ctx, "SELECT session FROM {sessions} WHERE sid = :sid",
		phparray.Of(":sid", utility.HashBase64(c.Value)), nil)
	if err != nil {
		return nil, err
	}
	v, ok, err := st.FetchField(0)
	if err != nil || !ok {
		return s, err
	}
	if err := json.Unmarshal([]byte(phparray.ScalarString(v)), &s.data); err != nil {
		s.data = map[string]json.RawMessage{}
		return s, nil
	}
	s.id = c.Value
	return s, nil
}

// Save writes the session after the request and sets or clears the cookie. A session with
// no data is not stored.
func (m *Manager) Save(ctx context.Context, w http.ResponseWriter, r *http.Request, s *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	secure := r.TLS != nil
	deleteRow := func(id string) error {
		if id == "" {
			return nil
		}
		_, err := m.DB.Query(ctx, "DELETE FROM {sessions} WHERE sid = :sid", phparray.Of(":sid", utility.HashBase64(id)), nil)
		return err
	}
	if s.destroyed || len(s.data) == 0 {
		if err := deleteRow(s.oldID); err != nil {
			return err
		}
		if s.id != "" || s.oldID != "" {
			if err := deleteRow(s.id); err != nil {
				return err
			}
			http.SetCookie(w, &http.Cookie{Name: m.CookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode})
		}
		return nil
	}
	if !s.changed && s.id != "" {
		return nil
	}
	if err := deleteRow(s.oldID); err != nil {
		return err
	}
	s.oldID = ""
	newCookie := s.id == ""
	if newCookie {
		s.id = utility.RandomBytesBase64(32)
	}
	encoded, err := json.Marshal(s.data)
	if err != nil {
		return err
	}
	uid := int64(0)
	if raw, ok := s.data["uid"]; ok {
		_ = json.Unmarshal(raw, &uid)
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	sid := utility.HashBase64(s.id)
	if err := deleteRow(s.id); err != nil {
		return err
	}
	if _, err := m.DB.Query(ctx, "INSERT INTO {sessions} (uid, sid, hostname, timestamp, session) VALUES (:uid, :sid, :host, :ts, :session)",
		phparray.Of(":uid", uid, ":sid", sid, ":host", host, ":ts", m.now().Unix(), ":session", db.LOB(encoded)), nil); err != nil { // a blob column: bound as bytea, like PDO::PARAM_LOB
		return err
	}
	if newCookie {
		cookie := &http.Cookie{Name: m.CookieName, Value: s.id, Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode}
		if m.Lifetime > 0 {
			cookie.MaxAge = int(m.Lifetime / time.Second)
		}
		http.SetCookie(w, cookie)
	}
	return nil
}

// FromContext is the request's session, or nil.
func FromContext(ctx context.Context) *Session {
	if r := sdk.FromContext(ctx); r != nil {
		s, _ := r.Session.(*Session)
		return s
	}
	return nil
}

// CSRFTokenGenerator is CsrfTokenGenerator: tokens are HMACs of a value keyed by the
// session's seed, the private key and the hash salt.
type CSRFTokenGenerator struct {
	PrivateKey string
	HashSalt   string
}

const seedKey = "_sf2_meta.csrf_token_seed"

// Get is get(): the token for value, creating the session's seed if needed.
func (g *CSRFTokenGenerator) Get(ctx context.Context, value string) string {
	s := FromContext(ctx)
	if s == nil {
		return ""
	}
	var seed string
	if !s.Get(seedKey, &seed) || seed == "" {
		seed = utility.RandomBytesBase64(32)
		_ = s.Set(seedKey, seed)
	}
	return utility.HmacBase64(value, seed+g.PrivateKey+g.HashSalt)
}

// Validate is validate(): whether token is value's token for this session.
func (g *CSRFTokenGenerator) Validate(ctx context.Context, token, value string) bool {
	s := FromContext(ctx)
	if s == nil {
		return false
	}
	var seed string
	if !s.Get(seedKey, &seed) || seed == "" {
		return false
	}
	want := utility.HmacBase64(value, seed+g.PrivateKey+g.HashSalt)
	return subtle.ConstantTimeCompare([]byte(want), []byte(token)) == 1
}

// SeedStore is a session's CSRF token seed, as MetadataBag's getCsrfTokenSeed() and
// setCsrfTokenSeed() see it, stored under the key CSRFTokenGenerator has always used, so
// tokens of existing sessions stay valid. A nil session has no seed.
type SeedStore struct{ Session *Session }

// CSRFTokenSeed is getCsrfTokenSeed(): "" when the session has no seed.
func (m SeedStore) CSRFTokenSeed() string {
	var seed string
	if m.Session != nil {
		m.Session.Get(seedKey, &seed)
	}
	return seed
}

// SetCSRFTokenSeed is setCsrfTokenSeed().
func (m SeedStore) SetCSRFTokenSeed(seed string) {
	if m.Session != nil {
		_ = m.Session.Set(seedKey, seed)
	}
}
