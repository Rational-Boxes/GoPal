// Package fieldtest is the field_test module (core/modules/field/tests/modules/field_test)
// as far as Gopal's ported field kernel tests need it, and FieldKernelTestBase: a kernel
// with the field module on top of entitytest.Kernel.
package fieldtest

import (
	"context"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	fieldmodule "github.com/Rational-Boxes/GoPal/go-implentation/modules/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Namespace is the field_test module's namespace.
const Namespace = `Drupal\field_test`

// ClassTestItem is the test_field item class.
const ClassTestItem = Namespace + `\Plugin\Field\FieldType\TestItem`

// Memorized function names (FieldTestHelper::memorize(__METHOD__, ...)).
const (
	MemorizeFieldDelete              = "field_test_field_delete"
	MemorizeFieldStorageConfigCreate = `Drupal\field_test\Hook\FieldTestHooks::fieldStorageConfigCreate`
)

var (
	memoryMu sync.Mutex
	memory   = map[string][][]any{}
)

// Memorize is FieldTestHelper::memorize($key, $value).
func Memorize(key string, value []any) {
	memoryMu.Lock()
	defer memoryMu.Unlock()
	memory[key] = append(memory[key], value)
}

// Memorized is FieldTestHelper::memorize() without arguments: the memorized calls, which
// are then forgotten.
func Memorized() map[string][][]any {
	memoryMu.Lock()
	defer memoryMu.Unlock()
	out := memory
	memory = map[string][][]any{}
	return out
}

// TestItem is TestItem (test_field): an integer value whose delete() is memorized.
type TestItem struct{ field.FieldItemBase }

// Delete is delete(): the call is memorized with the item's entity.
func (i *TestItem) Delete() error {
	Memorize(MemorizeFieldDelete, []any{i.Entity()})
	return nil
}

// IsEmpty is isEmpty(): empty($this->value).
func (i *TestItem) IsEmpty() bool { return !phparray.ToBool(i.Property("value")) }

// settingsMarker is the (settings)ToConfigData / FromConfigData pair of TestItem: to adds
// toKey and drops fromKey, from does the opposite.
func settingsMarker(add, drop string) func(*phparray.Array) *phparray.Array {
	return func(s *phparray.Array) *phparray.Array {
		out := s.Copy()
		out.Set(add, "TRUE")
		out.Delete(drop)
		return out
	}
}

func init() {
	field.RegisterFieldType(Namespace, phparray.Of(
		"id", "test_field", "label", "Test field",
		"default_widget", "test_field_widget", "default_formatter", "field_test_default",
		"class", ClassTestItem, "provider", "field_test"))
	field.RegisterClass(field.Class{Name: ClassTestItem, Parent: field.ClassFieldItemBase,
		DefaultStorageSettings: func() *phparray.Array {
			return phparray.Of("test_field_storage_setting", "dummy test string",
				"changeable", "a changeable field storage setting",
				"unchangeable", "an unchangeable field storage setting",
				"translatable_storage_setting", "a translatable field storage setting")
		},
		DefaultFieldSettings: func() *phparray.Array {
			return phparray.Of("test_field_setting", "dummy test string",
				"translatable_field_setting", "a translatable field setting")
		},
		PropertyDefinitions: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			d := typeddata.Create("integer")
			d.SetLabel("Test integer value")
			d.SetRequired(true)
			return phparray.Of("value", d)
		},
		Schema: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of(
				"columns", phparray.Of("value", phparray.Of("type", "int", "size", "medium")),
				"indexes", phparray.Of("value", phparray.List("value")))
		},
		StorageSettingsToConfigData:   settingsMarker("config_data_from_storage_setting", "storage_setting_from_config_data"),
		StorageSettingsFromConfigData: settingsMarker("storage_setting_from_config_data", "config_data_from_storage_setting"),
		FieldSettingsToConfigData:     settingsMarker("config_data_from_field_setting", "field_setting_from_config_data"),
		FieldSettingsFromConfigData:   settingsMarker("field_setting_from_config_data", "config_data_from_field_setting"),
	})
	typeddata.RegisterClass(typeddata.Class{Name: ClassTestItem, Parent: field.ClassFieldItemBase,
		Interfaces: []string{field.InterfaceFieldItem},
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			i := &TestItem{}
			return i, i.InitFieldItem(i, d, n, p)
		}})
}

// Hooks are the field_test hook implementations the ported tests rely on.
func Hooks() []sdk.HookImplementation {
	return []sdk.HookImplementation{
		// FieldTestFieldHooks::fieldStorageConfigUpdateForbid().
		sdk.NewHookImplementation("field_test", fieldmodule.HookFieldStorageConfigUpdateForbid,
			func(_ context.Context, fs, prior *fieldmodule.FieldStorageConfig) error {
				if fs.Type() == "test_field" && !phparray.LooseEqual(fs.Setting("unchangeable"), prior.Setting("unchangeable")) {
					return field.Errorf(fieldmodule.ErrFieldStorageUpdateForbidden, "field_test 'unchangeable' setting cannot be changed'")
				}
				return nil
			}),
		// FieldTestHooks::fieldStorageConfigCreate().
		sdk.NewHookImplementation("field_test", coreentity.EntityHook("field_storage_config_create"),
			func(_ context.Context, e coreentity.EntityInterface) error {
				Memorize(MemorizeFieldStorageConfigCreate, []any{e})
				return nil
			}),
	}
}
