package cache

import "context"

// Item is a cache item as get() returns it.
type Item struct {
	CID     string
	Data    any
	Created float64 // request time, seconds (microsecond precision in database backends)
	Expire  int64   // Unix time, or Permanent
	Tags    []string
	Valid   bool
}

// SetItem is one entry of setMultiple(), whose order is kept. Expire must be given:
// Permanent for no expiry.
type SetItem struct {
	CID    string
	Data   any
	Expire int64
	Tags   []string
}

// Backend is CacheBackendInterface: one cache bin. A miss is a nil item.
type Backend interface {
	Get(ctx context.Context, cid string, allowInvalid bool) (*Item, error)
	// GetMultiple returns the items found and the cids that were not (PHP passes $cids by
	// reference and leaves the misses in it).
	GetMultiple(ctx context.Context, cids []string, allowInvalid bool) (items map[string]*Item, missing []string, err error)
	Set(ctx context.Context, cid string, data any, expire int64, tags []string) error
	SetMultiple(ctx context.Context, items []SetItem) error
	Delete(ctx context.Context, cid string) error
	DeleteMultiple(ctx context.Context, cids []string) error
	DeleteAll(ctx context.Context) error
	Invalidate(ctx context.Context, cid string) error
	InvalidateMultiple(ctx context.Context, cids []string) error
	// InvalidateAll is deprecated in Drupal 11.2; use DeleteAll or tag invalidation.
	InvalidateAll(ctx context.Context) error
	GarbageCollection(ctx context.Context) error
	RemoveBin(ctx context.Context) error
}

// TagsInvalidator is CacheTagsInvalidatorInterface.
type TagsInvalidator interface {
	InvalidateTags(ctx context.Context, tags []string) error
}

// RequestTimer is the part of TimeInterface backends use.
type RequestTimer interface {
	RequestTime() int64
}
