package field

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// FieldItemDataDefinition is Drupal\Core\Field\TypedData\FieldItemDataDefinition: the
// definition of a field's items, data type "field_item:FIELD_TYPE".
type FieldItemDataDefinition struct {
	typeddata.DataDefinition
	fieldDefinition FieldDefinitionInterface
}

// CreateFieldItemDataDefinition is FieldItemDataDefinition::create($field_definition).
func CreateFieldItemDataDefinition(fieldDefinition FieldDefinitionInterface) *FieldItemDataDefinition {
	d := &FieldItemDataDefinition{fieldDefinition: fieldDefinition}
	d.Init(d, phparray.Of("type", "field_item:"+fieldDefinition.Type()))
	return d
}

// PropertyDefinition is getPropertyDefinition().
func (d *FieldItemDataDefinition) PropertyDefinition(name string) typeddata.DataDefinitionInterface {
	return d.fieldDefinition.FieldStorageDefinition().PropertyDefinition(name)
}

// PropertyDefinitions is getPropertyDefinitions().
func (d *FieldItemDataDefinition) PropertyDefinitions() *phparray.Array {
	return d.fieldDefinition.FieldStorageDefinition().PropertyDefinitions()
}

// MainPropertyName is getMainPropertyName().
func (d *FieldItemDataDefinition) MainPropertyName() string {
	return d.fieldDefinition.FieldStorageDefinition().MainPropertyName()
}

// FieldDefinition is getFieldDefinition().
func (d *FieldItemDataDefinition) FieldDefinition() FieldDefinitionInterface {
	return d.fieldDefinition
}

// SetFieldDefinition is setFieldDefinition().
func (d *FieldItemDataDefinition) SetFieldDefinition(fieldDefinition FieldDefinitionInterface) *FieldItemDataDefinition {
	d.fieldDefinition = fieldDefinition
	return d
}

// Label is getLabel(): the field type's label when none is set.
func (d *FieldItemDataDefinition) Label() any {
	if l := d.DataDefinition.Label(); phparray.ToBool(l) {
		return l
	}
	if m := d.TypedDataManager(); m != nil {
		if def := m.Definition(d.DataType()); def != nil {
			return def.Value("label")
		}
	}
	return nil
}

// clone copies the item definition for a cloned field definition.
func (d *FieldItemDataDefinition) clone(fieldDefinition FieldDefinitionInterface) *FieldItemDataDefinition {
	c := &FieldItemDataDefinition{fieldDefinition: fieldDefinition}
	c.Init(c, nil)
	c.CopyFrom(&d.DataDefinition)
	return c
}
