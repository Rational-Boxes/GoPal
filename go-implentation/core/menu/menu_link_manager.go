package menu

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// MenuLinkManagerInterface is Drupal\Core\Menu\MenuLinkManagerInterface (with the plugin
// manager methods menu code uses).
type MenuLinkManagerInterface interface {
	GetDefinitions(ctx context.Context) (*phparray.Array, error)
	Rebuild(ctx context.Context) error
	// GetDefinition is getDefinition($plugin_id, $exception_on_invalid): nil when the link
	// does not exist and exceptionOnInvalid is false.
	GetDefinition(ctx context.Context, pluginID string, exceptionOnInvalid bool) (*phparray.Array, error)
	HasDefinition(ctx context.Context, pluginID string) (bool, error)
	CreateInstance(ctx context.Context, pluginID string, configuration *phparray.Array) (MenuLink, error)
	DeleteLinksInMenu(ctx context.Context, menuName string) error
	RemoveDefinition(ctx context.Context, id string, persist bool) error
	MenuNameInUse(ctx context.Context, menuName string) (bool, error)
	CountMenuLinks(ctx context.Context, menuName string) (int64, error)
	// GetParentIds is getParentIds(): nil (PHP's NULL) for an unknown link.
	GetParentIds(ctx context.Context, id string) (*phparray.Array, error)
	GetChildIds(ctx context.Context, id string) (*phparray.Array, error)
	// LoadLinksByRoute is loadLinksByRoute(): the instances by plugin ID.
	LoadLinksByRoute(ctx context.Context, routeName string, routeParameters *phparray.Array, menuName string) (*phparray.Array, error)
	AddDefinition(ctx context.Context, id string, definition *phparray.Array) (MenuLink, error)
	UpdateDefinition(ctx context.Context, id string, newDefinitionValues *phparray.Array, persist bool) (MenuLink, error)
	ResetLink(ctx context.Context, id string) (MenuLink, error)
	ResetDefinitions()
}

// Module is an enabled module whose MODULE.links.menu.yml is discovered: its name and its
// directory under the discovery root.
type Module struct {
	Name, Path string
}

// LinkFactory makes a menu link plugin instance of a class ($class::create()).
type LinkFactory func(m *MenuLinkManager, configuration *phparray.Array, pluginID string, definition *phparray.Array) (MenuLink, error)

// MenuLinkManager is Drupal\Core\Menu\MenuLinkManager: static menu links from the enabled
// modules' *.links.menu.yml files (YamlDiscovery with translatable titles and descriptions),
// stored in the menu tree.
//
// Derivers (ContainerDerivativeDiscoveryDecorator) are not ported: definitions with a deriver
// are left out. The plugin classes are Classes' factories (ContainerFactory); MenuLinkDefault
// is always there.
type MenuLinkManager struct {
	TreeStorage MenuTreeStorageInterface
	Overrides   StaticMenuLinkOverridesInterface
	// Root is the directory the module paths are relative to (the Drupal root); Modules the
	// enabled modules in module order (ModuleHandler::getModuleDirectories()).
	Root    fs.FS
	Modules []Module
	// DiscoveredAlter are the hook_menu_links_discovered_alter() implementations.
	DiscoveredAlter []func(ctx context.Context, definitions *phparray.Array) error
	// Classes are the plugin classes by name.
	Classes map[string]LinkFactory
}

var _ MenuLinkManagerInterface = (*MenuLinkManager)(nil)

// NewMenuLinkManager is `new MenuLinkManager($tree_storage, $overrides, $module_handler)`.
func NewMenuLinkManager(treeStorage MenuTreeStorageInterface, overrides StaticMenuLinkOverridesInterface, root fs.FS, modules []Module) *MenuLinkManager {
	return &MenuLinkManager{TreeStorage: treeStorage, Overrides: overrides, Root: root, Modules: modules, Classes: map[string]LinkFactory{
		`Drupal\Core\Menu\MenuLinkDefault`: func(m *MenuLinkManager, configuration *phparray.Array, pluginID string, definition *phparray.Array) (MenuLink, error) {
			return NewMenuLinkDefault(configuration, pluginID, definition, m.Overrides), nil
		},
	}}
}

// processDefinition is processDefinition(): the defaults merged in, parent a string.
func processDefinition(definition *phparray.Array, pluginID string) *phparray.Array {
	definition = utility.MergeDeep(DefinitionDefaults(), definition)
	// Typecast so NULL, no parent, will be an empty string since the parent ID should be a
	// string.
	definition.Set("parent", stringValue(definition.Value("parent")))
	definition.Set("id", pluginID)
	return definition
}

// discover is YamlDiscovery::getDefinitions() with addTranslatableProperty('title',
// 'title_context') and ('description', 'description_context').
func (m *MenuLinkManager) discover() (*phparray.Array, error) {
	definitions := phparray.New()
	for _, module := range m.Modules {
		data, err := fs.ReadFile(m.Root, module.Path+"/"+module.Name+".links.menu.yml")
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		decoded, err := serialization.YAMLDecode(string(data))
		if err != nil {
			return nil, fmt.Errorf("menu: %s.links.menu.yml: %w", module.Name, err)
		}
		list, _ := decoded.(*phparray.Array)
		for id, v := range list.All() {
			definition, ok := v.(*phparray.Array)
			if !ok {
				definition = phparray.New()
			}
			definition = definition.Copy()
			for _, prop := range [][2]string{{"title", "title_context"}, {"description", "description_context"}} {
				value, ok := definition.Get(prop[0])
				if !ok || value == nil {
					continue
				}
				options := stringtranslation.Options{}
				// Move the t() context from the definition to the translation wrapper.
				if c, ok := definition.Get(prop[1]); ok && c != nil {
					options["context"] = c
					definition.Delete(prop[1])
				}
				definition.Set(prop[0], stringtranslation.NewTranslatableMarkup(stringValue(value), nil, options, nil))
			}
			// Add ID and provider.
			definition = union(definition, phparray.Of("provider", module.Name, "id", id))
			// ContainerDerivativeDiscoveryDecorator: derivers are not ported.
			if definition.Has("deriver") {
				continue
			}
			definitions.Set(id, definition)
		}
	}
	return definitions, nil
}

// GetDefinitions is getDefinitions(): the discovered definitions, altered and processed.
func (m *MenuLinkManager) GetDefinitions(ctx context.Context) (*phparray.Array, error) {
	definitions, err := m.discover()
	if err != nil {
		return nil, err
	}
	for _, alter := range m.DiscoveredAlter {
		if err := alter(ctx, definitions); err != nil {
			return nil, err
		}
	}
	out := phparray.New()
	enabled := map[string]bool{}
	for _, module := range m.Modules {
		enabled[module.Name] = true
	}
	for k, v := range definitions.All() {
		id := phparray.ScalarString(k)
		definition := arrayValue(v).Copy()
		definition.Set("id", id)
		definition = processDefinition(definition, id)
		// If this plugin was provided by a module that does not exist, remove the plugin
		// definition.
		if provider := stringValue(definition.Value("provider")); provider != "" && !enabled[provider] {
			continue
		}
		out.Set(k, definition)
	}
	return out, nil
}

// Rebuild is rebuild(): the definitions with their static overrides, saved in the tree.
func (m *MenuLinkManager) Rebuild(ctx context.Context) error {
	definitions, err := m.GetDefinitions(ctx)
	if err != nil {
		return err
	}
	// Apply overrides from config.
	if m.Overrides != nil {
		overrides, err := m.Overrides.LoadMultipleOverrides(ctx, keysOf(definitions))
		if err != nil {
			return err
		}
		for k, changes := range overrides.All() {
			if d, ok := definitions.Value(k).(*phparray.Array); ok && d.Len() > 0 {
				definitions.Set(k, union(arrayValue(changes), d))
			}
		}
	}
	return m.TreeStorage.Rebuild(ctx, definitions)
}

// GetDefinition is getDefinition().
func (m *MenuLinkManager) GetDefinition(ctx context.Context, pluginID string, exceptionOnInvalid bool) (*phparray.Array, error) {
	definition, err := m.TreeStorage.Load(ctx, pluginID)
	if err != nil {
		return nil, err
	}
	if (definition == nil || definition.Len() == 0) && exceptionOnInvalid {
		return nil, fmt.Errorf("%w: Plugin ID '%s' was not found.", ErrPluginNotFound, pluginID)
	}
	return definition, nil
}

// HasDefinition is hasDefinition().
func (m *MenuLinkManager) HasDefinition(ctx context.Context, pluginID string) (bool, error) {
	d, err := m.GetDefinition(ctx, pluginID, false)
	return d != nil && d.Len() > 0, err
}

// CreateInstance is createInstance(): ContainerFactory with the definition's class.
func (m *MenuLinkManager) CreateInstance(ctx context.Context, pluginID string, configuration *phparray.Array) (MenuLink, error) {
	definition, err := m.GetDefinition(ctx, pluginID, true)
	if err != nil {
		return nil, err
	}
	class := stringValue(definition.Value("class"))
	if class == "" {
		return nil, fmt.Errorf("%w: The plugin (%s) did not specify an instance class.", ErrPlugin, pluginID)
	}
	factory, ok := m.Classes[class]
	if !ok {
		return nil, fmt.Errorf("%w: Plugin (%s) instance class \"%s\" does not exist.", ErrPlugin, pluginID, class)
	}
	if configuration == nil {
		configuration = phparray.New()
	}
	return factory(m, configuration, pluginID, definition)
}

// DeleteLinksInMenu is deleteLinksInMenu(): the deletable links are deleted, the resettable
// ones reset.
func (m *MenuLinkManager) DeleteLinksInMenu(ctx context.Context, menuName string) error {
	links, err := m.TreeStorage.LoadByProperties(ctx, phparray.Of("menu_name", menuName))
	if err != nil {
		return err
	}
	for _, k := range links.Keys() {
		instance, err := m.CreateInstance(ctx, phparray.ScalarString(k), nil)
		if err != nil {
			return err
		}
		if instance.IsDeletable() {
			if err := m.deleteInstance(ctx, instance, true); err != nil {
				return err
			}
		} else if instance.IsResettable() {
			if _, err := m.resetInstance(ctx, instance); err != nil {
				return err
			}
		}
	}
	return nil
}

// deleteInstance is deleteInstance().
func (m *MenuLinkManager) deleteInstance(ctx context.Context, instance MenuLink, persist bool) error {
	id := instance.PluginID()
	if !instance.IsDeletable() {
		return fmt.Errorf("%w: Menu link plugin with ID '%s' does not support deletion", ErrPlugin, id)
	}
	if persist {
		if err := instance.DeleteLink(ctx); err != nil {
			return err
		}
	}
	return m.TreeStorage.Delete(ctx, id)
}

// RemoveDefinition is removeDefinition().
func (m *MenuLinkManager) RemoveDefinition(ctx context.Context, id string, persist bool) error {
	definition, err := m.TreeStorage.Load(ctx, id)
	if err != nil {
		return err
	}
	// It's possible the definition has already been deleted, or doesn't exist.
	if definition == nil || definition.Len() == 0 {
		return nil
	}
	instance, err := m.CreateInstance(ctx, id, nil)
	if err != nil {
		return err
	}
	return m.deleteInstance(ctx, instance, persist)
}

// MenuNameInUse is menuNameInUse(). Drupal's method has no return statement, so it always
// returns NULL; Gopal returns the storage's answer.
func (m *MenuLinkManager) MenuNameInUse(ctx context.Context, menuName string) (bool, error) {
	return m.TreeStorage.MenuNameInUse(ctx, menuName)
}

// CountMenuLinks is countMenuLinks().
func (m *MenuLinkManager) CountMenuLinks(ctx context.Context, menuName string) (int64, error) {
	return m.TreeStorage.CountMenuLinks(ctx, menuName)
}

// GetParentIds is getParentIds().
func (m *MenuLinkManager) GetParentIds(ctx context.Context, id string) (*phparray.Array, error) {
	if d, err := m.GetDefinition(ctx, id, false); err != nil || d == nil || d.Len() == 0 {
		return nil, err
	}
	return m.TreeStorage.GetRootPathIds(ctx, id)
}

// GetChildIds is getChildIds().
func (m *MenuLinkManager) GetChildIds(ctx context.Context, id string) (*phparray.Array, error) {
	if d, err := m.GetDefinition(ctx, id, false); err != nil || d == nil || d.Len() == 0 {
		return nil, err
	}
	return m.TreeStorage.GetAllChildIds(ctx, id)
}

// LoadLinksByRoute is loadLinksByRoute().
func (m *MenuLinkManager) LoadLinksByRoute(ctx context.Context, routeName string, routeParameters *phparray.Array, menuName string) (*phparray.Array, error) {
	instances := phparray.New()
	loaded, err := m.TreeStorage.LoadByRoute(ctx, routeName, routeParameters, menuName)
	if err != nil {
		return nil, err
	}
	for _, k := range loaded.Keys() {
		instance, err := m.CreateInstance(ctx, phparray.ScalarString(k), nil)
		if err != nil {
			return nil, err
		}
		instances.Set(k, instance)
	}
	return instances, nil
}

// AddDefinition is addDefinition().
func (m *MenuLinkManager) AddDefinition(ctx context.Context, id string, definition *phparray.Array) (MenuLink, error) {
	existing, err := m.TreeStorage.Load(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing != nil && existing.Len() > 0 {
		return nil, fmt.Errorf("%w: The menu link ID %s already exists as a plugin definition", ErrPlugin, id)
	}
	if id == "" {
		return nil, fmt.Errorf("%w: The menu link ID cannot be empty", ErrPlugin)
	}
	// Add defaults, so there is no requirement to specify everything.
	definition = processDefinition(definition, id)
	// Store the new link in the tree.
	if _, err := m.TreeStorage.Save(ctx, definition); err != nil {
		return nil, err
	}
	return m.CreateInstance(ctx, id, nil)
}

// UpdateDefinition is updateDefinition().
func (m *MenuLinkManager) UpdateDefinition(ctx context.Context, id string, newDefinitionValues *phparray.Array, persist bool) (MenuLink, error) {
	instance, err := m.CreateInstance(ctx, id, nil)
	if err != nil {
		return nil, err
	}
	values := newDefinitionValues.Copy()
	values.Set("id", id)
	changed, err := instance.UpdateLink(ctx, values, persist)
	if err != nil {
		return nil, err
	}
	if _, err := m.TreeStorage.Save(ctx, changed); err != nil {
		return nil, err
	}
	return instance, nil
}

// ResetLink is resetLink().
func (m *MenuLinkManager) ResetLink(ctx context.Context, id string) (MenuLink, error) {
	instance, err := m.CreateInstance(ctx, id, nil)
	if err != nil {
		return nil, err
	}
	return m.resetInstance(ctx, instance)
}

// resetInstance is resetInstance(): the definition from disk, without its override.
func (m *MenuLinkManager) resetInstance(ctx context.Context, instance MenuLink) (MenuLink, error) {
	id := instance.PluginID()
	if !instance.IsResettable() {
		return nil, fmt.Errorf("%w: Menu link %s is not resettable", ErrPlugin, id)
	}
	// Get the original data from disk, reset the override and re-save the menu tree for
	// this link.
	definitions, err := m.GetDefinitions(ctx)
	if err != nil {
		return nil, err
	}
	if m.Overrides != nil {
		if _, err := m.Overrides.DeleteOverride(ctx, id); err != nil {
			return nil, err
		}
	}
	if _, err := m.TreeStorage.Save(ctx, arrayValue(definitions.Value(id))); err != nil {
		return nil, err
	}
	return m.CreateInstance(ctx, id, nil)
}

// ResetDefinitions is resetDefinitions().
func (m *MenuLinkManager) ResetDefinitions() { m.TreeStorage.ResetDefinitions() }
