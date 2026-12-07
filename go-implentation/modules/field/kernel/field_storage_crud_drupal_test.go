// Ported from Drupal 11.4.14 core/modules/field/tests/src/Kernel/FieldStorageCrudTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"math/rand/v2"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	corefield "github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	fieldmodule "github.com/Rational-Boxes/GoPal/go-implentation/modules/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/field/fieldtest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// loadStorage is FieldStorageConfig::load($id).
func loadStorage(t *testing.T, id string) *fieldmodule.FieldStorageConfig {
	t.Helper()
	e, _ := k.LoadEntity("field_storage_config", id).(*fieldmodule.FieldStorageConfig)
	return e
}

// rawConfig is $this->config($name)->get().
func rawConfig(t *testing.T, name string) *phparray.Array {
	t.Helper()
	c := must(k.ConfigFactory.Get(k.Ctx, name))
	a, _ := c.Get("").(*phparray.Array)
	if a == nil {
		return phparray.New()
	}
	return a.Copy()
}

// saveNewStorage is FieldStorageConfig::create($values)->save(): the exception either
// throws.
func saveNewStorage(values *phparray.Array) error {
	e, err := k.CreateConfig("field_storage_config", values.Copy())
	if err != nil {
		return err
	}
	_, err = e.Save(k.Ctx)
	return err
}

// FieldStorageCrudTest_testCreate ports:
//
//	public function testCreate(): void {
//	  $field_storage_definition = [
//	    'field_name' => 'field_2',
//	    'entity_type' => 'entity_test',
//	    'type' => 'test_field',
//	  ];
//	  FieldTestHelper::memorize();
//	  $field_storage = FieldStorageConfig::create($field_storage_definition);
//	  $field_storage->save();
//
//	  $field_storage = FieldStorageConfig::load($field_storage->id());
//	  $this->assertEquals('TRUE', $field_storage->getSetting('storage_setting_from_config_data'));
//	  $this->assertNull($field_storage->getSetting('config_data_from_storage_setting'));
//
//	  $mem = FieldTestHelper::memorize();
//	  $this->assertSame($field_storage_definition['field_name'], $mem['Drupal\field_test\Hook\FieldTestHooks::fieldStorageConfigCreate'][0][0]->getName(), 'hook_entity_create() called with correct arguments.');
//	  $this->assertSame($field_storage_definition['type'], $mem['Drupal\field_test\Hook\FieldTestHooks::fieldStorageConfigCreate'][0][0]->getType(), 'hook_entity_create() called with correct arguments.');
//
//	  // Read the configuration. Check against raw configuration data rather than
//	  // the loaded ConfigEntity, to be sure we check that the defaults are
//	  // applied on write.
//	  $field_storage_config = $this->config('field.storage.' . $field_storage->id())->get();
//
//	  $this->assertTrue($field_storage_config['settings']['config_data_from_storage_setting']);
//	  $this->assertTrue(!isset($field_storage_config['settings']['storage_setting_from_config_data']));
//
//	  // Since we are working with raw configuration, this needs to be unset
//	  // manually.
//	  // @see Drupal\field_test\Plugin\Field\FieldType\TestItem::storageSettingsFromConfigData()
//	  unset($field_storage_config['settings']['config_data_from_storage_setting']);
//
//	  // Ensure that basic properties are preserved.
//	  $this->assertEquals($field_storage_definition['field_name'], $field_storage_config['field_name'], 'The field name is properly saved.');
//	  $this->assertEquals($field_storage_definition['entity_type'], $field_storage_config['entity_type'], 'The field entity type is properly saved.');
//	  $this->assertEquals($field_storage_definition['entity_type'] . '.' . $field_storage_definition['field_name'], $field_storage_config['id'], 'The field id is properly saved.');
//	  $this->assertEquals($field_storage_definition['type'], $field_storage_config['type'], 'The field type is properly saved.');
//
//	  // Ensure that cardinality defaults to 1.
//	  $this->assertEquals(1, $field_storage_config['cardinality'], 'Cardinality defaults to 1.');
//
//	  // Ensure that default settings are present.
//	  $field_type_manager = \Drupal::service('plugin.manager.field.field_type');
//	  $this->assertEquals($field_type_manager->getDefaultStorageSettings($field_storage_definition['type']), $field_storage_config['settings'], 'Default storage settings have been written.');
//
//	  // Guarantee that the name is unique.
//	  try {
//	    FieldStorageConfig::create($field_storage_definition)->save();
//	    $this->fail('Cannot create two fields with the same name.');
//	  }
//	  catch (\Exception $e) {
//	    $this->assertInstanceOf(EntityStorageException::class, $e);
//	  }
//
//	  // Check that field type is required.
//	  try {
//	    $field_storage_definition = [
//	      'field_name' => 'field_1',
//	      'entity_type' => 'entity_type',
//	    ];
//	    FieldStorageConfig::create($field_storage_definition)->save();
//	    $this->fail('Cannot create a field with no type.');
//	  }
//	  catch (\Exception $e) {
//	    $this->assertInstanceOf(FieldException::class, $e);
//	  }
//
//	  // Check that field name is required.
//	  try {
//	    $field_storage_definition = [
//	      'type' => 'test_field',
//	      'entity_type' => 'entity_test',
//	    ];
//	    FieldStorageConfig::create($field_storage_definition)->save();
//	    $this->fail('Cannot create an unnamed field.');
//	  }
//	  catch (\Exception $e) {
//	    $this->assertInstanceOf(FieldException::class, $e);
//	  }
//	  // Check that entity type is required.
//	  try {
//	    $field_storage_definition = [
//	      'field_name' => 'test_field',
//	      'type' => 'test_field',
//	    ];
//	    FieldStorageConfig::create($field_storage_definition)->save();
//	    $this->fail('Cannot create a field without an entity type.');
//	  }
//	  catch (\Exception $e) {
//	    $this->assertInstanceOf(FieldException::class, $e);
//	  }
//
//	  // Check that field name must start with a letter or _.
//	  try {
//	    $field_storage_definition = [
//	      'field_name' => '2field_2',
//	      'entity_type' => 'entity_test',
//	      'type' => 'test_field',
//	    ];
//	    FieldStorageConfig::create($field_storage_definition)->save();
//	    $this->fail('Cannot create a field with a name starting with a digit.');
//	  }
//	  catch (\Exception $e) {
//	    $this->assertInstanceOf(FieldException::class, $e);
//	  }
//
//	  // Check that field name must only contain lowercase alphanumeric or _.
//	  try {
//	    $field_storage_definition = [
//	      'field_name' => 'field#_3',
//	      'entity_type' => 'entity_test',
//	      'type' => 'test_field',
//	    ];
//	    FieldStorageConfig::create($field_storage_definition)->save();
//	    $this->fail('Cannot create a field with a name containing an invalid character.');
//	  }
//	  catch (\Exception $e) {
//	    $this->assertInstanceOf(FieldException::class, $e);
//	  }
//
//	  // Check that field name cannot be longer than 32 characters long.
//	  try {
//	    $field_storage_definition = [
//	      'field_name' => '_12345678901234567890123456789012',
//	      'entity_type' => 'entity_test',
//	      'type' => 'test_field',
//	    ];
//	    FieldStorageConfig::create($field_storage_definition)->save();
//	    $this->fail('Cannot create a field with a name longer than 32 characters.');
//	  }
//	  catch (\Exception $e) {
//	    $this->assertInstanceOf(FieldException::class, $e);
//	  }
//
//	  // Check that field name can not be an entity key.
//	  // "id" is known as an entity key from the "entity_test" type.
//	  try {
//	    $field_storage_definition = [
//	      'type' => 'test_field',
//	      'field_name' => 'id',
//	      'entity_type' => 'entity_test',
//	    ];
//	    FieldStorageConfig::create($field_storage_definition)->save();
//	    $this->fail('Cannot create a field bearing the name of an entity key.');
//	  }
//	  catch (\Exception $e) {
//	    $this->assertInstanceOf(FieldException::class, $e);
//	  }
//	}
func FieldStorageCrudTest_testCreate(t *testing.T) {
	def := phparray.Of("field_name", "field_2", "entity_type", "entity_test", "type", "test_field")
	fieldtest.Memorized()
	fs := k.CreateFieldStorage(def.Copy())
	k.SaveConfig(fs)

	fs = loadStorage(t, coreentity.ToString(fs.ID()))
	assert.Equal[any](t, "TRUE", fs.Setting("storage_setting_from_config_data"))
	assert.Nil(t, fs.Setting("config_data_from_storage_setting"))

	mem := fieldtest.Memorized()
	created := mem[fieldtest.MemorizeFieldStorageConfigCreate][0][0].(*fieldmodule.FieldStorageConfig)
	assert.Same(t, "field_2", created.Name(), "hook_entity_create() called with correct arguments.")
	assert.Same(t, "test_field", created.Type(), "hook_entity_create() called with correct arguments.")

	// Read the configuration. Check against raw configuration data rather than the
	// loaded ConfigEntity, to be sure we check that the defaults are applied on write.
	conf := rawConfig(t, "field.storage."+coreentity.ToString(fs.ID()))
	settings := conf.Value("settings").(*phparray.Array)
	assert.True(t, phparray.ToBool(settings.Value("config_data_from_storage_setting")))
	assert.False(t, settings.Has("storage_setting_from_config_data"))
	settings.Delete("config_data_from_storage_setting")

	assert.Equal[any](t, "field_2", conf.Value("field_name"), "The field name is properly saved.")
	assert.Equal[any](t, "entity_test", conf.Value("entity_type"), "The field entity type is properly saved.")
	assert.Equal[any](t, "entity_test.field_2", conf.Value("id"), "The field id is properly saved.")
	assert.Equal[any](t, "test_field", conf.Value("type"), "The field type is properly saved.")
	assert.True(t, phparray.LooseEqual(int64(1), conf.Value("cardinality")), "Cardinality defaults to 1.")
	assert.True(t, phparray.LooseEqual(k.FieldTypes.DefaultStorageSettings("test_field"), settings), "Default storage settings have been written.")

	// Guarantee that the name is unique.
	err := saveNewStorage(def)
	assert.ErrorIs(t, err, coreentity.ErrEntityStorage)

	// Check that field type is required.
	assert.ErrorIs(t, saveNewStorage(phparray.Of("field_name", "field_1", "entity_type", "entity_type")), corefield.ErrField)
	// Check that field name is required.
	assert.ErrorIs(t, saveNewStorage(phparray.Of("type", "test_field", "entity_type", "entity_test")), corefield.ErrField)
	// Check that entity type is required.
	assert.ErrorIs(t, saveNewStorage(phparray.Of("field_name", "test_field", "type", "test_field")), corefield.ErrField)
	// Check that field name must start with a letter or _.
	assert.ErrorIs(t, saveNewStorage(phparray.Of("field_name", "2field_2", "entity_type", "entity_test", "type", "test_field")), corefield.ErrField)
	// Check that field name must only contain lowercase alphanumeric or _.
	assert.ErrorIs(t, saveNewStorage(phparray.Of("field_name", "field#_3", "entity_type", "entity_test", "type", "test_field")), corefield.ErrField)
	// Check that field name cannot be longer than 32 characters long.
	assert.ErrorIs(t, saveNewStorage(phparray.Of("field_name", "_12345678901234567890123456789012", "entity_type", "entity_test", "type", "test_field")), corefield.ErrField)
	// Check that field name can not be an entity key.
	assert.ErrorIs(t, saveNewStorage(phparray.Of("type", "test_field", "field_name", "id", "entity_type", "entity_test")), corefield.ErrField)
}

// FieldStorageCrudTest_testCreateWithExplicitSchema ports:
//
//	public function testCreateWithExplicitSchema(): void {
//	  $schema = [
//	    'dummy' => 'foobar',
//	  ];
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => 'field_2',
//	    'entity_type' => 'entity_test',
//	    'type' => 'test_field',
//	    'schema' => $schema,
//	  ]);
//	  $this->assertEquals($schema, $field_storage->getSchema());
//	}
func FieldStorageCrudTest_testCreateWithExplicitSchema(t *testing.T) {
	schema := phparray.Of("dummy", "foobar")
	fs := k.CreateFieldStorage(phparray.Of("field_name", "field_2", "entity_type", "entity_test", "type", "test_field", "schema", schema))
	got, err := fs.Schema()
	assert.NoError(t, err)
	assert.True(t, phparray.LooseEqual(schema, got))
}

// FieldStorageCrudTest_testRead ports:
//
//	public function testRead(): void {
//	  $field_storage_definition = [
//	    'field_name' => 'field_1',
//	    'entity_type' => 'entity_test',
//	    'type' => 'test_field',
//	  ];
//	  $field_storage = FieldStorageConfig::create($field_storage_definition);
//	  $field_storage->save();
//	  $id = $field_storage->id();
//
//	  // Check that 'single column' criteria works.
//	  $field_storage_config_storage = \Drupal::entityTypeManager()->getStorage('field_storage_config');
//	  $fields = $field_storage_config_storage->loadByProperties(['field_name' => $field_storage_definition['field_name']]);
//	  $this->assertCount(1, $fields, 'The field was properly read.');
//	  $this->assertArrayHasKey($id, $fields, 'The field has the correct key.');
//
//	  // Check that 'multi column' criteria works.
//	  $fields = $field_storage_config_storage->loadByProperties([
//	    'field_name' => $field_storage_definition['field_name'],
//	    'type' => $field_storage_definition['type'],
//	    'entity_type' => $field_storage_definition['entity_type'],
//	  ]);
//	  $this->assertCount(1, $fields, 'The field was properly read.');
//	  $this->assertArrayHasKey($id, $fields, 'The field has the correct key.');
//	  $fields = $field_storage_config_storage->loadByProperties([
//	    'field_name' => $field_storage_definition['field_name'],
//	    'type' => 'foo',
//	  ]);
//	  $this->assertEmpty($fields, 'No field was found.');
//
//	  // Create a field from the field storage.
//	  $field_definition = [
//	    'field_name' => $field_storage_definition['field_name'],
//	    'entity_type' => 'entity_test',
//	    'bundle' => 'entity_test',
//	  ];
//	  FieldConfig::create($field_definition)->save();
//	}
func FieldStorageCrudTest_testRead(t *testing.T) {
	def := phparray.Of("field_name", "field_1", "entity_type", "entity_test", "type", "test_field")
	fs := k.CreateFieldStorage(def.Copy())
	k.SaveConfig(fs)
	id := fs.ID()

	// Check that 'single column' criteria works.
	storage := must(k.EntityTypes.Storage("field_storage_config"))
	fields := must(storage.LoadByProperties(k.Ctx, phparray.Of("field_name", "field_1")))
	assert.Len(t, 1, fields, "The field was properly read.")
	// adapt: loadByProperties() returns a list, not an array keyed by ID, so
	// assertArrayHasKey($id) checks the entity's ID.
	assert.Equal(t, id, fields[0].ID(), "The field has the correct key.")

	// Check that 'multi column' criteria works.
	fields = must(storage.LoadByProperties(k.Ctx, phparray.Of("field_name", "field_1", "type", "test_field", "entity_type", "entity_test")))
	assert.Len(t, 1, fields, "The field was properly read.")
	assert.Equal(t, id, fields[0].ID(), "The field has the correct key.")
	fields = must(storage.LoadByProperties(k.Ctx, phparray.Of("field_name", "field_1", "type", "foo")))
	assert.Len(t, 0, fields, "No field was found.")

	// Create a field from the field storage.
	k.SaveConfig(k.CreateField(phparray.Of("field_name", "field_1", "entity_type", "entity_test", "bundle", "entity_test")))
}

// FieldStorageCrudTest_testIndexes ports:
//
//	public function testIndexes(): void {
//	  // Check that indexes specified by the field type are used by default.
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => 'field_1',
//	    'entity_type' => 'entity_test',
//	    'type' => 'test_field',
//	  ]);
//	  $field_storage->save();
//	  $field_storage = FieldStorageConfig::load($field_storage->id());
//	  $schema = $field_storage->getSchema();
//	  $expected_indexes = ['value' => ['value']];
//	  $this->assertEquals($expected_indexes, $schema['indexes'], 'Field type indexes saved by default');
//
//	  // Check that indexes specified by the field definition override the field
//	  // type indexes.
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => 'field_2',
//	    'entity_type' => 'entity_test',
//	    'type' => 'test_field',
//	    'indexes' => [
//	      'value' => [],
//	    ],
//	  ]);
//	  $field_storage->save();
//	  $field_storage = FieldStorageConfig::load($field_storage->id());
//	  $schema = $field_storage->getSchema();
//	  $expected_indexes = ['value' => []];
//	  $this->assertEquals($expected_indexes, $schema['indexes'], 'Field definition indexes override field type indexes');
//
//	  // Check that indexes specified by the field definition add to the field
//	  // type indexes.
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => 'field_3',
//	    'entity_type' => 'entity_test',
//	    'type' => 'test_field',
//	    'indexes' => [
//	      'value_2' => ['value'],
//	    ],
//	  ]);
//	  $field_storage->save();
//	  $id = $field_storage->id();
//	  $field_storage = FieldStorageConfig::load($id);
//	  $schema = $field_storage->getSchema();
//	  $expected_indexes = ['value' => ['value'], 'value_2' => ['value']];
//	  $this->assertEquals($expected_indexes, $schema['indexes'], 'Field definition indexes are merged with field type indexes');
//	}
func FieldStorageCrudTest_testIndexes(t *testing.T) {
	// Check that indexes specified by the field type are used by default.
	fs := k.CreateFieldStorage(phparray.Of("field_name", "field_1", "entity_type", "entity_test", "type", "test_field"))
	k.SaveConfig(fs)
	fs = loadStorage(t, coreentity.ToString(fs.ID()))
	schema := must(fs.Schema())
	assert.True(t, phparray.LooseEqual(phparray.Of("value", phparray.List("value")), schema.Value("indexes")), "Field type indexes saved by default")

	// Check that indexes specified by the field definition override the field type
	// indexes.
	fs = k.CreateFieldStorage(phparray.Of("field_name", "field_2", "entity_type", "entity_test", "type", "test_field", "indexes", phparray.Of("value", phparray.New())))
	k.SaveConfig(fs)
	fs = loadStorage(t, coreentity.ToString(fs.ID()))
	schema = must(fs.Schema())
	assert.True(t, phparray.LooseEqual(phparray.Of("value", phparray.New()), schema.Value("indexes")), "Field definition indexes override field type indexes")

	// Check that indexes specified by the field definition add to the field type
	// indexes.
	fs = k.CreateFieldStorage(phparray.Of("field_name", "field_3", "entity_type", "entity_test", "type", "test_field", "indexes", phparray.Of("value_2", phparray.List("value"))))
	k.SaveConfig(fs)
	fs = loadStorage(t, coreentity.ToString(fs.ID()))
	schema = must(fs.Schema())
	assert.True(t, phparray.LooseEqual(phparray.Of("value", phparray.List("value"), "value_2", phparray.List("value")), schema.Value("indexes")), "Field definition indexes are merged with field type indexes")
}

// FieldStorageCrudTest_testDeleteNoData ports:
//
//	public function testDeleteNoData(): void {
//	  // Deleting and purging field storages with data is tested in
//	  // \Drupal\Tests\field\Kernel\BulkDeleteTest.
//
//	  // Create two fields (so we can test that only one is deleted).
//	  $field_storage_definition = [
//	    'field_name' => 'field_1',
//	    'type' => 'test_field',
//	    'entity_type' => 'entity_test',
//	  ];
//	  FieldStorageConfig::create($field_storage_definition)->save();
//	  $another_field_storage_definition = [
//	    'field_name' => 'field_2',
//	    'type' => 'test_field',
//	    'entity_type' => 'entity_test',
//	  ];
//	  FieldStorageConfig::create($another_field_storage_definition)->save();
//
//	  // Create fields for each.
//	  $field_definition = [
//	    'field_name' => $field_storage_definition['field_name'],
//	    'entity_type' => 'entity_test',
//	    'bundle' => 'entity_test',
//	  ];
//	  FieldConfig::create($field_definition)->save();
//	  $another_field_definition = $field_definition;
//	  $another_field_definition['field_name'] = $another_field_storage_definition['field_name'];
//	  FieldConfig::create($another_field_definition)->save();
//
//	  // Test that the first field is not deleted, and then delete it.
//	  $field_storage_config_storage = \Drupal::entityTypeManager()->getStorage('field_storage_config');
//	  $field_storage = current($field_storage_config_storage->loadByProperties([
//	    'field_name' => $field_storage_definition['field_name'],
//	    'include_deleted' => TRUE,
//	  ]));
//	  $this->assertFalse($field_storage->isDeleted());
//	  FieldStorageConfig::loadByName('entity_test', $field_storage_definition['field_name'])->delete();
//
//	  // Make sure that the field storage is deleted as it had no data.
//	  $field_storages = $field_storage_config_storage->loadByProperties([
//	    'field_name' => $field_storage_definition['field_name'],
//	    'include_deleted' => TRUE,
//	  ]);
//	  $this->assertCount(0, $field_storages, 'Field storage was deleted');
//
//	  // Make sure that this field is marked as deleted when it is
//	  // specifically loaded.
//	  $fields = \Drupal::entityTypeManager()
//	    ->getStorage('field_config')
//	    ->loadByProperties([
//	      'entity_type' => 'entity_test',
//	      'field_name' => $field_definition['field_name'],
//	      'bundle' => $field_definition['bundle'],
//	      'include_deleted' => TRUE,
//	    ]);
//	  $this->assertCount(0, $fields, 'Field storage was deleted');
//
//	  // Try to load the storage normally and make sure it does not show up.
//	  $field_storage = FieldStorageConfig::load('entity_test.' . $field_storage_definition['field_name']);
//	  $this->assertEmpty($field_storage, 'Field storage was deleted');
//
//	  // Try to load the field normally and make sure it does not show up.
//	  $field = FieldConfig::load('entity_test.' . $field_definition['bundle'] . '.' . $field_definition['field_name']);
//	  $this->assertEmpty($field, 'Field was deleted');
//
//	  // Make sure the other field and its storage are not deleted.
//	  $another_field_storage = FieldStorageConfig::load('entity_test.' . $another_field_storage_definition['field_name']);
//	  $this->assertFalse($another_field_storage->isDeleted());
//	  $another_field = FieldConfig::load('entity_test.' . $another_field_definition['bundle'] . '.' . $another_field_definition['field_name']);
//	  $this->assertFalse($another_field->isDeleted());
//
//	  // Try to create a new field the same name as a deleted field and
//	  // write data into it.
//	  FieldStorageConfig::create($field_storage_definition)->save();
//	  FieldConfig::create($field_definition)->save();
//	  $field_storage = FieldStorageConfig::load('entity_test.' . $field_storage_definition['field_name']);
//	  $this->assertFalse($field_storage->isDeleted());
//	  $field = FieldConfig::load('entity_test.' . $field_definition['bundle'] . '.' . $field_definition['field_name']);
//	  $this->assertFalse($field->isDeleted());
//
//	  // Save an entity with data for the field.
//	  $entity = EntityTest::create();
//	  $values[0]['value'] = mt_rand(1, 127);
//	  $entity->{$field_storage->getName()}->value = $values[0]['value'];
//	  $entity = $this->entitySaveReload($entity);
//
//	  // Verify the field is present on load.
//	  $this->assertCount(1, $entity->{$field_storage->getName()}, "Data in previously deleted field saves and loads correctly");
//	  foreach ($values as $delta => $value) {
//	    $this->assertEquals($values[$delta]['value'], $entity->{$field_storage->getName()}[$delta]->value, "Data in previously deleted field saves and loads correctly");
//	  }
//	}
func FieldStorageCrudTest_testDeleteNoData(t *testing.T) {
	def := phparray.Of("field_name", "field_1", "type", "test_field", "entity_type", "entity_test")
	k.SaveConfig(k.CreateFieldStorage(def.Copy()))
	anotherDef := phparray.Of("field_name", "field_2", "type", "test_field", "entity_type", "entity_test")
	k.SaveConfig(k.CreateFieldStorage(anotherDef.Copy()))

	// Create fields for each.
	fieldDef := phparray.Of("field_name", "field_1", "entity_type", "entity_test", "bundle", "entity_test")
	k.SaveConfig(k.CreateField(fieldDef.Copy()))
	anotherFieldDef := fieldDef.Copy()
	anotherFieldDef.Set("field_name", "field_2")
	k.SaveConfig(k.CreateField(anotherFieldDef.Copy()))

	// Test that the first field is not deleted, and then delete it.
	storage := must(k.EntityTypes.Storage("field_storage_config"))
	storages := must(storage.LoadByProperties(k.Ctx, phparray.Of("field_name", "field_1", "include_deleted", true)))
	assert.False(t, storages[0].(*fieldmodule.FieldStorageConfig).IsDeleted())
	assert.NoError(t, must(fieldmodule.LoadFieldStorageConfigByName(k.Ctx, k.EntityTypes, "entity_test", "field_1")).Delete(k.Ctx))

	// Make sure that the field storage is deleted as it had no data.
	storages = must(storage.LoadByProperties(k.Ctx, phparray.Of("field_name", "field_1", "include_deleted", true)))
	assert.Len(t, 0, storages, "Field storage was deleted")

	// Make sure that this field is marked as deleted when it is specifically loaded.
	fields := must(must(k.EntityTypes.Storage("field_config")).LoadByProperties(k.Ctx, phparray.Of("entity_type", "entity_test", "field_name", "field_1", "bundle", "entity_test", "include_deleted", true)))
	assert.Len(t, 0, fields, "Field storage was deleted")

	// Try to load the storage normally and make sure it does not show up.
	assert.Nil(t, k.LoadEntity("field_storage_config", "entity_test.field_1"), "Field storage was deleted")
	// Try to load the field normally and make sure it does not show up.
	assert.Nil(t, k.LoadEntity("field_config", "entity_test.entity_test.field_1"), "Field was deleted")

	// Make sure the other field and its storage are not deleted.
	assert.False(t, loadStorage(t, "entity_test.field_2").IsDeleted())
	assert.False(t, k.LoadEntity("field_config", "entity_test.entity_test.field_2").(*fieldmodule.FieldConfig).IsDeleted())

	// Try to create a new field the same name as a deleted field and write data into
	// it.
	k.SaveConfig(k.CreateFieldStorage(def.Copy()))
	k.SaveConfig(k.CreateField(fieldDef.Copy()))
	fs := loadStorage(t, "entity_test.field_1")
	assert.False(t, fs.IsDeleted())
	assert.False(t, k.LoadEntity("field_config", "entity_test.entity_test.field_1").(*fieldmodule.FieldConfig).IsDeleted())

	// Save an entity with data for the field.
	e := k.Create("entity_test", phparray.New())
	value := int64(1 + rand.IntN(127))
	assert.NoError(t, e.ContentEntity().SetFieldValue(fs.Name(), value))
	reloaded := k.EntitySaveReload(e).(coreentity.ContentEntityInterface)

	// Verify the field is present on load.
	items := must(reloaded.ContentEntity().Get(fs.Name()))
	assert.Equal(t, 1, items.Count(), "Data in previously deleted field saves and loads correctly")
	assert.True(t, phparray.LooseEqual(value, reloaded.ContentEntity().FieldValue(fs.Name(), "value")), "Data in previously deleted field saves and loads correctly")
}

// FieldStorageCrudTest_testUpdateFieldType ports:
//
//	public function testUpdateFieldType(): void {
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => 'field_type',
//	    'entity_type' => 'entity_test',
//	    'type' => 'decimal',
//	  ]);
//	  $field_storage->save();
//
//	  try {
//	    $field_storage->set('type', 'integer');
//	    $field_storage->save();
//	    $this->fail('Cannot update a field to a different type.');
//	  }
//	  catch (\Exception $e) {
//	    $this->assertInstanceOf(FieldException::class, $e);
//	  }
//	}
func FieldStorageCrudTest_testUpdateFieldType(t *testing.T) {
	fs := k.CreateFieldStorage(phparray.Of("field_name", "field_type", "entity_type", "entity_test", "type", "decimal"))
	k.SaveConfig(fs)
	must(fs.Set("type", "integer"))
	_, err := fs.Save(k.Ctx)
	assert.ErrorIs(t, err, corefield.ErrField)
}

// FieldStorageCrudTest_testUpdateEntityType ports:
//
//	public function testUpdateEntityType(): void {
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => 'field_type',
//	    'entity_type' => 'entity_test',
//	    'type' => 'decimal',
//	  ]);
//	  $field_storage->save();
//
//	  $this->expectException(FieldException::class);
//	  $this->expectExceptionMessage('Cannot change the field type for an existing field storage. The field storage entity_test.field_type has the type decimal.');
//
//	  $field_storage->set('type', 'foobar');
//	  $field_storage->save();
//	}
func FieldStorageCrudTest_testUpdateEntityType(t *testing.T) {
	fs := k.CreateFieldStorage(phparray.Of("field_name", "field_type", "entity_type", "entity_test", "type", "decimal"))
	k.SaveConfig(fs)
	must(fs.Set("type", "foobar"))
	_, err := fs.Save(k.Ctx)
	assert.ErrorIs(t, err, corefield.ErrField)
	assert.ErrorContains(t, err, "Cannot change the field type for an existing field storage. The field storage entity_test.field_type has the type decimal.")
}

// FieldStorageCrudTest_testUpdateEntityTargetType ports:
//
//	public function testUpdateEntityTargetType(): void {
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => 'field_type',
//	    'entity_type' => 'entity_test',
//	    'type' => 'decimal',
//	  ]);
//	  $field_storage->save();
//
//	  $this->expectException(FieldException::class);
//	  $this->expectExceptionMessage('Cannot change the entity type for an existing field storage. The field storage foobar.field_type has the type entity_test.');
//
//	  $field_storage->set('entity_type', 'foobar');
//	  $field_storage->save();
//	}
func FieldStorageCrudTest_testUpdateEntityTargetType(t *testing.T) {
	fs := k.CreateFieldStorage(phparray.Of("field_name", "field_type", "entity_type", "entity_test", "type", "decimal"))
	k.SaveConfig(fs)
	must(fs.Set("entity_type", "foobar"))
	_, err := fs.Save(k.Ctx)
	assert.ErrorIs(t, err, corefield.ErrField)
	assert.ErrorContains(t, err, "Cannot change the entity type for an existing field storage. The field storage foobar.field_type has the type entity_test.")
}

// FieldStorageCrudTest_testUpdate ports:
//
//	public function testUpdate(): void {
//	  // Create a field with a defined cardinality, so that we can ensure it's
//	  // respected. Since cardinality enforcement is consistent across database
//	  // systems, it makes a good test case.
//	  $cardinality = 4;
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => 'field_update',
//	    'entity_type' => 'entity_test',
//	    'type' => 'test_field',
//	    'cardinality' => $cardinality,
//	  ]);
//	  $field_storage->save();
//	  $field = FieldConfig::create([
//	    'field_storage' => $field_storage,
//	    'entity_type' => 'entity_test',
//	    'bundle' => 'entity_test',
//	  ]);
//	  $field->save();
//
//	  do {
//	    $entity = EntityTest::create();
//	    // Fill in the entity with more values than $cardinality.
//	    for ($i = 0; $i < 20; $i++) {
//	      // We can not use $i here because 0 values are filtered out.
//	      $entity->field_update[] = $i + 1;
//	    }
//	    // Load back and assert there are $cardinality number of values.
//	    $entity = $this->entitySaveReload($entity);
//	    $this->assertCount($field_storage->getCardinality(), $entity->field_update);
//	    // Now check the values themselves.
//	    for ($delta = 0; $delta < $cardinality; $delta++) {
//	      $this->assertEquals($delta + 1, $entity->field_update[$delta]->value);
//	    }
//	    // Increase $cardinality and set the field cardinality to the new value.
//	    $field_storage->setCardinality(++$cardinality);
//	    $field_storage->save();
//	  } while ($cardinality < 6);
//	}
func FieldStorageCrudTest_testUpdate(t *testing.T) {
	cardinality := 4
	fs := k.CreateFieldStorage(phparray.Of("field_name", "field_update", "entity_type", "entity_test", "type", "test_field", "cardinality", int64(cardinality)))
	k.SaveConfig(fs)
	k.SaveConfig(k.CreateField(phparray.Of("field_storage", fs, "entity_type", "entity_test", "bundle", "entity_test")))

	for {
		e := k.Create("entity_test", phparray.New())
		// Fill in the entity with more values than $cardinality.
		list := must(e.ContentEntity().Get("field_update"))
		for i := 0; i < 20; i++ {
			// We can not use $i here because 0 values are filtered out.
			must(list.AppendItem(int64(i + 1)))
		}
		// Load back and assert there are $cardinality number of values.
		reloaded := k.EntitySaveReload(e).(coreentity.ContentEntityInterface)
		items := must(reloaded.ContentEntity().Get("field_update"))
		assert.Equal(t, fs.Cardinality(), items.Count())
		// Now check the values themselves.
		for delta := 0; delta < cardinality; delta++ {
			assert.True(t, phparray.LooseEqual(int64(delta+1), must(items.Get(delta)).(corefield.FieldItemInterface).Property("value")))
		}
		// Increase $cardinality and set the field cardinality to the new value.
		cardinality++
		fs.SetCardinality(cardinality)
		k.SaveConfig(fs)
		if cardinality >= 6 {
			break
		}
	}
}

// FieldStorageCrudTest_testUpdateForbid ports:
//
//	public function testUpdateForbid(): void {
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => 'forbidden',
//	    'entity_type' => 'entity_test',
//	    'type' => 'test_field',
//	    'settings' => [
//	      'changeable' => 0,
//	      'unchangeable' => 0,
//	    ],
//	  ]);
//	  $field_storage->save();
//	  $field_storage->setSetting('changeable', $field_storage->getSetting('changeable') + 1);
//	  try {
//	    $field_storage->save();
//	  }
//	  catch (FieldStorageDefinitionUpdateForbiddenException $e) {
//	    $this->fail('An unchangeable setting cannot be updated.');
//	  }
//	  $field_storage->setSetting('unchangeable', $field_storage->getSetting('unchangeable') + 1);
//	  try {
//	    $field_storage->save();
//	    $this->fail('An unchangeable setting can be updated.');
//	  }
//	  catch (\Exception $e) {
//	    $this->assertInstanceOf(FieldStorageDefinitionUpdateForbiddenException::class, $e);
//	  }
//	}
func FieldStorageCrudTest_testUpdateForbid(t *testing.T) {
	fs := k.CreateFieldStorage(phparray.Of("field_name", "forbidden", "entity_type", "entity_test", "type", "test_field",
		"settings", phparray.Of("changeable", int64(0), "unchangeable", int64(0))))
	k.SaveConfig(fs)
	fs.SetSetting("changeable", phparray.ToInt(fs.Setting("changeable"))+1)
	_, err := fs.Save(k.Ctx)
	assert.NoError(t, err, "An unchangeable setting cannot be updated.")
	fs.SetSetting("unchangeable", phparray.ToInt(fs.Setting("unchangeable"))+1)
	_, err = fs.Save(k.Ctx)
	assert.ErrorIs(t, err, fieldmodule.ErrFieldStorageUpdateForbidden, "An unchangeable setting can be updated.")
}
