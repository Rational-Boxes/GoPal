// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Field/FieldStorageCreateCheckTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"testing"
)

// FieldStorageCreateCheckTest_testFieldStorageCreateCheck ports:
//
//	public function testFieldStorageCreateCheck(): void {
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('Creating the "entity_test.field_test" field storage definition without the entity schema "entity_test" being installed is not allowed.');
//
//	  FieldStorageConfig::create([
//	    'field_name' => 'field_test',
//	    'entity_type' => 'entity_test',
//	    'type' => 'integer',
//	  ])->save();
//	}
func FieldStorageCreateCheckTest_testFieldStorageCreateCheck(t *testing.T) {
	fs, err := k.CreateConfig("field_storage_config", phparray.Of(
		"field_name", "field_test",
		"entity_type", "entity_test",
		"type", "integer",
	))
	if !assert.NoError(t, err) {
		return
	}
	_, err = fs.Save(k.Ctx)
	assert.ErrorIs(t, err, coreentity.ErrLogic)
	assert.ErrorContains(t, err, `Creating the "entity_test.field_test" field storage definition without the entity schema "entity_test" being installed is not allowed.`)
}
