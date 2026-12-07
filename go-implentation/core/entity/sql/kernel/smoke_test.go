package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/entitytest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// Not a ported Drupal test: create, save, load, update and delete on each entity_test
// layout of the uniform storage.
func TestSQLStorageSmoke(t *testing.T) {
	for _, id := range []string{"entity_test", "entity_test_rev", "entity_test_mul", "entity_test_mulrev"} {
		t.Run(id, func(t *testing.T) {
			k := entitytest.NewKernel(t)
			k.InstallEntitySchema("user", id)
			e := k.Create(id, phparray.Of("name", "first"))
			assert.Equal(t, 1, k.Save(e))
			assert.Equal(t, any("1"), e.ID())
			k.Storage(id).ResetCache(nil)
			loaded := k.Load(id, int64(1))
			if loaded == nil {
				t.Fatal("not loaded")
			}
			assert.Equal(t, "first", loaded.ContentEntity().FieldValue("name", "value"))
			assert.Equal(t, e.UUID(), loaded.UUID())
			assert.Equal(t, id, loaded.Bundle())
			_, err := loaded.ContentEntity().Set("name", "second", true)
			assert.NoError(t, err)
			assert.Equal(t, 2, k.Save(loaded))
			k.Storage(id).ResetCache(nil)
			again := k.Load(id, int64(1))
			assert.Equal(t, "second", again.ContentEntity().FieldValue("name", "value"))
			res, err := k.Query(id, "AND").AccessCheck(false).Condition("name", "second", "", "").Execute(k.Ctx)
			assert.NoError(t, err)
			assert.Equal(t, 1, res.(*phparray.Array).Len())
			assert.NoError(t, k.Storage(id).Delete(k.Ctx, []entity.EntityInterface{again}))
			k.Storage(id).ResetCache(nil)
			if k.Load(id, int64(1)) != nil {
				t.Fatal("still loads after delete")
			}
		})
	}
}
