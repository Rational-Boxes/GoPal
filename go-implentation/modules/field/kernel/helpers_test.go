package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	fieldmodule "github.com/Rational-Boxes/GoPal/go-implentation/modules/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/field/fieldtest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// k is the booted kernel of the running test method (FieldKernelTestBase's container).
var k *fieldtest.Kernel

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// items is $entity->{$field_name}.
func items(e entity.ContentEntityInterface, name string) field.FieldItemListInterface {
	return must(e.ContentEntity().Get(name))
}

// itemValue is $entity->{$field_name}[$delta]->value.
func itemValue(e entity.ContentEntityInterface, name string, delta int) any {
	item := must(items(e, name).Get(delta))
	return item.(interface{ Property(string) any }).Property("value")
}

// sameArray compares PHP arrays by their print_r() dump (assertEquals on arrays).
func sameArray(t *testing.T, want, got any, msg string) {
	t.Helper()
	assert.Equal(t, phparray.PrintR(want), phparray.PrintR(got), msg)
}

// magicGetEmpty is empty($entity->{$name}): __get() returns the field item list for a
// field, and the raw (here unset, so NULL) value otherwise.
func magicGetEmpty(e entity.ContentEntityInterface, name string) bool {
	if !e.ContentEntity().HasField(name) {
		return true
	}
	return items(e, name).IsEmpty()
}

// loadFieldConfigs is the field_config storage's loadByProperties($values), keyed by UUID
// (adapt: the Go storage returns a list; Drupal's deleted and test-indexed results are
// keyed by UUID).
func loadFieldConfigs(t *testing.T, values *phparray.Array) map[string]entity.EntityInterface {
	t.Helper()
	s := must(k.EntityTypes.Storage("field_config")).(*fieldmodule.FieldConfigStorage)
	return byUUID(must(s.LoadByProperties(k.Ctx, values)))
}

// loadFieldStorageConfigs is the field_storage_config storage's loadByProperties($values),
// keyed by UUID.
func loadFieldStorageConfigs(t *testing.T, values *phparray.Array) map[string]entity.EntityInterface {
	t.Helper()
	s := must(k.EntityTypes.Storage("field_storage_config")).(*fieldmodule.FieldStorageConfigStorage)
	return byUUID(must(s.LoadByProperties(k.Ctx, values)))
}

func byUUID(list []entity.EntityInterface) map[string]entity.EntityInterface {
	out := map[string]entity.EntityInterface{}
	for _, e := range list {
		out[e.UUID()] = e
	}
	return out
}
