// Ported from Drupal 11.4.14 core/modules/field/tests/src/Kernel/FieldAttachStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"fmt"
	"math/rand/v2"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	fieldmodule "github.com/Rational-Boxes/GoPal/go-implentation/modules/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/field/fieldtest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FieldAttachStorageTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->installEntitySchema('entity_test_rev');
//	}
func FieldAttachStorageTest_setUp(t *testing.T) {
	FieldKernelTestBase_setUp(t)
	k.InstallEntitySchema("entity_test_rev")
}

// FieldAttachStorageTest_testFieldAttachSaveLoad ports:
//
//	public function testFieldAttachSaveLoad(): void {
//	  $entity_type = 'entity_test_rev';
//	  $this->createFieldWithStorage('', $entity_type);
//	  $cardinality = $this->fieldTestData->field_storage->getCardinality();
//
//	  // @todo Test empty values filtering and "compression" (store consecutive deltas).
//	  // Preparation: create three revisions and store them in $revision array.
//	  $values = [];
//	  $entity = $this->container->get('entity_type.manager')
//	    ->getStorage($entity_type)
//	    ->create();
//	  for ($revision_id = 0; $revision_id < 3; $revision_id++) {
//	    // Note: we try to insert one extra value.
//	    $current_values = $this->_generateTestFieldValues($cardinality + 1);
//	    $entity->{$this->fieldTestData->field_name}->setValue($current_values);
//	    $entity->setNewRevision();
//	    $entity->save();
//	    $entity_id = $entity->id();
//	    $current_revision = $entity->getRevisionId();
//	    $values[$current_revision] = $current_values;
//	  }
//
//	  /** @var \Drupal\Core\Entity\RevisionableStorageInterface $storage */
//	  $storage = $this->container->get('entity_type.manager')->getStorage($entity_type);
//	  $storage->resetCache();
//	  $entity = $storage->load($entity_id);
//	  // Confirm current revision loads the correct data.
//	  // Number of values per field loaded equals the field cardinality.
//	  $this->assertCount($cardinality, $entity->{$this->fieldTestData->field_name}, 'Current revision: expected number of values');
//	  for ($delta = 0; $delta < $cardinality; $delta++) {
//	    // The field value loaded matches the one inserted or updated.
//	    $this->assertEquals($values[$current_revision][$delta]['value'], $entity->{$this->fieldTestData->field_name}[$delta]->value, "Current revision: expected value $delta was found.");
//	  }
//
//	  // Confirm each revision loads the correct data.
//	  foreach (array_keys($values) as $revision_id) {
//	    $entity = $storage->loadRevision($revision_id);
//	    // Number of values per field loaded equals the field cardinality.
//	    $this->assertCount($cardinality, $entity->{$this->fieldTestData->field_name}, "Revision $revision_id: expected number of values.");
//	    for ($delta = 0; $delta < $cardinality; $delta++) {
//	      // The field value loaded matches the one inserted or updated.
//	      $this->assertEquals($values[$revision_id][$delta]['value'], $entity->{$this->fieldTestData->field_name}[$delta]->value, "Revision $revision_id: expected value $delta was found.");
//	    }
//	  }
//	}
func FieldAttachStorageTest_testFieldAttachSaveLoad(t *testing.T) {
	entityType := "entity_test_rev"
	k.CreateFieldWithStorage("", entityType, "")
	fieldName := k.FieldTestData["field_name"].(string)
	cardinality := k.FieldTestData["field_storage"].(*fieldmodule.FieldStorageConfig).Cardinality()

	values := map[any]*phparray.Array{}
	var revisions []any
	e := k.Create(entityType, phparray.New())
	var entityID, currentRevision any
	for revisionID := 0; revisionID < 3; revisionID++ {
		current := fieldtest.GenerateTestFieldValues(cardinality + 1)
		assert.NoError(t, items(e, fieldName).SetValue(current, true))
		assert.NoError(t, e.ContentEntity().SetNewRevision(true))
		k.Save(e)
		entityID = e.ID()
		currentRevision = e.ContentEntity().RevisionID()
		values[currentRevision] = current
		revisions = append(revisions, currentRevision)
	}

	storage := k.Storage(entityType)
	storage.ResetCache(nil)
	e = k.Load(entityType, entityID)
	assert.Equal(t, cardinality, items(e, fieldName).Count(), "Current revision: expected number of values")
	for delta := 0; delta < cardinality; delta++ {
		want := values[currentRevision].Value(delta).(*phparray.Array).Value("value")
		assert.True(t, phparray.LooseEqual(want, itemValue(e, fieldName, delta)), fmt.Sprintf("Current revision: expected value %d was found.", delta))
	}

	for _, revisionID := range revisions {
		r := must(storage.LoadRevision(k.Ctx, revisionID)).(entity.ContentEntityInterface)
		assert.Equal(t, cardinality, items(r, fieldName).Count(), fmt.Sprintf("Revision %v: expected number of values.", revisionID))
		for delta := 0; delta < cardinality; delta++ {
			want := values[revisionID].Value(delta).(*phparray.Array).Value("value")
			assert.True(t, phparray.LooseEqual(want, itemValue(r, fieldName, delta)), fmt.Sprintf("Revision %v: expected value %d was found.", revisionID, delta))
		}
	}
}

// FieldAttachStorageTest_testFieldAttachLoadMultiple ports:
//
//	public function testFieldAttachLoadMultiple(): void {
//	  $entity_type = 'entity_test_rev';
//
//	  // Define 2 bundles.
//	  $bundles = [
//	    1 => 'test_bundle_1',
//	    2 => 'test_bundle_2',
//	  ];
//	  EntityTestHelper::createBundle($bundles[1], entity_type: $entity_type);
//	  EntityTestHelper::createBundle($bundles[2], entity_type: $entity_type);
//	  // Define 3 fields:
//	  // - field_1 is in bundle_1 and bundle_2,
//	  // - field_2 is in bundle_1,
//	  // - field_3 is in bundle_2.
//	  $field_bundles_map = [
//	    1 => [1, 2],
//	    2 => [1],
//	    3 => [2],
//	  ];
//	  for ($i = 1; $i <= 3; $i++) {
//	    $field_names[$i] = 'field_' . $i;
//	    $field_storage = FieldStorageConfig::create([
//	      'field_name' => $field_names[$i],
//	      'entity_type' => $entity_type,
//	      'type' => 'test_field',
//	    ]);
//	    $field_storage->save();
//	    foreach ($field_bundles_map[$i] as $bundle) {
//	      FieldConfig::create([
//	        'field_name' => $field_names[$i],
//	        'entity_type' => $entity_type,
//	        'bundle' => $bundles[$bundle],
//	      ])->save();
//	    }
//	  }
//
//	  // Create one test entity per bundle, with random values.
//	  foreach ($bundles as $index => $bundle) {
//	    $entities[$index] = $this->container->get('entity_type.manager')
//	      ->getStorage($entity_type)
//	      ->create(['id' => $index, 'revision_id' => $index, 'type' => $bundle]);
//	    $entity = clone($entities[$index]);
//	    foreach ($field_names as $field_name) {
//	      if (!$entity->hasField($field_name)) {
//	        continue;
//	      }
//	      $values[$index][$field_name] = mt_rand(1, 127);
//	      $entity->$field_name->setValue(['value' => $values[$index][$field_name]]);
//	    }
//	    $entity->enforceIsNew();
//	    $entity->save();
//	  }
//
//	  // Check that a single load correctly loads field values for both entities.
//	  $controller = \Drupal::entityTypeManager()->getStorage($entity->getEntityTypeId());
//	  $controller->resetCache();
//	  $entities = $controller->loadMultiple();
//	  foreach ($entities as $index => $entity) {
//	    foreach ($field_names as $field_name) {
//	      if (!$entity->hasField($field_name)) {
//	        continue;
//	      }
//	      // The field value loaded matches the one inserted.
//	      $this->assertEquals($values[$index][$field_name], $entity->{$field_name}->value, "Entity $index: expected value was found.");
//	    }
//	  }
//	}
func FieldAttachStorageTest_testFieldAttachLoadMultiple(t *testing.T) {
	entityType := "entity_test_rev"
	bundles := map[int]string{1: "test_bundle_1", 2: "test_bundle_2"}
	k.CreateBundle(bundles[1], "", entityType)
	k.CreateBundle(bundles[2], "", entityType)
	fieldBundlesMap := map[int][]int{1: {1, 2}, 2: {1}, 3: {2}}
	fieldNames := map[int]string{}
	for i := 1; i <= 3; i++ {
		fieldNames[i] = fmt.Sprintf("field_%d", i)
		fs := k.CreateFieldStorage(phparray.Of("field_name", fieldNames[i], "entity_type", entityType, "type", "test_field"))
		k.SaveConfig(fs)
		for _, b := range fieldBundlesMap[i] {
			k.SaveConfig(k.CreateField(phparray.Of("field_name", fieldNames[i], "entity_type", entityType, "bundle", bundles[b])))
		}
	}

	values := map[int]map[string]int64{}
	for index := 1; index <= 2; index++ {
		init := k.Create(entityType, phparray.Of("id", int64(index), "revision_id", int64(index), "type", bundles[index]))
		e := entity.Clone(init).(entity.ContentEntityInterface)
		values[index] = map[string]int64{}
		for i := 1; i <= 3; i++ {
			fieldName := fieldNames[i]
			if !e.ContentEntity().HasField(fieldName) {
				continue
			}
			values[index][fieldName] = int64(1 + rand.IntN(127))
			assert.NoError(t, items(e, fieldName).SetValue(phparray.Of("value", values[index][fieldName]), true))
		}
		e.EnforceIsNew(true)
		k.Save(e)
	}

	controller := k.Storage(entityType)
	controller.ResetCache(nil)
	entities := must(controller.LoadMultiple(k.Ctx, nil))
	assert.Equal(t, 2, len(entities))
	for _, v := range entities {
		// adapt: loadMultiple() is keyed by ID in PHP; the Go storage returns a list, so
		// the index is the entity ID (created as 1 and 2).
		index := int(phparray.ToInt(v.ID()))
		e := v.(entity.ContentEntityInterface)
		for i := 1; i <= 3; i++ {
			fieldName := fieldNames[i]
			if !e.ContentEntity().HasField(fieldName) {
				continue
			}
			assert.True(t, phparray.LooseEqual(values[index][fieldName], itemValue(e, fieldName, 0)), fmt.Sprintf("Entity %d: expected value was found.", index))
		}
	}
}

// FieldAttachStorageTest_testFieldAttachSaveEmptyData ports:
//
//	public function testFieldAttachSaveEmptyData(): void {
//	  $entity_type = 'entity_test';
//	  $this->createFieldWithStorage('', $entity_type);
//
//	  $entity_init = $this->container->get('entity_type.manager')
//	    ->getStorage($entity_type)
//	    ->create(['id' => 1]);
//
//	  // Insert: Field is NULL.
//	  $entity = clone $entity_init;
//	  $entity->{$this->fieldTestData->field_name} = NULL;
//	  $entity->enforceIsNew();
//	  $entity = $this->entitySaveReload($entity);
//	  $this->assertTrue($entity->{$this->fieldTestData->field_name}->isEmpty(), 'Insert: NULL field results in no value saved');
//
//	  // All saves after this point should be updates, not inserts.
//	  $entity_init->enforceIsNew(FALSE);
//
//	  // Add some real data.
//	  $entity = clone($entity_init);
//	  $values = $this->_generateTestFieldValues(1);
//	  $entity->{$this->fieldTestData->field_name} = $values;
//	  $entity = $this->entitySaveReload($entity);
//	  $this->assertEquals($values, $entity->{$this->fieldTestData->field_name}->getValue(), 'Field data saved');
//
//	  // Update: Field is NULL. Data should be wiped.
//	  $entity = clone($entity_init);
//	  $entity->{$this->fieldTestData->field_name} = NULL;
//	  $entity = $this->entitySaveReload($entity);
//	  $this->assertTrue($entity->{$this->fieldTestData->field_name}->isEmpty(), 'Update: NULL field removes existing values');
//
//	  // Re-add some data.
//	  $entity = clone($entity_init);
//	  $values = $this->_generateTestFieldValues(1);
//	  $entity->{$this->fieldTestData->field_name} = $values;
//	  $entity = $this->entitySaveReload($entity);
//	  $this->assertEquals($values, $entity->{$this->fieldTestData->field_name}->getValue(), 'Field data saved');
//
//	  // Update: Field is empty array. Data should be wiped.
//	  $entity = clone($entity_init);
//	  $entity->{$this->fieldTestData->field_name} = [];
//	  $entity = $this->entitySaveReload($entity);
//	  $this->assertTrue($entity->{$this->fieldTestData->field_name}->isEmpty(), 'Update: empty array removes existing values');
//	}
func FieldAttachStorageTest_testFieldAttachSaveEmptyData(t *testing.T) {
	entityType := "entity_test"
	k.CreateFieldWithStorage("", entityType, "")
	fieldName := k.FieldTestData["field_name"].(string)

	init := k.Create(entityType, phparray.Of("id", int64(1)))

	e := entity.Clone(init).(entity.ContentEntityInterface)
	must(e.ContentEntity().Set(fieldName, nil, true))
	e.EnforceIsNew(true)
	e = k.EntitySaveReload(e).(entity.ContentEntityInterface)
	assert.True(t, items(e, fieldName).IsEmpty(), "Insert: NULL field results in no value saved")

	init.EnforceIsNew(false)

	e = entity.Clone(init).(entity.ContentEntityInterface)
	values := fieldtest.GenerateTestFieldValues(1)
	must(e.ContentEntity().Set(fieldName, values, true))
	e = k.EntitySaveReload(e).(entity.ContentEntityInterface)
	sameArray(t, values, items(e, fieldName).Value(), "Field data saved")

	e = entity.Clone(init).(entity.ContentEntityInterface)
	must(e.ContentEntity().Set(fieldName, nil, true))
	e = k.EntitySaveReload(e).(entity.ContentEntityInterface)
	assert.True(t, items(e, fieldName).IsEmpty(), "Update: NULL field removes existing values")

	e = entity.Clone(init).(entity.ContentEntityInterface)
	values = fieldtest.GenerateTestFieldValues(1)
	must(e.ContentEntity().Set(fieldName, values, true))
	e = k.EntitySaveReload(e).(entity.ContentEntityInterface)
	sameArray(t, values, items(e, fieldName).Value(), "Field data saved")

	e = entity.Clone(init).(entity.ContentEntityInterface)
	must(e.ContentEntity().Set(fieldName, phparray.New(), true))
	e = k.EntitySaveReload(e).(entity.ContentEntityInterface)
	assert.True(t, items(e, fieldName).IsEmpty(), "Update: empty array removes existing values")
}

// FieldAttachStorageTest_testFieldAttachSaveEmptyDataDefaultValue ports:
//
//	public function testFieldAttachSaveEmptyDataDefaultValue(): void {
//	  $entity_type = 'entity_test_rev';
//	  $this->createFieldWithStorage('', $entity_type);
//
//	  // Add a default value function.
//	  $this->fieldTestData->field->set('default_value_callback', FieldTestHelper::class . '::defaultValue');
//	  $this->fieldTestData->field->save();
//
//	  // Verify that fields are populated with default values.
//	  $entity_init = $this->container->get('entity_type.manager')
//	    ->getStorage($entity_type)
//	    ->create(['id' => 1, 'revision_id' => 1]);
//	  $this->assertInstanceOf(EntityTestRev::class, $entity_init);
//	  $default = FieldTestHelper::defaultValue($entity_init, $this->fieldTestData->field);
//	  $this->assertEquals($default, $entity_init->{$this->fieldTestData->field_name}->getValue(), 'Default field value correctly populated.');
//
//	  // Insert: Field is NULL.
//	  $entity = clone($entity_init);
//	  $entity->{$this->fieldTestData->field_name} = NULL;
//	  $entity->enforceIsNew();
//	  $entity = $this->entitySaveReload($entity);
//	  $this->assertTrue($entity->{$this->fieldTestData->field_name}->isEmpty(), 'Insert: NULL field results in no value saved');
//
//	  // Verify that prepopulated field values are not overwritten by defaults.
//	  $value = [['value' => $default[0]['value'] - mt_rand(1, 127)]];
//	  $entity = $this->container->get('entity_type.manager')
//	    ->getStorage($entity_type)
//	    ->create(['type' => $entity_init->bundle(), $this->fieldTestData->field_name => $value]);
//	  $this->assertEquals($value, $entity->{$this->fieldTestData->field_name}->getValue(), 'Prepopulated field value correctly maintained.');
//	}
func FieldAttachStorageTest_testFieldAttachSaveEmptyDataDefaultValue(t *testing.T) {
	entityType := "entity_test_rev"
	k.CreateFieldWithStorage("", entityType, "")
	fieldName := k.FieldTestData["field_name"].(string)
	f := k.FieldTestData["field"].(*fieldmodule.FieldConfig)

	must(f.Set("default_value_callback", fieldtest.DefaultValueCallbackName))
	k.SaveConfig(f)

	init := k.Create(entityType, phparray.Of("id", int64(1), "revision_id", int64(1)))
	assert.Equal(t, "entity_test_rev", init.EntityTypeID())
	def := fieldtest.DefaultValue(init, f.FieldDefinition())
	sameArray(t, def, items(init, fieldName).Value(), "Default field value correctly populated.")

	e := entity.Clone(init).(entity.ContentEntityInterface)
	must(e.ContentEntity().Set(fieldName, nil, true))
	e.EnforceIsNew(true)
	e = k.EntitySaveReload(e).(entity.ContentEntityInterface)
	assert.True(t, items(e, fieldName).IsEmpty(), "Insert: NULL field results in no value saved")

	defValue := phparray.ToInt(def.(*phparray.Array).Value(0).(*phparray.Array).Value("value"))
	value := phparray.List(phparray.Of("value", defValue-int64(1+rand.IntN(127))))
	e = k.Create(entityType, phparray.Of("type", init.Bundle(), fieldName, value))
	sameArray(t, value, items(e, fieldName).Value(), "Prepopulated field value correctly maintained.")
}

// FieldAttachStorageTest_testFieldAttachDelete ports:
//
//	public function testFieldAttachDelete(): void {
//	  $entity_type = 'entity_test_rev';
//	  $this->createFieldWithStorage('', $entity_type);
//	  $cardinality = $this->fieldTestData->field_storage->getCardinality();
//	  $entity = $this->container->get('entity_type.manager')
//	    ->getStorage($entity_type)
//	    ->create(['type' => $this->fieldTestData->field->getTargetBundle()]);
//	  $vids = [];
//
//	  // Create revision 0.
//	  $values = $this->_generateTestFieldValues($cardinality);
//	  $entity->{$this->fieldTestData->field_name} = $values;
//	  $entity->save();
//	  $vids[] = $entity->getRevisionId();
//
//	  // Create revision 1.
//	  $entity->setNewRevision();
//	  $entity->save();
//	  $vids[] = $entity->getRevisionId();
//
//	  // Create revision 2.
//	  $entity->setNewRevision();
//	  $entity->save();
//	  $vids[] = $entity->getRevisionId();
//	  /** @var \Drupal\Core\Entity\RevisionableStorageInterface $controller */
//	  $controller = $this->container->get('entity_type.manager')->getStorage($entity->getEntityTypeId());
//	  $controller->resetCache();
//
//	  // Confirm each revision loads.
//	  foreach ($vids as $vid) {
//	    $revision = $controller->loadRevision($vid);
//	    $this->assertCount($cardinality, $revision->{$this->fieldTestData->field_name}, "The test entity revision $vid has $cardinality values.");
//	  }
//
//	  // Delete revision 1, confirm the other two still load.
//	  $controller->deleteRevision($vids[1]);
//	  $controller->resetCache();
//	  foreach ([0, 2] as $key) {
//	    $vid = $vids[$key];
//	    $revision = $controller->loadRevision($vid);
//	    $this->assertCount($cardinality, $revision->{$this->fieldTestData->field_name}, "The test entity revision $vid has $cardinality values.");
//	  }
//
//	  // Confirm the current revision still loads.
//	  $controller->resetCache();
//	  $current = $controller->load($entity->id());
//	  $this->assertCount($cardinality, $current->{$this->fieldTestData->field_name}, "The test entity current revision has $cardinality values.");
//
//	  // Delete all field data, confirm nothing loads.
//	  $entity->delete();
//	  $controller->resetCache();
//	  foreach ([0, 1, 2] as $vid) {
//	    $revision = $controller->loadRevision($vid);
//	    $this->assertNull($revision);
//	  }
//	  $this->assertNull($controller->load($entity->id()));
//	}
func FieldAttachStorageTest_testFieldAttachDelete(t *testing.T) {
	entityType := "entity_test_rev"
	k.CreateFieldWithStorage("", entityType, "")
	fieldName := k.FieldTestData["field_name"].(string)
	f := k.FieldTestData["field"].(*fieldmodule.FieldConfig)
	cardinality := k.FieldTestData["field_storage"].(*fieldmodule.FieldStorageConfig).Cardinality()
	e := k.Create(entityType, phparray.Of("type", f.TargetBundle()))
	var vids []any

	values := fieldtest.GenerateTestFieldValues(cardinality)
	must(e.ContentEntity().Set(fieldName, values, true))
	k.Save(e)
	vids = append(vids, e.ContentEntity().RevisionID())

	assert.NoError(t, e.ContentEntity().SetNewRevision(true))
	k.Save(e)
	vids = append(vids, e.ContentEntity().RevisionID())

	assert.NoError(t, e.ContentEntity().SetNewRevision(true))
	k.Save(e)
	vids = append(vids, e.ContentEntity().RevisionID())
	controller := k.Storage(e.EntityTypeID())
	controller.ResetCache(nil)

	for _, vid := range vids {
		r := must(controller.LoadRevision(k.Ctx, vid)).(entity.ContentEntityInterface)
		assert.Equal(t, cardinality, items(r, fieldName).Count(), fmt.Sprintf("The test entity revision %v has %d values.", vid, cardinality))
	}

	assert.NoError(t, controller.DeleteRevision(k.Ctx, vids[1]))
	controller.ResetCache(nil)
	for _, key := range []int{0, 2} {
		vid := vids[key]
		r := must(controller.LoadRevision(k.Ctx, vid)).(entity.ContentEntityInterface)
		assert.Equal(t, cardinality, items(r, fieldName).Count(), fmt.Sprintf("The test entity revision %v has %d values.", vid, cardinality))
	}

	controller.ResetCache(nil)
	current := k.Load(entityType, e.ID())
	assert.Equal(t, cardinality, items(current, fieldName).Count(), fmt.Sprintf("The test entity current revision has %d values.", cardinality))

	assert.NoError(t, e.Delete(k.Ctx))
	controller.ResetCache(nil)
	// Drupal loops over the literal revision IDs 0, 1 and 2 (not $vids); the port
	// keeps that.
	for _, vid := range []int64{0, 1, 2} {
		r := must(controller.LoadRevision(k.Ctx, vid))
		assert.Nil(t, r)
	}
	assert.Nil(t, k.Load(entityType, e.ID()))
}

// FieldAttachStorageTest_testEntityCreateBundle ports:
//
//	public function testEntityCreateBundle(): void {
//	  $entity_type = 'entity_test_rev';
//	  $this->createFieldWithStorage('', $entity_type);
//	  $cardinality = $this->fieldTestData->field_storage->getCardinality();
//
//	  // Create a new bundle.
//	  $new_bundle = 'test_bundle_' . $this->randomMachineName();
//	  EntityTestHelper::createBundle($new_bundle, NULL, $entity_type);
//
//	  // Add a field to that bundle.
//	  $this->fieldTestData->field_definition['bundle'] = $new_bundle;
//	  FieldConfig::create($this->fieldTestData->field_definition)->save();
//
//	  // Save an entity with data in the field.
//	  $entity = $this->container->get('entity_type.manager')
//	    ->getStorage($entity_type)
//	    ->create(['type' => $this->fieldTestData->field->getTargetBundle()]);
//	  $values = $this->_generateTestFieldValues($cardinality);
//	  $entity->{$this->fieldTestData->field_name} = $values;
//
//	  // Verify the field data is present on load.
//	  $entity = $this->entitySaveReload($entity);
//	  $this->assertCount($cardinality, $entity->{$this->fieldTestData->field_name}, "Data is retrieved for the new bundle");
//	}
func FieldAttachStorageTest_testEntityCreateBundle(t *testing.T) {
	entityType := "entity_test_rev"
	k.CreateFieldWithStorage("", entityType, "")
	fieldName := k.FieldTestData["field_name"].(string)
	cardinality := k.FieldTestData["field_storage"].(*fieldmodule.FieldStorageConfig).Cardinality()

	newBundle := "test_bundle_" + testkit.RandomMachineName(t, 8)
	k.CreateBundle(newBundle, "", entityType)

	def := k.FieldTestData["field_definition"].(*phparray.Array)
	def.Set("bundle", newBundle)
	k.SaveConfig(k.CreateField(def.Copy()))

	f := k.FieldTestData["field"].(*fieldmodule.FieldConfig)
	e := k.Create(entityType, phparray.Of("type", f.TargetBundle()))
	values := fieldtest.GenerateTestFieldValues(cardinality)
	must(e.ContentEntity().Set(fieldName, values, true))

	e = k.EntitySaveReload(e).(entity.ContentEntityInterface)
	assert.Equal(t, cardinality, items(e, fieldName).Count(), "Data is retrieved for the new bundle")
}

// FieldAttachStorageTest_testEntityDeleteBundle ports:
//
//	public function testEntityDeleteBundle(): void {
//	  $entity_type = 'entity_test_rev';
//	  $this->createFieldWithStorage('', $entity_type);
//
//	  // Create a new bundle.
//	  $new_bundle = 'test_bundle_' . $this->randomMachineName();
//	  EntityTestHelper::createBundle($new_bundle, NULL, $entity_type);
//
//	  // Add a field to that bundle.
//	  $this->fieldTestData->field_definition['bundle'] = $new_bundle;
//	  FieldConfig::create($this->fieldTestData->field_definition)->save();
//
//	  // Create a second field for the test bundle.
//	  $field_name = $this->randomMachineName() . '_field_name';
//	  $field_storage = [
//	    'field_name' => $field_name,
//	    'entity_type' => $entity_type,
//	    'type' => 'test_field',
//	    'cardinality' => 1,
//	  ];
//	  FieldStorageConfig::create($field_storage)->save();
//	  $field = [
//	    'field_name' => $field_name,
//	    'entity_type' => $entity_type,
//	    'bundle' => $this->fieldTestData->field->getTargetBundle(),
//	    'label' => $this->randomMachineName() . '_label',
//	    'description' => $this->randomMachineName() . '_description',
//	    'weight' => mt_rand(0, 127),
//	  ];
//	  FieldConfig::create($field)->save();
//
//	  // Save an entity with data for both fields.
//	  $entity = $this->container->get('entity_type.manager')
//	    ->getStorage($entity_type)
//	    ->create(['type' => $this->fieldTestData->field->getTargetBundle()]);
//	  $values = $this->_generateTestFieldValues($this->fieldTestData->field_storage->getCardinality());
//	  $entity->{$this->fieldTestData->field_name} = $values;
//	  $entity->{$field_name} = $this->_generateTestFieldValues(1);
//	  $entity = $this->entitySaveReload($entity);
//
//	  // Verify the fields are present on load.
//	  $this->assertCount(4, $entity->{$this->fieldTestData->field_name}, 'First field got loaded');
//	  $this->assertCount(1, $entity->{$field_name}, 'Second field got loaded');
//
//	  // Delete the bundle. The form display has to be deleted first to prevent
//	  // schema errors when fields attached to the deleted bundle are themselves
//	  // deleted, which triggers an update of the form display.
//	  $this->container->get('entity_display.repository')
//	    ->getFormDisplay($entity_type, $this->fieldTestData->field->getTargetBundle())
//	    ->delete();
//	  EntityTestHelper::deleteBundle($this->fieldTestData->field->getTargetBundle(), $entity_type);
//
//	  // Verify no data gets loaded.
//	  $controller = $this->container->get('entity_type.manager')->getStorage($entity->getEntityTypeId());
//	  $controller->resetCache();
//	  $entity = $controller->load($entity->id());
//
//	  $this->assertEmpty($entity->{$this->fieldTestData->field_name}, 'No data for first field');
//	  $this->assertEmpty($entity->{$field_name}, 'No data for second field');
//
//	  // Verify that the fields are gone.
//	  $this->assertNull(FieldConfig::load('entity_test.' . $this->fieldTestData->field->getTargetBundle() . '.' . $this->fieldTestData->field_name), "First field is deleted");
//	  $this->assertNull(FieldConfig::load('entity_test.' . $field['bundle'] . '.' . $field_name), "Second field is deleted");
//	}
func FieldAttachStorageTest_testEntityDeleteBundle(t *testing.T) {
	entityType := "entity_test_rev"
	k.CreateFieldWithStorage("", entityType, "")
	firstName := k.FieldTestData["field_name"].(string)
	f := k.FieldTestData["field"].(*fieldmodule.FieldConfig)

	newBundle := "test_bundle_" + testkit.RandomMachineName(t, 8)
	k.CreateBundle(newBundle, "", entityType)

	def := k.FieldTestData["field_definition"].(*phparray.Array)
	def.Set("bundle", newBundle)
	k.SaveConfig(k.CreateField(def.Copy()))

	fieldName := testkit.RandomMachineName(t, 8) + "_field_name"
	k.SaveConfig(k.CreateFieldStorage(phparray.Of("field_name", fieldName, "entity_type", entityType, "type", "test_field", "cardinality", int64(1))))
	fieldValues := phparray.Of("field_name", fieldName, "entity_type", entityType, "bundle", f.TargetBundle(),
		"label", testkit.RandomMachineName(t, 8)+"_label",
		"description", testkit.RandomMachineName(t, 8)+"_description",
		"weight", int64(rand.IntN(128)))
	k.SaveConfig(k.CreateField(fieldValues.Copy()))

	e := k.Create(entityType, phparray.Of("type", f.TargetBundle()))
	values := fieldtest.GenerateTestFieldValues(k.FieldTestData["field_storage"].(*fieldmodule.FieldStorageConfig).Cardinality())
	must(e.ContentEntity().Set(firstName, values, true))
	must(e.ContentEntity().Set(fieldName, fieldtest.GenerateTestFieldValues(1), true))
	e = k.EntitySaveReload(e).(entity.ContentEntityInterface)

	assert.Equal(t, 4, items(e, firstName).Count(), "First field got loaded")
	assert.Equal(t, 1, items(e, fieldName).Count(), "Second field got loaded")

	// adapt: the form display delete is dropped: entity displays are not ported (and
	// createFieldWithStorage() created none).
	k.DeleteBundle(f.TargetBundle(), entityType)

	controller := k.Storage(e.EntityTypeID())
	controller.ResetCache(nil)
	e = k.Load(entityType, e.ID())

	// adapt: the fields are gone with the bundle, so PHP's $entity->{$name} is __get() on
	// an unknown field: the (unset) value, NULL. The port asserts the same emptiness.
	assert.True(t, magicGetEmpty(e, firstName), "No data for first field")
	assert.True(t, magicGetEmpty(e, fieldName), "No data for second field")

	// Drupal loads 'entity_test.<bundle>.<name>' although the fields are on
	// entity_test_rev, so both lookups are NULL whatever happened; the port keeps the IDs.
	assert.Nil(t, must(fieldmodule.LoadFieldConfigByName(k.Ctx, k.EntityTypes, "entity_test", f.TargetBundle(), firstName)), "First field is deleted")
	assert.Nil(t, must(fieldmodule.LoadFieldConfigByName(k.Ctx, k.EntityTypes, "entity_test", phparray.ScalarString(fieldValues.Value("bundle")), fieldName)), "Second field is deleted")
}
