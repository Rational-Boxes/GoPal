package kernel_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/entitytest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// Not a ported class: EntityCrudHookTest needs block, comment, file, node and taxonomy, so
// its testUserHooks() and testEntityRollback() are mirrored here on entity_test types with
// entity_crud_hook_test's hook implementations (they log "<hook> called [for type X]").

var hookLog []string

func registerCrudHooks(k *entitytest.Kernel, entityTypeID string) {
	for _, op := range []string{"create", "presave", "insert", "load", "update", "predelete", "delete"} {
		k.Modules.On("entity_crud_hook_test", entityTypeID+"_"+op, func(args ...any) (any, error) {
			hookLog = append(hookLog, fmt.Sprintf("entity_crud_hook_test_%s_%s called", entityTypeID, op))
			return nil, nil
		})
		k.Modules.On("entity_crud_hook_test", "entity_"+op, func(args ...any) (any, error) {
			typ := ""
			switch v := args[0].(type) {
			case entity.EntityInterface:
				typ = v.EntityTypeID()
			case []entity.EntityInterface:
				typ = v[0].EntityTypeID()
			default:
				// hook_entity_load($entities, $entity_type_id)
				typ, _ = args[1].(string)
			}
			hookLog = append(hookLog, fmt.Sprintf("entity_crud_hook_test_entity_%s called for type %s", op, typ))
			return nil, nil
		})
	}
}

// assertHookMessageOrder is EntityCrudHookTest::assertHookMessageOrder().
func assertHookMessageOrder(t *testing.T, messages []string) {
	t.Helper()
	var positions []int
	for _, m := range messages {
		p := slices.Index(hookLog, m)
		if p < 0 {
			t.Errorf("%s not logged; log: %q", m, hookLog)
		}
		positions = append(positions, p)
	}
	sorted := slices.Clone(positions)
	slices.Sort(sorted)
	assert.Equal(t, sorted, positions, "The hook messages appear in the correct order.", hookLog)
}

func TestEntityCrudHookOrder(t *testing.T) {
	for _, id := range []string{"entity_test", "entity_test_mulrev"} {
		t.Run(id, func(t *testing.T) {
			k = entitytest.NewKernel(t)
			k.InstallEntitySchema("user", id)
			registerCrudHooks(k, id)
			hookLog = nil
			e := k.Create(id, phparray.Of("name", "Test"))
			assertHookMessageOrder(t, []string{
				"entity_crud_hook_test_" + id + "_create called",
				"entity_crud_hook_test_entity_create called for type " + id,
			})
			hookLog = nil
			k.Save(e)
			assertHookMessageOrder(t, []string{
				"entity_crud_hook_test_" + id + "_presave called",
				"entity_crud_hook_test_entity_presave called for type " + id,
				"entity_crud_hook_test_" + id + "_insert called",
				"entity_crud_hook_test_entity_insert called for type " + id,
			})
			hookLog = nil
			k.Storage(id).ResetCache(nil)
			k.Load(id, e.ID())
			assertHookMessageOrder(t, []string{
				"entity_crud_hook_test_entity_load called for type " + id,
				"entity_crud_hook_test_" + id + "_load called",
			})
			hookLog = nil
			_, err := e.ContentEntity().Set("name", "New name", true)
			assert.NoError(t, err)
			k.Save(e)
			assertHookMessageOrder(t, []string{
				"entity_crud_hook_test_" + id + "_presave called",
				"entity_crud_hook_test_entity_presave called for type " + id,
				"entity_crud_hook_test_" + id + "_update called",
				"entity_crud_hook_test_entity_update called for type " + id,
			})
			hookLog = nil
			assert.NoError(t, k.Storage(id).Delete(k.Ctx, []entity.EntityInterface{e}))
			assertHookMessageOrder(t, []string{
				"entity_crud_hook_test_" + id + "_predelete called",
				"entity_crud_hook_test_entity_predelete called for type " + id,
				"entity_crud_hook_test_" + id + "_delete called",
				"entity_crud_hook_test_entity_delete called for type " + id,
			})
		})
	}
}

// testEntityRollback(): entity_test_entity_test_insert() throws for "fail_insert", and the
// transaction leaves nothing behind.
func TestEntityCrudHookRollback(t *testing.T) {
	k = entitytest.NewKernel(t)
	k.InstallEntitySchema("user", "entity_test")
	e := k.Create("entity_test", phparray.Of("name", "fail_insert"))
	if _, err := e.Save(k.Ctx); err == nil {
		t.Fatal("Expected exception has not been thrown.")
	}
	ids, err := k.Query("entity_test", "AND").AccessCheck(false).Condition("name", "fail_insert", "", "").Execute(k.Ctx)
	assert.NoError(t, err)
	assert.Equal(t, 0, ids.(*phparray.Array).Len())
}
