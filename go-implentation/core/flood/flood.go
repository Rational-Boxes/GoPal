package flood

import (
	"context"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
)

// DefaultWindow is FloodInterface's default window, in seconds.
const DefaultWindow = 3600

// Backend is FloodInterface. Windows are in seconds; an identifier of "" means the client IP
// of the request in ctx.
type Backend interface {
	Register(ctx context.Context, name string, window int, identifier string) error
	Clear(ctx context.Context, name, identifier string) error
	ClearByPrefix(ctx context.Context, name, prefix string) error
	IsAllowed(ctx context.Context, name string, threshold, window int, identifier string) (bool, error)
	GarbageCollection(ctx context.Context) error
}

// MemoryBackend is Drupal\Core\Flood\MemoryBackend: events kept in memory, timed with
// microtime (Clock). ClientIP gives the identifier default (PHP reads the current request).
type MemoryBackend struct {
	ClientIP func(ctx context.Context) string
	Clock    datetime.Clock

	mu     sync.Mutex
	events map[string]*identifiers
}

// identifiers keeps a name's identifiers in insertion order, as the PHP array does
// (clearByPrefix() depends on it).
type identifiers struct {
	order  []string
	events map[string][]event
}

type event struct{ expire, time float64 }

var _ Backend = (*MemoryBackend)(nil)

// NewMemoryBackend returns an empty backend; clock nil means the system clock.
func NewMemoryBackend(clientIP func(ctx context.Context) string, clock datetime.Clock) *MemoryBackend {
	return &MemoryBackend{ClientIP: clientIP, Clock: clock}
}

func (m *MemoryBackend) now() float64 {
	if m.Clock == nil {
		return (&datetime.Time{}).CurrentMicroTime()
	}
	return m.Clock.Micro()
}

func (m *MemoryBackend) identifier(ctx context.Context, identifier string) string {
	if identifier == "" && m.ClientIP != nil {
		return m.ClientIP(ctx)
	}
	return identifier
}

// Register is register().
func (m *MemoryBackend) Register(ctx context.Context, name string, window int, identifier string) error {
	identifier = m.identifier(ctx, identifier)
	// Not the request time: it would not guarantee uniqueness.
	now := m.now()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.events == nil {
		m.events = map[string]*identifiers{}
	}
	ids := m.events[name]
	if ids == nil {
		ids = &identifiers{events: map[string][]event{}}
		m.events[name] = ids
	}
	if _, ok := ids.events[identifier]; !ok {
		ids.order = append(ids.order, identifier)
	}
	ids.events[identifier] = append(ids.events[identifier], event{expire: now + float64(window), time: now})
	return nil
}

// Clear is clear().
func (m *MemoryBackend) Clear(ctx context.Context, name, identifier string) error {
	identifier = m.identifier(ctx, identifier)
	m.mu.Lock()
	defer m.mu.Unlock()
	if ids := m.events[name]; ids != nil {
		ids.remove(identifier)
	}
	return nil
}

func (ids *identifiers) remove(identifier string) {
	if _, ok := ids.events[identifier]; !ok {
		return
	}
	delete(ids.events, identifier)
	for i, id := range ids.order {
		if id == identifier {
			ids.order = append(ids.order[:i], ids.order[i+1:]...)
			break
		}
	}
}

// ClearByPrefix is clearByPrefix(). As in PHP, only the first identifier registered for
// name is considered: it is cleared when the part before its first "-" equals prefix.
func (m *MemoryBackend) ClearByPrefix(ctx context.Context, name, prefix string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	ids := m.events[name]
	if ids == nil || len(ids.order) == 0 {
		return nil
	}
	first := ids.order[0]
	if p, _, _ := strings.Cut(first, "-"); p == prefix {
		ids.remove(first)
	}
	return nil
}

// IsAllowed is isAllowed(): fewer than threshold events within window seconds.
func (m *MemoryBackend) IsAllowed(ctx context.Context, name string, threshold, window int, identifier string) (bool, error) {
	identifier = m.identifier(ctx, identifier)
	m.mu.Lock()
	defer m.mu.Unlock()
	var entries []event
	if ids := m.events[name]; ids != nil {
		var ok bool
		if entries, ok = ids.events[identifier]; !ok {
			return threshold > 0, nil
		}
	} else {
		return threshold > 0, nil
	}
	limit := m.now() - float64(window)
	number := 0
	for _, e := range entries {
		if e.time > limit {
			number++
		}
	}
	return number < threshold, nil
}

// GarbageCollection is garbageCollection(): drops expired events.
func (m *MemoryBackend) GarbageCollection(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ids := range m.events {
		for identifier, entries := range ids.events {
			kept := entries[:0]
			for _, e := range entries {
				if e.expire > m.now() {
					kept = append(kept, e)
				}
			}
			ids.events[identifier] = kept
		}
	}
	return nil
}
