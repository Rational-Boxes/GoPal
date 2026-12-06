package state

import (
	"context"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
)

// Change is one entry of getValuesSetDuringRequest(): the value a key was set to during the
// request and the value it had before the first set.
type Change struct {
	Value    any
	Original any
}

// State is Drupal\Core\State\State: the "state" key/value collection, read through a
// cache.Collector (cid "state"), so the values a request reads are cached in one item and
// written back at the end of the request (Destruct).
//
// Like Drupal's, a State belongs to one request; its methods are safe for concurrent use
// within it.
type State struct {
	store kv.Store
	c     *cache.Collector

	mu      sync.Mutex
	changes map[string]*Change
}

// New is `new State($key_value_factory, $cache, $lock)`.
func New(factory kv.Factory, cacheBackend cache.Backend, lk lock.Backend) *State {
	s := &State{store: factory.Get("state"), changes: map[string]*Change{}}
	s.c = cache.NewCollector("state", cacheBackend, lk, nil)
	s.c.ResolveMiss = s.resolveCacheMiss
	return s
}

// resolveCacheMiss is resolveCacheMiss(): the store's value, kept and persisted even when nil.
func (s *State) resolveCacheMiss(ctx context.Context, key string) (any, error) {
	v, err := s.store.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	s.c.Store(key, v)
	s.c.Persist(key, true)
	return v, nil
}

// Get is get(): the value, or def when it is not set (or nil).
func (s *State) Get(ctx context.Context, key string, def any) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, err := s.c.Get(ctx, key)
	if err != nil || v == nil {
		return def, err
	}
	return v, nil
}

// GetMultiple is getMultiple(): every key is present, nil when it is not set.
func (s *State) GetMultiple(ctx context.Context, keys []string) (map[string]any, error) {
	out := make(map[string]any, len(keys))
	for _, k := range keys {
		v, err := s.Get(ctx, k, nil)
		if err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, nil
}

// record is registerKeySetDuringRequest() (the caller holds mu).
func (s *State) record(key string, value, previous any) {
	c := s.changes[key]
	if c == nil {
		c = &Change{Original: previous}
		s.changes[key] = c
	}
	c.Value = value
}

// set is the shared part of set() and setMultiple() (the caller holds mu).
func (s *State) set(ctx context.Context, key string, value any) error {
	prev, err := s.c.Get(ctx, key)
	if err != nil {
		return err
	}
	s.record(key, value, prev)
	if err := s.c.Set(ctx, key, value); err != nil {
		return err
	}
	s.c.Persist(key, true)
	return nil
}

// Set is set(): stored, and the cache item written back at once.
func (s *State) Set(ctx context.Context, key string, value any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	prev, err := s.c.Get(ctx, key)
	if err != nil {
		return err
	}
	s.record(key, value, prev)
	if err := s.store.Set(ctx, key, value); err != nil {
		return err
	}
	if err := s.c.Set(ctx, key, value); err != nil {
		return err
	}
	s.c.Persist(key, true)
	return s.c.UpdateCache(ctx, true)
}

// SetMultiple is setMultiple().
func (s *State) SetMultiple(ctx context.Context, data map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.SetMultiple(ctx, data); err != nil {
		return err
	}
	for k, v := range data {
		if err := s.set(ctx, k, v); err != nil {
			return err
		}
	}
	return nil
}

// Delete is delete().
func (s *State) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.Delete(ctx, key); err != nil {
		return err
	}
	return s.c.Delete(ctx, key)
}

// DeleteMultiple is deleteMultiple().
func (s *State) DeleteMultiple(ctx context.Context, keys []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.DeleteMultiple(ctx, keys); err != nil {
		return err
	}
	for _, k := range keys {
		if err := s.c.Delete(ctx, k); err != nil {
			return err
		}
	}
	return nil
}

// ResetCache is resetCache(): drops the collected values and the cache item.
func (s *State) ResetCache(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.c.Clear(ctx)
}

// Destruct writes the values read during the request back to the cache (end of request).
func (s *State) Destruct(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.c.Destruct(ctx)
}

// ValuesSetDuringRequest is getValuesSetDuringRequest(): nil for a key not set during the
// request (the life of this State).
func (s *State) ValuesSetDuringRequest(key string) *Change {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c := s.changes[key]; c != nil {
		cp := *c
		return &cp
	}
	return nil
}
