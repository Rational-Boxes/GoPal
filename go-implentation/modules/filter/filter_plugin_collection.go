package filter

import (
	"sort"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	cplugin "github.com/Rational-Boxes/GoPal/go-implentation/component/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// PluginManager is the part of plugin.manager.filter a filter collection uses.
type PluginManager interface {
	Definitions() *phparray.Array
	Definition(pluginID string, exceptionOnInvalid bool) (any, error)
	CreateFilter(pluginID string, configuration *phparray.Array) (FilterInterface, error)
}

// FilterPluginCollection is Drupal\filter\FilterPluginCollection (a
// DefaultLazyPluginCollection): the filters of a text format, every available filter
// included once getAll() or sort() ran.
type FilterPluginCollection struct {
	manager        PluginManager
	configurations *phparray.Array
	instanceIDs    *phparray.Array
	originalOrder  *phparray.Array
	instances      *phparray.Array
	definitions    *phparray.Array
}

var _ cplugin.LazyPluginCollectionInterface = (*FilterPluginCollection)(nil)

// NewFilterPluginCollection is `new FilterPluginCollection($manager, $configurations)`.
func NewFilterPluginCollection(manager PluginManager, configurations *phparray.Array) *FilterPluginCollection {
	c := &FilterPluginCollection{manager: manager, instanceIDs: phparray.New(), originalOrder: phparray.New(), instances: phparray.New()}
	if configurations == nil {
		configurations = phparray.New()
	}
	c.configurations = configurations.Copy()
	for _, k := range configurations.Keys() {
		c.instanceIDs.Set(k, k)
		c.originalOrder.Set(k, k)
	}
	return c
}

// Clear is clear().
func (c *FilterPluginCollection) Clear() { c.instances = phparray.New() }

// Has is has().
func (c *FilterPluginCollection) Has(instanceID string) bool {
	return c.instances.Value(instanceID) != nil || c.instanceIDs.Value(instanceID) != nil
}

// Get is get().
func (c *FilterPluginCollection) Get(instanceID string) (any, error) {
	f, err := c.Filter(instanceID)
	if err != nil {
		return nil, err
	}
	return f, nil
}

// Filter is get() with the FilterInterface result.
func (c *FilterPluginCollection) Filter(instanceID string) (FilterInterface, error) {
	if c.instances.Value(instanceID) == nil {
		if err := c.initializePlugin(instanceID); err != nil {
			return nil, err
		}
	}
	f, _ := c.instances.Value(instanceID).(FilterInterface)
	return f, nil
}

// Set is set().
func (c *FilterPluginCollection) Set(instanceID string, value any) {
	c.instances.Set(instanceID, value)
	_ = c.AddInstanceID(instanceID, nil)
}

// Remove is remove().
func (c *FilterPluginCollection) Remove(instanceID string) { c.instances.Delete(instanceID) }

// AddInstanceID is addInstanceId().
func (c *FilterPluginCollection) AddInstanceID(id string, configuration *phparray.Array) error {
	if c.instanceIDs.Value(id) == nil {
		c.instanceIDs.Set(id, id)
	}
	if configuration != nil {
		if err := c.SetInstanceConfiguration(id, configuration); err != nil {
			return err
		}
	}
	if c.originalOrder.Value(id) == nil {
		c.originalOrder.Set(id, id)
	}
	return nil
}

// InstanceIDs is getInstanceIds().
func (c *FilterPluginCollection) InstanceIDs() *phparray.Array { return c.instanceIDs }

// RemoveInstanceID is removeInstanceId().
func (c *FilterPluginCollection) RemoveInstanceID(instanceID string) {
	c.instanceIDs.Delete(instanceID)
	c.Remove(instanceID)
	c.originalOrder.Delete(instanceID)
	c.configurations.Delete(instanceID)
}

// Instances is the iteration over the collection, in instance ID order.
func (c *FilterPluginCollection) Instances() ([]cplugin.Instance, error) {
	var out []cplugin.Instance
	for _, id := range c.instanceIDs.Values() {
		sid := phparray.ScalarString(id)
		f, err := c.Filter(sid)
		if err != nil {
			return nil, err
		}
		out = append(out, cplugin.Instance{ID: sid, Plugin: f})
	}
	return out, nil
}

// Filters is the iteration with FilterInterface values.
func (c *FilterPluginCollection) Filters() ([]FilterInterface, error) {
	all, err := c.Instances()
	if err != nil {
		return nil, err
	}
	out := make([]FilterInterface, len(all))
	for i, in := range all {
		out[i] = in.Plugin.(FilterInterface)
	}
	return out, nil
}

// Count is count().
func (c *FilterPluginCollection) Count() int { return c.instanceIDs.Len() }

// SetConfiguration is setConfiguration().
func (c *FilterPluginCollection) SetConfiguration(configuration *phparray.Array) error {
	unprocessed := c.instanceIDs.Copy()
	for k, v := range configuration.All() {
		conf, _ := v.(*phparray.Array)
		if err := c.SetInstanceConfiguration(phparray.ScalarString(k), conf); err != nil {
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
func (c *FilterPluginCollection) SetInstanceConfiguration(instanceID string, configuration *phparray.Array) error {
	if configuration == nil {
		configuration = phparray.New()
	}
	if c.instances.Value(instanceID) != nil {
		if newID := configuration.Value("id"); newID != nil {
			if old, ok := c.configurations.Value(instanceID).(*phparray.Array); ok {
				if oldID := old.Value("id"); oldID != nil && !phparray.Identical(newID, oldID) {
					c.instances.Delete(instanceID)
				}
			}
		}
	}
	c.configurations.Set(instanceID, configuration)
	f, err := c.Filter(instanceID)
	if err != nil {
		return err
	}
	f.SetConfiguration(configuration)
	return nil
}

// All is getAll(): an instance of every available filter (filter_null excepted).
func (c *FilterPluginCollection) All() (*phparray.Array, error) {
	if c.definitions == nil || c.definitions.Len() == 0 {
		c.definitions = c.manager.Definitions().Copy()
		c.definitions.Delete("filter_null")
	}
	for _, k := range c.definitions.Keys() {
		id := phparray.ScalarString(k)
		if c.instances.Value(id) == nil {
			if err := c.initializePlugin(id); err != nil {
				return nil, err
			}
		}
	}
	return c.instances, nil
}

// initializePlugin is initializePlugin(): the definition with the instance's configuration
// merged in.
func (c *FilterPluginCollection) initializePlugin(instanceID string) error {
	d, err := c.manager.Definition(instanceID, true)
	if err != nil {
		return err
	}
	def, _ := d.(*phparray.Array)
	configuration := phparray.New()
	if def != nil {
		configuration = def.Copy()
	}
	if conf, ok := c.configurations.Value(instanceID).(*phparray.Array); ok {
		configuration = utility.MergeDeepArray([]*phparray.Array{configuration, conf}, true)
	}
	c.configurations.Set(instanceID, configuration)
	// DefaultLazyPluginCollection::initializePlugin().
	if configuration.Value("id") == nil {
		return &discovery.PluginNotFoundError{PluginID: instanceID, Message: `Plugin ID '` + instanceID + `' was not found.`}
	}
	f, err := c.manager.CreateFilter(phparray.ScalarString(configuration.Value("id")), configuration)
	if err != nil {
		return err
	}
	c.Set(instanceID, f)
	return nil
}

// Sort is sort(): every filter instantiated, enabled ones first, then by weight, provider
// and plugin ID.
func (c *FilterPluginCollection) Sort() error {
	if _, err := c.All(); err != nil {
		return err
	}
	ids := c.instanceIDs.Keys()
	var sortErr error
	sort.SliceStable(ids, func(i, j int) bool {
		r, err := c.sortHelper(phparray.ScalarString(ids[i]), phparray.ScalarString(ids[j]))
		if err != nil && sortErr == nil {
			sortErr = err
		}
		return r < 0
	})
	if sortErr != nil {
		return sortErr
	}
	sorted := phparray.New()
	for _, k := range ids {
		sorted.Set(k, c.instanceIDs.Value(k))
	}
	c.instanceIDs = sorted
	return nil
}

// sortHelper is sortHelper().
func (c *FilterPluginCollection) sortHelper(aID, bID string) (int, error) {
	af, err := c.Filter(aID)
	if err != nil {
		return 0, err
	}
	bf, err := c.Filter(bID)
	if err != nil {
		return 0, err
	}
	a, b := af.Filter(), bf.Filter()
	if a.Status != b.Status {
		if a.Status {
			return -1, nil
		}
		return 1, nil
	}
	if a.Weight != b.Weight {
		if a.Weight < b.Weight {
			return -1, nil
		}
		return 1, nil
	}
	if a.Provider != b.Provider {
		return phparray.NatCompare(a.Provider, b.Provider, true), nil
	}
	// DefaultLazyPluginCollection::sortHelper().
	return phparray.NatCompare(af.PluginID(), bf.PluginID(), true), nil
}

// Configuration is getConfiguration(): the instances' configuration in their original
// order, without the filters whose configuration is their default.
func (c *FilterPluginCollection) Configuration() (*phparray.Array, error) {
	instances := phparray.New()
	current := c.instanceIDs
	merged := c.originalOrder.Copy()
	for k, v := range current.All() {
		if !merged.Has(k) {
			merged.Set(k, v)
		}
	}
	c.instanceIDs = merged
	all, err := c.Instances()
	c.instanceIDs = current
	if err != nil {
		return nil, err
	}
	for _, in := range all {
		instances.Set(in.ID, in.Plugin.(FilterInterface).Configuration())
	}
	for _, k := range instances.Keys() {
		id := phparray.ScalarString(k)
		f, err := c.Filter(id)
		if err != nil {
			return nil, err
		}
		def := phparray.Of("id", id)
		for dk, dv := range f.DefaultConfiguration().All() {
			if !def.Has(dk) {
				def.Set(dk, dv)
			}
		}
		if phparray.Identical(def, instances.Value(k)) {
			instances.Delete(k)
		}
	}
	return instances, nil
}
