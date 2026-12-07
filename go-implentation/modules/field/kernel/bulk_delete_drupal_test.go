// Ported from Drupal 11.4.14 core/modules/field/tests/src/Kernel/BulkDeleteTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	fieldmodule "github.com/Rational-Boxes/GoPal/go-implentation/modules/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/field/fieldtest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// BulkDeleteTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->fieldStorages = [];
//	  $this->entities = [];
//	  $this->entitiesByBundles = [];
//
//	  // Create two bundles.
//	  $this->bundles = ['bb_1' => 'bb_1', 'bb_2' => 'bb_2'];
//	  foreach ($this->bundles as $name => $desc) {
//	    EntityTestHelper::createBundle($name, $desc);
//	  }
//
//	  // Create two field storages.
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => 'bf_1',
//	    'entity_type' => $this->entityTypeId,
//	    'type' => 'test_field',
//	    'cardinality' => 1,
//	  ]);
//	  $field_storage->save();
//	  $this->fieldStorages[] = $field_storage;
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => 'bf_2',
//	    'entity_type' => $this->entityTypeId,
//	    'type' => 'test_field',
//	    'cardinality' => 4,
//	  ]);
//	  $field_storage->save();
//	  $this->fieldStorages[] = $field_storage;
//
//	  // For each bundle, create each field, and 10 entities with values for the
//	  // fields.
//	  foreach ($this->bundles as $bundle) {
//	    foreach ($this->fieldStorages as $field_storage) {
//	      FieldConfig::create([
//	        'field_storage' => $field_storage,
//	        'bundle' => $bundle,
//	      ])->save();
//	    }
//	    for ($i = 0; $i < 10; $i++) {
//	      $entity = $this->container->get('entity_type.manager')
//	        ->getStorage($this->entityTypeId)
//	        ->create(['type' => $bundle]);
//	      foreach ($this->fieldStorages as $field_storage) {
//	        $entity->{$field_storage->getName()}->setValue($this->_generateTestFieldValues($field_storage->getCardinality()));
//	      }
//	      $entity->save();
//	    }
//	  }
//	  $this->entities = $this->container->get('entity_type.manager')
//	    ->getStorage($this->entityTypeId)->loadMultiple();
//	  foreach ($this->entities as $entity) {
//	    // This test relies on the entities having stale field definitions
//	    // so that the deleted field can be accessed on them. Access the field
//	    // now, so that they are always loaded.
//	    $entity->bf_1->value;
//
//	    // Also keep track of the entities per bundle.
//	    $this->entitiesByBundles[$entity->bundle()][$entity->id()] = $entity;
//	  }
//	}
func BulkDeleteTest_setUp(t *testing.T) {
	FieldKernelTestBase_setUp(t)
	bd = &bulkDelete{entities: map[string]entity.ContentEntityInterface{}, entitiesByBundles: map[string]map[string]entity.ContentEntityInterface{}}
	// Create two bundles.
	bd.bundles = []string{"bb_1", "bb_2"}
	for _, name := range bd.bundles {
		k.CreateBundle(name, name, "")
	}

	// Create two field storages.
	fs := k.CreateFieldStorage(phparray.Of("field_name", "bf_1", "entity_type", bdEntityTypeID, "type", "test_field", "cardinality", int64(1)))
	k.SaveConfig(fs)
	bd.fieldStorages = append(bd.fieldStorages, fs)
	fs = k.CreateFieldStorage(phparray.Of("field_name", "bf_2", "entity_type", bdEntityTypeID, "type", "test_field", "cardinality", int64(4)))
	k.SaveConfig(fs)
	bd.fieldStorages = append(bd.fieldStorages, fs)

	// For each bundle, create each field, and 10 entities with values for the fields.
	for _, bundle := range bd.bundles {
		for _, fs := range bd.fieldStorages {
			k.SaveConfig(k.CreateField(phparray.Of("field_storage", fs, "bundle", bundle)))
		}
		for i := 0; i < 10; i++ {
			e := k.Create(bdEntityTypeID, phparray.Of("type", bundle))
			for _, fs := range bd.fieldStorages {
				assert.NoError(t, items(e, fs.Name()).SetValue(fieldtest.GenerateTestFieldValues(fs.Cardinality()), true))
			}
			k.Save(e)
		}
	}
	for _, v := range must(k.Storage(bdEntityTypeID).LoadMultiple(k.Ctx, nil)) {
		e := v.(entity.ContentEntityInterface)
		id := phparray.ScalarString(e.ID())
		bd.entities[id] = e
		// This test relies on the entities having stale field definitions so that the
		// deleted field can be accessed on them. Access the field now, so that they are
		// always loaded.
		_ = itemValue(e, "bf_1", 0)

		// Also keep track of the entities per bundle.
		if bd.entitiesByBundles[e.Bundle()] == nil {
			bd.entitiesByBundles[e.Bundle()] = map[string]entity.ContentEntityInterface{}
		}
		bd.entitiesByBundles[e.Bundle()][id] = e
	}
}

// BulkDeleteTest_testDeleteField ports:
//
//	public function testDeleteField(): void {
//	  $bundle = reset($this->bundles);
//	  $field_storage = reset($this->fieldStorages);
//	  $field_name = $field_storage->getName();
//	  $storage = \Drupal::entityTypeManager()->getStorage('entity_test');
//
//	  // There are 10 entities of this bundle.
//	  $found = $storage
//	    ->getQuery()
//	    ->accessCheck(FALSE)
//	    ->condition('type', $bundle)
//	    ->execute();
//	  $this->assertCount(10, $found, 'Correct number of entities found before deleting');
//
//	  // Delete the field.
//	  $field = FieldConfig::loadByName($this->entityTypeId, $bundle, $field_name);
//	  $field->delete();
//
//	  // The field still exists, deleted.
//	  $fields = \Drupal::entityTypeManager()
//	    ->getStorage('field_config')
//	    ->loadByProperties([
//	      'field_storage_uuid' => $field_storage->uuid(),
//	      'deleted' => TRUE,
//	      'include_deleted' => TRUE,
//	    ]);
//	  $this->assertCount(1, $fields, 'There is one deleted field');
//	  $field = $fields[$field->uuid()];
//	  $this->assertEquals($bundle, $field->getTargetBundle(), 'The deleted field is for the correct bundle');
//
//	  // Check that the actual stored content did not change during delete.
//	  /** @var \Drupal\Core\Entity\Sql\DefaultTableMapping $table_mapping */
//	  $table_mapping = $storage->getTableMapping();
//	  $table = $table_mapping->getDedicatedDataTableName($field_storage);
//	  $column = $table_mapping->getFieldColumnName($field_storage, 'value');
//	  $result = Database::getConnection()->select($table, 't')
//	    ->fields('t')
//	    ->execute();
//	  foreach ($result as $row) {
//	    $this->assertEquals($row->{$column}, $this->entities[$row->entity_id]->{$field_name}->value);
//	  }
//
//	  // There are 0 entities of this bundle with non-deleted data.
//	  $found = $storage
//	    ->getQuery()
//	    ->accessCheck(FALSE)
//	    ->condition('type', $bundle)
//	    ->condition("$field_name.deleted", 0)
//	    ->execute();
//	  $this->assertEmpty($found, 'No entities found after deleting');
//
//	  // There are 10 entities of this bundle when deleted fields are allowed, and
//	  // their values are correct.
//	  $found = $storage
//	    ->getQuery()
//	    ->accessCheck(FALSE)
//	    ->condition('type', $bundle)
//	    ->condition("$field_name.deleted", 1)
//	    ->sort('id')
//	    ->execute();
//	  $this->assertCount(10, $found, 'Correct number of entities found after deleting');
//	  $this->assertEmpty(array_diff($found, array_keys($this->entities)));
//	}
func BulkDeleteTest_testDeleteField(t *testing.T) {
	bundle := bd.bundles[0]
	fieldStorage := bd.fieldStorages[0]
	fieldName := fieldStorage.Name()
	storage := k.Storage("entity_test")

	// There are 10 entities of this bundle.
	found := bdQuery(t, bundle, nil)
	assert.Equal(t, 10, found.Len(), "Correct number of entities found before deleting")

	// Delete the field.
	f := must(fieldmodule.LoadFieldConfigByName(k.Ctx, k.EntityTypes, bdEntityTypeID, bundle, fieldName))
	assert.NoError(t, f.Delete(k.Ctx))

	// The field still exists, deleted.
	fields := loadFieldConfigs(t, phparray.Of("field_storage_uuid", fieldStorage.UUID(), "deleted", true, "include_deleted", true))
	assert.Equal(t, 1, len(fields), "There is one deleted field")
	assert.Equal(t, bundle, fields[f.UUID()].(*fieldmodule.FieldConfig).TargetBundle(), "The deleted field is for the correct bundle")

	// Check that the actual stored content did not change during delete.
	m := storage.TableMapping()
	table := m.DedicatedDataTableName(fieldStorage, false)
	column := must(m.FieldColumnName(fieldStorage, "value"))
	st := must(k.Conn.Select(table, "t", nil).AddFields("t").Execute(k.Ctx))
	for {
		row, ok, err := st.FetchAssoc()
		assert.NoError(t, err)
		if !ok {
			break
		}
		e := bd.entities[phparray.ScalarString(row.Value("entity_id"))]
		assert.True(t, phparray.LooseEqual(row.Value(column), itemValue(e, fieldName, 0)))
	}

	// There are 0 entities of this bundle with non-deleted data.
	found = bdQuery(t, bundle, func(q entity.QueryInterface) { q.Condition(fieldName+".deleted", int64(0), "", "") })
	assert.Equal(t, 0, found.Len(), "No entities found after deleting")

	// There are 10 entities of this bundle when deleted fields are allowed, and their
	// values are correct.
	found = bdQuery(t, bundle, func(q entity.QueryInterface) {
		q.Condition(fieldName+".deleted", int64(1), "", "")
		q.Sort("id", "", "")
	})
	assert.Equal(t, 10, found.Len(), "Correct number of entities found after deleting")
	for _, id := range found.Values() {
		_, ok := bd.entities[phparray.ScalarString(id)]
		assert.True(t, ok)
	}
}

// BulkDeleteTest_testPurgeWithDeletedAndActiveField ports:
//
//	public function testPurgeWithDeletedAndActiveField(): void {
//	  $bundle = reset($this->bundles);
//	  // Create another field storage.
//	  $field_name = 'bf_3';
//	  $deleted_field_storage = FieldStorageConfig::create([
//	    'field_name' => $field_name,
//	    'entity_type' => $this->entityTypeId,
//	    'type' => 'test_field',
//	    'cardinality' => 1,
//	  ]);
//	  $deleted_field_storage->save();
//	  // Create the field.
//	  FieldConfig::create([
//	    'field_storage' => $deleted_field_storage,
//	    'bundle' => $bundle,
//	  ])->save();
//
//	  for ($i = 0; $i < 20; $i++) {
//	    $entity = $this->container->get('entity_type.manager')
//	      ->getStorage($this->entityTypeId)
//	      ->create(['type' => $bundle]);
//	    $entity->{$field_name}->setValue($this->_generateTestFieldValues(1));
//	    $entity->save();
//	  }
//
//	  // Delete the field.
//	  $deleted_field = FieldConfig::loadByName($this->entityTypeId, $bundle, $field_name);
//	  $deleted_field->delete();
//	  $deleted_field_uuid = $deleted_field->uuid();
//
//	  // Reload the field storage.
//	  $field_storages = \Drupal::entityTypeManager()
//	    ->getStorage('field_storage_config')
//	    ->loadByProperties([
//	      'uuid' => $deleted_field_storage->uuid(),
//	      'include_deleted' => TRUE,
//	    ]);
//	  $deleted_field_storage = reset($field_storages);
//
//	  // Create the field again.
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => $field_name,
//	    'entity_type' => $this->entityTypeId,
//	    'type' => 'test_field',
//	    'cardinality' => 1,
//	  ]);
//	  $field_storage->save();
//	  FieldConfig::create([
//	    'field_storage' => $field_storage,
//	    'bundle' => $bundle,
//	  ])->save();
//
//	  // The field still exists, deleted, with the same field name.
//	  $fields = \Drupal::entityTypeManager()
//	    ->getStorage('field_config')
//	    ->loadByProperties([
//	      'uuid' => $deleted_field_uuid,
//	      'include_deleted' => TRUE,
//	    ]);
//	  $this->assertArrayHasKey($deleted_field_uuid, $fields);
//	  $this->assertTrue($fields[$deleted_field_uuid]->isDeleted());
//	  $this->assertSame($field_name, $fields[$deleted_field_uuid]->getName());
//
//	  for ($i = 0; $i < 10; $i++) {
//	    $entity = $this->container->get('entity_type.manager')
//	      ->getStorage($this->entityTypeId)
//	      ->create(['type' => $bundle]);
//	    $entity->{$field_name}->setValue($this->_generateTestFieldValues(1));
//	    $entity->save();
//	  }
//
//	  // Check that the two field storages have different tables.
//	  $storage = \Drupal::entityTypeManager()->getStorage($this->entityTypeId);
//	  /** @var \Drupal\Core\Entity\Sql\DefaultTableMapping $table_mapping */
//	  $table_mapping = $storage->getTableMapping();
//	  $deleted_table_name = $table_mapping->getDedicatedDataTableName($deleted_field_storage, TRUE);
//	  $active_table_name = $table_mapping->getDedicatedDataTableName($field_storage);
//
//	  \Drupal::service(FieldPurger::class)->purgeBatch(50);
//
//	  // Ensure the new field still has its table and the deleted one has been
//	  // removed.
//	  $this->assertTrue(\Drupal::database()->schema()->tableExists($active_table_name));
//	  $this->assertFalse(\Drupal::database()->schema()->tableExists($deleted_table_name));
//
//	  // The field has been removed from the system.
//	  $fields = \Drupal::entityTypeManager()
//	    ->getStorage('field_config')
//	    ->loadByProperties([
//	      'field_storage_uuid' => $deleted_field_storage->uuid(),
//	      'deleted' => TRUE,
//	      'include_deleted' => TRUE,
//	    ]);
//	  $this->assertCount(0, $fields, 'The field is gone');
//
//	  // Verify there are still 10 entries in the main table.
//	  $count = \Drupal::database()
//	    ->select('entity_test__' . $field_name, 'f')
//	    ->fields('f', ['entity_id'])
//	    ->condition('bundle', $bundle)
//	    ->countQuery()
//	    ->execute()
//	    ->fetchField();
//	  $this->assertEquals(10, $count);
//	}
func BulkDeleteTest_testPurgeWithDeletedAndActiveField(t *testing.T) {
	bundle := bd.bundles[0]
	// Create another field storage.
	fieldName := "bf_3"
	deletedFieldStorage := k.CreateFieldStorage(phparray.Of("field_name", fieldName, "entity_type", bdEntityTypeID, "type", "test_field", "cardinality", int64(1)))
	k.SaveConfig(deletedFieldStorage)
	// Create the field.
	k.SaveConfig(k.CreateField(phparray.Of("field_storage", deletedFieldStorage, "bundle", bundle)))

	for i := 0; i < 20; i++ {
		e := k.Create(bdEntityTypeID, phparray.Of("type", bundle))
		assert.NoError(t, items(e, fieldName).SetValue(fieldtest.GenerateTestFieldValues(1), true))
		k.Save(e)
	}

	// Delete the field.
	deletedField := must(fieldmodule.LoadFieldConfigByName(k.Ctx, k.EntityTypes, bdEntityTypeID, bundle, fieldName))
	assert.NoError(t, deletedField.Delete(k.Ctx))
	deletedFieldUUID := deletedField.UUID()

	// Reload the field storage.
	storages := loadFieldStorageConfigs(t, phparray.Of("uuid", deletedFieldStorage.UUID(), "include_deleted", true))
	deletedFieldStorage = storages[deletedFieldStorage.UUID()].(*fieldmodule.FieldStorageConfig)

	// Create the field again.
	fieldStorage := k.CreateFieldStorage(phparray.Of("field_name", fieldName, "entity_type", bdEntityTypeID, "type", "test_field", "cardinality", int64(1)))
	k.SaveConfig(fieldStorage)
	k.SaveConfig(k.CreateField(phparray.Of("field_storage", fieldStorage, "bundle", bundle)))

	// The field still exists, deleted, with the same field name.
	fields := loadFieldConfigs(t, phparray.Of("uuid", deletedFieldUUID, "include_deleted", true))
	df, ok := fields[deletedFieldUUID].(*fieldmodule.FieldConfig)
	assert.True(t, ok)
	if ok {
		assert.True(t, df.IsDeleted())
		assert.Same(t, fieldName, df.Name())
	}

	for i := 0; i < 10; i++ {
		e := k.Create(bdEntityTypeID, phparray.Of("type", bundle))
		assert.NoError(t, items(e, fieldName).SetValue(fieldtest.GenerateTestFieldValues(1), true))
		k.Save(e)
	}

	// Check that the two field storages have different tables.
	m := k.Storage(bdEntityTypeID).TableMapping()
	deletedTableName := m.DedicatedDataTableName(deletedFieldStorage, true)
	activeTableName := m.DedicatedDataTableName(fieldStorage, false)

	assert.NoError(t, k.Purger.PurgeBatch(k.Ctx, 50, ""))

	// Ensure the new field still has its table and the deleted one has been removed.
	assert.True(t, must(k.Conn.Schema().TableExists(k.Ctx, activeTableName, true)))
	assert.False(t, must(k.Conn.Schema().TableExists(k.Ctx, deletedTableName, true)))

	// The field has been removed from the system.
	fields = loadFieldConfigs(t, phparray.Of("field_storage_uuid", deletedFieldStorage.UUID(), "deleted", true, "include_deleted", true))
	assert.Equal(t, 0, len(fields), "The field is gone")

	// Verify there are still 10 entries in the main table.
	sel := must(k.Conn.Select("entity_test__"+fieldName, "f", nil).AddFields("f", "entity_id").Condition("bundle", bundle, ""))
	st := must(sel.CountQuery().Execute(k.Ctx))
	count, _, err := st.FetchField(0)
	assert.NoError(t, err)
	assert.Equal(t, int64(10), phparray.ToInt(count))
}

// BulkDeleteTest_testPurgeField ports:
//
//	public function testPurgeField(): void {
//	  // Start recording hook invocations.
//	  FieldTestHelper::memorize();
//
//	  $entity_field_purger = \Drupal::service(FieldPurger::class);
//
//	  $bundle = reset($this->bundles);
//	  $field_storage = reset($this->fieldStorages);
//	  $field_name = $field_storage->getName();
//
//	  // Delete the field.
//	  $field = FieldConfig::loadByName($this->entityTypeId, $bundle, $field_name);
//	  $field->delete();
//
//	  // No field hooks were called.
//	  $mem = FieldTestHelper::memorize();
//	  $this->assertCount(0, $mem, 'No field hooks were called');
//
//	  $batch_size = 2;
//	  for ($count = 8; $count >= 0; $count -= $batch_size) {
//	    // Purge two entities.
//	    $entity_field_purger->purgeBatch($batch_size);
//
//	    // There are $count deleted entities left.
//	    $found = \Drupal::entityQuery('entity_test')
//	      ->accessCheck(FALSE)
//	      ->condition('type', $bundle)
//	      ->condition($field_name . '.deleted', 1)
//	      ->execute();
//	    $this->assertCount($count, $found, 'Correct number of entities found after purging 2');
//	  }
//
//	  // Check hooks invocations.
//	  // FieldItemInterface::delete() should have been called once for each entity
//	  // in the bundle.
//	  $actual_hooks = FieldTestHelper::memorize();
//	  $hooks = [];
//	  $hooks['field_test_field_delete'] = $this->entitiesByBundles[$bundle];
//	  $this->checkHooksInvocations($hooks, $actual_hooks);
//
//	  // The field still exists, deleted.
//	  $fields = \Drupal::entityTypeManager()
//	    ->getStorage('field_config')
//	    ->loadByProperties([
//	      'field_storage_uuid' => $field_storage->uuid(),
//	      'deleted' => TRUE,
//	      'include_deleted' => TRUE,
//	    ]);
//	  $this->assertCount(1, $fields, 'There is one deleted field');
//
//	  // Purge the field.
//	  $entity_field_purger->purgeBatch($batch_size);
//
//	  // The field is gone.
//	  $fields = \Drupal::entityTypeManager()
//	    ->getStorage('field_config')
//	    ->loadByProperties([
//	      'field_storage_uuid' => $field_storage->uuid(),
//	      'deleted' => TRUE,
//	      'include_deleted' => TRUE,
//	    ]);
//	  $this->assertCount(0, $fields, 'The field is gone');
//
//	  // The field storage still exists, not deleted, because it has a second
//	  // field.
//	  $storages = \Drupal::entityTypeManager()
//	    ->getStorage('field_storage_config')
//	    ->loadByProperties([
//	      'uuid' => $field_storage->uuid(),
//	      'include_deleted' => TRUE,
//	    ]);
//	  $this->assertTrue(isset($storages[$field_storage->uuid()]), 'The field storage exists and is not deleted');
//	}
func BulkDeleteTest_testPurgeField(t *testing.T) {
	// Start recording hook invocations.
	fieldtest.Memorized()

	bundle := bd.bundles[0]
	fieldStorage := bd.fieldStorages[0]
	fieldName := fieldStorage.Name()

	// Delete the field.
	f := must(fieldmodule.LoadFieldConfigByName(k.Ctx, k.EntityTypes, bdEntityTypeID, bundle, fieldName))
	assert.NoError(t, f.Delete(k.Ctx))

	// No field hooks were called.
	assert.Equal(t, 0, len(fieldtest.Memorized()), "No field hooks were called")

	batchSize := int64(2)
	for count := 8; count >= 0; count -= int(batchSize) {
		// Purge two entities.
		assert.NoError(t, k.Purger.PurgeBatch(k.Ctx, batchSize, ""))

		// There are $count deleted entities left.
		found := bdQuery(t, bundle, func(q entity.QueryInterface) { q.Condition(fieldName+".deleted", int64(1), "", "") })
		assert.Equal(t, count, found.Len(), "Correct number of entities found after purging 2")
	}

	// Check hooks invocations. FieldItemInterface::delete() should have been called once
	// for each entity in the bundle.
	checkHooksInvocations(t, map[string]map[string]entity.ContentEntityInterface{fieldtest.MemorizeFieldDelete: bd.entitiesByBundles[bundle]}, fieldtest.Memorized())

	// The field still exists, deleted.
	fields := loadFieldConfigs(t, phparray.Of("field_storage_uuid", fieldStorage.UUID(), "deleted", true, "include_deleted", true))
	assert.Equal(t, 1, len(fields), "There is one deleted field")

	// Purge the field.
	assert.NoError(t, k.Purger.PurgeBatch(k.Ctx, batchSize, ""))

	// The field is gone.
	fields = loadFieldConfigs(t, phparray.Of("field_storage_uuid", fieldStorage.UUID(), "deleted", true, "include_deleted", true))
	assert.Equal(t, 0, len(fields), "The field is gone")

	// The field storage still exists, not deleted, because it has a second field.
	storages := loadFieldStorageConfigs(t, phparray.Of("uuid", fieldStorage.UUID(), "include_deleted", true))
	_, ok := storages[fieldStorage.UUID()]
	assert.True(t, ok, "The field storage exists and is not deleted")
}

// BulkDeleteTest_testPurgeFieldStorage ports:
//
//	public function testPurgeFieldStorage(): void {
//	  // Start recording hook invocations.
//	  FieldTestHelper::memorize();
//
//	  $entity_field_purger = \Drupal::service(FieldPurger::class);
//
//	  $field_storage = reset($this->fieldStorages);
//	  $field_name = $field_storage->getName();
//
//	  // Delete the first field.
//	  $bundle = reset($this->bundles);
//	  $field = FieldConfig::loadByName($this->entityTypeId, $bundle, $field_name);
//	  $field->delete();
//
//	  // Assert that FieldItemInterface::delete() was not called yet.
//	  $mem = FieldTestHelper::memorize();
//	  $this->assertCount(0, $mem, 'No field hooks were called.');
//
//	  // Purge the data.
//	  $entity_field_purger->purgeBatch(10);
//
//	  // Check hooks invocations.
//	  // FieldItemInterface::delete() should have been called once for each entity in the
//	  // bundle.
//	  $actual_hooks = FieldTestHelper::memorize();
//	  $hooks = [];
//	  $hooks['field_test_field_delete'] = $this->entitiesByBundles[$bundle];
//	  $this->checkHooksInvocations($hooks, $actual_hooks);
//
//	  // The field still exists, deleted.
//	  $fields = \Drupal::entityTypeManager()
//	    ->getStorage('field_config')
//	    ->loadByProperties(['uuid' => $field->uuid(), 'include_deleted' => TRUE]);
//	  $this->assertArrayHasKey($field->uuid(), $fields);
//	  $this->assertTrue($fields[$field->uuid()]->isDeleted());
//
//	  // Purge again to purge the field.
//	  $entity_field_purger->purgeBatch(0);
//	  // The field is gone.
//	  $fields = \Drupal::entityTypeManager()
//	    ->getStorage('field_config')
//	    ->loadByProperties(['uuid' => $field->uuid(), 'include_deleted' => TRUE]);
//	  $this->assertCount(0, $fields, 'The field is purged.');
//	  // The field storage still exists, not deleted.
//	  $storages = \Drupal::entityTypeManager()
//	    ->getStorage('field_storage_config')
//	    ->loadByProperties([
//	      'uuid' => $field_storage->uuid(),
//	      'include_deleted' => TRUE,
//	    ]);
//	  $this->assertArrayHasKey($field_storage->uuid(), $storages);
//	  $this->assertFalse($storages[$field_storage->uuid()]->isDeleted());
//
//	  // Delete the second field.
//	  $bundle = next($this->bundles);
//	  $field = FieldConfig::loadByName($this->entityTypeId, $bundle, $field_name);
//	  $field->delete();
//
//	  // Assert that FieldItemInterface::delete() was not called yet.
//	  $mem = FieldTestHelper::memorize();
//	  $this->assertCount(0, $mem, 'No field hooks were called.');
//
//	  // Purge the data.
//	  $entity_field_purger->purgeBatch(10);
//
//	  // Check hooks invocations (same as above, for the 2nd bundle).
//	  $actual_hooks = FieldTestHelper::memorize();
//	  $hooks = [];
//	  $hooks['field_test_field_delete'] = $this->entitiesByBundles[$bundle];
//	  $this->checkHooksInvocations($hooks, $actual_hooks);
//
//	  // The field and the storage still exist, deleted.
//	  $fields = \Drupal::entityTypeManager()
//	    ->getStorage('field_config')
//	    ->loadByProperties(['uuid' => $field->uuid(), 'include_deleted' => TRUE]);
//	  $this->assertArrayHasKey($field->uuid(), $fields);
//	  $this->assertTrue($fields[$field->uuid()]->isDeleted());
//	  $storages = \Drupal::entityTypeManager()
//	    ->getStorage('field_storage_config')
//	    ->loadByProperties([
//	      'uuid' => $field_storage->uuid(),
//	      'include_deleted' => TRUE,
//	    ]);
//	  $this->assertArrayHasKey($field_storage->uuid(), $storages);
//	  $this->assertTrue($storages[$field_storage->uuid()]->isDeleted());
//
//	  // Purge again to purge the field and the storage.
//	  $entity_field_purger->purgeBatch(0);
//
//	  // The field and the storage are gone.
//	  $fields = \Drupal::entityTypeManager()
//	    ->getStorage('field_config')
//	    ->loadByProperties(['uuid' => $field->uuid(), 'include_deleted' => TRUE]);
//	  $this->assertCount(0, $fields, 'The field is purged.');
//	  $storages = \Drupal::entityTypeManager()
//	    ->getStorage('field_storage_config')
//	    ->loadByProperties([
//	      'uuid' => $field_storage->uuid(),
//	      'include_deleted' => TRUE,
//	    ]);
//	  $this->assertCount(0, $storages, 'The field storage is purged.');
//	}
func BulkDeleteTest_testPurgeFieldStorage(t *testing.T) {
	// Start recording hook invocations.
	fieldtest.Memorized()

	fieldStorage := bd.fieldStorages[0]
	fieldName := fieldStorage.Name()

	// Delete the first field.
	bundle := bd.bundles[0]
	f := must(fieldmodule.LoadFieldConfigByName(k.Ctx, k.EntityTypes, bdEntityTypeID, bundle, fieldName))
	assert.NoError(t, f.Delete(k.Ctx))

	// Assert that FieldItemInterface::delete() was not called yet.
	assert.Equal(t, 0, len(fieldtest.Memorized()), "No field hooks were called.")

	// Purge the data.
	assert.NoError(t, k.Purger.PurgeBatch(k.Ctx, 10, ""))

	// Check hooks invocations. FieldItemInterface::delete() should have been called once
	// for each entity in the bundle.
	checkHooksInvocations(t, map[string]map[string]entity.ContentEntityInterface{fieldtest.MemorizeFieldDelete: bd.entitiesByBundles[bundle]}, fieldtest.Memorized())

	// The field still exists, deleted.
	fields := loadFieldConfigs(t, phparray.Of("uuid", f.UUID(), "include_deleted", true))
	df, ok := fields[f.UUID()].(*fieldmodule.FieldConfig)
	assert.True(t, ok)
	assert.True(t, ok && df.IsDeleted())

	// Purge again to purge the field.
	assert.NoError(t, k.Purger.PurgeBatch(k.Ctx, 0, ""))
	// The field is gone.
	fields = loadFieldConfigs(t, phparray.Of("uuid", f.UUID(), "include_deleted", true))
	assert.Equal(t, 0, len(fields), "The field is purged.")
	// The field storage still exists, not deleted.
	storages := loadFieldStorageConfigs(t, phparray.Of("uuid", fieldStorage.UUID(), "include_deleted", true))
	sd, ok := storages[fieldStorage.UUID()].(*fieldmodule.FieldStorageConfig)
	assert.True(t, ok)
	assert.False(t, ok && sd.IsDeleted())

	// Delete the second field.
	bundle = bd.bundles[1]
	f = must(fieldmodule.LoadFieldConfigByName(k.Ctx, k.EntityTypes, bdEntityTypeID, bundle, fieldName))
	assert.NoError(t, f.Delete(k.Ctx))

	// Assert that FieldItemInterface::delete() was not called yet.
	assert.Equal(t, 0, len(fieldtest.Memorized()), "No field hooks were called.")

	// Purge the data.
	assert.NoError(t, k.Purger.PurgeBatch(k.Ctx, 10, ""))

	// Check hooks invocations (same as above, for the 2nd bundle).
	checkHooksInvocations(t, map[string]map[string]entity.ContentEntityInterface{fieldtest.MemorizeFieldDelete: bd.entitiesByBundles[bundle]}, fieldtest.Memorized())

	// The field and the storage still exist, deleted.
	fields = loadFieldConfigs(t, phparray.Of("uuid", f.UUID(), "include_deleted", true))
	df, ok = fields[f.UUID()].(*fieldmodule.FieldConfig)
	assert.True(t, ok)
	assert.True(t, ok && df.IsDeleted())
	storages = loadFieldStorageConfigs(t, phparray.Of("uuid", fieldStorage.UUID(), "include_deleted", true))
	sd, ok = storages[fieldStorage.UUID()].(*fieldmodule.FieldStorageConfig)
	assert.True(t, ok)
	assert.True(t, ok && sd.IsDeleted())

	// Purge again to purge the field and the storage.
	assert.NoError(t, k.Purger.PurgeBatch(k.Ctx, 0, ""))

	// The field and the storage are gone.
	fields = loadFieldConfigs(t, phparray.Of("uuid", f.UUID(), "include_deleted", true))
	assert.Equal(t, 0, len(fields), "The field is purged.")
	storages = loadFieldStorageConfigs(t, phparray.Of("uuid", fieldStorage.UUID(), "include_deleted", true))
	assert.Equal(t, 0, len(storages), "The field storage is purged.")
}

// bdEntityTypeID is $this->entityTypeId.
const bdEntityTypeID = "entity_test"

// bulkDelete is BulkDeleteTest's state.
type bulkDelete struct {
	bundles       []string
	fieldStorages []*fieldmodule.FieldStorageConfig
	// entities and entitiesByBundles are keyed by entity ID (as a string).
	entities          map[string]entity.ContentEntityInterface
	entitiesByBundles map[string]map[string]entity.ContentEntityInterface
}

var bd *bulkDelete

// bdQuery is \Drupal::entityQuery('entity_test')->accessCheck(FALSE)->condition('type',
// $bundle), more conditions, ->execute().
func bdQuery(t *testing.T, bundle string, more func(entity.QueryInterface)) *phparray.Array {
	t.Helper()
	q := k.Query(bdEntityTypeID, "AND").AccessCheck(false).Condition("type", bundle, "", "")
	if more != nil {
		more(q)
	}
	return must(q.Execute(k.Ctx)).(*phparray.Array)
}

// checkHooksInvocations is checkHooksInvocations(): each expected entity was the first
// argument of one invocation of the hook.
func checkHooksInvocations(t *testing.T, expected map[string]map[string]entity.ContentEntityInterface, actual map[string][][]any) {
	t.Helper()
	for hook, invocations := range expected {
		actualInvocations := actual[hook]
		// Check that the number of invocations is correct.
		assert.Equal(t, len(invocations), len(actualInvocations), hook+"() was called the expected number of times.")
		// Check that the hook was called for each expected argument.
		for _, argument := range invocations {
			found := false
			for _, args := range actualInvocations {
				if e, ok := args[0].(entity.EntityInterface); ok && phparray.LooseEqual(e.ID(), argument.ID()) {
					found = true
					break
				}
			}
			assert.True(t, found, hook+"() was called on expected argument")
		}
	}
}
