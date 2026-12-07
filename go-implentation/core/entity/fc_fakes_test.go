package entity_test

// Fakes shared by the EntityTypeManager, EntityTypeRepository, EntityTypeBundleInfo and
// access tests: the PHPUnit and Prophecy mocks of their PHP counterparts.

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/hook"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
)

// fcEntityType is a prophesized EntityTypeInterface: a real EntityType whose configured
// methods are overridden. Methods left unconfigured return what an empty entity type
// returns (Prophecy's defaults for the return types).
type fcEntityType struct {
	*entity.EntityType
	id        string
	idCalls   int
	label     any
	class     *string
	decorated []string
	bundleET  string

	// Configured handler methods; unconfigured ones return Prophecy's NULL defaults
	// (configureHandlers switches this on).
	mockHandlers   bool
	hasHandler     map[string]bool
	handlerClass   map[string]string
	formClass      map[string]string
	handlerClasses *phparray.Array
	routeProviders *phparray.Array
	links          *phparray.Array
}

func newFcEntityType(id string) *fcEntityType {
	base, _ := entity.NewEntityType(phparray.Of("id", id))
	f := &fcEntityType{EntityType: base, id: id}
	base.SetThis(f)
	return f
}

func (f *fcEntityType) ID() string {
	f.idCalls++
	return f.id
}

func (f *fcEntityType) Label() any {
	if f.label != nil {
		return f.label
	}
	return f.EntityType.Label()
}

func (f *fcEntityType) Class() string {
	if f.class != nil {
		return *f.class
	}
	return f.EntityType.Class()
}

func (f *fcEntityType) DecoratedClasses() []string {
	if f.decorated != nil {
		return f.decorated
	}
	return []string{}
}

func (f *fcEntityType) BundleEntityType() string { return f.bundleET }

// configureHandlers makes the handler methods return only what a test configures.
func (f *fcEntityType) configureHandlers() *fcEntityType {
	f.mockHandlers = true
	f.hasHandler = map[string]bool{}
	f.handlerClass = map[string]string{}
	f.formClass = map[string]string{}
	return f
}

func (f *fcEntityType) HasHandlerClass(typ, nested string) bool {
	if f.mockHandlers {
		return f.hasHandler[typ]
	}
	return f.EntityType.HasHandlerClass(typ, nested)
}

func (f *fcEntityType) HandlerClass(typ, nested string) string {
	if f.mockHandlers {
		return f.handlerClass[typ]
	}
	return f.EntityType.HandlerClass(typ, nested)
}

func (f *fcEntityType) FormClass(op string) string {
	if f.mockHandlers {
		return f.formClass[op]
	}
	return f.EntityType.FormClass(op)
}

func (f *fcEntityType) HandlerClasses() *phparray.Array {
	if f.handlerClasses != nil {
		return f.handlerClasses
	}
	if f.mockHandlers {
		return phparray.New()
	}
	return f.EntityType.HandlerClasses()
}

func (f *fcEntityType) RouteProviderClasses() *phparray.Array {
	if f.routeProviders != nil {
		return f.routeProviders
	}
	if f.mockHandlers {
		return phparray.New()
	}
	return f.EntityType.RouteProviderClasses()
}

func (f *fcEntityType) LinkTemplates() *phparray.Array {
	if f.links != nil {
		return f.links
	}
	return phparray.New()
}

// SetClass is mocked to return the entity type unchanged.
func (f *fcEntityType) SetClass(string) entity.EntityTypeInterface { return f }

// fcManager is a mocked EntityTypeManagerInterface over a list of definitions.
type fcManager struct {
	defs     []entity.EntityTypeInterface
	storages map[string]entity.StorageInterface
	handlers map[string]map[string]any
	defCalls int
}

func (m *fcManager) Definition(id string, exceptionOnInvalid bool) (entity.EntityTypeInterface, error) {
	m.defCalls++
	for _, d := range m.defs {
		if d.ID() == id {
			return d, nil
		}
	}
	if !exceptionOnInvalid {
		return nil, nil
	}
	return nil, &discovery.PluginNotFoundError{PluginID: id, Message: `Plugin ID '` + id + `' was not found.`}
}

func (m *fcManager) Definitions() []entity.EntityTypeInterface { return m.defs }

func (m *fcManager) HasDefinition(id string) bool {
	d, _ := m.Definition(id, false)
	return d != nil
}

func (m *fcManager) ClearCachedDefinitions() {}

func (m *fcManager) Storage(id string) (entity.StorageInterface, error) {
	if s, ok := m.storages[id]; ok {
		return s, nil
	}
	return nil, entity.Errorf(entity.ErrInvalidPluginDefinition, "no storage for %s", id)
}

func (m *fcManager) AccessControlHandler(id string) (entity.AccessControlHandlerInterface, error) {
	h, err := m.Handler(id, "access")
	if err != nil {
		return nil, err
	}
	a, _ := h.(entity.AccessControlHandlerInterface)
	return a, nil
}

func (m *fcManager) Handler(id, typ string) (any, error) {
	if h, ok := m.handlers[id][typ]; ok {
		return h, nil
	}
	return nil, entity.Errorf(entity.ErrInvalidPluginDefinition, "no %s handler for %s", typ, id)
}

func (m *fcManager) HasHandler(id, typ string) bool {
	_, ok := m.handlers[id][typ]
	return ok
}

func (m *fcManager) CreateHandlerInstance(string, entity.EntityTypeInterface) (any, error) {
	return nil, entity.Errorf(entity.ErrNotImplemented, "fake manager")
}

// fcBundleInfo is a mocked EntityTypeBundleInfoInterface.
type fcBundleInfo struct {
	all *phparray.Array
}

func (b *fcBundleInfo) AllBundleInfo(context.Context) (*phparray.Array, error) {
	if b.all == nil {
		return phparray.New(), nil
	}
	return b.all, nil
}

func (b *fcBundleInfo) BundleInfo(ctx context.Context, id string) (*phparray.Array, error) {
	all, _ := b.AllBundleInfo(ctx)
	if v, ok := all.Value(id).(*phparray.Array); ok {
		return v, nil
	}
	return phparray.New(), nil
}

func (b *fcBundleInfo) ClearCachedBundles() {}

func strp(s string) *string { return &s }

// fcModuleHandler is a mocked ModuleHandlerInterface: invokeAll() results by hook, recorded
// invokeAll() and alter() calls, and alter listeners.
type fcModuleHandler struct {
	results  map[string]*phparray.Array
	modules  map[string]bool
	invoked  []string
	altered  []string
	alterFns map[string]func(data, c1, c2 any)
}

func (m *fcModuleHandler) ModuleExists(module string) bool { return m.modules[module] }

func (m *fcModuleHandler) InvokeAll(_ context.Context, hookName string, _ ...any) (*phparray.Array, error) {
	m.invoked = append(m.invoked, hookName)
	if r, ok := m.results[hookName]; ok {
		return r.Copy(), nil
	}
	return phparray.New(), nil
}

func (m *fcModuleHandler) InvokeAllWith(_ context.Context, hookName string, _ func(l hook.Listener, module string) error) error {
	m.invoked = append(m.invoked, hookName)
	return nil
}

func (m *fcModuleHandler) Alter(_ context.Context, kind string, data, c1, c2 any) error {
	m.altered = append(m.altered, kind)
	if f := m.alterFns[kind]; f != nil {
		f(data, c1, c2)
	}
	return nil
}

func (m *fcModuleHandler) count(list []string, name string) int {
	n := 0
	for _, s := range list {
		if s == name {
			n++
		}
	}
	return n
}

// fcCache is a mocked cache backend: get() answers from items, set() calls are recorded,
// and onSet runs after a set() (Prophecy's will()).
type fcCache struct {
	items map[string]*cache.Item
	gets  []string
	sets  []fcCacheSet
	onSet func(cid string)
}

type fcCacheSet struct {
	cid    string
	data   any
	expire int64
	tags   []string
}

func (c *fcCache) Get(_ context.Context, cid string, _ bool) (*cache.Item, error) {
	c.gets = append(c.gets, cid)
	return c.items[cid], nil
}

func (c *fcCache) Set(_ context.Context, cid string, data any, expire int64, tags []string) error {
	c.sets = append(c.sets, fcCacheSet{cid, data, expire, tags})
	if c.onSet != nil {
		c.onSet(cid)
	}
	return nil
}

// fcInvalidator records invalidateTags() calls.
type fcInvalidator struct{ calls [][]string }

func (i *fcInvalidator) InvalidateTags(_ context.Context, tags []string) error {
	i.calls = append(i.calls, tags)
	return nil
}

// fcLanguageManager is a mocked LanguageManagerInterface.
type fcLanguageManager struct{ current *language.Language }

func (l *fcLanguageManager) Language(string) *language.Language        { return nil }
func (l *fcLanguageManager) CurrentLanguage(string) *language.Language { return l.current }
func (l *fcLanguageManager) DefaultLanguage() *language.Language       { return l.current }
func (l *fcLanguageManager) IsMultilingual() bool                      { return false }

// fcClearer counts clearCachedDefinitions() calls.
type fcClearer struct{ cleared int }

func (c *fcClearer) ClearCachedDefinitions() { c.cleared++ }

// fcDiscovery is a mocked DiscoveryInterface over definitions keyed by ID.
type fcDiscovery struct{ defs *phparray.Array }

func (d *fcDiscovery) Definition(id string, exceptionOnInvalid bool) (any, error) {
	return discovery.DoGetDefinition(d.defs, id, exceptionOnInvalid)
}

func (d *fcDiscovery) Definitions() *phparray.Array { return d.defs }

func (d *fcDiscovery) HasDefinition(id string) bool { return d.defs.Value(id) != nil }
