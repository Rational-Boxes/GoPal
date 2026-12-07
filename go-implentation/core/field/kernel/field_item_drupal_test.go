// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Field/FieldItemTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/entitytest"
	corefield "github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"strings"
	"testing"
)

// FieldItemTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->container->get('state')->set('entity_test.field_test_item', TRUE);
//	  $this->entityTypeManager->clearCachedDefinitions();
//
//	  $entity_type_id = 'entity_test_mulrev';
//	  $this->installEntitySchema($entity_type_id);
//
//	  $this->fieldName = $this->randomMachineName();
//
//	  FieldStorageConfig::create([
//	    'field_name' => $this->fieldName,
//	    'type' => 'field_test',
//	    'entity_type' => $entity_type_id,
//	    'cardinality' => 1,
//	  ])->save();
//
//	  FieldConfig::create([
//	    'entity_type' => $entity_type_id,
//	    'field_name' => $this->fieldName,
//	    'bundle' => $entity_type_id,
//	    'label' => 'Test field',
//	  ])->save();
//
//	  $this->entityTypeManager->clearCachedDefinitions();
//	  $definitions = \Drupal::service('entity_field.manager')->getFieldStorageDefinitions($entity_type_id);
//	  $this->assertNotEmpty($definitions[$this->fieldName]);
//	}
func FieldItemTest_setUp(t *testing.T) {
	EntityKernelTestBase_setUp(t)

	// adapt: the entity_test.field_test_item state flag makes entity_test's
	// hook_entity_base_field_info() add the field_test_item base field to
	// entity_test_mulrev; Gopal's entity_test reads the additional base fields from
	// entitytest.AdditionalBaseFields, so the field is put there.
	entitytest.AdditionalBaseFields["entity_test_mulrev"] = phparray.Of("field_test_item",
		corefield.CreateBaseFieldDefinition(k.FieldTypes, "field_test").
			SetLabel("Field test").
			SetDescription("A field test.").
			SetRevisionable(true).
			SetTranslatable(true))
	t.Cleanup(func() { delete(entitytest.AdditionalBaseFields, "entity_test_mulrev") })
	k.ResetCaches()

	entityTypeID := "entity_test_mulrev"
	k.InstallEntitySchema(entityTypeID)

	fieldItemTestFieldName = testkit.RandomMachineName(t, 8)

	k.SaveConfig(k.CreateFieldStorage(phparray.Of(
		"field_name", fieldItemTestFieldName,
		"type", "field_test",
		"entity_type", entityTypeID,
		"cardinality", int64(1),
	)))

	k.SaveConfig(k.CreateField(phparray.Of(
		"entity_type", entityTypeID,
		"field_name", fieldItemTestFieldName,
		"bundle", entityTypeID,
		"label", "Test field",
	)))

	k.EntityTypes.ClearCachedDefinitions()
	definitions := must(k.Fields.FieldStorageDefinitions(k.Ctx, entityTypeID))
	assert.True(t, phparray.ToBool(definitions.Value(fieldItemTestFieldName)))
}

// FieldItemTest_testSaveWorkflow ports:
//
//	public function testSaveWorkflow(): void {
//	  $entity = EntityTestMulRev::create([
//	    'name' => $this->randomString(),
//	    'field_test_item' => $this->randomString(),
//	    $this->fieldName => $this->randomString(),
//	  ]);
//
//	  // Save a new entity and verify that the initial field value is overwritten
//	  // with a value containing the entity id, which implies a resave. Check that
//	  // the entity data structure and the stored values match.
//	  $this->assertSavedFieldItemValue($entity, "field_test:{$this->fieldName}:1:1");
//
//	  // Update the entity and verify that the field value is overwritten on
//	  // presave if it is not resaved.
//	  $this->assertSavedFieldItemValue($entity, 'overwritten');
//
//	  // Flag the field value as needing to be resaved and verify it actually is.
//	  $entity->field_test_item->value = $entity->{$this->fieldName}->value = 'resave';
//	  $this->assertSavedFieldItemValue($entity, "field_test:{$this->fieldName}:1:3");
//	}
func FieldItemTest_testSaveWorkflow(t *testing.T) {
	entity := k.Create("entity_test_mulrev", phparray.Of(
		"name", testkit.RandomString(t, 8),
		"field_test_item", testkit.RandomString(t, 8),
		fieldItemTestFieldName, testkit.RandomString(t, 8),
	))

	// Save a new entity and verify that the initial field value is overwritten
	// with a value containing the entity id, which implies a resave. Check that
	// the entity data structure and the stored values match.
	assertSavedFieldItemValue(t, entity, "field_test:"+fieldItemTestFieldName+":1:1")

	// Update the entity and verify that the field value is overwritten on
	// presave if it is not resaved.
	assertSavedFieldItemValue(t, entity, "overwritten")

	// Flag the field value as needing to be resaved and verify it actually is.
	assert.NoError(t, must(entity.ContentEntity().Get(fieldItemTestFieldName)).SetProperty("value", "resave"))
	assert.NoError(t, must(entity.ContentEntity().Get("field_test_item")).SetProperty("value", "resave"))
	assertSavedFieldItemValue(t, entity, "field_test:"+fieldItemTestFieldName+":1:3")
}

// FieldItemTest_testGetLabel ports:
//
//	public function testGetLabel(): void {
//	  $data_definition = \Drupal::service('typed_data_manager')->createDataDefinition('field_item:string');
//	  $this->assertEquals('Short text', $data_definition->getLabel());
//
//	  $label = 'Foo bar';
//	  $data_definition->setLabel($label);
//	  $this->assertEquals($label, $data_definition->getLabel());
//	}
func FieldItemTest_testGetLabel(t *testing.T) {
	dataDefinition := must(k.TypedData.CreateDataDefinition("field_item:string"))
	assert.Equal(t, "Short text", phparray.ScalarString(dataDefinition.Label()))

	label := "Foo bar"
	dataDefinition.(interface {
		SetLabel(any) typeddata.DataDefinitionInterface
	}).SetLabel(label)
	assert.Equal(t, label, phparray.ScalarString(dataDefinition.Label()))
}

// fieldItemTestFieldName is FieldItemTest::$fieldName.
var fieldItemTestFieldName string

// assertSavedFieldItemValue is assertSavedFieldItemValue(): the entity is saved as a new
// revision, and the field values of it and of its reloaded copy are checked.
func assertSavedFieldItemValue(t *testing.T, entity coreentity.ContentEntityInterface, expectedValue string) {
	t.Helper()
	assert.NoError(t, entity.ContentEntity().SetNewRevision(true))
	k.Save(entity)
	baseFieldExpectedValue := strings.ReplaceAll(expectedValue, fieldItemTestFieldName, "field_test_item")
	assert.Equal[any](t, baseFieldExpectedValue, entity.ContentEntity().FieldValue("field_test_item", "value"))
	assert.Equal[any](t, expectedValue, entity.ContentEntity().FieldValue(fieldItemTestFieldName, "value"))
	// $this->reloadEntity($entity).
	k.Storage(entity.EntityTypeID()).ResetCache([]any{entity.ID()})
	entity = k.Load(entity.EntityTypeID(), entity.ID())
	assert.Equal[any](t, baseFieldExpectedValue, entity.ContentEntity().FieldValue("field_test_item", "value"))
	assert.Equal[any](t, expectedValue, entity.ContentEntity().FieldValue(fieldItemTestFieldName, "value"))
}
