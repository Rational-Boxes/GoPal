package typeddata_test

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// Doubles for EntityAdapterUnitTest's mocks.

type eauState struct {
	id               int64
	entityTypeID     string
	bundle           string
	typedDataManager *eauTypedDataManager
	fieldItemList    *eauItems
	entity           *eauMockable
	entityAdapter    *entity.EntityAdapter
}

var entityAdapterUnitTest eauState

type eauEntityType struct {
	entity.EntityTypeInterface
	keys   *phparray.Array
	keyMap map[string]string
}

func (e *eauEntityType) Keys() *phparray.Array          { return e.keys }
func (e *eauEntityType) Key(k string) string            { return e.keyMap[k] }
func (e *eauEntityType) HasKey(string) bool             { return false }
func (e *eauEntityType) IsRevisionable() bool           { return false }
func (e *eauEntityType) LinkTemplates() *phparray.Array { return phparray.New() }

type eauEntityTypeManager struct {
	entity.EntityTypeManagerInterface
	id string
	et entity.EntityTypeInterface
}

func (m *eauEntityTypeManager) Definition(id string, _ bool) (entity.EntityTypeInterface, error) {
	if id == m.id {
		return m.et, nil
	}
	return nil, nil
}

// eauTypedDataManager is the mocked TypedDataManagerInterface: getDefinition('entity')
// is EntityAdapter, getDefaultConstraints() is [] and the validation constraint
// manager's create() returns [].
type eauTypedDataManager struct {
	typeddata.TypedDataManagerInterface
}

func (m *eauTypedDataManager) HasDefinition(string) bool { return false }
func (m *eauTypedDataManager) Definition(id string) *phparray.Array {
	if id == "entity" {
		return phparray.Of("class", `\Drupal\Core\Entity\Plugin\DataType\EntityAdapter`)
	}
	return nil
}
func (m *eauTypedDataManager) DefaultConstraints(typeddata.DataDefinitionInterface) *phparray.Array {
	return phparray.New()
}
func (m *eauTypedDataManager) ValidationConstraintManager() typeddata.ConstraintFactory {
	return eauConstraintManager{}
}

type eauConstraintManager struct{}

// Create is the mocked create(): [] in PHP, nil here.
func (eauConstraintManager) Create(string, any) (*validation.Constraint, error) { return nil, nil }

type eauLanguageManager struct {
	languages []*language.Language
}

func (l *eauLanguageManager) Language(code string) *language.Language {
	for _, lang := range l.languages {
		if lang.ID() == code {
			return lang
		}
	}
	return nil
}
func (l *eauLanguageManager) CurrentLanguage(string) *language.Language { return nil }
func (l *eauLanguageManager) DefaultLanguage() *language.Language       { return nil }
func (l *eauLanguageManager) IsMultilingual() bool                      { return false }
func (l *eauLanguageManager) Languages(int) []*language.Language        { return l.languages }

// eauItems is the mocked FieldItemListInterface: getValue() returns NULL; setValue() and
// applyDefaultValue() are recorded.
type eauItems struct {
	field.FieldItemListInterface
	setValues         []any
	applyDefaultCalls int
}

func (i *eauItems) Value() any { return nil }
func (i *eauItems) SetValue(v any, _ bool) error {
	i.setValues = append(i.setValues, v)
	return nil
}
func (i *eauItems) SetLangcode(string)  {}
func (i *eauItems) Property(string) any { return nil }
func (i *eauItems) ApplyDefaultValue(bool) (typeddata.TypedDataInterface, error) {
	i.applyDefaultCalls++
	return nil, nil
}

type eauFieldTypeManager struct {
	list field.FieldItemListInterface
}

func (m *eauFieldTypeManager) Definitions() *phparray.Array { return phparray.New() }
func (m *eauFieldTypeManager) Definition(string, bool) (*phparray.Array, error) {
	return nil, nil
}
func (m *eauFieldTypeManager) DefaultStorageSettings(string) *phparray.Array { return phparray.New() }
func (m *eauFieldTypeManager) DefaultFieldSettings(string) *phparray.Array   { return phparray.New() }
func (m *eauFieldTypeManager) CreateFieldItemList(field.FieldableEntity, string, any) (field.FieldItemListInterface, error) {
	return m.list, nil
}

type eauFieldManager struct {
	entityTypeID, bundle string
	defs                 *phparray.Array
}

func (m *eauFieldManager) FieldDefinitions(_ context.Context, id, bundle string) (*phparray.Array, error) {
	if id == m.entityTypeID && bundle == m.bundle {
		return m.defs, nil
	}
	return nil, nil
}

// eauMockable is ContentEntityBaseMockableClass with no method mocked.
type eauMockable struct {
	entity.ContentEntityBase
}

func newEauMockable(values *phparray.Array, entityTypeID, bundle string, s *entity.Services) *eauMockable {
	m := &eauMockable{}
	m.InitContent(m, values, entityTypeID, bundle, nil, s)
	return m
}

// eauContentEntity is a mocked ContentEntityInterface: onChange() is recorded and
// label() returns label.
type eauContentEntity struct {
	entity.FieldableEntityInterface
	onChange   []string
	label      any
	labelCalls int
}

func (e *eauContentEntity) OnChange(name string) { e.onChange = append(e.onChange, name) }
func (e *eauContentEntity) Label() any {
	e.labelCalls++
	return e.label
}

// eauTraversable is a mocked TraversableTypedDataInterface.
type eauTraversable struct {
	typeddata.TraversableTypedDataInterface
}
