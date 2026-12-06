package config

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// MaxNameLength is ConfigBase::MAX_NAME_LENGTH.
const MaxNameLength = 250

// Errors for Drupal's config exceptions. Each error returned wraps one of these and keeps
// Drupal's message.
var (
	ErrConfigName          = errors.New("config name")           // ConfigNameException
	ErrConfigValue         = errors.New("config value")          // ConfigValueException
	ErrImmutableConfig     = errors.New("immutable config")      // ImmutableConfigException
	ErrUnsupportedDataType = errors.New("unsupported data type") // UnsupportedDataTypeConfigException
)

type configError struct {
	kind error
	msg  string
}

func (e *configError) Error() string        { return e.msg }
func (e *configError) Is(target error) bool { return target == e.kind }

func errorf(kind error, format string, args ...any) error {
	return &configError{kind: kind, msg: fmt.Sprintf(format, args...)}
}

// Event names (ConfigEvents and ConfigCollectionEvents).
const (
	EventSave               = "config.save"
	EventDelete             = "config.delete"
	EventSaveInCollection   = "config.save.collection"
	EventDeleteInCollection = "config.delete.collection"
)

// CrudEvent is ConfigCrudEvent: the configuration object saved or deleted.
type CrudEvent struct {
	Config *Config
}

// EventDispatcher is the part of the event dispatcher config objects use. The host's event
// system (doc 03, sdk.Subscribe) provides it.
type EventDispatcher interface {
	Dispatch(ctx context.Context, name string, event any) error
}

// TypedConfigManager is the part of TypedConfigManagerInterface config objects use.
// CastData is StorableConfigBase::castValue(NULL, $data): the data cast to the types its
// schema declares, with mappings in schema order and sequences sorted as declared; it lives
// with the schema code (core/config/schema).
type TypedConfigManager interface {
	HasConfigSchema(name string) bool
	CastData(name string, data *phparray.Array) (*phparray.Array, error)
}

// Deps are the services a Config needs. PHP takes the first three in the constructor and
// reads the cache tag invalidator from the container.
type Deps struct {
	Storage     Storage
	Events      EventDispatcher
	TypedConfig TypedConfigManager
	Invalidator cache.TagsInvalidator
}

// Config is Drupal\Core\Config\Config (with ConfigBase and StorableConfigBase): one
// configuration object, editable, with module and settings overrides applied on read.
// An editable Config is not safe for concurrent use. An ImmutableConfig handed out by the
// factory is frozen first and can then be read from any goroutine.
type Config struct {
	cache.CacheableMetadata

	name              string
	deps              Deps
	data              *phparray.Array
	originalData      *phparray.Array
	isNew             bool
	moduleOverrides   *phparray.Array
	settingsOverrides *phparray.Array
	overridden        *phparray.Array // nil until computed
	immutable         bool
}

// NewConfig is `new Config($name, $storage, $event_dispatcher, $typed_config)`.
func NewConfig(name string, deps Deps) *Config {
	return &Config{name: name, deps: deps, data: phparray.New(), originalData: phparray.New(), isNew: true}
}

// NewImmutableConfig is `new ImmutableConfig(...)`: a Config whose writes fail with
// ErrImmutableConfig.
func NewImmutableConfig(name string, deps Deps) *Config {
	c := NewConfig(name, deps)
	c.immutable = true
	return c
}

// Name is getName().
func (c *Config) Name() string { return c.name }

// SetName is setName().
func (c *Config) SetName(name string) *Config {
	c.name = name
	return c
}

// IsImmutable reports whether this is an ImmutableConfig.
func (c *Config) IsImmutable() bool { return c.immutable }

// ValidateName is ConfigBase::validateName(): names need a namespace (a "."), at most
// MaxNameLength bytes, and none of : ? * < > " ' / \.
func ValidateName(name string) error {
	if !strings.Contains(name, ".") {
		return errorf(ErrConfigName, "Missing namespace in Config object name %s.", name)
	}
	if len(name) > MaxNameLength {
		return errorf(ErrConfigName, "Config object name %s exceeds maximum allowed length of %d characters.", name, MaxNameLength)
	}
	if strings.ContainsAny(name, `:?*<>"'/\`) {
		return errorf(ErrConfigName, "Invalid character in Config object name %s.", name)
	}
	return nil
}

// lookup is the shared body of get() and getOriginal(): "" for everything, otherwise a
// dotted path. Arrays are returned as copies, as PHP returns array values.
func lookup(data *phparray.Array, key string) any {
	var v any
	if key == "" {
		v = data
	} else {
		parts := splitKey(key)
		got, ok := utility.GetValue(data, parts)
		if !ok {
			return nil
		}
		v = got
	}
	if a, ok := v.(*phparray.Array); ok {
		return a.Copy()
	}
	return v
}

func splitKey(key string) []any {
	parts := strings.Split(key, ".")
	out := make([]any, len(parts))
	for i, p := range parts {
		out[i] = p
	}
	return out
}

// Get is get($key): the value with overrides applied, nil when the key is not set.
func (c *Config) Get(key string) any {
	if c.overridden != nil {
		return lookup(c.overridden, key)
	}
	data := c.withOverrides(c.data)
	if !c.immutable {
		c.overridden = data // editable objects are not shared; cache as PHP does
	}
	return lookup(data, key)
}

// withOverrides is data with module overrides, then settings overrides, merged in.
func (c *Config) withOverrides(data *phparray.Array) *phparray.Array {
	if c.moduleOverrides != nil {
		data = utility.MergeDeepArray([]*phparray.Array{data, c.moduleOverrides}, true)
	}
	if c.settingsOverrides != nil {
		data = utility.MergeDeepArray([]*phparray.Array{data, c.settingsOverrides}, true)
	}
	return data
}

// freeze computes the overridden view of an immutable config before the factory shares it,
// so that reads from several goroutines never write.
func (c *Config) freeze() {
	if c.immutable {
		c.overridden = c.withOverrides(c.data)
	}
}

// RawData is getRawData(): the data without overrides (a copy).
func (c *Config) RawData() *phparray.Array { return c.data.Copy() }

func (c *Config) reset() { c.overridden = nil }

// castSafeStrings turns Markup into plain strings, also inside arrays.
func castSafeStrings(v any) any {
	switch x := v.(type) {
	case render.Markup:
		return x.String()
	case *phparray.Array:
		out := phparray.New()
		for k, val := range x.All() {
			out.Set(k, castSafeStrings(val))
		}
		return out
	}
	return v
}

// validateKeys is validateKeys(): keys may not contain ".".
func validateKeys(data *phparray.Array) error {
	for k, v := range data.All() {
		if s, ok := k.(string); ok && strings.Contains(s, ".") {
			return errorf(ErrConfigValue, "%s key contains a dot which is not supported.", s)
		}
		if sub, ok := v.(*phparray.Array); ok {
			if err := validateKeys(sub); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *Config) immutableError(format string, args ...any) error {
	return errorf(ErrImmutableConfig, format+` Use \Drupal\Core\Config\ConfigFactoryInterface::getEditable() to retrieve a mutable configuration object`, args...)
}

// SetData is setData(): replaces all data.
func (c *Config) SetData(data *phparray.Array) error {
	data = castSafeStrings(data.Copy()).(*phparray.Array)
	if err := validateKeys(data); err != nil {
		return err
	}
	c.data = data
	c.reset()
	return nil
}

// Set is set($key, $value): sets a value at a dotted path.
func (c *Config) Set(key string, value any) error {
	if c.immutable {
		return c.immutableError("Can not set values on immutable configuration %s:%s.", c.name, key)
	}
	value = castSafeStrings(value)
	if a, ok := value.(*phparray.Array); ok {
		if err := validateKeys(a); err != nil {
			return err
		}
	}
	if err := utility.SetValue(c.data, splitKey(key), value, false); err != nil {
		return err
	}
	c.reset()
	return nil
}

// Clear is clear($key): removes the value at a dotted path.
func (c *Config) Clear(key string) error {
	if c.immutable {
		return c.immutableError("Can not clear %s key in immutable configuration %s.", key, c.name)
	}
	utility.UnsetValue(c.data, splitKey(key))
	c.reset()
	return nil
}

// Merge is merge(): deep-merges data in, keeping integer keys.
func (c *Config) Merge(data *phparray.Array) error {
	return c.SetData(utility.MergeDeepArray([]*phparray.Array{c.data, data}, true))
}

// InitWithData is initWithData(): loads stored data; the object is no longer new.
func (c *Config) InitWithData(data *phparray.Array) *Config {
	c.isNew = false
	c.data = data.Copy()
	c.originalData = data.Copy()
	c.reset()
	return c
}

// IsNew is isNew(): not yet saved or loaded.
func (c *Config) IsNew() bool { return c.isNew }

// Storage is getStorage().
func (c *Config) Storage() Storage { return c.deps.Storage }

// SetModuleOverride is setModuleOverride(); nil removes the overrides.
func (c *Config) SetModuleOverride(data *phparray.Array) *Config {
	c.moduleOverrides = data.Copy()
	c.reset()
	return c
}

// SetSettingsOverride is setSettingsOverride(); nil removes the overrides.
func (c *Config) SetSettingsOverride(data *phparray.Array) *Config {
	c.settingsOverrides = data.Copy()
	c.reset()
	return c
}

// Original is getOriginal($key, $apply_overrides): the data as loaded or last saved.
func (c *Config) Original(key string, applyOverrides bool) any {
	data := c.originalData
	if applyOverrides {
		data = c.withOverrides(data)
	}
	return lookup(data, key)
}

// HasOverrides is hasOverrides($key): whether any override applies (to key, if given).
func (c *Config) HasOverrides(key string) bool {
	if key == "" {
		return c.moduleOverrides.Len() > 0 || c.settingsOverrides.Len() > 0
	}
	parts := splitKey(key)
	for _, o := range []*phparray.Array{c.moduleOverrides, c.settingsOverrides} {
		if o != nil && utility.KeyExists(o, parts) {
			return true
		}
	}
	return false
}

// CacheTags is getCacheTags(): config:<name> plus any added tags.
func (c *Config) CacheTags() []string {
	return cache.MergeTags([]string{"config:" + c.name}, c.CacheableMetadata.CacheTags())
}

// validateValue is validateValue(): values must be scalars, nil or arrays of them.
func (c *Config) validateValue(key string, value any) error {
	switch x := value.(type) {
	case *phparray.Array:
		for k, v := range x.All() {
			if err := c.validateValue(fmt.Sprintf("%s.%v", key, k), v); err != nil {
				return err
			}
		}
	case nil, string, bool, int, int64, float64:
	default:
		return errorf(ErrUnsupportedDataType, "Invalid data type for config element %s:%s", c.name, key)
	}
	return nil
}

func (c *Config) eventName(defaultName, collectionName string) string {
	if c.deps.Storage.CollectionName() == DefaultCollection {
		return defaultName
	}
	return collectionName
}

// Save is save(): validates the name, casts the data to its schema (or checks its types when
// there is none), writes it, invalidates config:<name> unless new, and dispatches
// config.save. PHP's deprecated $has_trusted_data argument is not carried over.
func (c *Config) Save(ctx context.Context) error {
	if c.immutable {
		return c.immutableError("Can not save immutable configuration %s.", c.name)
	}
	if err := ValidateName(c.name); err != nil {
		return err
	}
	if c.deps.TypedConfig != nil && c.deps.TypedConfig.HasConfigSchema(c.name) {
		cast, err := c.deps.TypedConfig.CastData(c.name, c.data)
		if err != nil {
			return err
		}
		c.data = cast
	} else {
		for k, v := range c.data.All() {
			if err := c.validateValue(fmt.Sprint(k), v); err != nil {
				return err
			}
		}
	}
	c.reset()
	if _, err := c.deps.Storage.Write(ctx, c.name, c.data); err != nil {
		return err
	}
	if !c.isNew && c.deps.Invalidator != nil {
		if err := c.deps.Invalidator.InvalidateTags(ctx, c.CacheTags()); err != nil {
			return err
		}
	}
	c.isNew = false
	if c.deps.Events != nil {
		if err := c.deps.Events.Dispatch(ctx, c.eventName(EventSave, EventSaveInCollection), &CrudEvent{Config: c}); err != nil {
			return err
		}
	}
	c.originalData = c.data.Copy()
	return nil
}

// Delete is delete(): removes the object from storage, invalidates config:<name> and
// dispatches config.delete. Overrides are kept.
func (c *Config) Delete(ctx context.Context) error {
	if c.immutable {
		return c.immutableError("Can not delete immutable configuration %s.", c.name)
	}
	c.data = phparray.New()
	if _, err := c.deps.Storage.Delete(ctx, c.name); err != nil {
		return err
	}
	if c.deps.Invalidator != nil {
		if err := c.deps.Invalidator.InvalidateTags(ctx, c.CacheTags()); err != nil {
			return err
		}
	}
	c.isNew = true
	c.reset()
	if c.deps.Events != nil {
		if err := c.deps.Events.Dispatch(ctx, c.eventName(EventDelete, EventDeleteInCollection), &CrudEvent{Config: c}); err != nil {
			return err
		}
	}
	c.originalData = c.data.Copy()
	return nil
}
