package entity_test

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Doubles for ContentEntityBaseUnitTest's mocks.

type cebEntityType struct {
	entity.EntityTypeInterface
	id       string
	keys     *phparray.Array
	keyMap   map[string]string
	hasKey   func(key string) bool
	hasCalls []string
}

func (e *cebEntityType) ID() string            { return e.id }
func (e *cebEntityType) Keys() *phparray.Array { return e.keys }
func (e *cebEntityType) Key(k string) string   { return e.keyMap[k] }
func (e *cebEntityType) HasKey(k string) bool {
	e.hasCalls = append(e.hasCalls, k)
	if e.hasKey != nil {
		return e.hasKey(k)
	}
	return false
}
func (e *cebEntityType) IsRevisionable() bool           { return false }
func (e *cebEntityType) LinkTemplates() *phparray.Array { return phparray.New() }

type cebManager struct {
	entity.EntityTypeManagerInterface
	id          string
	et          entity.EntityTypeInterface
	access      entity.AccessControlHandlerInterface
	accessCalls int
	storage     entity.StorageInterface
}

func (m *cebManager) Definition(id string, exceptionOnInvalid bool) (entity.EntityTypeInterface, error) {
	if id == m.id {
		return m.et, nil
	}
	return nil, nil
}

func (m *cebManager) AccessControlHandler(string) (entity.AccessControlHandlerInterface, error) {
	m.accessCalls++
	return m.access, nil
}

func (m *cebManager) Storage(string) (entity.StorageInterface, error) { return m.storage, nil }

type cebAccess struct {
	entity.AccessControlHandlerInterface
	accessCalls, createCalls []string
	entities                 []entity.EntityInterface
}

func (a *cebAccess) Access(_ context.Context, e entity.EntityInterface, op string, _ sdk.Account) (access.Result, error) {
	a.accessCalls = append(a.accessCalls, op)
	a.entities = append(a.entities, e)
	return access.Allowed(), nil
}

func (a *cebAccess) CreateAccess(_ context.Context, bundle string, _ sdk.Account, _ *phparray.Array) (access.Result, error) {
	a.createCalls = append(a.createCalls, bundle)
	return access.Allowed(), nil
}

type cebFieldManager struct {
	entityTypeID, bundle string
	defs                 *phparray.Array
}

func (m *cebFieldManager) FieldDefinitions(_ context.Context, id, bundle string) (*phparray.Array, error) {
	if id == m.entityTypeID && bundle == m.bundle {
		return m.defs, nil
	}
	return nil, nil
}

type cebBundleInfo struct {
	entity.EntityTypeBundleInfoInterface
	bundles map[string]*phparray.Array
}

func (b *cebBundleInfo) BundleInfo(_ context.Context, id string) (*phparray.Array, error) {
	return b.bundles[id], nil
}

type cebLanguageManager struct {
	languages    []*language.Language
	multilingual bool
}

func (l *cebLanguageManager) Language(code string) *language.Language {
	for _, lang := range l.languages {
		if lang.ID() == code {
			return lang
		}
	}
	return nil
}
func (l *cebLanguageManager) CurrentLanguage(string) *language.Language { return nil }
func (l *cebLanguageManager) DefaultLanguage() *language.Language       { return nil }
func (l *cebLanguageManager) IsMultilingual() bool                      { return l.multilingual }
func (l *cebLanguageManager) Languages(int) []*language.Language        { return l.languages }

// cebItems is a mocked FieldItemListInterface: getValue() and $items->$property return
// NULL; setValue() and setLangcode() are recorded.
type cebItems struct {
	name      string
	setValues []any
	langcodes []string
}

func (i *cebItems) Value() any { return nil }
func (i *cebItems) SetValue(v any, _ bool) error {
	i.setValues = append(i.setValues, v)
	return nil
}
func (i *cebItems) SetLangcode(l string) { i.langcodes = append(i.langcodes, l) }
func (i *cebItems) Property(string) any  { return nil }

type cebCreateCall struct {
	entity    field.FieldableEntity
	fieldName string
	values    any
}

// cebFieldTypeManager is the mocked FieldTypePluginManager.
type cebFieldTypeManager struct {
	list  field.FieldItemListInterface
	calls []cebCreateCall
}

func (m *cebFieldTypeManager) Definitions() *phparray.Array { return phparray.New() }
func (m *cebFieldTypeManager) Definition(string, bool) (*phparray.Array, error) {
	return nil, nil
}
func (m *cebFieldTypeManager) DefaultStorageSettings(string) *phparray.Array { return phparray.New() }
func (m *cebFieldTypeManager) DefaultFieldSettings(string) *phparray.Array   { return phparray.New() }
func (m *cebFieldTypeManager) CreateFieldItemList(e field.FieldableEntity, name string, values any) (field.FieldItemListInterface, error) {
	m.calls = append(m.calls, cebCreateCall{e, name, values})
	if m.list == nil {
		return &cebItems{name: name}, nil
	}
	return m.list, nil
}

// cebMockable is ContentEntityBaseMockableClass, with the methods a test mocks.
type cebMockable struct {
	entity.ContentEntityBase
	mockIsNew        bool
	isNew            bool
	translatedField  func(name, langcode string) (field.FieldItemListInterface, error)
	fieldDefinitions func() *phparray.Array
	get              func(name string) (field.FieldItemListInterface, error)
	calls            map[string]int
}

func (m *cebMockable) IsNew() bool {
	if m.mockIsNew {
		return m.isNew
	}
	return m.ContentEntityBase.IsNew()
}

func (m *cebMockable) TranslatedField(name, langcode string) (field.FieldItemListInterface, error) {
	if m.translatedField != nil {
		m.calls["getTranslatedField"]++
		return m.translatedField(name, langcode)
	}
	return m.ContentEntityBase.TranslatedField(name, langcode)
}

func (m *cebMockable) FieldDefinitions() *phparray.Array {
	if m.fieldDefinitions != nil {
		m.calls["getFieldDefinitions"]++
		return m.fieldDefinitions()
	}
	return m.ContentEntityBase.FieldDefinitions()
}

func (m *cebMockable) Get(name string) (field.FieldItemListInterface, error) {
	if m.get != nil {
		m.calls["get"]++
		return m.get(name)
	}
	return m.ContentEntityBase.Get(name)
}

var _ entity.ContentEntityInterface = (*cebMockable)(nil)

// newCebMockable is getMockBuilder(ContentEntityBaseMockableClass::class)
// ->setConstructorArgs([$values, $entity_type_id, $bundle]).
func newCebMockable(values *phparray.Array, entityTypeID, bundle string, mockIsNew bool, s *entity.Services) *cebMockable {
	m := &cebMockable{mockIsNew: mockIsNew, calls: map[string]int{}}
	m.InitContent(m, values, entityTypeID, bundle, nil, s)
	return m
}

// newCebUnconstructed is getMockBuilder(...)->disableOriginalConstructor().
func newCebUnconstructed() *cebMockable {
	m := &cebMockable{calls: map[string]int{}}
	m.InitUnconstructed(m)
	return m
}

// cebFieldDefinition is a mocked FieldDefinitionInterface whose isComputed() calls are
// counted.
type cebFieldDefinition struct {
	field.FieldDefinitionInterface
	computed      bool
	computedCalls int
}

func (d *cebFieldDefinition) IsComputed() bool {
	d.computedCalls++
	return d.computed
}

type typeddataDefinition = typeddata.DataDefinitionInterface
