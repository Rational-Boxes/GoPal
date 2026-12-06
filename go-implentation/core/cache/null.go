package cache

import "context"

// NullBackend is Drupal\Core\Cache\NullBackend: stores nothing, every get misses.
type NullBackend struct{}

var _ Backend = NullBackend{}

// NewNullBackend is `new NullBackend($bin)`.
func NewNullBackend(bin string) NullBackend { return NullBackend{} }

func (NullBackend) Get(context.Context, string, bool) (*Item, error) { return nil, nil }
func (NullBackend) GetMultiple(_ context.Context, cids []string, _ bool) (map[string]*Item, []string, error) {
	return map[string]*Item{}, cids, nil
}
func (NullBackend) Set(context.Context, string, any, int64, []string) error { return nil }
func (NullBackend) SetMultiple(context.Context, []SetItem) error            { return nil }
func (NullBackend) Delete(context.Context, string) error                    { return nil }
func (NullBackend) DeleteMultiple(context.Context, []string) error          { return nil }
func (NullBackend) DeleteAll(context.Context) error                         { return nil }
func (NullBackend) Invalidate(context.Context, string) error                { return nil }
func (NullBackend) InvalidateMultiple(context.Context, []string) error      { return nil }
func (NullBackend) InvalidateAll(context.Context) error                     { return nil }
func (NullBackend) GarbageCollection(context.Context) error                 { return nil }
func (NullBackend) RemoveBin(context.Context) error                         { return nil }
