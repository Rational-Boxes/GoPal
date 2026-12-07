package menu

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/exception"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
)

// ErrPlugin is PluginException; ErrPluginNotFound PluginNotFoundException.
var (
	ErrPlugin         = exception.ErrPlugin
	ErrPluginNotFound = exception.ErrPluginNotFound
)

// StaticMenuLinkOverridesInterface is Drupal\Core\Menu\StaticMenuLinkOverridesInterface: the
// changes saved for static menu links (core.menu.static_menu_link_overrides).
type StaticMenuLinkOverridesInterface interface {
	Reload()
	LoadOverride(ctx context.Context, id string) (*phparray.Array, error)
	DeleteMultipleOverrides(ctx context.Context, ids []string) (bool, error)
	DeleteOverride(ctx context.Context, id string) (bool, error)
	LoadMultipleOverrides(ctx context.Context, ids []string) (*phparray.Array, error)
	SaveOverride(ctx context.Context, id string, definition *phparray.Array) ([]string, error)
	CacheTags(ctx context.Context) ([]string, error)
}

// EditableConfig is the part of an editable Config object the overrides use.
type EditableConfig interface {
	Get(key string) any
	Set(key string, value any) error
	Save(ctx context.Context) error
	CacheTags() []string
}

// ConfigFactory is the part of ConfigFactoryInterface the overrides use.
type ConfigFactory interface {
	GetEditable(ctx context.Context, name string) (EditableConfig, error)
	Reset(name string)
}

// FactoryAdapter is a *config.Factory as a ConfigFactory.
type FactoryAdapter struct{ Factory *config.Factory }

// GetEditable is getEditable().
func (a FactoryAdapter) GetEditable(ctx context.Context, name string) (EditableConfig, error) {
	c, err := a.Factory.GetEditable(ctx, name)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// Reset is reset().
func (a FactoryAdapter) Reset(name string) { a.Factory.Reset(name) }

// StaticMenuLinkOverrides is Drupal\Core\Menu\StaticMenuLinkOverrides.
type StaticMenuLinkOverrides struct {
	ConfigName    string
	ConfigFactory ConfigFactory
	config        EditableConfig
}

var _ StaticMenuLinkOverridesInterface = (*StaticMenuLinkOverrides)(nil)

// NewStaticMenuLinkOverrides is `new StaticMenuLinkOverrides($config_factory)`.
func NewStaticMenuLinkOverrides(configFactory ConfigFactory) *StaticMenuLinkOverrides {
	return &StaticMenuLinkOverrides{ConfigName: "core.menu.static_menu_link_overrides", ConfigFactory: configFactory}
}

// getConfig is getConfig(): an override free and editable configuration object.
func (o *StaticMenuLinkOverrides) getConfig(ctx context.Context) (EditableConfig, error) {
	if o.config == nil {
		c, err := o.ConfigFactory.GetEditable(ctx, o.ConfigName)
		if err != nil {
			return nil, err
		}
		o.config = c
	}
	return o.config, nil
}

func (o *StaticMenuLinkOverrides) definitions(ctx context.Context) (EditableConfig, *phparray.Array, error) {
	c, err := o.getConfig(ctx)
	if err != nil {
		return nil, nil, err
	}
	all, _ := c.Get("definitions").(*phparray.Array)
	if all == nil {
		all = phparray.New()
	} else {
		all = all.Copy()
	}
	return c, all, nil
}

// Reload is reload().
func (o *StaticMenuLinkOverrides) Reload() {
	o.config = nil
	o.ConfigFactory.Reset(o.ConfigName)
}

// LoadOverride is loadOverride(): the override of the link, or an empty array.
func (o *StaticMenuLinkOverrides) LoadOverride(ctx context.Context, id string) (*phparray.Array, error) {
	_, all, err := o.definitions(ctx)
	if err != nil {
		return nil, err
	}
	if v, ok := all.Value(encodeID(id)).(*phparray.Array); ok {
		return v, nil
	}
	return phparray.New(), nil
}

// DeleteMultipleOverrides is deleteMultipleOverrides(): whether anything was deleted.
func (o *StaticMenuLinkOverrides) DeleteMultipleOverrides(ctx context.Context, ids []string) (bool, error) {
	c, all, err := o.definitions(ctx)
	if err != nil {
		return false, err
	}
	save := false
	for _, id := range ids {
		id = encodeID(id)
		if v, ok := all.Get(id); ok && v != nil {
			all.Delete(id)
			save = true
		}
	}
	if save {
		if err := c.Set("definitions", all); err != nil {
			return false, err
		}
		if err := c.Save(ctx); err != nil {
			return false, err
		}
	}
	return save, nil
}

// DeleteOverride is deleteOverride().
func (o *StaticMenuLinkOverrides) DeleteOverride(ctx context.Context, id string) (bool, error) {
	return o.DeleteMultipleOverrides(ctx, []string{id})
}

// LoadMultipleOverrides is loadMultipleOverrides(): the overrides by link ID.
func (o *StaticMenuLinkOverrides) LoadMultipleOverrides(ctx context.Context, ids []string) (*phparray.Array, error) {
	result := phparray.New()
	if len(ids) == 0 {
		return result, nil
	}
	_, all, err := o.definitions(ctx)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if v, ok := all.Get(encodeID(id)); ok && v != nil {
			result.Set(id, v)
		}
	}
	return result, nil
}

// SaveOverride is saveOverride(): the allowed keys of definition, with defaults, are saved
// for the link; it returns the keys saved.
func (o *StaticMenuLinkOverrides) SaveOverride(ctx context.Context, id string, definition *phparray.Array) ([]string, error) {
	// Only allow to override a specific subset of the keys.
	expected := phparray.Of("menu_name", "", "parent", "", "weight", int64(0), "expanded", false, "enabled", false)
	// Filter the overrides to only those that are expected, and ensure all values are set.
	filtered := phparray.New()
	for k, v := range definition.All() {
		if expected.Has(k) {
			filtered.Set(k, v)
		}
	}
	filtered = union(filtered, expected)
	// Cast keys to avoid config schema during save.
	filtered.Set("menu_name", stringValue(filtered.Value("menu_name")))
	filtered.Set("parent", stringValue(filtered.Value("parent")))
	filtered.Set("weight", phparray.ToInt(filtered.Value("weight")))
	filtered.Set("expanded", phparray.ToBool(filtered.Value("expanded")))
	filtered.Set("enabled", phparray.ToBool(filtered.Value("enabled")))
	encoded := encodeID(id)
	c, all, err := o.definitions(ctx)
	if err != nil {
		return nil, err
	}
	// Combine with any existing data. As in Drupal, loadOverride() gets the encoded ID and
	// encodes it again, so an ID with "." or "__" never finds its existing override (which
	// changes nothing: the definition has every key already).
	existing, err := o.LoadOverride(ctx, encoded)
	if err != nil {
		return nil, err
	}
	all.Set(encoded, union(filtered, existing))
	if err := c.Set("definitions", all); err != nil {
		return nil, err
	}
	if err := c.Save(ctx); err != nil {
		return nil, err
	}
	keys := make([]string, 0, filtered.Len())
	for _, k := range filtered.Keys() {
		keys = append(keys, phparray.ScalarString(k))
	}
	return keys, nil
}

// CacheTags is getCacheTags().
func (o *StaticMenuLinkOverrides) CacheTags(ctx context.Context) ([]string, error) {
	c, err := o.getConfig(ctx)
	if err != nil {
		return nil, err
	}
	return c.CacheTags(), nil
}

// encodeID is encodeId(): strtr($id, ['.' => '__', '__' => '___']), longest match first.
func encodeID(id string) string {
	var b strings.Builder
	for i := 0; i < len(id); {
		switch {
		case strings.HasPrefix(id[i:], "__"):
			b.WriteString("___")
			i += 2
		case id[i] == '.':
			b.WriteString("__")
			i++
		default:
			b.WriteByte(id[i])
			i++
		}
	}
	return b.String()
}
