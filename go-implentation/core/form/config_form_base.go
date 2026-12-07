package form

import (
	"context"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
)

// ConfigFactory is the part of ConfigFactoryInterface the config forms use; *config.Factory
// implements it.
type ConfigFactory interface {
	Get(ctx context.Context, name string) (*config.Config, error)
	GetEditable(ctx context.Context, name string) (*config.Config, error)
}

// ConfigFormBaseTrait is Drupal\Core\Form\ConfigFormBaseTrait. A form embeds it and sets
// ConfigFactory (PHP: its configFactory() method or $configFactory property) and
// EditableConfigNames (PHP: the abstract getEditableConfigNames()).
type ConfigFormBaseTrait struct {
	ConfigFactory       ConfigFactory
	EditableConfigNames func() []string
}

// Config is the protected config(): the editable config object if name is one of the
// form's editable config names, else the immutable one.
func (t *ConfigFormBaseTrait) Config(ctx context.Context, name string) (*config.Config, error) {
	if t.ConfigFactory == nil {
		return nil, newException(ErrLogic, "No config factory available for ConfigFormBaseTrait")
	}
	var editable []string
	if t.EditableConfigNames != nil {
		editable = t.EditableConfigNames()
	}
	for _, n := range editable {
		if n == name {
			// Get a mutable object from the factory.
			return t.ConfigFactory.GetEditable(ctx, name)
		}
	}
	return t.ConfigFactory.Get(ctx, name)
}

// RedundantEditableConfigNames is RedundantEditableConfigNamesTrait::getEditableConfigNames():
// the form uses #config_target instead.
func RedundantEditableConfigNames() []string { return []string{} }

// ConfigFormBaseConfigKeyToFormElementMap is ConfigFormBase::CONFIG_KEY_TO_FORM_ELEMENT_MAP.
const ConfigFormBaseConfigKeyToFormElementMap = "config_targets"

// ConfigFormBase is Drupal\Core\Form\ConfigFormBase. Ported so far: the #config_target map
// (storeConfigKeyToFormElementMap()).
type ConfigFormBase struct {
	ConfigFormBaseTrait
	// TypedConfigManager is the typed config manager service.
	TypedConfigManager config.TypedConfigManager
}

// NewConfigFormBase is the ConfigFormBase constructor. editableConfigNames is the form's
// getEditableConfigNames().
func NewConfigFormBase(configFactory ConfigFactory, typedConfigManager config.TypedConfigManager, editableConfigNames func() []string) *ConfigFormBase {
	return &ConfigFormBase{
		ConfigFormBaseTrait: ConfigFormBaseTrait{ConfigFactory: configFactory, EditableConfigNames: editableConfigNames},
		TypedConfigManager:  typedConfigManager,
	}
}

// StoreConfigKeyToFormElementMap is storeConfigKeyToFormElementMap(), an #after_build
// callback: it maps the config property paths to the form elements whose #config_target
// they are, and adds the configs' cache tags to the form.
func (f *ConfigFormBase) StoreConfigKeyToFormElementMap(ctx context.Context, element *phparray.Array, formState StateInterface) (*phparray.Array, error) {
	// Empty the map to ensure the information is always correct after rebuilding the form.
	formState.Set(ConfigFormBaseConfigKeyToFormElementMap, phparray.New())

	element, err := f.doStoreConfigMap(element, formState)
	if err != nil {
		return nil, err
	}

	// Use the map to set the cacheability metadata on the form.
	var names []string
	if m, ok := formState.Get(ConfigFormBaseConfigKeyToFormElementMap).(*phparray.Array); ok {
		for _, k := range m.Keys() {
			names = append(names, phparray.ScalarString(k))
		}
	}
	if f.EditableConfigNames != nil {
		names = append(names, f.EditableConfigNames()...)
	}
	var tags []string
	for _, name := range names {
		if f.ConfigFactory == nil {
			return nil, newException(ErrLogic, "No config factory available for ConfigFormBaseTrait")
		}
		c, err := f.ConfigFactory.GetEditable(ctx, name)
		if err != nil {
			return nil, err
		}
		tags = cache.MergeTags(tags, c.CacheTags())
	}
	if len(tags) > 0 {
		m := render.BubbleableMetadataFromRenderArray(element)
		m.AddCacheTags(tags)
		applyCacheability(m.CacheableMetadata, element)
	}
	return element, nil
}

// applyCacheability is CacheableMetadata::applyTo() on a render array: its #cache contexts,
// tags and max-age.
func applyCacheability(m *cache.CacheableMetadata, element *phparray.Array) {
	c, _ := element.Value("#cache").(*phparray.Array)
	if c == nil {
		c = phparray.New()
		element.Set("#cache", c)
	}
	list := func(s []string) *phparray.Array {
		a := phparray.New()
		for _, v := range s {
			a.Append(v)
		}
		return a
	}
	c.Set("contexts", list(m.CacheContexts()))
	c.Set("tags", list(m.CacheTags()))
	c.Set("max-age", int64(m.CacheMaxAge()))
}

// doStoreConfigMap is the protected doStoreConfigMap().
func (f *ConfigFormBase) doStoreConfigMap(element *phparray.Array, formState StateInterface) (*phparray.Array, error) {
	if element.Has("#config_target") {
		m, _ := formState.Get(ConfigFormBaseConfigKeyToFormElementMap).(*phparray.Array)
		if m == nil {
			m = phparray.New()
		}
		raw := element.Value("#config_target")
		target, err := configTargetOf(raw)
		if err != nil {
			return nil, err
		}
		if target == nil {
			return nil, fmt.Errorf("form: #config_target %v is not a string or a ConfigTarget", raw)
		}
		if _, isString := raw.(string); !isString && (isClosure(target.ToConfig) || isClosure(target.FromConfig)) {
			// If the form uses closures as toConfig or fromConfig callables, the form
			// cannot be cached.
			formState.DisableCache()
		}
		arrayParents := element.Value("#array_parents")
		for _, propertyPath := range target.PropertyPaths {
			byConfig, _ := m.Value(target.ConfigName).(*phparray.Array)
			if byConfig != nil && byConfig.Value(propertyPath) != nil {
				return nil, newException(ErrLogic, "Two #config_targets both target \"%s\" in the \"%s\" config: `%s` and `%s`.",
					propertyPath,
					target.ConfigName,
					"$form['"+strings.Join(stringsOf(byConfig.Value(propertyPath)), "']['")+"']",
					"$form['"+strings.Join(stringsOf(arrayParents), "']['")+"']",
				)
			}
			if byConfig == nil {
				byConfig = phparray.New()
				m.Set(target.ConfigName, byConfig)
			}
			byConfig.Set(propertyPath, arrayParents)
		}
		formState.Set(ConfigFormBaseConfigKeyToFormElementMap, m)
	}
	children, err := render.Children(element, false)
	if err != nil {
		return nil, err
	}
	for _, key := range children {
		child, _ := element.Value(key).(*phparray.Array)
		if child == nil {
			continue
		}
		out, err := f.doStoreConfigMap(child, formState)
		if err != nil {
			return nil, err
		}
		element.Set(key, out)
	}
	return element, nil
}

// stringsOf is the values of a list as strings.
func stringsOf(v any) []string {
	var out []string
	for _, x := range keyParents(v) {
		out = append(out, phparray.ScalarString(x))
	}
	return out
}
