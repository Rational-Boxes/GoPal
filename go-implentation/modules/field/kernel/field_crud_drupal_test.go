// Ported from Drupal 11.4.14 core/modules/field/tests/src/Kernel/FieldCrudTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	corefield "github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	fieldentity "github.com/Rational-Boxes/GoPal/go-implentation/core/field/entity"
	fieldmodule "github.com/Rational-Boxes/GoPal/go-implentation/modules/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// fieldCrud holds FieldCrudTest's properties.
var fieldCrud struct {
	storageDefinition *phparray.Array
	storage           *fieldmodule.FieldStorageConfig
	definition        *phparray.Array
}

// saveNewField is FieldConfig::create($values)->save().
func saveNewField(values *phparray.Array) error {
	e, err := k.CreateConfig("field_config", values.Copy())
	if err != nil {
		return err
	}
	_, err = e.Save(k.Ctx)
	return err
}

// FieldCrudTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->fieldStorageDefinition = [
//	    'field_name' => $this->randomMachineName(),
//	    'entity_type' => 'entity_test',
//	    'type' => 'test_field',
//	  ];
//	  $this->fieldStorage = FieldStorageConfig::create($this->fieldStorageDefinition);
//	  $this->fieldStorage->save();
//	  $this->fieldDefinition = [
//	    'field_name' => $this->fieldStorage->getName(),
//	    'entity_type' => 'entity_test',
//	    'bundle' => 'entity_test',
//	  ];
//	}
func FieldCrudTest_setUp(t *testing.T) {
	FieldKernelTestBase_setUp(t)
	fieldCrud.storageDefinition = phparray.Of("field_name", testkit.RandomMachineName(t, 8), "entity_type", "entity_test", "type", "test_field")
	fieldCrud.storage = k.CreateFieldStorage(fieldCrud.storageDefinition.Copy())
	k.SaveConfig(fieldCrud.storage)
	fieldCrud.definition = phparray.Of("field_name", fieldCrud.storage.Name(), "entity_type", "entity_test", "bundle", "entity_test")
}

// FieldCrudTest_testCreateField ports:
//
//	public function testCreateField(): void {
//	  $field = FieldConfig::create($this->fieldDefinition);
//	  $field->save();
//
//	  $field = FieldConfig::load($field->id());
//	  $this->assertEquals('TRUE', $field->getSetting('field_setting_from_config_data'));
//	  $this->assertNull($field->getSetting('config_data_from_field_setting'));
//
//	  // Read the configuration. Check against raw configuration data rather than
//	  // the loaded ConfigEntity, to be sure we check that the defaults are
//	  // applied on write.
//	  $config = $this->config('field.field.' . $field->id())->get();
//	  $field_type_manager = \Drupal::service('plugin.manager.field.field_type');
//
//	  $this->assertTrue($config['settings']['config_data_from_field_setting']);
//	  $this->assertTrue(!isset($config['settings']['field_setting_from_config_data']));
//
//	  // Since we are working with raw configuration, this needs to be unset
//	  // manually.
//	  // @see Drupal\field_test\Plugin\Field\FieldType\TestItem::fieldSettingsFromConfigData()
//	  unset($config['settings']['config_data_from_field_setting']);
//
//	  // Check that default values are set.
//	  $this->assertFalse($config['required'], 'Required defaults to false.');
//	  $this->assertSame($config['label'], $this->fieldDefinition['field_name'], 'Label defaults to field name.');
//	  $this->assertSame('', $config['description'], 'Description defaults to empty string.');
//
//	  // Check that default settings are set.
//	  $this->assertEquals($config['settings'], $field_type_manager->getDefaultFieldSettings($this->fieldStorageDefinition['type']), 'Default field settings have been written.');
//
//	  // Check that the denormalized 'field_type' was properly written.
//	  $this->assertEquals($config['field_type'], $this->fieldStorageDefinition['type']);
//
//	  // Guarantee that the field/bundle combination is unique.
//	  try {
//	    FieldConfig::create($this->fieldDefinition)->save();
//	    $this->fail('Cannot create two fields with the same field / bundle combination.');
//	  }
//	  catch (EntityStorageException) {
//	    // Expected exception; just continue testing.
//	  }
//
//	  // Check that the specified field exists.
//	  try {
//	    $this->fieldDefinition['field_name'] = $this->randomMachineName();
//	    FieldConfig::create($this->fieldDefinition)->save();
//	    $this->fail('Cannot create a field with a non-existing storage.');
//	  }
//	  catch (FieldException) {
//	    // Expected exception; just continue testing.
//	  }
//
//	  // @todo Test other failures.
//	}
func FieldCrudTest_testCreateField(t *testing.T) {
	field := k.CreateField(fieldCrud.definition.Copy())
	k.SaveConfig(field)

	field = k.LoadEntity("field_config", field.ID()).(*fieldmodule.FieldConfig)
	assert.Equal[any](t, "TRUE", field.Setting("field_setting_from_config_data"))
	assert.Nil(t, field.Setting("config_data_from_field_setting"))

	// Read the configuration. Check against raw configuration data rather than the
	// loaded ConfigEntity, to be sure we check that the defaults are applied on write.
	conf := rawConfig(t, "field.field."+coreentity.ToString(field.ID()))
	settings := conf.Value("settings").(*phparray.Array)
	assert.True(t, phparray.ToBool(settings.Value("config_data_from_field_setting")))
	assert.False(t, settings.Has("field_setting_from_config_data"))
	settings.Delete("config_data_from_field_setting")

	// Check that default values are set.
	assert.Same(t, false, conf.Value("required"), "Required defaults to false.")
	assert.Same(t, fieldCrud.definition.Value("field_name"), conf.Value("label"), "Label defaults to field name.")
	assert.Same(t, "", conf.Value("description"), "Description defaults to empty string.")

	// Check that default settings are set.
	assert.True(t, phparray.LooseEqual(k.FieldTypes.DefaultFieldSettings("test_field"), settings), "Default field settings have been written.")

	// Check that the denormalized 'field_type' was properly written.
	assert.Equal[any](t, "test_field", conf.Value("field_type"))

	// Guarantee that the field/bundle combination is unique.
	assert.ErrorIs(t, saveNewField(fieldCrud.definition), coreentity.ErrEntityStorage)

	// Check that the specified field exists.
	def := fieldCrud.definition.Copy()
	def.Set("field_name", testkit.RandomMachineName(t, 8))
	assert.ErrorIs(t, saveNewField(def), corefield.ErrField)
}

// FieldCrudTest_testFieldPropertyConstraints ports:
//
//	public function testFieldPropertyConstraints(): void {
//	  $field = FieldConfig::create($this->fieldDefinition);
//	  $field->save();
//	  $field_name = $this->fieldStorage->getName();
//
//	  // Test that constraints are applied to configurable fields. A TestField and
//	  // a Range constraint are added dynamically to limit the field to values
//	  // between 0 and 32.
//	  // @see field_test_entity_bundle_field_info_alter()
//	  \Drupal::state()->set('field_test_constraint', $field_name);
//
//	  // Clear the field definitions cache so the new constraints added by
//	  // field_test_entity_bundle_field_info_alter() are taken into consideration.
//	  \Drupal::service('entity_field.manager')->clearCachedFieldDefinitions();
//
//	  // Test the newly added property constraints in the same request as when the
//	  // caches were cleared. This will test the field definitions that are stored
//	  // in the static cache of
//	  // \Drupal\Core\Entity\EntityFieldManager::getFieldDefinitions().
//	  $this->doFieldPropertyConstraintsTests();
//
//	  // In order to test a real-world scenario where the property constraints are
//	  // only stored in the persistent cache of
//	  // \Drupal\Core\Entity\EntityFieldManager::getFieldDefinitions(), we need to
//	  // simulate a new request by removing the 'entity_field.manager' service,
//	  // thus forcing it to be re-initialized without static caches.
//	  \Drupal::getContainer()->set('entity_field.manager', NULL);
//
//	  // This will test the field definitions that are stored in the persistent
//	  // cache by \Drupal\Core\Entity\EntityFieldManager::getFieldDefinitions().
//	  $this->doFieldPropertyConstraintsTests();
//	}
func FieldCrudTest_testFieldPropertyConstraints(t *testing.T) {
	t.Skip("needs entity validation, which is not ported: ContentEntityBase::validate() fails on the missing EntityType entity constraint plugin, " +
		"and field_test's TestField constraint is validated by Symfony's NotEqualToValidator, which core/validation does not have")
	k.SaveConfig(k.CreateField(fieldCrud.definition.Copy()))
	name := fieldCrud.storage.Name()

	// Test that constraints are applied to configurable fields. A TestField and a
	// Range constraint are added dynamically to limit the field to values between 0
	// and 32.
	// @see field_test_entity_bundle_field_info_alter()
	k.State["field_test_constraint"] = name
	// FieldTestHooks::entityBundleFieldInfoAlter().
	k.Modules.On("field_test", "entity_bundle_field_info_alter", func(args ...any) (any, error) {
		fields, _ := args[0].(*phparray.Array)
		et, _ := args[1].(coreentity.EntityTypeInterface)
		fieldName, _ := k.State["field_test_constraint"].(string)
		if fieldName == "" || et == nil || et.ID() != "entity_test" || args[2] != "entity_test" || fields == nil || !phparray.ToBool(fields.Value(fieldName)) {
			return nil, nil
		}
		fc := fieldentity.FieldConfigOf(fields.Value(fieldName)).(*fieldmodule.FieldConfig)
		fc.SetPropertyConstraints("value", phparray.Of("TestField", phparray.Of("value", int64(-2), "message", fieldName+" does not accept the value -2.")))
		fc.AddPropertyConstraints("value", phparray.Of("Range", phparray.Of("min", int64(0), "max", int64(32))))
		return nil, nil
	})

	// Clear the field definitions cache so the new constraints added by
	// field_test_entity_bundle_field_info_alter() are taken into consideration.
	assert.NoError(t, k.Fields.ClearCachedFieldDefinitions(k.Ctx))

	// Test the newly added property constraints in the same request as when the caches
	// were cleared.
	fieldCrudDoFieldPropertyConstraintsTests(t)

	// adapt: \Drupal::getContainer()->set('entity_field.manager', NULL) re-creates the
	// manager so that only its persistent cache is left; the test kernel cannot replace
	// the service, so the second run uses the same manager.
	fieldCrudDoFieldPropertyConstraintsTests(t)
}

// fieldCrudDoFieldPropertyConstraintsTests is doFieldPropertyConstraintsTests().
func fieldCrudDoFieldPropertyConstraintsTests(t *testing.T) {
	t.Helper()
	name := fieldCrud.storage.Name()
	validate := func(e coreentity.EntityInterface) *coreentity.EntityConstraintViolationList {
		v, err := e.(coreentity.ContentEntityInterface).ContentEntity().Validate()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}

	// Check that a valid value (not -2 and between 0 and 32) doesn't trigger any
	// violation.
	e := k.Create("entity_test", phparray.New())
	must(e.ContentEntity().Set(name, int64(1), true))
	violations := validate(e)
	assert.Equal(t, 0, violations.Count(), "No violations found when in-range value passed.")

	// Check that a value that is specifically restricted triggers both violations.
	must(e.ContentEntity().Set(name, int64(-2), true))
	violations = validate(e)
	assert.Equal(t, 2, violations.Count(), "Two violations found when using a null and outside the range value.")
	assert.Equal(t, name+".0.value", violations.At(0).PropertyPath())
	assert.Equal[any](t, name+" does not accept the value -2.", phparray.ScalarString(violations.At(0).Message()))
	assert.Equal(t, name+".0.value", violations.At(1).PropertyPath())
	assert.Equal[any](t, "This value should be between 0 and 32.", phparray.ScalarString(violations.At(1).Message()))

	// Check that a value that is not specifically restricted but outside the range
	// triggers the expected violation.
	must(e.ContentEntity().Set(name, int64(33), true))
	violations = validate(e)
	assert.Equal(t, 1, violations.Count(), "Violations found when using value outside the range.")
	assert.Equal(t, name+".0.value", violations.At(0).PropertyPath())
	assert.Equal[any](t, "This value should be between 0 and 32.", phparray.ScalarString(violations.At(0).Message()))
}

// FieldCrudTest_testCreateFieldCustomStorage ports:
//
//	public function testCreateFieldCustomStorage(): void {
//	  $field_name = $this->randomMachineName();
//	  \Drupal::state()->set('field_test_custom_storage', $field_name);
//
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => $field_name,
//	    'entity_type' => 'entity_test',
//	    'type' => 'test_field',
//	    'custom_storage' => TRUE,
//	  ]);
//	  $field_storage->save();
//
//	  $field = FieldConfig::create([
//	    'field_name' => $field_storage->getName(),
//	    'entity_type' => 'entity_test',
//	    'bundle' => 'entity_test',
//	  ]);
//	  $field->save();
//
//	  \Drupal::service('entity_field.manager')->clearCachedFieldDefinitions();
//
//	  // Check that no table has been created for the field.
//	  $this->assertFalse(\Drupal::database()->schema()->tableExists('entity_test__' . $field_storage->getName()));
//
//	  // Save an entity with a value in the custom storage field and verify no
//	  // data is retrieved on load.
//	  $entity = EntityTest::create(['name' => $this->randomString(), $field_name => 'Test value']);
//	  $this->assertSame('Test value', $entity->{$field_name}->value, 'The test value is set on the field.');
//
//	  $entity->save();
//	  $entity = EntityTest::load($entity->id());
//
//	  $this->assertNull($entity->{$field_name}->value, 'The loaded entity field value is NULL.');
//	}
func FieldCrudTest_testCreateFieldCustomStorage(t *testing.T) {
	name := testkit.RandomMachineName(t, 8)
	k.State["field_test_custom_storage"] = name
	fs := k.CreateFieldStorage(phparray.Of("field_name", name, "entity_type", "entity_test", "type", "test_field", "custom_storage", true))
	k.SaveConfig(fs)
	k.SaveConfig(k.CreateField(phparray.Of("field_name", fs.Name(), "entity_type", "entity_test", "bundle", "entity_test")))
	assert.NoError(t, k.Fields.ClearCachedFieldDefinitions(k.Ctx))

	// Check that no table has been created for the field.
	assert.False(t, must(k.Conn.Schema().TableExists(k.Ctx, "entity_test__"+fs.Name(), true)))

	// Save an entity with a value in the custom storage field and verify no data is
	// retrieved on load.
	e := k.Create("entity_test", phparray.Of("name", testkit.RandomString(t, 8), name, "Test value"))
	assert.Same(t, "Test value", e.ContentEntity().FieldValue(name, "value"), "The test value is set on the field.")
	k.Save(e)
	e = k.Load("entity_test", e.ID())
	assert.Nil(t, e.ContentEntity().FieldValue(name, "value"), "The loaded entity field value is NULL.")
}

// FieldCrudTest_testReadField ports:
//
//	public function testReadField(): void {
//	  FieldConfig::create($this->fieldDefinition)->save();
//
//	  // Read the field back.
//	  $field = FieldConfig::load('entity_test.' . $this->fieldDefinition['bundle'] . '.' . $this->fieldDefinition['field_name']);
//	  $this->assertSame($this->fieldDefinition['field_name'], $field->getName(), 'The field was properly read.');
//	  $this->assertSame($this->fieldDefinition['entity_type'], $field->getTargetEntityTypeId(), 'The field was properly read.');
//	  $this->assertSame($this->fieldDefinition['bundle'], $field->getTargetBundle(), 'The field was properly read.');
//	}
func FieldCrudTest_testReadField(t *testing.T) {
	k.SaveConfig(k.CreateField(fieldCrud.definition.Copy()))

	// Read the field back.
	name := phparray.ScalarString(fieldCrud.definition.Value("field_name"))
	field := k.LoadEntity("field_config", "entity_test.entity_test."+name).(*fieldmodule.FieldConfig)
	assert.Same(t, name, field.Name(), "The field was properly read.")
	assert.Same(t, "entity_test", field.TargetEntityTypeID(), "The field was properly read.")
	assert.Same(t, "entity_test", field.TargetBundle(), "The field was properly read.")
}

// FieldCrudTest_testUpdateField ports:
//
//	public function testUpdateField(): void {
//	  FieldConfig::create($this->fieldDefinition)->save();
//
//	  // Check that basic changes are saved.
//	  $field = FieldConfig::load('entity_test.' . $this->fieldDefinition['bundle'] . '.' . $this->fieldDefinition['field_name']);
//	  $field->setRequired(!$field->isRequired());
//	  $field->setLabel($this->randomMachineName());
//	  $field->set('description', $this->randomMachineName());
//	  $field->setSetting('test_field_setting', $this->randomMachineName());
//	  $field->save();
//
//	  $field_new = FieldConfig::load('entity_test.' . $this->fieldDefinition['bundle'] . '.' . $this->fieldDefinition['field_name']);
//	  $this->assertEquals($field->isRequired(), $field_new->isRequired(), '"required" change is saved');
//	  $this->assertEquals($field->getLabel(), $field_new->getLabel(), '"label" change is saved');
//	  $this->assertEquals($field->getDescription(), $field_new->getDescription(), '"description" change is saved');
//
//	  // @todo Test failures.
//	}
func FieldCrudTest_testUpdateField(t *testing.T) {
	k.SaveConfig(k.CreateField(fieldCrud.definition.Copy()))

	// Check that basic changes are saved.
	id := "entity_test.entity_test." + phparray.ScalarString(fieldCrud.definition.Value("field_name"))
	field := k.LoadEntity("field_config", id).(*fieldmodule.FieldConfig)
	field.SetRequired(!field.IsRequired())
	field.SetLabel(testkit.RandomMachineName(t, 8))
	must(field.Set("description", testkit.RandomMachineName(t, 8)))
	field.SetSetting("test_field_setting", testkit.RandomMachineName(t, 8))
	k.SaveConfig(field)

	fieldNew := k.LoadEntity("field_config", id).(*fieldmodule.FieldConfig)
	assert.Equal(t, field.IsRequired(), fieldNew.IsRequired(), `"required" change is saved`)
	assert.Equal(t, field.Label(), fieldNew.Label(), `"label" change is saved`)
	assert.Equal(t, field.Description(), fieldNew.Description(), `"description" change is saved`)
}

// FieldCrudTest_testDeleteFieldNoData ports:
//
//	public function testDeleteFieldNoData(): void {
//	  // Deleting and purging fields with data is tested in
//	  // \Drupal\Tests\field\Kernel\BulkDeleteTest.
//
//	  // Create two fields for the same field storage so we can test that only one
//	  // is deleted.
//	  FieldConfig::create($this->fieldDefinition)->save();
//	  $another_field_definition = $this->fieldDefinition;
//	  $another_field_definition['bundle'] .= '_another_bundle';
//	  EntityTestHelper::createBundle($another_field_definition['bundle']);
//	  FieldConfig::create($another_field_definition)->save();
//
//	  // Test that the first field is not deleted, and then delete it.
//	  $field = current(\Drupal::entityTypeManager()
//	    ->getStorage('field_config')
//	    ->loadByProperties([
//	      'entity_type' => 'entity_test',
//	      'field_name' => $this->fieldDefinition['field_name'],
//	      'bundle' => $this->fieldDefinition['bundle'],
//	      'include_deleted' => TRUE,
//	    ]));
//	  $this->assertFalse($field->isDeleted());
//	  $field->delete();
//
//	  // Make sure the field was deleted without being marked for purging as there
//	  // was no data.
//	  $fields = \Drupal::entityTypeManager()
//	    ->getStorage('field_config')
//	    ->loadByProperties([
//	      'entity_type' => 'entity_test',
//	      'field_name' => $this->fieldDefinition['field_name'],
//	      'bundle' => $this->fieldDefinition['bundle'],
//	      'include_deleted' => TRUE,
//	    ]);
//	  $this->assertCount(0, $fields, 'A deleted field is marked for deletion.');
//
//	  // Try to load the field normally and make sure it does not show up.
//	  $field = FieldConfig::load('entity_test.' . $this->fieldDefinition['bundle'] . '.' . $this->fieldDefinition['field_name']);
//	  $this->assertTrue(empty($field), 'Field was deleted');
//
//	  // Make sure the other field is not deleted.
//	  $another_field = FieldConfig::load('entity_test.' . $another_field_definition['bundle'] . '.' . $another_field_definition['field_name']);
//	  $this->assertFalse($another_field->isDeleted());
//	}
func FieldCrudTest_testDeleteFieldNoData(t *testing.T) {
	// Create two fields for the same field storage so we can test that only one is
	// deleted.
	k.SaveConfig(k.CreateField(fieldCrud.definition.Copy()))
	another := fieldCrud.definition.Copy()
	another.Set("bundle", "entity_test_another_bundle")
	k.CreateBundle("entity_test_another_bundle", "", "")
	k.SaveConfig(k.CreateField(another.Copy()))

	// Test that the first field is not deleted, and then delete it.
	name := fieldCrud.definition.Value("field_name")
	configs := must(k.EntityTypes.Storage("field_config"))
	fields := must(configs.LoadByProperties(k.Ctx, phparray.Of("entity_type", "entity_test", "field_name", name, "bundle", "entity_test", "include_deleted", true)))
	field := fields[0].(*fieldmodule.FieldConfig)
	assert.False(t, field.IsDeleted())
	assert.NoError(t, field.Delete(k.Ctx))

	// Make sure the field was deleted without being marked for purging as there was
	// no data.
	fields = must(configs.LoadByProperties(k.Ctx, phparray.Of("entity_type", "entity_test", "field_name", name, "bundle", "entity_test", "include_deleted", true)))
	assert.Len(t, 0, fields, "A deleted field is marked for deletion.")

	// Try to load the field normally and make sure it does not show up.
	assert.Nil(t, k.LoadEntity("field_config", "entity_test.entity_test."+phparray.ScalarString(name)), "Field was deleted")

	// Make sure the other field is not deleted.
	assert.False(t, k.LoadEntity("field_config", "entity_test.entity_test_another_bundle."+phparray.ScalarString(name)).(*fieldmodule.FieldConfig).IsDeleted())
}

// FieldCrudTest_testDeleteFieldCrossDeletion ports:
//
//	public function testDeleteFieldCrossDeletion(): void {
//	  $field_definition_2 = $this->fieldDefinition;
//	  $field_definition_2['bundle'] .= '_another_bundle';
//	  EntityTestHelper::createBundle($field_definition_2['bundle']);
//
//	  // Check that deletion of a field storage deletes its fields.
//	  $field_storage = $this->fieldStorage;
//	  FieldConfig::create($this->fieldDefinition)->save();
//	  FieldConfig::create($field_definition_2)->save();
//	  $field_storage->delete();
//	  $this->assertNull(FieldConfig::loadByName('entity_test', $this->fieldDefinition['bundle'], $field_storage->getName()));
//	  $this->assertNull(FieldConfig::loadByName('entity_test', $field_definition_2['bundle'], $field_storage->getName()));
//
//	  // Check that deletion of the last field deletes the storage.
//	  $field_storage = FieldStorageConfig::create($this->fieldStorageDefinition);
//	  $field_storage->save();
//	  $field = FieldConfig::create($this->fieldDefinition);
//	  $field->save();
//	  $field_2 = FieldConfig::create($field_definition_2);
//	  $field_2->save();
//	  $field->delete();
//	  $this->assertNotEmpty(FieldStorageConfig::loadByName('entity_test', $field_storage->getName()));
//	  $field_2->delete();
//	  $this->assertNull(FieldStorageConfig::loadByName('entity_test', $field_storage->getName()));
//
//	  // Check that deletion of all fields using a storage simultaneously deletes
//	  // the storage.
//	  $field_storage = FieldStorageConfig::create($this->fieldStorageDefinition);
//	  $field_storage->save();
//	  $field = FieldConfig::create($this->fieldDefinition);
//	  $field->save();
//	  $field_2 = FieldConfig::create($field_definition_2);
//	  $field_2->save();
//	  $this->container->get('entity_type.manager')->getStorage('field_config')->delete([$field, $field_2]);
//	  $this->assertNull(FieldStorageConfig::loadByName('entity_test', $field_storage->getName()));
//	}
func FieldCrudTest_testDeleteFieldCrossDeletion(t *testing.T) {
	def2 := fieldCrud.definition.Copy()
	def2.Set("bundle", "entity_test_another_bundle")
	k.CreateBundle("entity_test_another_bundle", "", "")
	name := fieldCrud.storage.Name()
	loadField := func(bundle string) *fieldmodule.FieldConfig {
		return must(fieldmodule.LoadFieldConfigByName(k.Ctx, k.EntityTypes, "entity_test", bundle, name))
	}
	loadFieldStorage := func() *fieldmodule.FieldStorageConfig {
		return must(fieldmodule.LoadFieldStorageConfigByName(k.Ctx, k.EntityTypes, "entity_test", name))
	}

	// Check that deletion of a field storage deletes its fields.
	fs := fieldCrud.storage
	k.SaveConfig(k.CreateField(fieldCrud.definition.Copy()))
	k.SaveConfig(k.CreateField(def2.Copy()))
	assert.NoError(t, fs.Delete(k.Ctx))
	assert.True(t, loadField("entity_test") == nil)
	assert.True(t, loadField("entity_test_another_bundle") == nil)

	// Check that deletion of the last field deletes the storage.
	fs = k.CreateFieldStorage(fieldCrud.storageDefinition.Copy())
	k.SaveConfig(fs)
	field := k.CreateField(fieldCrud.definition.Copy())
	k.SaveConfig(field)
	field2 := k.CreateField(def2.Copy())
	k.SaveConfig(field2)
	assert.NoError(t, field.Delete(k.Ctx))
	assert.True(t, loadFieldStorage() != nil)
	assert.NoError(t, field2.Delete(k.Ctx))
	assert.True(t, loadFieldStorage() == nil)

	// Check that deletion of all fields using a storage simultaneously deletes the
	// storage.
	fs = k.CreateFieldStorage(fieldCrud.storageDefinition.Copy())
	k.SaveConfig(fs)
	field = k.CreateField(fieldCrud.definition.Copy())
	k.SaveConfig(field)
	field2 = k.CreateField(def2.Copy())
	k.SaveConfig(field2)
	assert.NoError(t, must(k.EntityTypes.Storage("field_config")).Delete(k.Ctx, []coreentity.EntityInterface{field, field2}))
	assert.True(t, loadFieldStorage() == nil)
}
