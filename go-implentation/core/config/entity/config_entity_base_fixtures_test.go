package entity_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	cplugin "github.com/Rational-Boxes/GoPal/go-implentation/component/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/plugin"
)

// mockConfigEntityType is a mocked ConfigEntityTypeInterface: the configured methods
// answer as the test sets them up, and unconfigured getKey()/hasKey()/
// getPropertiesToExport()/getClass() return PHPUnit's defaults (NULL, FALSE).
type mockConfigEntityType struct {
	*entity.ConfigEntityType
	provider           string
	configPrefix       string
	keys               map[string]string
	keyCalls           []string
	hasKeys            map[string]bool
	hasKeyCalls        []string
	propertiesToExport *phparray.Array
	class              string
}

func (m *mockConfigEntityType) Provider() string              { return m.provider }
func (m *mockConfigEntityType) ConfigPrefix() (string, error) { return m.configPrefix, nil }
func (m *mockConfigEntityType) Class() string                 { return m.class }
func (m *mockConfigEntityType) BundleOf() string              { return "" }
func (m *mockConfigEntityType) PropertiesToExport(any) *phparray.Array {
	return m.propertiesToExport
}

func (m *mockConfigEntityType) Key(key string) string {
	m.keyCalls = append(m.keyCalls, key)
	return m.keys[key]
}

func (m *mockConfigEntityType) HasKey(key string) bool {
	m.hasKeyCalls = append(m.hasKeyCalls, key)
	return m.hasKeys[key]
}

// testConfigurablePlugin is Drupal\Tests\Core\Plugin\Fixtures\TestConfigurablePlugin;
// calc and onRemoval replace its methods when the test mocks them.
type testConfigurablePlugin struct {
	*plugin.ConfigurablePluginBase
	calc           func() *phparray.Array
	calcCalls      int
	onRemoval      func(*phparray.Array) plugin.RemovableDependentPluginReturn
	onRemovalCalls int
}

func newTestConfigurablePlugin(configuration *phparray.Array, pluginID string, definition any) *testConfigurablePlugin {
	return &testConfigurablePlugin{ConfigurablePluginBase: plugin.NewConfigurablePluginBase(configuration, pluginID, definition, nil)}
}

func (p *testConfigurablePlugin) CalculateDependencies() *phparray.Array {
	p.calcCalls++
	if p.calc != nil {
		return p.calc()
	}
	return phparray.New()
}

func (p *testConfigurablePlugin) OnCollectionDependencyRemoval(deps *phparray.Array) plugin.RemovableDependentPluginReturn {
	p.onRemovalCalls++
	if p.onRemoval != nil {
		return p.onRemoval(deps)
	}
	return plugin.Unchanged
}

// mockPluginCollection is a DefaultLazyPluginCollection mock built without its
// constructor whose get() returns one instance.
type mockPluginCollection struct {
	*plugin.DefaultLazyPluginCollection
	instanceID string
	instance   any
	getCalls   int
}

func newMockPluginCollection(instanceID string, instance any) *mockPluginCollection {
	m := &mockPluginCollection{DefaultLazyPluginCollection: &plugin.DefaultLazyPluginCollection{}, instanceID: instanceID, instance: instance}
	m.InitDefault(m, nil, nil)
	return m
}

func (m *mockPluginCollection) Get(id string) (any, error) {
	m.getCalls++
	if id == m.instanceID {
		return m.instance, nil
	}
	return nil, nil
}

// configEntityBaseWithPluginCollections is a mock of
// Fixtures\ConfigEntityBaseWithPluginCollections with getPluginCollections() mocked.
type configEntityBaseWithPluginCollections struct {
	entity.ConfigEntityBase
	collections []entity.PluginCollection
	calls       int
}

func newConfigEntityBaseWithPluginCollections(values *phparray.Array, entityTypeID string, s *coreentity.Services) *configEntityBaseWithPluginCollections {
	e := &configEntityBaseWithPluginCollections{}
	e.InitConfig(e, nil, values, entityTypeID, s)
	return e
}

func (e *configEntityBaseWithPluginCollections) PluginCollections() []entity.PluginCollection {
	e.calls++
	return e.collections
}

// fakePluginManager is a prophesized PluginManagerInterface: createInstance() returns
// instance for instanceID and is counted.
type fakePluginManager struct {
	instanceID string
	instance   any
	calls      int
}

func (m *fakePluginManager) CreateInstance(pluginID string, _ *phparray.Array) (any, error) {
	m.calls++
	if pluginID == m.instanceID {
		return m.instance, nil
	}
	return nil, nil
}

// testConfigEntityWithPluginCollections is TestConfigEntityWithPluginCollections.
type testConfigEntityWithPluginCollections struct {
	entity.ConfigEntityBase
	pluginCollection *plugin.DefaultLazyPluginCollection
	pluginManager    plugin.PluginManager
}

func newTestConfigEntityWithPluginCollections(values *phparray.Array, entityTypeID string, s *coreentity.Services) *testConfigEntityWithPluginCollections {
	e := &testConfigEntityWithPluginCollections{}
	e.InitConfig(e, phparray.Of("the_plugin_collection_config", phparray.New()), values, entityTypeID, s)
	return e
}

func (e *testConfigEntityWithPluginCollections) SetPluginManager(m plugin.PluginManager) {
	e.pluginManager = m
}

func (e *testConfigEntityWithPluginCollections) PluginCollections() []entity.PluginCollection {
	if e.pluginCollection == nil {
		conf, _ := e.Property("the_plugin_collection_config").(*phparray.Array)
		e.pluginCollection = plugin.NewDefaultLazyPluginCollection(e.pluginManager, conf)
	}
	return []entity.PluginCollection{{Key: "the_plugin_collection_config", Collection: e.pluginCollection}}
}

// sortTestConfigEntityWithWeight is SortTestConfigEntityWithWeight (label and weight are
// properties).
type sortTestConfigEntityWithWeight struct{ entity.ConfigEntityBase }

func newSortTestConfigEntityWithWeight(values *phparray.Array, entityTypeID string, s *coreentity.Services) *sortTestConfigEntityWithWeight {
	e := &sortTestConfigEntityWithWeight{}
	e.InitConfig(e, nil, values, entityTypeID, s)
	return e
}

var (
	_ cplugin.LazyPluginCollectionImpl           = (*mockPluginCollection)(nil)
	_ entity.EntityWithPluginCollectionInterface = (*testConfigEntityWithPluginCollections)(nil)
)
