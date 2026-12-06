package kv

import "context"

// Store is KeyValueStoreInterface: one collection. A key that is not set reads as nil.
type Store interface {
	CollectionName() string
	Has(ctx context.Context, key string) (bool, error)
	Get(ctx context.Context, key string) (any, error)
	// GetMultiple returns only the keys that are set.
	GetMultiple(ctx context.Context, keys []string) (map[string]any, error)
	GetAll(ctx context.Context) (map[string]any, error)
	Set(ctx context.Context, key string, value any) error
	SetIfNotExists(ctx context.Context, key string, value any) (bool, error)
	SetMultiple(ctx context.Context, data map[string]any) error
	Rename(ctx context.Context, key, newKey string) error
	Delete(ctx context.Context, key string) error
	DeleteMultiple(ctx context.Context, keys []string) error
	DeleteAll(ctx context.Context) error
}

// Factory is KeyValueFactoryInterface.
type Factory interface {
	Get(collection string) Store
}
