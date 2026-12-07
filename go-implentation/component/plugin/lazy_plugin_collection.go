package plugin

import "github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"

// Inspection is PluginInspectionInterface.
type Inspection interface {
	PluginID() string
	Definition() any
}

// Configurable is ConfigurableInterface.
type Configurable interface {
	Configuration() *phparray.Array
	SetConfiguration(configuration *phparray.Array)
	DefaultConfiguration() *phparray.Array
}

// LazyPluginCollectionInterface is the public API of LazyPluginCollection, which
// collections built on it (and test doubles of them) implement.
type LazyPluginCollectionInterface interface {
	Clear()
	Has(instanceID string) bool
	// Get is get(): the instance, initialised on first use.
	Get(instanceID string) (any, error)
	Set(instanceID string, value any)
	Remove(instanceID string)
	AddInstanceID(id string, configuration *phparray.Array) error
	InstanceIDs() *phparray.Array
	RemoveInstanceID(instanceID string)
	// Instances is iteration over the collection: instance ID and instance pairs in order.
	Instances() ([]Instance, error)
	Count() int
	Configuration() (*phparray.Array, error)
	SetConfiguration(configuration *phparray.Array) error
}

// Instance is one plugin instance of a collection.
type Instance struct {
	ID     string
	Plugin any
}

// LazyPluginCollectionImpl is what a concrete collection gives LazyPluginCollection: its
// public methods (for calls PHP makes through $this) and initializePlugin().
type LazyPluginCollectionImpl interface {
	LazyPluginCollectionInterface
	InitializePlugin(instanceID string) error
}

// LazyPluginCollection is Drupal\Component\Plugin\LazyPluginCollection.
type LazyPluginCollection struct {
	this            LazyPluginCollectionImpl
	pluginInstances *phparray.Array
	instanceIDs     *phparray.Array
}

// Init sets the outermost collection value.
func (c *LazyPluginCollection) Init(this LazyPluginCollectionImpl) {
	c.this = this
	if c.pluginInstances == nil {
		c.pluginInstances = phparray.New()
	}
	if c.instanceIDs == nil {
		c.instanceIDs = phparray.New()
	}
}

// PluginInstances returns the initialised instances (the protected $pluginInstances).
func (c *LazyPluginCollection) PluginInstances() *phparray.Array { return c.pluginInstances }

// SetInstanceIDs replaces the protected $instanceIds.
func (c *LazyPluginCollection) SetInstanceIDs(ids *phparray.Array) { c.instanceIDs = ids }

// Clear is clear().
func (c *LazyPluginCollection) Clear() { c.pluginInstances = phparray.New() }

// Has is has().
func (c *LazyPluginCollection) Has(instanceID string) bool {
	return c.pluginInstances.Value(instanceID) != nil || c.instanceIDs.Value(instanceID) != nil
}

// Get is get().
func (c *LazyPluginCollection) Get(instanceID string) (any, error) {
	if c.pluginInstances.Value(instanceID) == nil {
		if err := c.this.InitializePlugin(instanceID); err != nil {
			return nil, err
		}
	}
	return c.pluginInstances.Value(instanceID), nil
}

// Set is set().
func (c *LazyPluginCollection) Set(instanceID string, value any) {
	c.pluginInstances.Set(instanceID, value)
	_ = c.this.AddInstanceID(instanceID, nil)
}

// Remove is remove().
func (c *LazyPluginCollection) Remove(instanceID string) { c.pluginInstances.Delete(instanceID) }

// AddInstanceID is addInstanceId().
func (c *LazyPluginCollection) AddInstanceID(id string, _ *phparray.Array) error {
	if c.instanceIDs.Value(id) == nil {
		c.instanceIDs.Set(id, id)
	}
	return nil
}

// InstanceIDs is getInstanceIds().
func (c *LazyPluginCollection) InstanceIDs() *phparray.Array { return c.instanceIDs }

// RemoveInstanceID is removeInstanceId().
func (c *LazyPluginCollection) RemoveInstanceID(instanceID string) {
	c.instanceIDs.Delete(instanceID)
	c.this.Remove(instanceID)
}

// Instances is getIterator().
func (c *LazyPluginCollection) Instances() ([]Instance, error) {
	var out []Instance
	for _, id := range c.this.InstanceIDs().Values() {
		sid := phparray.ScalarString(id)
		p, err := c.this.Get(sid)
		if err != nil {
			return nil, err
		}
		out = append(out, Instance{ID: sid, Plugin: p})
	}
	return out, nil
}

// Count is count().
func (c *LazyPluginCollection) Count() int { return c.instanceIDs.Len() }
