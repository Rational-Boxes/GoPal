package config

import (
	"context"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// EventRename and EventRenameInCollection are ConfigEvents::RENAME and
// ConfigCollectionEvents::RENAME_IN_COLLECTION.
const (
	EventRename             = "config.rename"
	EventRenameInCollection = "config.rename.collection"
)

// RenameEvent is ConfigRenameEvent.
type RenameEvent struct {
	Config  *Config
	OldName string
}

// FactoryOverride is ConfigFactoryOverrideInterface: a source of module overrides, such as
// translations (language collections) or a module's own overrides.
// createConfigObject() is not carried over yet; it is only used by the config installer.
type FactoryOverride interface {
	// LoadOverrides returns name => override data for the names it overrides.
	LoadOverrides(ctx context.Context, names []string) (*phparray.Array, error)
	// CacheSuffix distinguishes this override's variant in the factory's cache keys.
	CacheSuffix() string
	// CacheableMetadata is what the overrides for name vary by.
	CacheableMetadata(ctx context.Context, name string) (*cache.CacheableMetadata, error)
}

// Factory is Drupal\Core\Config\ConfigFactory: it loads configuration objects, applies
// overrides to the immutable ones, and keeps the objects it made for reuse (PHP: for the
// request). Safe for concurrent use.
type Factory struct {
	deps Deps
	// GlobalOverrides is name => data from the settings file's config section (PHP's
	// $GLOBALS['config']); it wins over module overrides. Set it before use.
	GlobalOverrides *phparray.Array

	mu        sync.Mutex
	cache     map[string]*Config
	overrides []FactoryOverride
}

// NewFactory is `new ConfigFactory($storage, $event_dispatcher, $typed_config)`; deps also
// carries the cache tag invalidator.
func NewFactory(deps Deps) *Factory {
	return &Factory{deps: deps, cache: map[string]*Config{}}
}

// AddOverride is addOverride().
func (f *Factory) AddOverride(o FactoryOverride) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.overrides = append(f.overrides, o)
}

// Get is get($name): the immutable object, with overrides. A missing object is returned
// new and empty.
func (f *Factory) Get(ctx context.Context, name string) (*Config, error) {
	return f.doGet(ctx, name, true)
}

// GetEditable is getEditable($name): the editable object, without overrides.
func (f *Factory) GetEditable(ctx context.Context, name string) (*Config, error) {
	return f.doGet(ctx, name, false)
}

func (f *Factory) doGet(ctx context.Context, name string, immutable bool) (*Config, error) {
	list, err := f.doLoadMultiple(ctx, []string{name}, immutable)
	if err != nil {
		return nil, err
	}
	if c, ok := list[name]; ok {
		return c, nil
	}
	c := f.createConfigObject(name, immutable)
	if immutable {
		overrides, err := f.loadOverrides(ctx, []string{name})
		if err != nil {
			return nil, err
		}
		if o, ok := overrides.Value(name).(*phparray.Array); ok {
			c.SetModuleOverride(o)
		}
		if o, ok := f.GlobalOverrides.Value(name).(*phparray.Array); ok {
			c.SetSettingsOverride(o)
		}
	}
	if err := f.addOverrideCacheability(ctx, c, name); err != nil {
		return nil, err
	}
	c.freeze()
	return c, nil
}

// LoadMultiple is loadMultiple(): the immutable objects that exist, by name.
func (f *Factory) LoadMultiple(ctx context.Context, names []string) (map[string]*Config, error) {
	return f.doLoadMultiple(ctx, names, true)
}

func (f *Factory) doLoadMultiple(ctx context.Context, names []string, immutable bool) (map[string]*Config, error) {
	list := map[string]*Config{}
	var toLoad []string
	f.mu.Lock()
	for _, n := range names {
		if c, ok := f.cache[f.configCacheKey(n, immutable)]; ok {
			list[n] = c
		} else {
			toLoad = append(toLoad, n)
		}
	}
	f.mu.Unlock()
	if len(toLoad) == 0 {
		return list, nil
	}
	data, err := f.deps.Storage.ReadMultiple(ctx, toLoad)
	if err != nil {
		return nil, err
	}
	overrides := phparray.New()
	if immutable && data.Len() > 0 {
		if overrides, err = f.loadOverrides(ctx, toLoad); err != nil {
			return nil, err
		}
	}
	for k, v := range data.All() {
		name := phpKeyString(k)
		values, _ := v.(*phparray.Array)
		c := f.createConfigObject(name, immutable).InitWithData(values)
		if immutable {
			if o, ok := overrides.Value(name).(*phparray.Array); ok {
				c.SetModuleOverride(o)
			}
			if o, ok := f.GlobalOverrides.Value(name).(*phparray.Array); ok {
				c.SetSettingsOverride(o)
			}
		}
		if err := f.addOverrideCacheability(ctx, c, name); err != nil {
			return nil, err
		}
		c.freeze()
		f.mu.Lock()
		f.cache[f.configCacheKey(name, immutable)] = c
		f.mu.Unlock()
		list[name] = c
	}
	return list, nil
}

// loadOverrides merges every override's data, earlier overrides winning.
func (f *Factory) loadOverrides(ctx context.Context, names []string) (*phparray.Array, error) {
	out := phparray.New()
	for _, o := range f.overrideList() {
		data, err := o.LoadOverrides(ctx, names)
		if err != nil {
			return nil, err
		}
		out = utility.MergeDeepArray([]*phparray.Array{data, out}, true)
	}
	return out, nil
}

func (f *Factory) addOverrideCacheability(ctx context.Context, c *Config, name string) error {
	for _, o := range f.overrideList() {
		m, err := o.CacheableMetadata(ctx, name)
		if err != nil {
			return err
		}
		c.AddCacheableDependency(m)
	}
	return nil
}

func (f *Factory) overrideList() []FactoryOverride {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]FactoryOverride(nil), f.overrides...)
}

// Reset is reset($name): forgets the objects made for name ("" for all).
func (f *Factory) Reset(name string) {
	f.mu.Lock()
	if name == "" {
		f.cache = map[string]*Config{}
	} else {
		f.forget(name)
	}
	f.mu.Unlock()
	if s, ok := f.deps.Storage.(interface{ ResetListCache() }); ok {
		s.ResetListCache()
	}
}

// forget drops the cached objects for name. The caller holds the lock.
func (f *Factory) forget(name string) {
	for _, k := range f.configCacheKeys(name) {
		delete(f.cache, k)
	}
}

// Rename is rename(): invalidates the old name's cache tags, renames in storage and
// dispatches config.rename.
func (f *Factory) Rename(ctx context.Context, oldName, newName string) error {
	old, err := f.Get(ctx, oldName)
	if err != nil {
		return err
	}
	if f.deps.Invalidator != nil {
		if err := f.deps.Invalidator.InvalidateTags(ctx, old.CacheTags()); err != nil {
			return err
		}
	}
	if _, err := f.deps.Storage.Rename(ctx, oldName, newName); err != nil {
		return err
	}
	f.mu.Lock()
	f.forget(oldName)
	f.mu.Unlock()
	c, err := f.Get(ctx, newName)
	if err != nil {
		return err
	}
	if f.deps.Events == nil {
		return nil
	}
	name := EventRename
	if f.deps.Storage.CollectionName() != DefaultCollection {
		name = EventRenameInCollection
	}
	return f.deps.Events.Dispatch(ctx, name, &RenameEvent{Config: c, OldName: oldName})
}

// CacheKeys is getCacheKeys(): what the immutable objects' cache keys vary by.
func (f *Factory) CacheKeys() []string {
	keys := []string{"global_overrides"}
	for _, o := range f.overrideList() {
		keys = append(keys, o.CacheSuffix())
	}
	return keys
}

// configCacheKey must not take the lock: CacheKeys does.
func (f *Factory) configCacheKey(name string, immutable bool) string {
	if !immutable {
		return name
	}
	keys := []string{"global_overrides"}
	for _, o := range f.overrides {
		keys = append(keys, o.CacheSuffix())
	}
	return name + ":" + strings.Join(keys, ":")
}

// configCacheKeys lists the cached keys for name. The caller holds the lock.
func (f *Factory) configCacheKeys(name string) []string {
	var keys []string
	for k := range f.cache {
		if k == name || strings.HasPrefix(k, name+":") {
			keys = append(keys, k)
		}
	}
	return keys
}

// ClearStaticCache is clearStaticCache().
func (f *Factory) ClearStaticCache() {
	f.mu.Lock()
	f.cache = map[string]*Config{}
	f.mu.Unlock()
}

// ListAll is listAll($prefix).
func (f *Factory) ListAll(ctx context.Context, prefix string) ([]string, error) {
	return f.deps.Storage.ListAll(ctx, prefix)
}

// OnConfigSave is onConfigSave() (config.save, priority 255): cached objects for the saved
// name are reloaded with its data.
func (f *Factory) OnConfigSave(_ context.Context, ev *CrudEvent) {
	saved := ev.Config
	if saved.Storage().CollectionName() != f.deps.Storage.CollectionName() {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, k := range f.configCacheKeys(saved.Name()) {
		if cached := f.cache[k]; cached != saved {
			// Replace rather than mutate: other goroutines may be reading the old object.
			c := f.createConfigObject(saved.Name(), cached.immutable).InitWithData(saved.RawData())
			c.moduleOverrides, c.settingsOverrides = cached.moduleOverrides, cached.settingsOverrides
			c.CacheableMetadata = cached.CacheableMetadata
			c.freeze()
			f.cache[k] = c
		}
	}
}

// OnConfigDelete is onConfigDelete() (config.delete, priority 255).
func (f *Factory) OnConfigDelete(_ context.Context, ev *CrudEvent) {
	if ev.Config.Storage().CollectionName() != f.deps.Storage.CollectionName() {
		return
	}
	f.mu.Lock()
	f.forget(ev.Config.Name())
	f.mu.Unlock()
}

func (f *Factory) createConfigObject(name string, immutable bool) *Config {
	if immutable {
		return NewImmutableConfig(name, f.deps)
	}
	return NewConfig(name, f.deps)
}

// FilterNestedArray is ConfigFactoryOverrideBase::filterNestedArray(): it removes from
// override every key that the original data does not have (or has as a scalar where the
// override has an array), and reports whether it removed anything.
func FilterNestedArray(original, override *phparray.Array) bool {
	changed := false
	for _, k := range override.Keys() {
		ov := override.Value(k)
		orig := original.Value(k)
		if orig == nil {
			override.Delete(k)
			changed = true
			continue
		}
		sub, ok := ov.(*phparray.Array)
		if !ok {
			continue
		}
		if origSub, ok := orig.(*phparray.Array); ok {
			if FilterNestedArray(origSub, sub) {
				changed = true
			}
			if sub.Len() == 0 {
				override.Delete(k)
				changed = true
			}
		} else {
			override.Delete(k)
			changed = true
		}
	}
	return changed
}
