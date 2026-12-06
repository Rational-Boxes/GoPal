package kv

import (
	"context"
	"slices"
	"sync"
)

// MemoryStore is Drupal\Core\KeyValueStore\MemoryStorage: one collection held in memory,
// keeping insertion order like the PHP array. Safe for concurrent use.
type MemoryStore struct {
	collection string
	mu         sync.Mutex
	keys       []string
	data       map[string]any
}

var _ Store = (*MemoryStore)(nil)

// NewMemoryStore is `new MemoryStorage($collection)`.
func NewMemoryStore(collection string) *MemoryStore {
	return &MemoryStore{collection: collection, data: map[string]any{}}
}

// CollectionName is getCollectionName().
func (s *MemoryStore) CollectionName() string { return s.collection }

// Has is has(): whether the key is set, even to nil.
func (s *MemoryStore) Has(_ context.Context, key string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.data[key]
	return ok, nil
}

// Get is get($key).
func (s *MemoryStore) Get(_ context.Context, key string) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data[key], nil
}

// GetMultiple is getMultiple(): the keys that are set.
func (s *MemoryStore) GetMultiple(_ context.Context, keys []string) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]any{}
	for _, k := range keys {
		if v, ok := s.data[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

// GetAll is getAll().
func (s *MemoryStore) GetAll(_ context.Context) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]any, len(s.data))
	for k, v := range s.data {
		out[k] = v
	}
	return out, nil
}

// Keys returns the keys in insertion order (getAllKeys()).
func (s *MemoryStore) Keys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.keys)
}

// set stores a value. The caller holds the lock.
func (s *MemoryStore) set(key string, value any) {
	if _, ok := s.data[key]; !ok {
		s.keys = append(s.keys, key)
	}
	s.data[key] = value
}

// remove drops a key. The caller holds the lock.
func (s *MemoryStore) remove(key string) {
	if _, ok := s.data[key]; !ok {
		return
	}
	delete(s.data, key)
	s.keys = slices.DeleteFunc(s.keys, func(k string) bool { return k == key })
}

// Set is set().
func (s *MemoryStore) Set(_ context.Context, key string, value any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.set(key, value)
	return nil
}

// SetIfNotExists is setIfNotExists(): a key set to nil counts as not set (isset()).
func (s *MemoryStore) SetIfNotExists(_ context.Context, key string, value any) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data[key] != nil {
		return false, nil
	}
	s.set(key, value)
	return true, nil
}

// SetMultiple is setMultiple().
func (s *MemoryStore) SetMultiple(_ context.Context, data map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range data {
		s.set(k, v)
	}
	return nil
}

// Rename is rename(): the value moves to newKey (nil when key was not set, as in PHP).
func (s *MemoryStore) Rename(_ context.Context, key, newKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if key != newKey {
		s.set(newKey, s.data[key])
		s.remove(key)
	}
	return nil
}

// Delete is delete().
func (s *MemoryStore) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.remove(key)
	return nil
}

// DeleteMultiple is deleteMultiple().
func (s *MemoryStore) DeleteMultiple(_ context.Context, keys []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, k := range keys {
		s.remove(k)
	}
	return nil
}

// DeleteAll is deleteAll().
func (s *MemoryStore) DeleteAll(_ context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys, s.data = nil, map[string]any{}
	return nil
}

// MemoryFactory is KeyValueMemoryFactory: one MemoryStore per collection.
type MemoryFactory struct {
	mu          sync.Mutex
	collections map[string]*MemoryStore
}

// NewMemoryFactory is `new KeyValueMemoryFactory()`.
func NewMemoryFactory() *MemoryFactory {
	return &MemoryFactory{collections: map[string]*MemoryStore{}}
}

// Get is get($collection).
func (f *MemoryFactory) Get(collection string) Store {
	f.mu.Lock()
	defer f.mu.Unlock()
	s, ok := f.collections[collection]
	if !ok {
		s = NewMemoryStore(collection)
		f.collections[collection] = s
	}
	return s
}
