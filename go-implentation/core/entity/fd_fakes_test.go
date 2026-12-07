package entity_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// fdFieldTypeManager is a mocked FieldTypePluginManagerInterface: it knows the field type
// definitions given to it, with their storage_settings and field_settings.
type fdFieldTypeManager struct {
	defs *phparray.Array
}

func (m *fdFieldTypeManager) Definitions() *phparray.Array { return m.defs }

func (m *fdFieldTypeManager) Definition(id string, _ bool) (*phparray.Array, error) {
	d, _ := m.defs.Value(id).(*phparray.Array)
	return d, nil
}

func (m *fdFieldTypeManager) settings(id, key string) *phparray.Array {
	if d, ok := m.defs.Value(id).(*phparray.Array); ok {
		if s, ok := d.Value(key).(*phparray.Array); ok {
			return s.Copy()
		}
	}
	return nil
}

func (m *fdFieldTypeManager) DefaultStorageSettings(id string) *phparray.Array {
	return m.settings(id, "storage_settings")
}

func (m *fdFieldTypeManager) DefaultFieldSettings(id string) *phparray.Array {
	return m.settings(id, "field_settings")
}

// fdEntity stands for ContentEntityBaseMockableClass built without its constructor.
type fdEntity struct{}

func (fdEntity) EntityTypeID() string { return "" }
func (fdEntity) Bundle() string       { return "" }

// fdClassDefinition is a DataDefinition mock built without its constructor whose
// getClass() returns class.
type fdClassDefinition struct {
	*typeddata.DataDefinition
	class string
}

func newFdClassDefinition(class string) *fdClassDefinition {
	d := &fdClassDefinition{DataDefinition: &typeddata.DataDefinition{}, class: class}
	d.Init(d, nil)
	return d
}

func (d *fdClassDefinition) Class() string { return d.class }

// fdTypedDataManager is a prophesized TypedDataManager: every method returns NULL.
type fdTypedDataManager struct{}

func (fdTypedDataManager) Definition(string) *phparray.Array { return nil }
func (fdTypedDataManager) CreateDataDefinition(string) (typeddata.DataDefinitionInterface, error) {
	return nil, nil
}
func (fdTypedDataManager) DefaultConstraints(typeddata.DataDefinitionInterface) *phparray.Array {
	return nil
}

// fdStorageDefinition is a prophesized FieldStorageDefinitionInterface: the configured
// methods answer, every other returns NULL (the zero value).
type fdStorageDefinition struct {
	mainProperty, typ, name string
	translatable            *bool
	settings                *phparray.Array
}

var _ field.FieldStorageDefinitionInterface = (*fdStorageDefinition)(nil)

func (s *fdStorageDefinition) Name() string              { return s.name }
func (s *fdStorageDefinition) Type() string              { return s.typ }
func (s *fdStorageDefinition) Settings() *phparray.Array { return s.settings }
func (s *fdStorageDefinition) Setting(name string) any   { return s.settings.Value(name) }
func (s *fdStorageDefinition) IsTranslatable() bool {
	return s.translatable != nil && *s.translatable
}
func (s *fdStorageDefinition) IsRevisionable() bool { return false }
func (s *fdStorageDefinition) Label() any           { return nil }
func (s *fdStorageDefinition) Description() any     { return nil }
func (s *fdStorageDefinition) IsMultiple() bool     { return false }
func (s *fdStorageDefinition) Cardinality() int     { return 0 }
func (s *fdStorageDefinition) PropertyDefinition(string) typeddata.DataDefinitionInterface {
	return nil
}
func (s *fdStorageDefinition) PropertyDefinitions() *phparray.Array { return nil }
func (s *fdStorageDefinition) PropertyNames() []string              { return nil }
func (s *fdStorageDefinition) MainPropertyName() string             { return s.mainProperty }
func (s *fdStorageDefinition) TargetEntityTypeID() string           { return "" }
func (s *fdStorageDefinition) Schema() (*phparray.Array, error)     { return nil, nil }
func (s *fdStorageDefinition) Columns() (*phparray.Array, error)    { return nil, nil }
func (s *fdStorageDefinition) Constraints() *phparray.Array         { return nil }
func (s *fdStorageDefinition) Constraint(string) any                { return nil }
func (s *fdStorageDefinition) Provider() string                     { return "" }
func (s *fdStorageDefinition) HasCustomStorage() bool               { return false }
func (s *fdStorageDefinition) IsBaseField() bool                    { return false }
func (s *fdStorageDefinition) UniqueStorageIdentifier() string      { return "" }
func (s *fdStorageDefinition) IsDeleted() bool                      { return false }
