package config

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// DefaultCollection is StorageInterface::DEFAULT_COLLECTION.
const DefaultCollection = ""

// ErrReadOnly is the BadMethodCallException a ReadOnlyStorage throws on writes.
var ErrReadOnly = errors.New("not allowed on a ReadOnlyStorage")

// Storage is StorageInterface: a set of named configuration objects in one collection.
//
// Read gives nil (PHP's FALSE) for a missing object. Write, Delete, Rename and DeleteAll
// report whether they changed anything, as PHP's booleans do; failures are errors.
// encode() and decode() are not part of the interface: only storages that persist bytes
// (files, the database) have a codec, and nothing outside them calls it.
type Storage interface {
	Exists(ctx context.Context, name string) (bool, error)
	Read(ctx context.Context, name string) (*phparray.Array, error)
	// ReadMultiple returns the objects found as name => data, in storage order (which the
	// dependency sort's tie-breaking depends on); missing names are left out.
	ReadMultiple(ctx context.Context, names []string) (*phparray.Array, error)
	Write(ctx context.Context, name string, data *phparray.Array) (bool, error)
	Delete(ctx context.Context, name string) (bool, error)
	Rename(ctx context.Context, name, newName string) (bool, error)
	// ListAll returns the names starting with prefix ("" for all), in storage order.
	ListAll(ctx context.Context, prefix string) ([]string, error)
	DeleteAll(ctx context.Context, prefix string) (bool, error)
	// CreateCollection returns a storage for another collection of the same store.
	CreateCollection(collection string) Storage
	// AllCollectionNames returns the non-default collections holding data, sorted.
	AllCollectionNames(ctx context.Context) ([]string, error)
	CollectionName() string
}

// NullStorage is Drupal\Core\Config\NullStorage: it holds nothing and writes nothing.
type NullStorage struct {
	collection string
}

var _ Storage = NullStorage{}

// NewNullStorage is `new NullStorage($collection)`.
func NewNullStorage(collection string) NullStorage { return NullStorage{collection: collection} }

func (NullStorage) Exists(context.Context, string) (bool, error) { return false, nil }

// Read returns an empty array, as PHP's NullStorage does (not FALSE).
func (NullStorage) Read(context.Context, string) (*phparray.Array, error) {
	return phparray.New(), nil
}

func (NullStorage) ReadMultiple(context.Context, []string) (*phparray.Array, error) {
	return phparray.New(), nil
}
func (NullStorage) Write(context.Context, string, *phparray.Array) (bool, error) { return false, nil }
func (NullStorage) Delete(context.Context, string) (bool, error)                 { return false, nil }
func (NullStorage) Rename(context.Context, string, string) (bool, error)         { return false, nil }
func (NullStorage) ListAll(context.Context, string) ([]string, error)            { return []string{}, nil }
func (NullStorage) DeleteAll(context.Context, string) (bool, error)              { return false, nil }
func (NullStorage) CreateCollection(c string) Storage                            { return NullStorage{collection: c} }
func (NullStorage) AllCollectionNames(context.Context) ([]string, error)         { return []string{}, nil }
func (s NullStorage) CollectionName() string                                     { return s.collection }

// memoryData is the store a MemoryStorage and its collections share.
type memoryData struct {
	mu          sync.RWMutex
	collections map[string]*phparray.Array // collection => name => *phparray.Array
}

// MemoryStorage is Drupal\Core\Config\MemoryStorage. Data is copied in and out, as PHP
// arrays are values. Collections created from it share its data. Safe for concurrent use.
type MemoryStorage struct {
	collection string
	data       *memoryData
}

var _ Storage = (*MemoryStorage)(nil)

// NewMemoryStorage is `new MemoryStorage($collection)`.
func NewMemoryStorage(collection string) *MemoryStorage {
	d := &memoryData{collections: map[string]*phparray.Array{collection: phparray.New()}}
	return &MemoryStorage{collection: collection, data: d}
}

// items returns the collection's name => data array, or nil. The caller holds the lock.
func (s *MemoryStorage) items() *phparray.Array { return s.data.collections[s.collection] }

func (s *MemoryStorage) Exists(_ context.Context, name string) (bool, error) {
	s.data.mu.RLock()
	defer s.data.mu.RUnlock()
	return s.items() != nil && s.items().Value(name) != nil, nil
}

func (s *MemoryStorage) Read(_ context.Context, name string) (*phparray.Array, error) {
	s.data.mu.RLock()
	defer s.data.mu.RUnlock()
	if s.items() == nil {
		return nil, nil
	}
	v, _ := s.items().Value(name).(*phparray.Array)
	return v.Copy(), nil
}

// ReadMultiple is array_intersect_key($stored, array_flip($names)): storage order.
func (s *MemoryStorage) ReadMultiple(_ context.Context, names []string) (*phparray.Array, error) {
	s.data.mu.RLock()
	defer s.data.mu.RUnlock()
	out := phparray.New()
	if s.items() == nil {
		return out, nil
	}
	want := make(map[string]bool, len(names))
	for _, n := range names {
		want[n] = true
	}
	for k, v := range s.items().All() {
		if a, ok := v.(*phparray.Array); ok && want[phpKeyString(k)] {
			out.Set(k, a.Copy())
		}
	}
	return out, nil
}

func (s *MemoryStorage) Write(_ context.Context, name string, data *phparray.Array) (bool, error) {
	s.data.mu.Lock()
	defer s.data.mu.Unlock()
	if s.items() == nil {
		s.data.collections[s.collection] = phparray.New()
	}
	if data == nil {
		data = phparray.New()
	}
	s.items().Set(name, data.Copy())
	return true, nil
}

// dropIfEmpty removes an emptied collection, as PHP's MemoryStorage does.
func (s *MemoryStorage) dropIfEmpty() {
	if s.items() != nil && s.items().Len() == 0 {
		delete(s.data.collections, s.collection)
	}
}

func (s *MemoryStorage) Delete(_ context.Context, name string) (bool, error) {
	s.data.mu.Lock()
	defer s.data.mu.Unlock()
	if s.items() == nil || s.items().Value(name) == nil {
		return false, nil
	}
	s.items().Delete(name)
	s.dropIfEmpty()
	return true, nil
}

func (s *MemoryStorage) Rename(_ context.Context, name, newName string) (bool, error) {
	s.data.mu.Lock()
	defer s.data.mu.Unlock()
	if s.items() == nil || s.items().Value(name) == nil {
		return false, nil
	}
	s.items().Set(newName, s.items().Value(name))
	s.items().Delete(name)
	return true, nil
}

func (s *MemoryStorage) ListAll(_ context.Context, prefix string) ([]string, error) {
	s.data.mu.RLock()
	defer s.data.mu.RUnlock()
	names := []string{}
	if s.items() == nil {
		return names, nil
	}
	for k := range s.items().All() {
		if n := phpKeyString(k); strings.HasPrefix(n, prefix) {
			names = append(names, n)
		}
	}
	return names, nil
}

func (s *MemoryStorage) DeleteAll(_ context.Context, prefix string) (bool, error) {
	s.data.mu.Lock()
	defer s.data.mu.Unlock()
	if s.items() == nil {
		return false, nil
	}
	if prefix == "" {
		delete(s.data.collections, s.collection)
		return true, nil
	}
	deleted := false
	for _, k := range s.items().Keys() {
		if strings.HasPrefix(phpKeyString(k), prefix) {
			s.items().Delete(k)
			deleted = true
		}
	}
	s.dropIfEmpty()
	return deleted, nil
}

func (s *MemoryStorage) CreateCollection(collection string) Storage {
	return &MemoryStorage{collection: collection, data: s.data}
}

func (s *MemoryStorage) AllCollectionNames(context.Context) ([]string, error) {
	s.data.mu.RLock()
	defer s.data.mu.RUnlock()
	names := []string{}
	for c, items := range s.data.collections {
		if c != DefaultCollection && items.Len() > 0 {
			names = append(names, c)
		}
	}
	slices.Sort(names)
	return names, nil
}

func (s *MemoryStorage) CollectionName() string { return s.collection }

// phpKeyString is a config name from an array key ("123" becomes int 123 in a PHP array).
func phpKeyString(k any) string {
	if s, ok := k.(string); ok {
		return s
	}
	return fmt.Sprint(k) // an int64 key
}

// ReadOnlyStorage is Drupal\Core\Config\ReadOnlyStorage: reads pass through, writes fail
// with ErrReadOnly.
type ReadOnlyStorage struct {
	storage Storage
}

var _ Storage = ReadOnlyStorage{}

// NewReadOnlyStorage is `new ReadOnlyStorage($storage)`.
func NewReadOnlyStorage(s Storage) ReadOnlyStorage { return ReadOnlyStorage{storage: s} }

func readOnly(method string) error {
	return &readOnlyError{method: method}
}

type readOnlyError struct{ method string }

func (e *readOnlyError) Error() string {
	return "Drupal\\Core\\Config\\ReadOnlyStorage::" + e.method + "() is not allowed on a ReadOnlyStorage"
}
func (e *readOnlyError) Is(target error) bool { return target == ErrReadOnly }

func (s ReadOnlyStorage) Exists(ctx context.Context, name string) (bool, error) {
	return s.storage.Exists(ctx, name)
}
func (s ReadOnlyStorage) Read(ctx context.Context, name string) (*phparray.Array, error) {
	return s.storage.Read(ctx, name)
}
func (s ReadOnlyStorage) ReadMultiple(ctx context.Context, names []string) (*phparray.Array, error) {
	return s.storage.ReadMultiple(ctx, names)
}
func (ReadOnlyStorage) Write(context.Context, string, *phparray.Array) (bool, error) {
	return false, readOnly("write")
}
func (ReadOnlyStorage) Delete(context.Context, string) (bool, error) {
	return false, readOnly("delete")
}
func (ReadOnlyStorage) Rename(context.Context, string, string) (bool, error) {
	return false, readOnly("rename")
}
func (s ReadOnlyStorage) ListAll(ctx context.Context, prefix string) ([]string, error) {
	return s.storage.ListAll(ctx, prefix)
}
func (ReadOnlyStorage) DeleteAll(context.Context, string) (bool, error) {
	return false, readOnly("deleteAll")
}
func (s ReadOnlyStorage) CreateCollection(c string) Storage {
	return ReadOnlyStorage{storage: s.storage.CreateCollection(c)}
}
func (s ReadOnlyStorage) AllCollectionNames(ctx context.Context) ([]string, error) {
	return s.storage.AllCollectionNames(ctx)
}
func (s ReadOnlyStorage) CollectionName() string { return s.storage.CollectionName() }

// CachedStorage is Drupal\Core\Config\CachedStorage: reads go through a cache bin, and
// prefix listings are kept for the storage's lifetime (PHP: the request) until a write.
type CachedStorage struct {
	storage Storage
	cache   cache.Backend

	mu       sync.Mutex
	byPrefix map[string][]string
}

var _ Storage = (*CachedStorage)(nil)

// NewCachedStorage is `new CachedStorage($storage, $cache)`.
func NewCachedStorage(s Storage, c cache.Backend) *CachedStorage {
	return &CachedStorage{storage: s, cache: c, byPrefix: map[string][]string{}}
}

func (s *CachedStorage) Exists(ctx context.Context, name string) (bool, error) {
	return s.storage.Exists(ctx, name)
}

func (s *CachedStorage) Read(ctx context.Context, name string) (*phparray.Array, error) {
	key := s.cacheKey(name)
	item, err := s.cache.Get(ctx, key, false)
	if err != nil {
		return nil, err
	}
	if item != nil {
		data, _ := item.Data.(*phparray.Array)
		return data.Copy(), nil
	}
	data, err := s.storage.Read(ctx, name)
	if err != nil {
		return nil, err
	}
	if err := s.cache.Set(ctx, key, data.Copy(), cache.Permanent, nil); err != nil {
		return nil, err
	}
	return data, nil
}

// ReadMultiple is readMultiple(): objects read from the storage come first (in the order of
// names), then cached ones; misses and empty objects are left out (PHP's array_filter()).
func (s *CachedStorage) ReadMultiple(ctx context.Context, names []string) (*phparray.Array, error) {
	keys := make([]string, len(names))
	byKey := make(map[string]string, len(names))
	for i, n := range names {
		keys[i] = s.cacheKey(n)
		byKey[keys[i]] = n
	}
	cached, missing, err := s.cache.GetMultiple(ctx, keys, false)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	keep := func(name string, data *phparray.Array) {
		if data != nil && data.Len() > 0 {
			out.Set(name, data)
		}
	}
	if len(missing) > 0 {
		toGet := make([]string, len(missing))
		for i, k := range missing {
			toGet[i] = byKey[k]
		}
		list, err := s.storage.ReadMultiple(ctx, toGet)
		if err != nil {
			return nil, err
		}
		items := make([]cache.SetItem, 0, len(toGet))
		for _, n := range toGet {
			data, _ := list.Value(n).(*phparray.Array)
			keep(n, data)
			items = append(items, cache.SetItem{CID: s.cacheKey(n), Data: data.Copy(), Expire: cache.Permanent})
		}
		if err := s.cache.SetMultiple(ctx, items); err != nil {
			return nil, err
		}
	}
	for _, k := range keys {
		if item, ok := cached[k]; ok {
			data, _ := item.Data.(*phparray.Array)
			keep(byKey[k], data.Copy())
		}
	}
	return out, nil
}

func (s *CachedStorage) resetList() {
	s.mu.Lock()
	s.byPrefix = map[string][]string{}
	s.mu.Unlock()
}

func (s *CachedStorage) Write(ctx context.Context, name string, data *phparray.Array) (bool, error) {
	ok, err := s.storage.Write(ctx, name, data)
	if err != nil || !ok {
		return false, err
	}
	if err := s.cache.Set(ctx, s.cacheKey(name), data.Copy(), cache.Permanent, nil); err != nil {
		return false, err
	}
	s.resetList()
	return true, nil
}

func (s *CachedStorage) Delete(ctx context.Context, name string) (bool, error) {
	ok, err := s.storage.Delete(ctx, name)
	if err != nil || !ok {
		return false, err
	}
	if err := s.cache.Delete(ctx, s.cacheKey(name)); err != nil {
		return false, err
	}
	s.resetList()
	return true, nil
}

func (s *CachedStorage) Rename(ctx context.Context, name, newName string) (bool, error) {
	ok, err := s.storage.Rename(ctx, name, newName)
	if err != nil || !ok {
		return false, err
	}
	if err := s.cache.DeleteMultiple(ctx, []string{s.cacheKey(name), s.cacheKey(newName)}); err != nil {
		return false, err
	}
	s.resetList()
	return true, nil
}

// ListAll is listAll(): prefixed listings are remembered until the next change.
func (s *CachedStorage) ListAll(ctx context.Context, prefix string) ([]string, error) {
	if prefix == "" {
		return s.storage.ListAll(ctx, "")
	}
	key := s.cacheKey(prefix)
	s.mu.Lock()
	names, ok := s.byPrefix[key]
	s.mu.Unlock()
	if ok {
		return slices.Clone(names), nil
	}
	names, err := s.storage.ListAll(ctx, prefix)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.byPrefix[key] = names
	s.mu.Unlock()
	return slices.Clone(names), nil
}

func (s *CachedStorage) DeleteAll(ctx context.Context, prefix string) (bool, error) {
	names, err := s.storage.ListAll(ctx, prefix)
	if err != nil {
		return false, err
	}
	ok, err := s.storage.DeleteAll(ctx, prefix)
	if err != nil || !ok {
		return false, err
	}
	keys := make([]string, len(names))
	for i, n := range names {
		keys[i] = s.cacheKey(n)
	}
	return true, s.cache.DeleteMultiple(ctx, keys)
}

// ResetListCache is resetListCache().
func (s *CachedStorage) ResetListCache() { s.resetList() }

func (s *CachedStorage) CreateCollection(c string) Storage {
	return NewCachedStorage(s.storage.CreateCollection(c), s.cache)
}

func (s *CachedStorage) AllCollectionNames(ctx context.Context) ([]string, error) {
	return s.storage.AllCollectionNames(ctx)
}

func (s *CachedStorage) CollectionName() string { return s.storage.CollectionName() }

func (s *CachedStorage) cacheKey(name string) string {
	if c := s.storage.CollectionName(); c != DefaultCollection {
		return c + ":" + name
	}
	return name
}

// ReplaceStorageContents is StorageCopyTrait::replaceStorageContents(): it makes target hold
// exactly what source holds, in every collection, and returns target switched to source's
// active collection (PHP replaces $target by reference). Objects the source cannot read are
// removed from the target and logged, as Drupal's "config" logger does.
func ReplaceStorageContents(ctx context.Context, source, target Storage, logger *slog.Logger) (Storage, error) {
	if logger == nil {
		logger = slog.Default()
	}
	sourceCollections, err := source.AllCollectionNames(ctx)
	if err != nil {
		return nil, err
	}
	targetCollections, err := target.AllCollectionNames(ctx)
	if err != nil {
		return nil, err
	}
	for _, c := range targetCollections {
		if !slices.Contains(sourceCollections, c) {
			if _, err := target.CreateCollection(c).DeleteAll(ctx, ""); err != nil {
				return nil, err
			}
		}
	}
	for _, c := range append([]string{DefaultCollection}, sourceCollections...) {
		src, dst := source.CreateCollection(c), target.CreateCollection(c)
		names, err := src.ListAll(ctx, "")
		if err != nil {
			return nil, err
		}
		existing, err := dst.ListAll(ctx, "")
		if err != nil {
			return nil, err
		}
		for _, n := range existing {
			if !slices.Contains(names, n) {
				if _, err := dst.Delete(ctx, n); err != nil {
					return nil, err
				}
			}
		}
		for _, n := range names {
			data, err := src.Read(ctx, n)
			if err != nil {
				return nil, err
			}
			if data == nil {
				if _, err := dst.Delete(ctx, n); err != nil {
					return nil, err
				}
				logger.Info("Missing required data for configuration: %config", "channel", "config", "%config", n)
				continue
			}
			current, err := dst.Read(ctx, n)
			if err != nil {
				return nil, err
			}
			if !phparray.Identical(current, data) {
				if _, err := dst.Write(ctx, n, data); err != nil {
					return nil, err
				}
			}
		}
	}
	return target.CreateCollection(source.CollectionName()), nil
}
