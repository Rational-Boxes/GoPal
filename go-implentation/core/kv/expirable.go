package kv

import (
	"context"
	"sync"
	"time"
)

// ExpirableStore is KeyValueStoreExpirableInterface: a Store whose items can expire. expire
// is a lifetime in seconds.
type ExpirableStore interface {
	Store
	// SetWithExpire is setWithExpire().
	SetWithExpire(ctx context.Context, key string, value any, expire int) error
	// SetWithExpireIfNotExists is setWithExpireIfNotExists(): false when the key is set.
	SetWithExpireIfNotExists(ctx context.Context, key string, value any, expire int) (bool, error)
	// SetMultipleWithExpire is setMultipleWithExpire().
	SetMultipleWithExpire(ctx context.Context, data map[string]any, expire int) error
}

// ExpirableFactory is KeyValueExpirableFactoryInterface.
type ExpirableFactory interface {
	Get(collection string) ExpirableStore
}

// MemoryExpirableStore is a MemoryStore whose items expire: an expired item reads as unset.
// Drupal has no in-memory expirable store; this one serves tests and single-process sites.
type MemoryExpirableStore struct {
	*MemoryStore
	// Now is the clock; nil is time.Now.
	Now func() time.Time

	mu      sync.Mutex
	expires map[string]time.Time
}

var _ ExpirableStore = (*MemoryExpirableStore)(nil)

// NewMemoryExpirableStore returns an empty expirable store for collection.
func NewMemoryExpirableStore(collection string) *MemoryExpirableStore {
	return &MemoryExpirableStore{MemoryStore: NewMemoryStore(collection), expires: map[string]time.Time{}}
}

func (s *MemoryExpirableStore) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// purge deletes key when it has expired.
func (s *MemoryExpirableStore) purge(ctx context.Context, key string) {
	s.mu.Lock()
	exp, ok := s.expires[key]
	expired := ok && !s.now().Before(exp)
	if expired {
		delete(s.expires, key)
	}
	s.mu.Unlock()
	if expired {
		_ = s.MemoryStore.Delete(ctx, key)
	}
}

func (s *MemoryExpirableStore) purgeAll(ctx context.Context) {
	s.mu.Lock()
	keys := make([]string, 0, len(s.expires))
	for k := range s.expires {
		keys = append(keys, k)
	}
	s.mu.Unlock()
	for _, k := range keys {
		s.purge(ctx, k)
	}
}

func (s *MemoryExpirableStore) setExpire(key string, expire int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expires[key] = s.now().Add(time.Duration(expire) * time.Second)
}

func (s *MemoryExpirableStore) clearExpire(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.expires, key)
}

// Has is has().
func (s *MemoryExpirableStore) Has(ctx context.Context, key string) (bool, error) {
	s.purge(ctx, key)
	return s.MemoryStore.Has(ctx, key)
}

// Get is get().
func (s *MemoryExpirableStore) Get(ctx context.Context, key string) (any, error) {
	s.purge(ctx, key)
	return s.MemoryStore.Get(ctx, key)
}

// GetMultiple is getMultiple().
func (s *MemoryExpirableStore) GetMultiple(ctx context.Context, keys []string) (map[string]any, error) {
	for _, k := range keys {
		s.purge(ctx, k)
	}
	return s.MemoryStore.GetMultiple(ctx, keys)
}

// GetAll is getAll().
func (s *MemoryExpirableStore) GetAll(ctx context.Context) (map[string]any, error) {
	s.purgeAll(ctx)
	return s.MemoryStore.GetAll(ctx)
}

// Set is set(): an item that never expires.
func (s *MemoryExpirableStore) Set(ctx context.Context, key string, value any) error {
	s.clearExpire(key)
	return s.MemoryStore.Set(ctx, key, value)
}

// SetIfNotExists is setIfNotExists().
func (s *MemoryExpirableStore) SetIfNotExists(ctx context.Context, key string, value any) (bool, error) {
	s.purge(ctx, key)
	return s.MemoryStore.SetIfNotExists(ctx, key, value)
}

// SetMultiple is setMultiple().
func (s *MemoryExpirableStore) SetMultiple(ctx context.Context, data map[string]any) error {
	for k := range data {
		s.clearExpire(k)
	}
	return s.MemoryStore.SetMultiple(ctx, data)
}

// Rename is rename(): the expiry moves with the item.
func (s *MemoryExpirableStore) Rename(ctx context.Context, key, newKey string) error {
	s.purge(ctx, key)
	s.mu.Lock()
	if exp, ok := s.expires[key]; ok {
		delete(s.expires, key)
		s.expires[newKey] = exp
	} else {
		delete(s.expires, newKey)
	}
	s.mu.Unlock()
	return s.MemoryStore.Rename(ctx, key, newKey)
}

// Delete is delete().
func (s *MemoryExpirableStore) Delete(ctx context.Context, key string) error {
	s.clearExpire(key)
	return s.MemoryStore.Delete(ctx, key)
}

// DeleteMultiple is deleteMultiple().
func (s *MemoryExpirableStore) DeleteMultiple(ctx context.Context, keys []string) error {
	for _, k := range keys {
		s.clearExpire(k)
	}
	return s.MemoryStore.DeleteMultiple(ctx, keys)
}

// DeleteAll is deleteAll().
func (s *MemoryExpirableStore) DeleteAll(ctx context.Context) error {
	s.mu.Lock()
	s.expires = map[string]time.Time{}
	s.mu.Unlock()
	return s.MemoryStore.DeleteAll(ctx)
}

// SetWithExpire is setWithExpire().
func (s *MemoryExpirableStore) SetWithExpire(ctx context.Context, key string, value any, expire int) error {
	if err := s.MemoryStore.Set(ctx, key, value); err != nil {
		return err
	}
	s.setExpire(key, expire)
	return nil
}

// SetWithExpireIfNotExists is setWithExpireIfNotExists().
func (s *MemoryExpirableStore) SetWithExpireIfNotExists(ctx context.Context, key string, value any, expire int) (bool, error) {
	s.purge(ctx, key)
	ok, err := s.MemoryStore.SetIfNotExists(ctx, key, value)
	if ok && err == nil {
		s.setExpire(key, expire)
	}
	return ok, err
}

// SetMultipleWithExpire is setMultipleWithExpire().
func (s *MemoryExpirableStore) SetMultipleWithExpire(ctx context.Context, data map[string]any, expire int) error {
	if err := s.MemoryStore.SetMultiple(ctx, data); err != nil {
		return err
	}
	for k := range data {
		s.setExpire(k, expire)
	}
	return nil
}
