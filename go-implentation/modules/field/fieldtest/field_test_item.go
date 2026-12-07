package fieldtest

import (
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// ClassFieldTestItem is entity_test's FieldTestItem class.
const ClassFieldTestItem = EntityTestNamespace + `\Plugin\Field\FieldType\FieldTestItem`

// fieldTestItemCounter is FieldTestItem::$counter: preSave() calls by field name.
var (
	fieldTestItemMu      sync.Mutex
	fieldTestItemCounter = map[string]int{}
)

// FieldTestItem is entity_test's FieldTestItem (field_test): a string value that is
// overwritten on presave and resaved with the entity ID on create or when it is "resave".
type FieldTestItem struct{ field.FieldItemBase }

func (i *FieldTestItem) fieldName() string {
	if d := i.FieldDefinition(); d != nil {
		return d.Name()
	}
	return ""
}

// PreSave is preSave(): the value is overwritten unless it is going to be resaved.
func (i *FieldTestItem) PreSave() error {
	name := i.fieldName()
	fieldTestItemMu.Lock()
	fieldTestItemCounter[name]++
	fieldTestItemMu.Unlock()
	// Overwrite the field value unless it is going to be overridden, in which case its
	// final value will already be different from the current one.
	e, _ := i.Entity().(interface{ IsNew() bool })
	if e != nil && !e.IsNew() && !i.mustResave() {
		return i.SetValue("overwritten", true)
	}
	return nil
}

// PostSave is postSave(): on create, or when asked to, the value becomes
// "field_test:{field}:{entity id}:{counter}" and is written again.
func (i *FieldTestItem) PostSave(update bool) (bool, error) {
	resave := !update || i.mustResave()
	if resave {
		name := i.fieldName()
		var id any
		if e, ok := i.Entity().(interface{ ID() any }); ok {
			id = e.ID()
		}
		fieldTestItemMu.Lock()
		n := fieldTestItemCounter[name]
		fieldTestItemMu.Unlock()
		value := "field_test:" + name + ":" + phparray.ScalarString(id) + ":" + phparray.ScalarString(int64(n))
		if err := i.SetValue(value, true); err != nil {
			return false, err
		}
	}
	return resave, nil
}

// mustResave is mustResave().
func (i *FieldTestItem) mustResave() bool {
	return phparray.LooseEqual(i.Property("value"), "resave")
}

func init() {
	field.RegisterFieldType(EntityTestNamespace, phparray.Of(
		"id", "field_test", "label", "Test field item",
		"description", "A field containing a plain string value.",
		"class", ClassFieldTestItem, "provider", "entity_test"))
	field.RegisterClass(field.Class{Name: ClassFieldTestItem, Parent: field.ClassFieldItemBase,
		PropertyDefinitions: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			d := typeddata.Create("string")
			d.SetLabel("Test value")
			d.SetRequired(true)
			return phparray.Of("value", d)
		},
		Schema: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("columns", phparray.Of("value", phparray.Of("type", "varchar", "length", int64(255))))
		},
	})
	typeddata.RegisterClass(typeddata.Class{Name: ClassFieldTestItem, Parent: field.ClassFieldItemBase,
		Interfaces: []string{field.InterfaceFieldItem},
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			i := &FieldTestItem{}
			if err := i.InitFieldItem(i, d, n, p); err != nil {
				return nil, err
			}
			// The constructor resets the counter of the field.
			fieldTestItemMu.Lock()
			fieldTestItemCounter[i.fieldName()] = 0
			fieldTestItemMu.Unlock()
			return i, nil
		}})
}
