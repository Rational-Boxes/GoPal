package state

import (
	"context"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
)

// Change is one entry of getValuesSetDuringRequest(): the value a key was set to during the
// request and the value it had before the first set.
type Change struct {
	Value    any
	Original any
}

// State is Drupal\Core\State\State: the "state" key/value collection with a static cache.
//
// Drupal's State is a CacheCollector that also writes the values it read to a cache backend
// at the end of the request (under a lock). That persistent layer is added with core/cache;
// until then State caches per instance only, which is what the unit tests observe.
type State struct {
	store kv.Store

	mu      sync.Mutex
	storage map[string]any
	changes map[string]*Change
}

// New is `new State($key_value_factory, $cache, $lock)`.
func New(factory kv.Factory) *State {
	return &State{store: factory.Get("state"), storage: map[string]any{}, changes: map[string]*Change{}}
}

// lookup is CacheCollector::get() (the caller holds mu): the static cache, else the store,
// remembering the result even when it is nil.
func (s *State) lookup(ctx context.Context, key string) (any, error) {
	if v, ok := s.storage[key]; ok {
		return v, nil
	}
	v, err := s.store.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	s.storage[key] = v
	return v, nil
}

// Get is get(): the value, or def when it is not set (or nil).
func (s *State) Get(ctx context.Context, key string, def any) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, err := s.lookup(ctx, key)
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

// Set is set().
func (s *State) Set(ctx context.Context, key string, value any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	prev, err := s.lookup(ctx, key)
	if err != nil {
		return err
	}
	s.record(key, value, prev)
	if err := s.store.Set(ctx, key, value); err != nil {
		return err
	}
	s.storage[key] = value
	return nil
}

// SetMultiple is setMultiple().
func (s *State) SetMultiple(ctx context.Context, data map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.SetMultiple(ctx, data); err != nil {
		return err
	}
	for k, v := range data {
		prev, err := s.lookup(ctx, k)
		if err != nil {
			return err
		}
		s.record(k, v, prev)
		s.storage[k] = v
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
	delete(s.storage, key)
	return nil
}

// DeleteMultiple is deleteMultiple().
func (s *State) DeleteMultiple(ctx context.Context, keys []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.DeleteMultiple(ctx, keys); err != nil {
		return err
	}
	for _, k := range keys {
		delete(s.storage, k)
	}
	return nil
}

// ResetCache is resetCache(): drops the static cache.
func (s *State) ResetCache() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.storage = map[string]any{}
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
