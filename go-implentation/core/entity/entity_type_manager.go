package entity

import (
	"context"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/exception"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/hook"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// EntityTypeManagerModuleHandler is the module handler the entity type manager needs:
// hook_entity_type_build() (invokeAllWith) and hook_entity_type_alter()
// (*extension.ModuleHandler implements it).
type EntityTypeManagerModuleHandler interface {
	ModuleHandler
	Alterer
	HookInvoker
}

// ClassResolver is ClassResolverInterface::getInstanceFromDefinition() for the form classes
// the manager instantiates.
type ClassResolver interface {
	InstanceFromDefinition(class string) (any, error)
}

// RegistryClassResolver resolves classes through the class registry: a registered Handler
// factory is called with the services and no entity type (a ContainerInjectionInterface
// class's create($container), or `new $class()`).
type RegistryClassResolver struct {
	Services *Services
}

// InstanceFromDefinition is getInstanceFromDefinition().
func (r RegistryClassResolver) InstanceFromDefinition(class string) (any, error) {
	f := handlerFactory(class)
	if f == nil {
		return nil, Errorf(ErrInvalidArgument, `Class "%s" does not exist.`, class)
	}
	return f(r.Services, nil)
}

// LastInstalledSchemaRepository is the part of EntityLastInstalledSchemaRepositoryInterface
// the manager uses.
type LastInstalledSchemaRepository interface {
	LastInstalledDefinition(ctx context.Context, entityTypeID string) (EntityTypeInterface, error)
}

// EntityFormObject is the part of EntityFormInterface the manager calls on a form object.
type EntityFormObject interface {
	SetStringTranslation(t stringtranslation.Translation)
	SetModuleHandler(m ModuleHandler)
	SetEntityTypeManager(m EntityTypeManagerInterface)
	SetOperation(operation string)
}

// MemoryCacheResetter is MemoryCacheInterface::reset() (the entity.memory_cache service).
type MemoryCacheResetter interface{ Reset() }

// EntityTypeManager is Drupal\Core\Entity\EntityTypeManager, with the DefaultPluginManager
// behaviour it relies on: definitions come from a discovery, are processed, built by
// hook_entity_type_build(), altered by hook_entity_type_alter(), and cached in memory and in
// a cache backend ("entity_type", tag "entity_types").
//
// Gopal's entity types are Go values registered by modules, so the discovery is any
// discovery.Interface whose definitions are EntityTypeInterface values (PHP uses attribute
// and annotation discovery). The definitions are built on first use. The interface methods
// take no context (as in PHP), so that build, and the cache invalidation of
// ClearCachedDefinitions(), run with context.Background(); call BuildDefinitions(ctx) first
// to build them with a request context.
type EntityTypeManager struct {
	discovery         discovery.Interface
	moduleHandler     EntityTypeManagerModuleHandler
	cacheBackend      CacheBackend
	cacheTagsInv      cache.TagsInvalidator
	cacheKey          string
	cacheTags         []string
	alterHook         string
	useCaches         bool
	stringTranslation stringtranslation.Translation
	classResolver     ClassResolver
	lastInstalled     LastInstalledSchemaRepository
	services          *Services

	definitions *phparray.Array // nil until built: ID => EntityTypeInterface
	buildErr    error
	handlers    map[string]map[string]any
	routeProv   map[string]*phparray.Array
}

var _ EntityTypeManagerInterface = (*EntityTypeManager)(nil)

// EntityTypeManagerDeps are the constructor arguments of EntityTypeManager. Services is the
// container handlers are created from (createInstance($container, …)); the manager sets
// itself as its EntityTypeManager when that is nil. CacheTagsInvalidator is what PHP's
// Cache::invalidateTags() reads from the container.
type EntityTypeManagerDeps struct {
	Discovery            discovery.Interface
	ModuleHandler        EntityTypeManagerModuleHandler
	Cache                CacheBackend
	CacheTagsInvalidator cache.TagsInvalidator
	StringTranslation    stringtranslation.Translation
	ClassResolver        ClassResolver
	LastInstalled        LastInstalledSchemaRepository
	Services             *Services
}

// NewEntityTypeManager is `new EntityTypeManager(...)`.
func NewEntityTypeManager(d EntityTypeManagerDeps) *EntityTypeManager {
	m := &EntityTypeManager{
		discovery: d.Discovery, moduleHandler: d.ModuleHandler, cacheBackend: d.Cache,
		cacheTagsInv: d.CacheTagsInvalidator, cacheKey: "entity_type", cacheTags: []string{"entity_types"},
		alterHook: "entity_type", useCaches: true, stringTranslation: d.StringTranslation,
		classResolver: d.ClassResolver, lastInstalled: d.LastInstalled, services: d.Services,
		handlers: map[string]map[string]any{}, routeProv: map[string]*phparray.Array{},
	}
	if m.services == nil {
		m.services = &Services{}
	}
	if m.services.EntityTypeManager == nil {
		m.services.EntityTypeManager = m
	}
	if m.classResolver == nil {
		m.classResolver = RegistryClassResolver{Services: m.services}
	}
	return m
}

// SetDiscovery replaces the discovery (TestEntityTypeManager::setDiscovery()).
func (m *EntityTypeManager) SetDiscovery(d discovery.Interface) { m.discovery = d }

// ProcessDefinition is processDefinition(): the class loses its leading backslash, and
// link templates must start with a slash.
func (m *EntityTypeManager) ProcessDefinition(definition EntityTypeInterface, pluginID string) error {
	definition.SetClass(strings.TrimLeft(definition.Class(), `\`))
	for k, v := range definition.LinkTemplates().All() {
		tpl := ToString(v)
		if !strings.HasPrefix(tpl, "/") {
			return Errorf(ErrInvalidLinkTemplate, "Link template '%s' for entity type '%s' must start with a leading slash, the current link template is '%s'", phparray.ScalarString(k), pluginID, tpl)
		}
	}
	definition.SetServices(m.services)
	return nil
}

// findDefinitions is findDefinitions().
func (m *EntityTypeManager) findDefinitions(ctx context.Context) (*phparray.Array, error) {
	found := phparray.New()
	if m.discovery != nil {
		if d := m.discovery.Definitions(); d != nil {
			found = d
		}
	}
	definitions := phparray.New()
	bundleClassBundleInfo := phparray.New()
	for k, v := range found.All() {
		id := phparray.ScalarString(k)
		def, ok := v.(EntityTypeInterface)
		if !ok {
			continue
		}
		if strings.Contains(id, plugin.DerivativeSeparator) {
			bundleInfo, isArr := def.Get("entity_type_bundle_info").(*phparray.Array)
			if def.Get("entity_type_bundle_info") != nil {
				if err := m.ProcessDefinition(def, id); err != nil {
					return nil, err
				}
				parts := strings.SplitN(id, plugin.DerivativeSeparator, 2)
				var translatable any
				if isArr {
					if b, ok := bundleInfo.Value(parts[1]).(*phparray.Array); ok {
						translatable = b.Value("translatable")
					}
				}
				byType, ok := bundleClassBundleInfo.Value(parts[0]).(*phparray.Array)
				if !ok {
					byType = phparray.New()
					bundleClassBundleInfo.Set(parts[0], byType)
				}
				byType.Set(parts[1], phparray.Of("class", def.Class(), "label", def.Label(), "translatable", translatable))
			}
			continue
		}
		definitions.Set(k, def)
	}
	if m.moduleHandler != nil {
		if err := m.moduleHandler.InvokeAllWith(ctx, "entity_type_build", func(l hook.Listener, _ string) error {
			_, err := l(definitions)
			return err
		}); err != nil {
			return nil, err
		}
	}
	for k, v := range definitions.All() {
		if def, ok := v.(EntityTypeInterface); ok {
			if err := m.ProcessDefinition(def, phparray.ScalarString(k)); err != nil {
				return nil, err
			}
		}
	}
	for k, v := range bundleClassBundleInfo.All() {
		def, ok := definitions.Value(k).(EntityTypeInterface)
		if !ok {
			continue
		}
		info, _ := def.Get("entity_type_bundle_info").(*phparray.Array)
		if info == nil {
			info = phparray.New()
		} else {
			info = info.Copy()
		}
		union(info, v.(*phparray.Array))
		def.Set("entity_type_bundle_info", info)
	}
	if m.moduleHandler != nil && m.alterHook != "" {
		if err := m.moduleHandler.Alter(ctx, m.alterHook, definitions, nil, nil); err != nil {
			return nil, err
		}
	}
	return definitions, nil
}

// BuildDefinitions builds (or reads from the cache) the definitions with ctx. It is what
// getDefinitions() does on first use.
func (m *EntityTypeManager) BuildDefinitions(ctx context.Context) error {
	if m.definitions != nil {
		return nil
	}
	if m.useCaches && m.cacheBackend != nil {
		it, err := m.cacheBackend.Get(ctx, m.cacheKey, false)
		if err != nil {
			return err
		}
		if it != nil {
			if d, ok := it.Data.(*phparray.Array); ok {
				m.definitions = d
				return nil
			}
		}
	}
	defs, err := m.findDefinitions(ctx)
	if err != nil {
		return err
	}
	if m.useCaches && m.cacheBackend != nil {
		if err := m.cacheBackend.Set(ctx, m.cacheKey, defs, cache.Permanent, m.cacheTags); err != nil {
			return err
		}
	}
	m.definitions = defs
	return nil
}

func (m *EntityTypeManager) defs() *phparray.Array {
	if m.definitions == nil {
		m.buildErr = m.BuildDefinitions(context.Background())
		if m.definitions == nil {
			return phparray.New()
		}
	}
	return m.definitions
}

// Definitions is getDefinitions(). A failure to build them (an invalid link template)
// leaves the list empty; Definition() returns the error.
func (m *EntityTypeManager) Definitions() []EntityTypeInterface {
	var out []EntityTypeInterface
	for _, v := range m.defs().Values() {
		if d, ok := v.(EntityTypeInterface); ok {
			out = append(out, d)
		}
	}
	return out
}

// Definition is getDefinition().
func (m *EntityTypeManager) Definition(entityTypeID string, exceptionOnInvalid bool) (EntityTypeInterface, error) {
	if strings.Contains(entityTypeID, plugin.DerivativeSeparator) {
		return nil, Errorf(ErrLogic, "Bundle entity types are not supported directly.")
	}
	defs := m.defs()
	if m.buildErr != nil {
		err := m.buildErr
		m.buildErr = nil
		return nil, err
	}
	if def, ok := defs.Value(entityTypeID).(EntityTypeInterface); ok && ClassExists(def.Class()) {
		return def, nil
	}
	if !exceptionOnInvalid {
		return nil, nil
	}
	return nil, &Error{Kind: ErrPluginNotFound, Msg: fmt.Sprintf(`The "%s" entity type does not exist.`, entityTypeID), Wrapped: exception.ErrPluginNotFound}
}

// HasDefinition is hasDefinition().
func (m *EntityTypeManager) HasDefinition(entityTypeID string) bool {
	d, _ := m.Definition(entityTypeID, false)
	return d != nil
}

// ActiveDefinition is getActiveDefinition(): the last installed definition, or the current
// one.
func (m *EntityTypeManager) ActiveDefinition(ctx context.Context, entityTypeID string) (EntityTypeInterface, error) {
	if m.lastInstalled != nil {
		d, err := m.lastInstalled.LastInstalledDefinition(ctx, entityTypeID)
		if err != nil {
			return nil, err
		}
		if d != nil {
			return d, nil
		}
	}
	return m.Definition(entityTypeID, true)
}

// ClearCachedDefinitions is clearCachedDefinitions().
func (m *EntityTypeManager) ClearCachedDefinitions() {
	if m.cacheBackend != nil && m.cacheTagsInv != nil {
		_ = m.cacheTagsInv.InvalidateTags(context.Background(), m.cacheTags)
	}
	if c, ok := m.discovery.(CachedDefinitionsClearer); ok {
		c.ClearCachedDefinitions()
	}
	m.definitions = nil
	m.handlers = map[string]map[string]any{}
	m.routeProv = map[string]*phparray.Array{}
}

// UseCaches is useCaches().
func (m *EntityTypeManager) UseCaches(useCaches bool) {
	if c, ok := m.discovery.(interface{ UseCaches(bool) }); ok {
		c.UseCaches(useCaches)
	}
	m.useCaches = useCaches
	if !useCaches {
		m.definitions = nil
		m.handlers = map[string]map[string]any{}
		m.routeProv = map[string]*phparray.Array{}
		if r, ok := m.services.Service("entity.memory_cache").(MemoryCacheResetter); ok {
			r.Reset()
		}
	}
}

// HasHandler is hasHandler().
func (m *EntityTypeManager) HasHandler(entityTypeID, handlerType string) bool {
	def, _ := m.Definition(entityTypeID, false)
	if def == nil {
		return false
	}
	return def.HasHandlerClass(handlerType, "")
}

// Storage is getStorage().
func (m *EntityTypeManager) Storage(entityTypeID string) (StorageInterface, error) {
	h, err := m.Handler(entityTypeID, "storage")
	if err != nil {
		return nil, err
	}
	s, ok := h.(StorageInterface)
	if !ok {
		return nil, Errorf(ErrInvalidPluginDefinition, `The storage handler of the "%s" entity type is not an entity storage.`, entityTypeID)
	}
	return s, nil
}

// ListBuilder is getListBuilder().
func (m *EntityTypeManager) ListBuilder(entityTypeID string) (any, error) {
	return m.Handler(entityTypeID, "list_builder")
}

// ViewBuilder is getViewBuilder().
func (m *EntityTypeManager) ViewBuilder(entityTypeID string) (any, error) {
	return m.Handler(entityTypeID, "view_builder")
}

// AccessControlHandler is getAccessControlHandler().
func (m *EntityTypeManager) AccessControlHandler(entityTypeID string) (AccessControlHandlerInterface, error) {
	h, err := m.Handler(entityTypeID, "access")
	if err != nil {
		return nil, err
	}
	a, ok := h.(AccessControlHandlerInterface)
	if !ok {
		return nil, Errorf(ErrInvalidPluginDefinition, `The access handler of the "%s" entity type is not an access control handler.`, entityTypeID)
	}
	return a, nil
}

// FormObject is getFormObject().
func (m *EntityTypeManager) FormObject(entityTypeID, operation string) (EntityFormObject, error) {
	def, err := m.Definition(entityTypeID, true)
	if err != nil {
		return nil, err
	}
	class := def.FormClass(operation)
	if class == "" {
		forms, _ := def.HandlerClasses().Value("form").(*phparray.Array)
		if forms == nil || forms.Value(operation) == nil {
			return nil, Errorf(ErrInvalidPluginDefinition, `The "%s" entity type did not specify a "%s" form class.`, entityTypeID, operation)
		}
		return nil, Errorf(ErrInvalidPluginDefinition, `The "%s" form handler of the "%s" entity type specifies a non-existent class "%s".`, operation, entityTypeID, ToString(forms.Value(operation)))
	}
	obj, err := m.classResolver.InstanceFromDefinition(class)
	if err != nil {
		return nil, err
	}
	form, ok := obj.(EntityFormObject)
	if !ok {
		return nil, Errorf(ErrInvalidPluginDefinition, `The "%s" form handler of the "%s" entity type specifies a class "%s" that does not extend "%s".`, operation, entityTypeID, class, ClassEntityFormInterface)
	}
	form.SetStringTranslation(m.stringTranslation)
	form.SetModuleHandler(m.moduleHandler)
	form.SetEntityTypeManager(m)
	form.SetOperation(operation)
	return form, nil
}

// RouteProviders is getRouteProviders(): route provider type => handler.
func (m *EntityTypeManager) RouteProviders(entityTypeID string) (*phparray.Array, error) {
	if p, ok := m.routeProv[entityTypeID]; ok {
		return p, nil
	}
	def, err := m.Definition(entityTypeID, true)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	for k, v := range def.RouteProviderClasses().All() {
		h, err := m.CreateHandlerInstance(ToString(v), def)
		if err != nil {
			return nil, err
		}
		out.Set(k, h)
	}
	if out.Len() > 0 {
		m.routeProv[entityTypeID] = out
	}
	return out, nil
}

// Handler is getHandler().
func (m *EntityTypeManager) Handler(entityTypeID, handlerType string) (any, error) {
	if h, ok := m.handlers[handlerType][entityTypeID]; ok {
		return h, nil
	}
	def, err := m.Definition(entityTypeID, true)
	if err != nil {
		return nil, err
	}
	class := def.HandlerClass(handlerType, "")
	if class == "" {
		handlers := def.HandlerClasses()
		v, ok := handlers.Get(handlerType)
		if !ok || v == nil {
			return nil, Errorf(ErrInvalidPluginDefinition, `The "%s" entity type did not specify a %s handler.`, entityTypeID, handlerType)
		}
		return nil, Errorf(ErrInvalidPluginDefinition, `The %s handler of the "%s" entity type specifies a non-existent class "%s".`, handlerType, entityTypeID, ToString(v))
	}
	h, err := m.CreateHandlerInstance(class, def)
	if err != nil {
		return nil, err
	}
	if m.handlers[handlerType] == nil {
		m.handlers[handlerType] = map[string]any{}
	}
	m.handlers[handlerType][entityTypeID] = h
	return h, nil
}

// CreateHandlerInstance is createHandlerInstance(): the class's registered Handler factory
// is both EntityHandlerInterface::createInstance($container, $definition) and
// `new $class($definition)`.
func (m *EntityTypeManager) CreateHandlerInstance(class string, definition EntityTypeInterface) (any, error) {
	f := handlerFactory(class)
	if f == nil {
		return nil, Errorf(ErrInvalidPluginDefinition, `The handler class "%s" has no Go constructor.`, class)
	}
	h, err := f(m.services, definition)
	if err != nil {
		return nil, err
	}
	if s, ok := h.(ModuleHandlerSetter); ok && m.moduleHandler != nil {
		s.SetModuleHandler(m.moduleHandler)
	}
	if s, ok := h.(StringTranslationSetter); ok {
		s.SetStringTranslation(m.stringTranslation)
	}
	return h, nil
}
