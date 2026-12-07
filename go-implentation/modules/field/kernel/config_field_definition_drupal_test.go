// Ported from Drupal 11.4.14 core/modules/field/tests/src/Kernel/ConfigFieldDefinitionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	fieldmodule "github.com/Rational-Boxes/GoPal/go-implentation/modules/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ConfigFieldDefinitionTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // Create a field and a storage of type 'test_field', on the 'entity_test'
//	  // entity type.
//	  $this->entityType = 'entity_test';
//	  $this->bundle = 'entity_test';
//	  $this->createFieldWithStorage('', $this->entityType, $this->bundle);
//
//	  // Create a second field on 'entity_test_rev'.
//	  $this->installEntitySchema('entity_test_rev');
//	  $this->createFieldWithStorage('_rev', 'entity_test_rev', 'entity_test_rev');
//	}
func ConfigFieldDefinitionTest_setUp(t *testing.T) {
	FieldKernelTestBase_setUp(t)
	k.CreateFieldWithStorage("", "entity_test", "entity_test")
	k.InstallEntitySchema("entity_test_rev")
	k.CreateFieldWithStorage("_rev", "entity_test_rev", "entity_test_rev")
}

// ConfigFieldDefinitionTest_testBundleFieldDefinition ports:
//
//	public function testBundleFieldDefinition(): void {
//	  $definitions = \Drupal::service('entity_field.manager')->getFieldDefinitions($this->entityType, $this->bundle);
//	  $this->assertTrue(isset($definitions[$this->fieldTestData->field->getName()]));
//	  $this->assertInstanceOf(FieldDefinitionInterface::class, $definitions[$this->fieldTestData->field->getName()]);
//	  // Make sure fields on other entity types are not exposed.
//	  $this->assertFalse(isset($definitions[$this->fieldTestData->field_rev->getName()]));
//	}
func ConfigFieldDefinitionTest_testBundleFieldDefinition(t *testing.T) {
	definitions := must(k.Fields.FieldDefinitions(k.Ctx, "entity_test", "entity_test"))
	name := k.FieldTestData["field"].(*fieldmodule.FieldConfig).Name()
	assert.True(t, definitions.Has(name))
	_, ok := definitions.Value(name).(field.FieldDefinitionInterface)
	assert.True(t, ok)
	// Make sure fields on other entity types are not exposed.
	assert.False(t, definitions.Has(k.FieldTestData["field_rev"].(*fieldmodule.FieldConfig).Name()))
}

// ConfigFieldDefinitionTest_testFieldStorageDefinition ports:
//
//	public function testFieldStorageDefinition(): void {
//	  $field_storage_definitions = \Drupal::service('entity_field.manager')->getFieldStorageDefinitions($this->entityType);
//	  $this->assertTrue(isset($field_storage_definitions[$this->fieldTestData->field->getName()]));
//	  $this->assertInstanceOf(FieldStorageDefinitionInterface::class, $field_storage_definitions[$this->fieldTestData->field->getName()]);
//	  // Make sure storages on other entity types are not exposed.
//	  $this->assertFalse(isset($field_storage_definitions[$this->fieldTestData->field_rev->getName()]));
//	}
func ConfigFieldDefinitionTest_testFieldStorageDefinition(t *testing.T) {
	definitions := must(k.Fields.FieldStorageDefinitions(k.Ctx, "entity_test"))
	name := k.FieldTestData["field"].(*fieldmodule.FieldConfig).Name()
	assert.True(t, definitions.Has(name))
	_, ok := definitions.Value(name).(field.FieldStorageDefinitionInterface)
	assert.True(t, ok)
	// Make sure storages on other entity types are not exposed.
	assert.False(t, definitions.Has(k.FieldTestData["field_rev"].(*fieldmodule.FieldConfig).Name()))
}
