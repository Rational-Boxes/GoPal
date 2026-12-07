package plugin

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	cplugin "github.com/Rational-Boxes/GoPal/go-implentation/component/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// RemovableDependentPluginReturn is the RemovableDependentPluginReturn enum.
type RemovableDependentPluginReturn int

// The cases of RemovableDependentPluginReturn.
const (
	Changed RemovableDependentPluginReturn = iota
	Remove
	Unchanged
)

// DependentPlugin is DependentPluginInterface.
type DependentPlugin interface {
	CalculateDependencies() *phparray.Array
}

// RemovableDependentPlugin is RemovableDependentPluginInterface.
type RemovableDependentPlugin interface {
	OnCollectionDependencyRemoval(dependencies *phparray.Array) RemovableDependentPluginReturn
}

// PluginDefinition is the part of PluginDefinitionInterface (and
// DependentPluginDefinitionInterface) dependency calculation reads from object
// definitions.
type PluginDefinition interface {
	Provider() string
}

// DependentPluginDefinition is DependentPluginDefinitionInterface.
type DependentPluginDefinition interface {
	ConfigDependencies() *phparray.Array
}

// ModuleExister and ThemeExister are the module and theme handler methods
// PluginDependencyTrait uses.
type ModuleExister interface{ ModuleExists(module string) bool }

// ThemeExister is ThemeHandlerInterface::themeExists().
type ThemeExister interface {
	ThemeExists(ctx context.Context, theme string) (bool, error)
}

// PluginDependencies is PluginDependencyTrait::getPluginDependencies().
func PluginDependencies(ctx context.Context, instance cplugin.Inspection, modules ModuleExister, themes ThemeExister) (*phparray.Array, error) {
	dependencies := phparray.New()
	definition := instance.Definition()
	provider := ""
	configDependencies := phparray.New()
	switch d := definition.(type) {
	case *phparray.Array:
		provider = phparray.ScalarString(d.Value("provider"))
		if cd, ok := d.Value("config_dependencies").(*phparray.Array); ok {
			configDependencies = cd
		}
	case PluginDefinition:
		provider = d.Provider()
		if dd, ok := d.(DependentPluginDefinition); ok {
			configDependencies = dd.ConfigDependencies()
		}
	}
	if provider != "" {
		addTo := func(typ string) {
			l, ok := dependencies.Value(typ).(*phparray.Array)
			if !ok {
				l = phparray.New()
				dependencies.Set(typ, l)
			}
			l.Append(provider)
		}
		switch {
		case provider == "core" || (modules != nil && modules.ModuleExists(provider)):
			addTo("module")
		case themes != nil:
			exists, err := themes.ThemeExists(ctx, provider)
			if err != nil {
				return nil, err
			}
			if exists {
				addTo("theme")
			}
		}
	}
	if configDependencies.Len() > 0 {
		dependencies = utility.MergeDeep(dependencies, configDependencies)
	}
	if dp, ok := instance.(DependentPlugin); ok {
		if pd := dp.CalculateDependencies(); pd != nil && pd.Len() > 0 {
			dependencies = utility.MergeDeep(dependencies, pd)
		}
	}
	return dependencies, nil
}

// PluginManager is the PluginManagerInterface method collections use.
type PluginManager interface {
	CreateInstance(pluginID string, configuration *phparray.Array) (any, error)
}

// DefaultLazyPluginCollection is Drupal\Core\Plugin\DefaultLazyPluginCollection.
type DefaultLazyPluginCollection struct {
	cplugin.LazyPluginCollection

	manager        PluginManager
	configurations *phparray.Array
	pluginKey      string
	originalOrder  *phparray.Array
}

// NewDefaultLazyPluginCollection is `new DefaultLazyPluginCollection($manager, $configurations)`.
func NewDefaultLazyPluginCollection(manager PluginManager, configurations *phparray.Array) *DefaultLazyPluginCollection {
	c := &DefaultLazyPluginCollection{}
	c.InitDefault(c, manager, configurations)
	return c
}

// InitDefault is the constructor for the outermost collection value this (a subclass or a
// test double embedding the collection).
func (c *DefaultLazyPluginCollection) InitDefault(this cplugin.LazyPluginCollectionImpl, manager PluginManager, configurations *phparray.Array) {
	c.Init(this)
	c.manager = manager
	c.pluginKey = "id"
	c.originalOrder = phparray.New()
	if configurations == nil {
		configurations = phparray.New()
	}
	c.configurations = configurations.Copy()
	if configurations.Len() > 0 {
		ids := phparray.New()
		for _, k := range configurations.Keys() {
			ids.Set(k, k)
		}
		c.SetInstanceIDs(ids)
		c.originalOrder = ids.Copy()
	}
}

// InitializePlugin is initializePlugin().
func (c *DefaultLazyPluginCollection) InitializePlugin(instanceID string) error {
	conf, _ := c.configurations.Value(instanceID).(*phparray.Array)
	if conf == nil || conf.Value(c.pluginKey) == nil {
		return &discovery.PluginNotFoundError{PluginID: instanceID, Message: `Plugin ID '` + instanceID + `' was not found.`}
	}
	inst, err := c.manager.CreateInstance(phparray.ScalarString(conf.Value(c.pluginKey)), conf)
	if err != nil {
		return err
	}
	c.Set(instanceID, inst)
	return nil
}

// Configuration is getConfiguration(): each instance's configuration, in original order.
func (c *DefaultLazyPluginCollection) Configuration() (*phparray.Array, error) {
	instances := phparray.New()
	current := c.InstanceIDs()
	merged := c.originalOrder.Copy()
	for k, v := range current.All() {
		if !merged.Has(k) {
			merged.Set(k, v)
		}
	}
	c.SetInstanceIDs(merged)
	defer c.SetInstanceIDs(current)
	all, err := c.Instances()
	if err != nil {
		return nil, err
	}
	for _, in := range all {
		if cf, ok := in.Plugin.(cplugin.Configurable); ok {
			instances.Set(in.ID, cf.Configuration())
		} else {
			instances.Set(in.ID, c.configurations.Value(in.ID))
		}
	}
	return instances, nil
}

// SetConfiguration is setConfiguration().
func (c *DefaultLazyPluginCollection) SetConfiguration(configuration *phparray.Array) error {
	unprocessed := c.InstanceIDs().Copy()
	for k, v := range configuration.All() {
		id := phparray.ScalarString(k)
		conf, _ := v.(*phparray.Array)
		if err := c.SetInstanceConfiguration(id, conf); err != nil {
			return err
		}
		unprocessed.Delete(k)
	}
	for _, id := range unprocessed.Values() {
		c.RemoveInstanceID(phparray.ScalarString(id))
	}
	return nil
}

// SetInstanceConfiguration is setInstanceConfiguration().
func (c *DefaultLazyPluginCollection) SetInstanceConfiguration(instanceID string, configuration *phparray.Array) error {
	if configuration == nil {
		configuration = phparray.New()
	}
	if c.PluginInstances().Value(instanceID) != nil {
		if newID := configuration.Value(c.pluginKey); newID != nil {
			if old, ok := c.configurations.Value(instanceID).(*phparray.Array); ok {
				if oldID := old.Value(c.pluginKey); oldID != nil && !phparray.Identical(newID, oldID) {
					c.PluginInstances().Delete(instanceID)
				}
			}
		}
	}
	c.configurations.Set(instanceID, configuration)
	inst, err := c.Get(instanceID)
	if err != nil {
		return err
	}
	if cf, ok := inst.(cplugin.Configurable); ok {
		cf.SetConfiguration(configuration)
	}
	return nil
}

// AddInstanceID is addInstanceId().
func (c *DefaultLazyPluginCollection) AddInstanceID(id string, configuration *phparray.Array) error {
	_ = c.LazyPluginCollection.AddInstanceID(id, nil)
	if configuration != nil {
		if err := c.SetInstanceConfiguration(id, configuration); err != nil {
			return err
		}
	}
	if c.originalOrder == nil {
		c.originalOrder = phparray.New()
	}
	if c.originalOrder.Value(id) == nil {
		c.originalOrder.Set(id, id)
	}
	return nil
}

// RemoveInstanceID is removeInstanceId().
func (c *DefaultLazyPluginCollection) RemoveInstanceID(instanceID string) {
	c.LazyPluginCollection.RemoveInstanceID(instanceID)
	c.originalOrder.Delete(instanceID)
	c.configurations.Delete(instanceID)
}

// ConfigurablePluginBase is Drupal\Core\Plugin\ConfigurablePluginBase (with
// ConfigurableTrait).
type ConfigurablePluginBase struct {
	cplugin.Base
	defaults func() *phparray.Array
}

// NewConfigurablePluginBase is ConfigurablePluginBase::__construct(); defaults is
// defaultConfiguration() (nil: none).
func NewConfigurablePluginBase(configuration *phparray.Array, pluginID string, definition any, defaults func() *phparray.Array) *ConfigurablePluginBase {
	p := &ConfigurablePluginBase{Base: *cplugin.NewBase(configuration, pluginID, definition), defaults: defaults}
	p.SetConfiguration(configuration)
	return p
}

// Configuration is getConfiguration().
func (p *ConfigurablePluginBase) Configuration() *phparray.Array { return p.Base.Configuration }

// SetConfiguration is setConfiguration(): the configuration merged into the defaults.
func (p *ConfigurablePluginBase) SetConfiguration(configuration *phparray.Array) {
	if configuration == nil {
		configuration = phparray.New()
	}
	p.Base.Configuration = utility.MergeDeep(p.DefaultConfiguration(), configuration)
}

// DefaultConfiguration is defaultConfiguration().
func (p *ConfigurablePluginBase) DefaultConfiguration() *phparray.Array {
	if p.defaults == nil {
		return phparray.New()
	}
	return p.defaults()
}
