package entity_test

import (
	"context"
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/hook"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// Doubles for EntityFieldManagerTest's prophecies. Methods a prophecy does not configure
// return NULL (the zero value); interfaces embedded as nil are never called.

type efmEntityType struct {
	entity.EntityTypeInterface
	id, class, provider    string
	label                  any
	keys                   *phparray.Array
	translatable, revision bool
	fieldable              bool
}

func (e *efmEntityType) ID() string                        { return e.id }
func (e *efmEntityType) Class() string                     { return e.class }
func (e *efmEntityType) Provider() string                  { return e.provider }
func (e *efmEntityType) Label() any                        { return e.label }
func (e *efmEntityType) Keys() *phparray.Array             { return e.keys }
func (e *efmEntityType) IsTranslatable() bool              { return e.translatable }
func (e *efmEntityType) IsRevisionable() bool              { return e.revision }
func (e *efmEntityType) EntityClassImplements(string) bool { return e.fieldable }
func (e *efmEntityType) LinkTemplates() *phparray.Array    { return phparray.New() }

type efmEntityTypeManager struct {
	entity.EntityTypeManagerInterface
	defs     map[string]entity.EntityTypeInterface
	order    []string
	storages map[string]entity.StorageInterface
}

func (m *efmEntityTypeManager) Definition(id string, exceptionOnInvalid bool) (entity.EntityTypeInterface, error) {
	if d, ok := m.defs[id]; ok {
		return d, nil
	}
	if exceptionOnInvalid {
		return nil, entity.Errorf(entity.ErrPluginNotFound, "%s", id)
	}
	return nil, nil
}

func (m *efmEntityTypeManager) Definitions() []entity.EntityTypeInterface {
	out := []entity.EntityTypeInterface{}
	for _, id := range m.order {
		out = append(out, m.defs[id])
	}
	return out
}

func (m *efmEntityTypeManager) Storage(id string) (entity.StorageInterface, error) {
	if s, ok := m.storages[id]; ok {
		return s, nil
	}
	return nil, entity.Errorf(entity.ErrPluginNotFound, "%s", id)
}

type efmStorage struct {
	entity.StorageInterface
	classes map[string]string
	def     string
}

func (s *efmStorage) LoadMultiple(context.Context, []any) ([]entity.EntityInterface, error) {
	return nil, nil
}

func (s *efmStorage) EntityClass(bundle string) (string, error) {
	if c, ok := s.classes[bundle]; ok {
		return c, nil
	}
	return s.def, nil
}

type efmBundleInfo struct {
	entity.EntityTypeBundleInfoInterface
	bundles map[string]*phparray.Array
	calls   map[string]int
}

func (b *efmBundleInfo) BundleInfo(_ context.Context, id string) (*phparray.Array, error) {
	b.calls[id]++
	return b.bundles[id], nil
}

type efmAlter struct {
	kind string
	data *phparray.Array
	ctx1 any
	ctx2 any
}

type efmModuleHandler struct {
	// invokeAllWith maps a hook to what invokeAllWith() does; "*" is any hook.
	invokeAllWith map[string]func(cb func(hook.Listener, string) error) error
	invokeAll     map[string]*phparray.Array
	alters        []efmAlter
}

func (h *efmModuleHandler) InvokeAll(_ context.Context, name string, _ ...any) (*phparray.Array, error) {
	if r, ok := h.invokeAll[name]; ok {
		return r.Copy(), nil
	}
	return nil, nil
}

func (h *efmModuleHandler) InvokeAllWith(_ context.Context, name string, cb func(hook.Listener, string) error) error {
	if f, ok := h.invokeAllWith[name]; ok {
		return f(cb)
	}
	if f, ok := h.invokeAllWith["*"]; ok {
		return f(cb)
	}
	return nil
}

func (h *efmModuleHandler) Alter(_ context.Context, kind string, data, c1, c2 any) error {
	a, _ := data.(*phparray.Array)
	if a != nil {
		a = a.Copy()
	}
	h.alters = append(h.alters, efmAlter{kind, a, c1, c2})
	return nil
}

// efmReturning is the listener `function () use ($definitions) { return $definitions; }`.
func efmReturning(defs *phparray.Array, module string) func(cb func(hook.Listener, string) error) error {
	return func(cb func(hook.Listener, string) error) error {
		return cb(func(...any) (any, error) { return defs, nil }, module)
	}
}

type efmCache struct {
	cache.Backend
	get         map[string]func() *cache.Item
	gets        map[string]int
	onSet       map[string]func(data any)
	sets        []cache.SetItem
	setMultiple [][]cache.SetItem
}

func newEfmCache() *efmCache {
	return &efmCache{get: map[string]func() *cache.Item{}, gets: map[string]int{}, onSet: map[string]func(any){}}
}

func (c *efmCache) Get(_ context.Context, cid string, _ bool) (*cache.Item, error) {
	c.gets[cid]++
	if f, ok := c.get[cid]; ok {
		return f(), nil
	}
	return nil, nil
}

func (c *efmCache) Set(_ context.Context, cid string, data any, expire int64, tags []string) error {
	c.sets = append(c.sets, cache.SetItem{CID: cid, Data: data, Expire: expire, Tags: tags})
	if f, ok := c.onSet[cid]; ok {
		f(data)
	}
	return nil
}

func (c *efmCache) SetMultiple(_ context.Context, items []cache.SetItem) error {
	c.setMultiple = append(c.setMultiple, items)
	return nil
}

func efmData(data any) func() *cache.Item {
	return func() *cache.Item { return &cache.Item{Data: data} }
}

type efmLanguageManager struct {
	language.ManagerInterface
	current *language.Language
	calls   int
}

func (l *efmLanguageManager) CurrentLanguage(string) *language.Language {
	l.calls++
	return l.current
}

type efmTypedDataManager struct {
	defs    map[string]*phparray.Array
	cleared int
}

func (m *efmTypedDataManager) Definition(t string) *phparray.Array { return m.defs[t] }
func (m *efmTypedDataManager) CreateDataDefinition(string) (typeddata.DataDefinitionInterface, error) {
	return nil, nil
}
func (m *efmTypedDataManager) DefaultConstraints(typeddata.DataDefinitionInterface) *phparray.Array {
	return nil
}
func (m *efmTypedDataManager) ClearCachedDefinitions() { m.cleared++ }

type efmInvalidator struct{ calls [][]string }

func (i *efmInvalidator) InvalidateTags(_ context.Context, tags []string) error {
	i.calls = append(i.calls, tags)
	return nil
}

// efmFieldAndStorage is FieldDefinitionInterface & FieldStorageDefinitionInterface.
type efmFieldAndStorage interface {
	field.FieldDefinitionInterface
	field.FieldStorageDefinitionInterface
}

// efmFieldDefinition is
// prophesize()->willImplement(FieldDefinitionInterface)->willImplement(FieldStorageDefinitionInterface).
type efmFieldDefinition struct {
	efmFieldAndStorage
	name            string
	translatable    bool
	setTranslatable []bool
}

func (f *efmFieldDefinition) Name() string         { return f.name }
func (f *efmFieldDefinition) Type() string         { return "" }
func (f *efmFieldDefinition) Label() any           { return nil }
func (f *efmFieldDefinition) IsTranslatable() bool { return f.translatable }
func (f *efmFieldDefinition) IsRevisionable() bool { return false }
func (f *efmFieldDefinition) IsComputed() bool     { return false }
func (f *efmFieldDefinition) SetTranslatable(v bool) {
	f.setTranslatable = append(f.setTranslatable, v)
}

// efmStorageDefinition is a prophesized FieldStorageDefinitionInterface.
type efmStorageDefinition struct {
	field.FieldStorageDefinitionInterface
	name string
}

func (s *efmStorageDefinition) Name() string { return s.name }

// efmBaseFieldDefinition is a prophesized BaseFieldDefinition: it records the setters the
// manager calls; getProvider() returns NULL.
type efmBaseFieldDefinition struct {
	*field.BaseFieldDefinition
	calls []string
}

func newEfmBaseFieldDefinition() *efmBaseFieldDefinition {
	return &efmBaseFieldDefinition{BaseFieldDefinition: field.CreateBaseFieldDefinition(nil, "")}
}

func (b *efmBaseFieldDefinition) record(format string, args ...any) *field.BaseFieldDefinition {
	b.calls = append(b.calls, fmt.Sprintf(format, args...))
	return nil
}

func (b *efmBaseFieldDefinition) Provider() string {
	b.calls = append(b.calls, "getProvider()")
	return ""
}
func (b *efmBaseFieldDefinition) SetProvider(p string) *field.BaseFieldDefinition {
	return b.record("setProvider(%s)", p)
}
func (b *efmBaseFieldDefinition) SetName(n string) *field.BaseFieldDefinition {
	return b.record("setName(%s)", n)
}
func (b *efmBaseFieldDefinition) SetTargetEntityTypeID(id string) *field.BaseFieldDefinition {
	return b.record("setTargetEntityTypeId(%s)", id)
}
func (b *efmBaseFieldDefinition) SetTargetBundle(bundle string) *field.BaseFieldDefinition {
	if bundle == "" {
		return b.record("setTargetBundle(NULL)")
	}
	return b.record("setTargetBundle(%s)", bundle)
}
func (b *efmBaseFieldDefinition) SetTranslatable(v bool) *field.BaseFieldDefinition {
	return b.record("setTranslatable(%v)", v)
}

func (b *efmBaseFieldDefinition) count(call string) int {
	n := 0
	for _, c := range b.calls {
		if c == call {
			n++
		}
	}
	return n
}

type hookListener = hook.Listener
