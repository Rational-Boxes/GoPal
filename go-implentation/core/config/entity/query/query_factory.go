package query

import (
	"context"
	"errors"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	cfgentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
)

// ConfigLookupPrefix is QueryFactory::CONFIG_LOOKUP_PREFIX.
const ConfigLookupPrefix = "config.entity.key_store."

type lookupKeyError struct{ msg string }

func (e *lookupKeyError) Error() string { return e.msg }

// Is matches InvalidLookupKeyException's parent \LogicException (coreentity.ErrLogic).
func (e *lookupKeyError) Is(target error) bool { return target == coreentity.ErrLogic }

// ErrQuery is Drupal\Core\Entity\Query\QueryException.
var ErrQuery = errors.New("entity query")

// ConfigManagerInterface is the part of ConfigManagerInterface the factory uses.
type ConfigManagerInterface interface {
	// EntityTypeIDByName is getEntityTypeIdByName(): "" when the config is not an entity.
	EntityTypeIDByName(name string) string
	EntityTypeManager() coreentity.EntityTypeManagerInterface
}

// ConfigReader is the part of a Config object getKeys() reads.
type ConfigReader interface {
	Name() string
	Get(key string) any
	Original(key string, applyOverrides bool) any
}

// QueryFactory is Drupal\Core\Config\Entity\Query\QueryFactory.
type QueryFactory struct {
	configFactory   cfgentity.ConfigFactoryInterface
	keyValueFactory kv.Factory
	configManager   ConfigManagerInterface
}

var _ coreentity.QueryFactoryInterface = (*QueryFactory)(nil)

// NewQueryFactory is `new QueryFactory($config_factory, $key_value, $config_manager)`.
func NewQueryFactory(configFactory cfgentity.ConfigFactoryInterface, keyValue kv.Factory, configManager ConfigManagerInterface) *QueryFactory {
	return &QueryFactory{configFactory: configFactory, keyValueFactory: keyValue, configManager: configManager}
}

// Get is get().
func (f *QueryFactory) Get(entityType coreentity.EntityTypeInterface, conjunction string) (coreentity.QueryInterface, error) {
	ct, ok := entityType.(cfgentity.ConfigEntityTypeInterface)
	if !ok {
		return nil, coreentity.Errorf(ErrQuery, "%s is not a config entity type", entityType.ID())
	}
	return NewQuery(ct, conjunction, f.configFactory, f.keyValueFactory), nil
}

// GetAggregate is getAggregate().
func (f *QueryFactory) GetAggregate(coreentity.EntityTypeInterface, string) (coreentity.QueryInterface, error) {
	return nil, coreentity.Errorf(ErrQuery, "Aggregation over configuration entities is not supported")
}

func (f *QueryFactory) configKeyStore(entityType coreentity.EntityTypeInterface) kv.Store {
	return f.keyValueFactory.Get(ConfigLookupPrefix + entityType.ID())
}

func stringList(v any) []string {
	out := []string{}
	if a, ok := v.(*phparray.Array); ok {
		for _, e := range a.Values() {
			out = append(out, phparray.ScalarString(e))
		}
	}
	if l, ok := v.([]string); ok {
		out = append(out, l...)
	}
	return out
}

// UpdateConfigKeyStore is updateConfigKeyStore().
func (f *QueryFactory) UpdateConfigKeyStore(ctx context.Context, entityType cfgentity.ConfigEntityTypeInterface, c ConfigReader) error {
	store := f.configKeyStore(entityType)
	for _, lookupKey := range entityType.LookupKeys() {
		keys, err := f.Keys(c, lookupKey, "get", entityType)
		if err != nil {
			return err
		}
		for _, k := range keys {
			key := phparray.ScalarString(k)
			v, err := store.Get(ctx, key)
			if err != nil {
				return err
			}
			values := stringList(v)
			found := false
			for _, n := range values {
				if n == c.Name() {
					found = true
				}
			}
			if !found {
				values = append(values, c.Name())
				if err := store.Set(ctx, key, values); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// DeleteConfigKeyStore is deleteConfigKeyStore().
func (f *QueryFactory) DeleteConfigKeyStore(ctx context.Context, entityType cfgentity.ConfigEntityTypeInterface, c ConfigReader) error {
	store := f.configKeyStore(entityType)
	for _, lookupKey := range entityType.LookupKeys() {
		keys, err := f.Keys(c, lookupKey, "getOriginal", entityType)
		if err != nil {
			return err
		}
		for _, k := range keys {
			key := phparray.ScalarString(k)
			v, err := store.Get(ctx, key)
			if err != nil {
				return err
			}
			var values []string
			for _, n := range stringList(v) {
				if n != c.Name() {
					values = append(values, n)
				}
			}
			if len(values) == 0 {
				err = store.Delete(ctx, key)
			} else {
				err = store.Set(ctx, key, values)
			}
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// Keys is the protected getKeys(): the lookup values of key in the configuration, as
// "key:value" strings (non-scalar leaves, such as NULL, are kept as they are). getMethod is
// "get" or "getOriginal".
func (f *QueryFactory) Keys(c ConfigReader, key, getMethod string, entityType cfgentity.ConfigEntityTypeInterface) ([]any, error) {
	if strings.HasSuffix(key, "*") {
		return nil, &lookupKeyError{entityType.ID() + " lookup key " + key + " ends with a wildcard this can not be used as a lookup"}
	}
	parts := strings.Split(key, ".*")
	for i, p := range parts {
		parts[i] = strings.Trim(p, ".")
	}
	var values []any
	switch v := f.values(c, parts[0], getMethod, parts, 0).(type) {
	case nil:
	case *phparray.Array:
		values = v.Values()
	case []any:
		values = v
	default:
		values = []any{v}
	}
	output := []any{}
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case []any:
			for _, e := range x {
				walk(e)
			}
		case *phparray.Array:
			for _, e := range x.Values() {
				walk(e)
			}
		case string, bool, int64, int, float64:
			output = append(output, key+":"+phparray.ScalarString(x))
		default:
			output = append(output, x)
		}
	}
	for _, v := range values {
		walk(v)
	}
	return output, nil
}

// values is getValues().
func (f *QueryFactory) values(c ConfigReader, key, getMethod string, parts []string, start int) any {
	var value any
	if getMethod == "getOriginal" {
		value = c.Original(key, true)
	} else {
		value = c.Get(key)
	}
	arr, ok := value.(*phparray.Array)
	if !ok {
		return value
	}
	start++
	if start >= len(parts) {
		return nil
	}
	newValue := []any{}
	for _, bit := range arr.Keys() {
		newKey := key + "." + phparray.ScalarString(bit)
		if parts[start] != "" {
			newKey += "." + parts[start]
		}
		newValue = append(newValue, f.values(c, newKey, getMethod, parts, start))
	}
	return newValue
}

// OnConfigSave is onConfigSave().
func (f *QueryFactory) OnConfigSave(ctx context.Context, ev *config.CrudEvent) error {
	return f.onConfig(ctx, ev, f.UpdateConfigKeyStore)
}

// OnConfigDelete is onConfigDelete().
func (f *QueryFactory) OnConfigDelete(ctx context.Context, ev *config.CrudEvent) error {
	return f.onConfig(ctx, ev, f.DeleteConfigKeyStore)
}

func (f *QueryFactory) onConfig(ctx context.Context, ev *config.CrudEvent, fn func(context.Context, cfgentity.ConfigEntityTypeInterface, ConfigReader) error) error {
	c := ev.Config
	id := f.configManager.EntityTypeIDByName(c.Name())
	if id == "" {
		return nil
	}
	def, err := f.configManager.EntityTypeManager().Definition(id, true)
	if err != nil {
		return err
	}
	ct, ok := def.(cfgentity.ConfigEntityTypeInterface)
	if !ok {
		return nil
	}
	return fn(ctx, ct, c)
}
