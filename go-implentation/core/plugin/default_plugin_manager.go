package plugin

import (
	"context"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// PHP finds plugin classes by scanning the "Plugin/<Type>" directory of every enabled
// namespace for classes with a plugin attribute (AttributeClassDiscovery). Go has no class
// scanning: a package that holds plugin classes registers each attribute here, under the
// plugin type's subdirectory and the PHP namespace the class lives in, usually from an
// init function. A plugin manager is then given the namespaces to look in, as in PHP.

type registeredDefinition struct {
	namespace  string
	definition *phparray.Array
}

var (
	registryMu sync.RWMutex
	registry   = map[string][]registeredDefinition{}
)

// RegisterDefinition records the plugin attribute of a class in namespace (the namespace
// root, such as `Drupal\Core\TypedData` or `Drupal\node`) for plugins in subdir (such as
// "Plugin/DataType"). The definition must hold the plugin "id".
func RegisterDefinition(subdir, namespace string, definition *phparray.Array) {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry[subdir] = append(registry[subdir], registeredDefinition{namespace: strings.Trim(namespace, `\`), definition: definition})
}

// ProviderFromNamespace is DefaultPluginManager::extractProviderFromDefinition() for a
// namespace: "core" for Drupal\Core and Drupal\Component, else the module name.
func ProviderFromNamespace(namespace string) string {
	parts := strings.Split(strings.Trim(namespace, `\`), `\`)
	if len(parts) < 2 {
		return ""
	}
	if parts[1] == "Core" || parts[1] == "Component" {
		return "core"
	}
	return parts[1]
}

// AttributeClassDiscovery is AttributeClassDiscovery over the registry: the definitions of
// the plugins registered for Subdir in Namespaces, in namespace order and then in
// registration order (PHP's order is the file system's). Each definition is a copy with
// "provider" set from its namespace when it has none; a later definition with the same ID
// replaces an earlier one, as in PHP.
type AttributeClassDiscovery struct {
	discovery.Trait
	Subdir     string
	Namespaces []string
}

// NewAttributeClassDiscovery is `new AttributeClassDiscovery($subdir, $namespaces)`.
func NewAttributeClassDiscovery(subdir string, namespaces []string) *AttributeClassDiscovery {
	d := &AttributeClassDiscovery{Subdir: subdir, Namespaces: namespaces}
	d.Defs = d.find
	return d
}

func (d *AttributeClassDiscovery) find() *phparray.Array {
	registryMu.RLock()
	entries := append([]registeredDefinition(nil), registry[d.Subdir]...)
	registryMu.RUnlock()
	out := phparray.New()
	for _, ns := range d.Namespaces {
		ns = strings.Trim(ns, `\`)
		for _, e := range entries {
			if e.namespace != ns {
				continue
			}
			def := e.definition.Copy()
			if def.Value("provider") == nil {
				def.Set("provider", ProviderFromNamespace(ns))
			}
			out.Set(phparray.ScalarString(def.Value("id")), def)
		}
	}
	return out
}

// Alterer is ModuleHandlerInterface::alter(), as *extension.ModuleHandler implements it.
type Alterer interface {
	Alter(ctx context.Context, kind string, data, context1, context2 any) error
}

// DefaultPluginManager is the part of Drupal\Core\Plugin\DefaultPluginManager the typed
// data and validation constraint managers use: definitions from a discovery, merged into
// Defaults, processed, altered by hook_ALTER_HOOK_alter() and kept in memory until
// ClearCachedDefinitions(). Definitions are arrays.
//
// adapt: PHP also caches the definitions in a cache backend; a Gopal process keeps them in
// memory for its lifetime, so only the in-memory cache exists. The interface methods take
// no context, so the alter hook runs with context.Background().
type DefaultPluginManager struct {
	Discovery         discovery.Interface
	ModuleHandler     Alterer
	AlterHook         string
	Defaults          *phparray.Array
	ProcessDefinition func(definition *phparray.Array, pluginID string) error

	mu          sync.Mutex
	definitions *phparray.Array
	buildErr    error
}

// Definitions is getDefinitions().
func (m *DefaultPluginManager) Definitions() *phparray.Array {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.definitions == nil {
		m.definitions, m.buildErr = m.findDefinitions()
	}
	return m.definitions
}

// BuildError is the error the last discovery, processing or alter step returned (PHP
// throws it from getDefinitions()).
func (m *DefaultPluginManager) BuildError() error {
	m.Definitions()
	return m.buildErr
}

func (m *DefaultPluginManager) findDefinitions() (*phparray.Array, error) {
	out := phparray.New()
	if m.Discovery == nil {
		return out, nil
	}
	for id, d := range m.Discovery.Definitions().All() {
		def, ok := d.(*phparray.Array)
		if !ok {
			out.Set(id, d)
			continue
		}
		if m.Defaults != nil {
			def = utility.MergeDeep(m.Defaults.Copy(), def)
		}
		if m.ProcessDefinition != nil {
			if err := m.ProcessDefinition(def, phparray.ScalarString(id)); err != nil {
				return out, err
			}
		}
		out.Set(id, def)
	}
	if m.ModuleHandler != nil && m.AlterHook != "" {
		if err := m.ModuleHandler.Alter(context.Background(), m.AlterHook, out, nil, nil); err != nil {
			return out, err
		}
	}
	return out, nil
}

// Definition is getDefinition().
func (m *DefaultPluginManager) Definition(pluginID string, exceptionOnInvalid bool) (any, error) {
	return discovery.DoGetDefinition(m.Definitions(), pluginID, exceptionOnInvalid)
}

// HasDefinition is hasDefinition().
func (m *DefaultPluginManager) HasDefinition(pluginID string) bool {
	d, _ := m.Definition(pluginID, false)
	return phparray.ToBool(d)
}

// ClearCachedDefinitions is clearCachedDefinitions().
func (m *DefaultPluginManager) ClearCachedDefinitions() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.definitions = nil
	m.buildErr = nil
}

// SetDefinition adds a definition after discovery, as StaticDiscoveryDecorator's
// registerDefinitions callback does.
func (m *DefaultPluginManager) SetDefinition(pluginID string, definition any) {
	defs := m.Definitions()
	m.mu.Lock()
	defer m.mu.Unlock()
	defs.Set(pluginID, definition)
}
