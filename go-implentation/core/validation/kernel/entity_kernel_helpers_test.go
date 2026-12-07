package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/entitytest"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
)

// ek is the entity kernel of the running test method, for classes that enable
// entity_test (their $this->container).
var ek *entitytest.Kernel

// entityClassSetUps is KernelTestBase::setUp() of the classes whose static::$modules
// include entity_test.
var entityClassSetUps = map[string]func(t *testing.T){
	// entity_test, unique_field_constraint_test, user.
	"UniqueFieldConstraintTest": func(t *testing.T) {
		ek = entitytest.NewKernel(t)
		ek.Modules.Modules = append(ek.Modules.Modules, "unique_field_constraint_test")
		registerUniqueFieldConstraintTestHooks(ek)
	},
}

// registerUniqueFieldConstraintTestHooks registers UniqueFieldConstraintTestHooks.
func registerUniqueFieldConstraintTestHooks(k *entitytest.Kernel) {
	// entityBaseFieldInfoAlter(): hook_entity_base_field_info_alter().
	k.Modules.On("unique_field_constraint_test", "entity_base_field_info_alter", func(args ...any) (any, error) {
		fields, _ := args[0].(*phparray.Array)
		et, _ := args[1].(entity.EntityTypeInterface)
		if fields == nil || et == nil {
			return nil, nil
		}
		if et.ID() == "entity_test_string_id" || et.ID() == "entity_test" {
			if name, ok := fields.Value("name").(*field.BaseFieldDefinition); ok {
				name.AddConstraint("UniqueField", nil)
			}
		}
		return nil, nil
	})
	// queryEntityTestAccessAlter(): hook_query_entity_test_access_alter(). Set an
	// impossible condition to filter out all entities.
	k.Modules.On("unique_field_constraint_test", "query_entity_test_access_alter", func(args ...any) (any, error) {
		if q, ok := args[0].(*db.Select); ok {
			_, err := q.Condition("entity_test.id", int64(0), "")
			return nil, err
		}
		return nil, nil
	})
}
