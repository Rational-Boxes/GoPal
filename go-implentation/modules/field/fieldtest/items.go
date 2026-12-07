package fieldtest

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// EntityTestNamespace is the entity_test module's namespace (ShapeItem lives there).
const EntityTestNamespace = `Drupal\entity_test`

// Class names of the other test field types.
const (
	ClassHiddenTestItem = Namespace + `\Plugin\Field\FieldType\HiddenTestItem`
	ClassShapeItem      = EntityTestNamespace + `\Plugin\Field\FieldType\ShapeItem`
)

// HiddenTestItem is HiddenTestItem (hidden_test_field): a TestItem hidden from Field UI.
type HiddenTestItem struct{ TestItem }

// ShapeItem is entity_test's ShapeItem (shape): a shape and a colour.
type ShapeItem struct{ field.FieldItemBase }

// IsEmpty is isEmpty(): neither a shape nor a colour.
func (i *ShapeItem) IsEmpty() bool {
	return !phparray.ToBool(i.Property("shape")) && !phparray.ToBool(i.Property("color"))
}

func init() {
	field.RegisterFieldType(Namespace, phparray.Of(
		"id", "hidden_test_field", "label", "Hidden from UI test field",
		"description", "Dummy hidden field type used for tests.",
		"default_widget", "test_field_widget", "default_formatter", "field_test_default",
		"no_ui", true, "class", ClassHiddenTestItem, "provider", "field_test"))
	field.RegisterClass(field.Class{Name: ClassHiddenTestItem, Parent: ClassTestItem})
	typeddata.RegisterClass(typeddata.Class{Name: ClassHiddenTestItem, Parent: ClassTestItem,
		Interfaces: []string{field.InterfaceFieldItem},
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			i := &HiddenTestItem{}
			return i, i.InitFieldItem(i, d, n, p)
		}})

	field.RegisterFieldType(EntityTestNamespace, phparray.Of(
		"id", "shape", "label", "Shape", "description", "Another dummy field type.",
		"class", ClassShapeItem, "provider", "entity_test"))
	field.RegisterClass(field.Class{Name: ClassShapeItem, Parent: field.ClassFieldItemBase,
		MainPropertyName: func() string { return "shape" },
		DefaultStorageSettings: func() *phparray.Array {
			return phparray.Of("foreign_key_name", "shape")
		},
		PropertyDefinitions: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			shape := typeddata.Create("string")
			shape.SetLabel("Shape")
			color := typeddata.Create("string")
			color.SetLabel("Color")
			return phparray.Of("shape", shape, "color", color)
		},
		Schema: func(d field.FieldStorageDefinitionInterface) *phparray.Array {
			schema := phparray.Of("columns", phparray.Of(
				"shape", phparray.Of("type", "varchar", "length", int64(32)),
				"color", phparray.Of("type", "varchar", "length", int64(32))))
			if fk := d.Setting("foreign_key_name"); phparray.ToBool(fk) {
				name := phparray.ScalarString(fk)
				schema.Set("foreign keys", phparray.Of(name, phparray.Of("table", name, "columns", phparray.Of(name, "id"))))
			}
			return schema
		},
	})
	typeddata.RegisterClass(typeddata.Class{Name: ClassShapeItem, Parent: field.ClassFieldItemBase,
		Interfaces: []string{field.InterfaceFieldItem},
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			i := &ShapeItem{}
			return i, i.InitFieldItem(i, d, n, p)
		}})
}

// DefaultValueCallbackName is FieldTestHelper::class . '::defaultValue'.
const DefaultValueCallbackName = Namespace + `\FieldTestHelper::defaultValue`

// DefaultValue is FieldTestHelper::defaultValue(): [['value' => 99]].
func DefaultValue(field.FieldableEntity, field.FieldDefinitionInterface) any {
	return phparray.List(phparray.Of("value", int64(99)))
}

func init() {
	field.RegisterCallback(DefaultValueCallbackName, DefaultValue)
}
