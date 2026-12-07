// Ported from Drupal 11.4.14 core/modules/field/tests/src/Kernel/FieldDataCountTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"math/rand/v2"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	fieldmodule "github.com/Rational-Boxes/GoPal/go-implentation/modules/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/field/fieldtest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FieldDataCountTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->installEntitySchema('entity_test_rev');
//	  $this->storage = \Drupal::entityTypeManager()->getStorage('entity_test');
//	  $this->storageRev = \Drupal::entityTypeManager()->getStorage('entity_test_rev');
//	  $this->storageUser = \Drupal::entityTypeManager()->getStorage('user');
//	}
func FieldDataCountTest_setUp(t *testing.T) {
	FieldKernelTestBase_setUp(t)
	k.InstallEntitySchema("entity_test_rev")
}

// FieldDataCountTest_testEntityCountAndHasData ports:
//
//	public function testEntityCountAndHasData(): void {
//	  // Create a field with a cardinality of 2 to show that we are counting
//	  // entities and not rows in a table.
//	  /** @var \Drupal\field\Entity\FieldStorageConfig $field_storage */
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => 'field_int',
//	    'entity_type' => 'entity_test',
//	    'type' => 'integer',
//	    'cardinality' => 2,
//	  ]);
//	  $field_storage->save();
//	  FieldConfig::create([
//	    'field_storage' => $field_storage,
//	    'bundle' => 'entity_test',
//	  ])->save();
//
//	  $this->assertFalse($field_storage->hasData(), 'There are no entities with field data.');
//	  $this->assertSame(0, $this->storage->countFieldData($field_storage), 'There are 0 entities with field data.');
//
//	  // Create 1 entity without the field.
//	  $entity = EntityTest::create();
//	  $entity->name->value = $this->randomMachineName();
//	  $entity->save();
//
//	  $this->assertFalse($field_storage->hasData(), 'There are no entities with field data.');
//	  $this->assertSame(0, $this->storage->countFieldData($field_storage), 'There are 0 entities with field data.');
//
//	  // Create 12 entities to ensure that the purging works as expected.
//	  for ($i = 0; $i < 12; $i++) {
//	    $entity = EntityTest::create();
//	    $entity->field_int[] = mt_rand(1, 99);
//	    $entity->field_int[] = mt_rand(1, 99);
//	    $entity->name[] = $this->randomMachineName();
//	    $entity->save();
//	  }
//
//	  $storage = \Drupal::entityTypeManager()->getStorage('entity_test');
//	  if ($storage instanceof SqlContentEntityStorage) {
//	    // Count the actual number of rows in the field table.
//	    $table_mapping = $storage->getTableMapping();
//	    $field_table_name = $table_mapping->getDedicatedDataTableName($field_storage);
//	    $result = Database::getConnection()->select($field_table_name, 't')
//	      ->fields('t')
//	      ->countQuery()
//	      ->execute()
//	      ->fetchField();
//	    $this->assertEquals(24, $result, 'The field table has 24 rows.');
//	  }
//
//	  $this->assertTrue($field_storage->hasData(), 'There are entities with field data.');
//	  $this->assertEquals(12, $this->storage->countFieldData($field_storage), 'There are 12 entities with field data.');
//
//	  // Ensure the methods work on deleted fields.
//	  $field_storage->delete();
//	  $this->assertTrue($field_storage->hasData(), 'There are entities with deleted field data.');
//	  $this->assertEquals(12, $this->storage->countFieldData($field_storage), 'There are 12 entities with deleted field data.');
//
//	  \Drupal::service(FieldPurger::class)->purgeBatch(6);
//	  $this->assertTrue($field_storage->hasData(), 'There are entities with deleted field data.');
//	  $this->assertEquals(6, $this->storage->countFieldData($field_storage), 'There are 6 entities with deleted field data.');
//
//	  $entity_type = 'entity_test_rev';
//	  $this->createFieldWithStorage('_2', $entity_type);
//
//	  $entity_init = $this->container->get('entity_type.manager')
//	    ->getStorage($entity_type)
//	    ->create(['type' => $entity_type]);
//	  $cardinality = $this->fieldTestData->field_storage_2->getCardinality();
//
//	  $this->assertFalse($this->fieldTestData->field_storage_2->hasData(), 'There are no entities with field data.');
//	  $this->assertSame(0, $this->storageRev->countFieldData($this->fieldTestData->field_storage_2), 'There are 0 entities with field data.');
//
//	  // Create 1 entity with the field.
//	  $entity = clone($entity_init);
//	  $values = $this->_generateTestFieldValues($this->fieldTestData->field_storage_2->getCardinality());
//	  $entity->{$this->fieldTestData->field_name_2} = $values;
//	  $entity->setNewRevision();
//	  $entity->save();
//	  $first_revision = $entity->getRevisionId();
//
//	  $this->assertTrue($this->fieldTestData->field_storage_2->hasData(), 'There are entities with field data.');
//	  $this->assertSame(1, $this->storageRev->countFieldData($this->fieldTestData->field_storage_2), 'There is 1 entity with field data.');
//
//	  $entity->{$this->fieldTestData->field_name_2} = [];
//	  $entity->setNewRevision();
//	  $entity->save();
//
//	  $this->assertTrue($this->fieldTestData->field_storage_2->hasData(), 'There are entities with field data.');
//
//	  /** @var \Drupal\Core\Entity\RevisionableStorageInterface $storage */
//	  $storage = $this->container->get('entity_type.manager')->getStorage($entity_type);
//	  $entity = $storage->loadRevision($first_revision);
//	  $this->assertCount($cardinality, $entity->{$this->fieldTestData->field_name_2}, "Revision $first_revision: expected number of values.");
//	}
func FieldDataCountTest_testEntityCountAndHasData(t *testing.T) {
	storage := k.Storage("entity_test")
	storageRev := k.Storage("entity_test_rev")
	fieldStorage := k.CreateFieldStorage(phparray.Of("field_name", "field_int", "entity_type", "entity_test", "type", "integer", "cardinality", int64(2)))
	k.SaveConfig(fieldStorage)
	k.SaveConfig(k.CreateField(phparray.Of("field_storage", fieldStorage, "bundle", "entity_test")))

	assert.False(t, must(fieldStorage.HasData(k.Ctx)), "There are no entities with field data.")
	assert.Same(t, int64(0), must(storage.CountFieldData(k.Ctx, fieldStorage, false)), "There are 0 entities with field data.")

	// Create 1 entity without the field.
	e := k.Create("entity_test", phparray.New())
	must(e.ContentEntity().Set("name", testkit.RandomMachineName(t, 8), true))
	k.Save(e)

	assert.False(t, must(fieldStorage.HasData(k.Ctx)), "There are no entities with field data.")
	assert.Same(t, int64(0), must(storage.CountFieldData(k.Ctx, fieldStorage, false)), "There are 0 entities with field data.")

	// Create 12 entities to ensure that the purging works as expected.
	for i := 0; i < 12; i++ {
		e := k.Create("entity_test", phparray.New())
		items := must(e.ContentEntity().Get("field_int"))
		must(items.AppendItem(int64(1 + rand.IntN(99))))
		must(items.AppendItem(int64(1 + rand.IntN(99))))
		must(must(e.ContentEntity().Get("name")).AppendItem(testkit.RandomMachineName(t, 8)))
		k.Save(e)
	}

	// Count the actual number of rows in the field table.
	table := storage.TableMapping().DedicatedDataTableName(fieldStorage, false)
	st := must(k.Conn.Select(table, "t", nil).AddFields("t").CountQuery().Execute(k.Ctx))
	v, _, err := st.FetchField(0)
	assert.NoError(t, err)
	assert.Equal(t, int64(24), phparray.ToInt(v), "The field table has 24 rows.")

	assert.True(t, must(fieldStorage.HasData(k.Ctx)), "There are entities with field data.")
	assert.Equal(t, int64(12), must(storage.CountFieldData(k.Ctx, fieldStorage, false)), "There are 12 entities with field data.")

	// Ensure the methods work on deleted fields.
	assert.NoError(t, fieldStorage.Delete(k.Ctx))
	assert.True(t, must(fieldStorage.HasData(k.Ctx)), "There are entities with deleted field data.")
	assert.Equal(t, int64(12), must(storage.CountFieldData(k.Ctx, fieldStorage, false)), "There are 12 entities with deleted field data.")

	assert.NoError(t, k.Purger.PurgeBatch(k.Ctx, 6, ""))
	assert.True(t, must(fieldStorage.HasData(k.Ctx)), "There are entities with deleted field data.")
	assert.Equal(t, int64(6), must(storage.CountFieldData(k.Ctx, fieldStorage, false)), "There are 6 entities with deleted field data.")

	entityType := "entity_test_rev"
	k.CreateFieldWithStorage("_2", entityType, "")
	fieldStorage2 := k.FieldTestData["field_storage_2"].(*fieldmodule.FieldStorageConfig)
	fieldName2 := k.FieldTestData["field_name_2"].(string)

	entityInit := k.Create(entityType, phparray.Of("type", entityType))
	cardinality := fieldStorage2.Cardinality()

	assert.False(t, must(fieldStorage2.HasData(k.Ctx)), "There are no entities with field data.")
	assert.Same(t, int64(0), must(storageRev.CountFieldData(k.Ctx, fieldStorage2, false)), "There are 0 entities with field data.")

	// Create 1 entity with the field.
	e2 := entity.Clone(entityInit).(entity.ContentEntityInterface)
	values := fieldtest.GenerateTestFieldValues(fieldStorage2.Cardinality())
	must(e2.ContentEntity().Set(fieldName2, values, true))
	assert.NoError(t, e2.ContentEntity().SetNewRevision(true))
	k.Save(e2)
	firstRevision := e2.ContentEntity().RevisionID()

	assert.True(t, must(fieldStorage2.HasData(k.Ctx)), "There are entities with field data.")
	assert.Same(t, int64(1), must(storageRev.CountFieldData(k.Ctx, fieldStorage2, false)), "There is 1 entity with field data.")

	must(e2.ContentEntity().Set(fieldName2, phparray.New(), true))
	assert.NoError(t, e2.ContentEntity().SetNewRevision(true))
	k.Save(e2)

	assert.True(t, must(fieldStorage2.HasData(k.Ctx)), "There are entities with field data.")

	rev := must(storageRev.LoadRevision(k.Ctx, firstRevision)).(entity.ContentEntityInterface)
	assert.Equal(t, cardinality, must(rev.ContentEntity().Get(fieldName2)).Count(), "Revision: expected number of values.")
}

// FieldDataCountTest_testCountWithIndex0 ports:
//
//	public function testCountWithIndex0(): void {
//	  // Create a field that will require dedicated storage.
//	  /** @var \Drupal\field\Entity\FieldStorageConfig $field_storage */
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => 'field_int',
//	    'entity_type' => 'user',
//	    'type' => 'integer',
//	    'cardinality' => 2,
//	  ]);
//	  $field_storage->save();
//	  FieldConfig::create([
//	    'field_storage' => $field_storage,
//	    'bundle' => 'user',
//	  ])->save();
//
//	  // Create an entry for the anonymous user, who has user ID 0.
//	  $user = $this->storageUser
//	    ->create([
//	      'uid' => 0,
//	      'name' => 'anonymous',
//	      'mail' => NULL,
//	      'status' => FALSE,
//	      'field_int' => 42,
//	    ]);
//	  $user->save();
//
//	  // Test shared table storage.
//	  $storage = $user->getFieldDefinition('name')->getFieldStorageDefinition();
//	  $this->assertTrue($this->storageUser->countFieldData($storage, TRUE));
//
//	  // Test dedicated table storage.
//	  $storage = $user->getFieldDefinition('field_int')->getFieldStorageDefinition();
//	  $this->assertTrue($this->storageUser->countFieldData($storage, TRUE));
//	}
func FieldDataCountTest_testCountWithIndex0(t *testing.T) {
	storageUser := k.Storage("user")
	// Create a field that will require dedicated storage.
	fieldStorage := k.CreateFieldStorage(phparray.Of("field_name", "field_int", "entity_type", "user", "type", "integer", "cardinality", int64(2)))
	k.SaveConfig(fieldStorage)
	k.SaveConfig(k.CreateField(phparray.Of("field_storage", fieldStorage, "bundle", "user")))

	// Create an entry for the anonymous user, who has user ID 0.
	// adapt: the user stand-in of entitytest has no mail or status field.
	user := k.Create("user", phparray.Of("uid", int64(0), "name", "anonymous", "field_int", int64(42)))
	k.Save(user)

	// Test shared table storage.
	sd := user.ContentEntity().FieldDefinition("name").(field.FieldDefinitionInterface).FieldStorageDefinition()
	assert.True(t, must(storageUser.CountFieldData(k.Ctx, sd, true)) != 0)

	// Test dedicated table storage.
	sd = user.ContentEntity().FieldDefinition("field_int").(field.FieldDefinitionInterface).FieldStorageDefinition()
	assert.True(t, must(storageUser.CountFieldData(k.Ctx, sd, true)) != 0)
}
