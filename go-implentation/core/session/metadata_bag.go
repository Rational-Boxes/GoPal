package session

import (
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// MetadataBag is Drupal\Core\Session\MetadataBag on Symfony's MetadataBag: the session's
// metadata (created and last-updated times, cookie lifetime) and Drupal's CSRF token seed,
// stored in the session under "_sf2_meta".
type MetadataBag struct {
	// Meta is the stored metadata: "c" created, "u" updated, "l" lifetime (Unix seconds and
	// seconds) and "s" the CSRF token seed.
	Meta map[string]any
	// UpdateThreshold is session_write_interval: how long a session's "u" time may lag.
	UpdateThreshold int64
	// CookieLifetime is session.cookie_lifetime, the default lifetime of stampNew().
	CookieLifetime int64
	// Now is the clock; nil is time.Now.
	Now func() time.Time

	lastUsed int64
}

const (
	// MetadataStorageKey is the session key the metadata is stored under.
	MetadataStorageKey = "_sf2_meta"
	// CSRFTokenSeedKey is MetadataBag::CSRF_TOKEN_SEED.
	CSRFTokenSeedKey = "s"
)

// Settings is the part of Drupal\Core\Site\Settings a MetadataBag reads.
type Settings interface {
	// Get is Settings::get(): the setting's value, or def when it is not set.
	Get(name string, def any) any
}

// NewMetadataBag is __construct(): the update threshold is the session_write_interval
// setting (default 180 seconds). settings may be nil.
func NewMetadataBag(settings Settings) *MetadataBag {
	var threshold any = int64(180)
	if settings != nil {
		threshold = settings.Get("session_write_interval", int64(180))
	}
	b := &MetadataBag{Meta: map[string]any{"c": int64(0), "u": int64(0), "l": int64(0)}}
	switch v := threshold.(type) {
	case int64:
		b.UpdateThreshold = v
	case int:
		b.UpdateThreshold = int64(v)
	}
	return b
}

func (b *MetadataBag) now() int64 {
	if b.Now != nil {
		return b.Now().Unix()
	}
	return time.Now().Unix()
}

// Initialize is initialize(): meta is the stored metadata (Go keeps the map, as PHP keeps
// the reference). A session seen before updates its "u" time once the threshold passed; a
// new one is stamped as created now.
func (b *MetadataBag) Initialize(meta map[string]any) {
	if meta == nil {
		meta = map[string]any{}
	}
	b.Meta = meta
	if c, ok := meta["c"]; ok && c != nil {
		b.lastUsed = asInt64(meta["u"])
		ts := b.now()
		if ts-asInt64(meta["u"]) >= b.UpdateThreshold {
			meta["u"] = ts
		}
		return
	}
	b.stampCreated(nil)
}

// LastUsed is getLastUsed().
func (b *MetadataBag) LastUsed() int64 { return b.lastUsed }

// Created is getCreated().
func (b *MetadataBag) Created() int64 { return asInt64(b.Meta["c"]) }

// Lifetime is getLifetime().
func (b *MetadataBag) Lifetime() int64 { return asInt64(b.Meta["l"]) }

// StorageKey is getStorageKey().
func (b *MetadataBag) StorageKey() string { return MetadataStorageKey }

// Clear is clear(): nothing, as in Symfony.
func (b *MetadataBag) Clear() {}

// StampNew is stampNew(): the session is stamped as created now and gets a new CSRF token
// seed at once, to avoid a race between two simultaneous requests without a seed.
func (b *MetadataBag) StampNew() {
	b.stampCreated(nil)
	b.SetCSRFTokenSeed(utility.RandomBytesBase64(32))
}

// StampNewWithLifetime is stampNew($lifetime).
func (b *MetadataBag) StampNewWithLifetime(lifetime int64) {
	b.stampCreated(&lifetime)
	b.SetCSRFTokenSeed(utility.RandomBytesBase64(32))
}

func (b *MetadataBag) stampCreated(lifetime *int64) {
	if b.Meta == nil {
		b.Meta = map[string]any{}
	}
	ts := b.now()
	b.Meta["c"], b.Meta["u"], b.lastUsed = ts, ts, ts
	if lifetime != nil {
		b.Meta["l"] = *lifetime
	} else {
		b.Meta["l"] = b.CookieLifetime
	}
}

// SetCSRFTokenSeed is setCsrfTokenSeed().
func (b *MetadataBag) SetCSRFTokenSeed(seed string) {
	if b.Meta == nil {
		b.Meta = map[string]any{}
	}
	b.Meta[CSRFTokenSeedKey] = seed
}

// CSRFTokenSeed is getCsrfTokenSeed(): "" (PHP's NULL) when no seed is set.
func (b *MetadataBag) CSRFTokenSeed() string {
	s, _ := b.Meta[CSRFTokenSeedKey].(string)
	return s
}

func asInt64(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case float64:
		return int64(n)
	}
	return 0
}
