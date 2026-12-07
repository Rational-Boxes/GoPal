// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Entity/Sql/SqlContentEntityStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/field/fieldtest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// sk is the kernel of the running SqlContentEntityStorageTest method (EntityKernelTestBase
// with the field module; fieldtest's kernel also installs entity_test and user).
var sk *fieldtest.Kernel

// logDispatcher is an event_dispatcher that hands ended statements to a query log (the
// StatementExecutionSubscriber).
type logDispatcher struct {
	log  *db.Log
	next db.EventDispatcher
}

func (d logDispatcher) Dispatch(ctx context.Context, event any, name string) (any, error) {
	if e, ok := event.(*db.StatementExecutionEndEvent); ok {
		d.log.LogFromEvent(e)
	}
	if d.next != nil {
		return d.next.Dispatch(ctx, event, name)
	}
	return event, nil
}

// createStringFields creates count string fields field_test_N on entity_test_rev.
func createStringFields(t *testing.T, count int, cardinality int64) {
	t.Helper()
	for i := 1; i <= count; i++ {
		fs := sk.CreateFieldStorage(phparray.Of("field_name", fmt.Sprintf("field_test_%d", i), "entity_type", "entity_test_rev", "type", "string", "cardinality", cardinality))
		sk.SaveConfig(fs)
		sk.SaveConfig(sk.CreateField(phparray.Of("field_storage", fs, "bundle", "entity_test_rev")))
	}
}

// SqlContentEntityStorageTest_setUp ports:
//
//	public function setUp(): void {
//	  parent::setUp();
//	  $this->installEntitySchema('entity_test_rev');
//	}
func SqlContentEntityStorageTest_setUp(t *testing.T) {
	sk = fieldtest.NewKernel(t)
	sk.InstallEntitySchema("entity_test_rev")
}

// SqlContentEntityStorageTest_testDeleteFromDedicatedTablesExecutesOneDelete ports:
//
//	public function testDeleteFromDedicatedTablesExecutesOneDelete(): void {
//	  // The array of entity IDs to delete.
//	  $ids = [1, 2, 3];
//
//	  // Create a dummy field storage definition.
//	  $dummy_storage_definition = $this->getMockBuilder(FieldStorageDefinitionInterface::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $fieldStorageDefinitions = [$dummy_storage_definition];
//
//	  // Create a dummy entity type that is revisionable.
//	  $entityType = $this->getMockBuilder(EntityTypeInterface::class)
//	    ->getMock();
//	  $entityType->method('isRevisionable')
//	    ->willReturn(TRUE);
//
//	  // Create a dummy table mapping that always requires dedicated table storage.
//	  $dummyTableMapping = $this->getMockBuilder(DefaultTableMapping::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $dummyTableMapping
//	    ->method('requiresDedicatedTableStorage')
//	    ->with($dummy_storage_definition)
//	    ->willReturn(TRUE);
//	  $dummyTableMapping
//	    ->method('getDedicatedDataTableName')
//	    ->with($dummy_storage_definition)
//	    ->willReturn('dedicated_table');
//	  $dummyTableMapping
//	    ->method('getDedicatedRevisionTableName')
//	    ->with($dummy_storage_definition)
//	    ->willReturn('dedicated_revision_table');
//
//	  // Create an instance of our testable storage subclass.
//	  $storage = new TestableSqlContentEntityStorage();
//	  // Use the real database connection from the container.
//	  $storage->database = $this->container->get('database');
//	  $storage->entityType = $entityType;
//	  $storage->fieldStorageDefinitions = $fieldStorageDefinitions;
//	  $storage->setTableMapping($dummyTableMapping);
//
//	  // Create the dummy dedicated data tables.
//	  $schema = $storage->database->schema();
//	  $schema->createTable('dedicated_table', [
//	    'fields' => [
//	      'entity_id' => [
//	        'type' => 'int',
//	        'not null' => TRUE,
//	      ],
//	    ],
//	  ]);
//	  $schema->createTable('dedicated_revision_table', [
//	    'fields' => [
//	      'entity_id' => [
//	        'type' => 'int',
//	        'not null' => TRUE,
//	      ],
//	      'vid' => [
//	        'type' => 'int',
//	        'not null' => TRUE,
//	      ],
//	    ],
//	  ]);
//
//	  // Set up a test query logger to capture executed queries.
//	  $logger = new Log();
//	  $storage->database->setLogger($logger);
//	  $storage->database->enableEvents(StatementEvent::all());
//
//	  // Call the method that exposes the protected deleteFromDedicatedTables() method.
//	  $logger->start('default');
//	  $storage->publicDeleteFromDedicatedTables($ids);
//	  $queries = $logger->get('default');
//	  $logger->end('default');
//
//	  // Filter queries to include only DELETE queries over each table.
//	  $dedicatedTableDeleteQueries = array_filter($queries, static function ($query) {
//	    return preg_match('/^DELETE FROM ".*dedicated_table"/', $query['query']);
//	  });
//	  $dedicatedRevisionTableDeleteQueries = array_filter($queries, static function ($query) {
//	    return preg_match('/^DELETE FROM ".*dedicated_revision_table"/', $query['query']);
//	  });
//
//	  // Assert that exactly one DELETE query was executed on each table.
//	  $this->assertCount(1, $dedicatedTableDeleteQueries, 'Only one DELETE query on the dedicated data table was executed.');
//	  $this->assertCount(1, $dedicatedRevisionTableDeleteQueries, 'Only one DELETE query on the dedicated revision data table was executed.');
//	}
func SqlContentEntityStorageTest_testDeleteFromDedicatedTablesExecutesOneDelete(t *testing.T) {
	// adapt: Go has no mock builder for a protected method and a mocked table mapping.
	// The same property is checked on the real storage: entity_test_rev gets a field with
	// dedicated tables (entity_test_rev__field_test_1 and its revision table, decision 10
	// naming, which is Drupal's here), three entities are deleted through the storage, and
	// exactly one DELETE runs on each dedicated table.
	createStringFields(t, 1, -1)
	storage := sk.Storage("entity_test_rev")
	var entities []entity.EntityInterface
	for i := 1; i <= 3; i++ {
		e := sk.Create("entity_test_rev", phparray.Of("name", "e", "field_test_1", phparray.List("a", "b")))
		sk.Save(e)
		entities = append(entities, e)
	}

	logger := db.NewLog("default")
	sk.Conn.Dispatcher = logDispatcher{log: logger, next: sk.Conn.Dispatcher}
	sk.Conn.SetLogger(logger)
	assert.NoError(t, sk.Conn.EnableEvents(db.AllStatementEvents()...))

	logger.Start("default")
	assert.NoError(t, storage.Delete(sk.Ctx, entities))
	queries := logger.Get("default")
	logger.End("default")

	dataRe := regexp.MustCompile(`^DELETE FROM ".*entity_test_rev__field_test_1"`)
	revisionRe := regexp.MustCompile(`^DELETE FROM ".*entity_test_rev_revision__field_test_1"`)
	dataDeletes, revisionDeletes := 0, 0
	for _, q := range queries {
		if dataRe.MatchString(q.Query) {
			dataDeletes++
		}
		if revisionRe.MatchString(q.Query) {
			revisionDeletes++
		}
	}
	assert.Equal(t, 1, dataDeletes, "Only one DELETE query on the dedicated data table was executed.")
	assert.Equal(t, 1, revisionDeletes, "Only one DELETE query on the dedicated revision data table was executed.")
}

// SqlContentEntityStorageTest_testEntityWithManyFieldsLoad ports:
//
//	#[DataProvider('providerCardinality')]
//	public function testEntityWithManyFieldsLoad(int $cardinality): void {
//	  $fieldCount = 71;
//	  for ($i = 1; $i <= $fieldCount; $i++) {
//	    $fieldStorage = FieldStorageConfig::create([
//	      'field_name' => 'field_test_' . $i,
//	      'entity_type' => 'entity_test_rev',
//	      'type' => 'string',
//	      'cardinality' => $cardinality,
//	    ]);
//	    $fieldStorage->save();
//
//	    FieldConfig::create([
//	      'field_storage' => $fieldStorage,
//	      'bundle' => 'entity_test_rev',
//	    ])->save();
//	  }
//
//	  $values = [
//	    'name' => 'Test entity',
//	    'bundle' => 'entity_test_rev',
//	  ];
//	  for ($i = 1; $i <= $fieldCount; $i++) {
//	    $values['field_test_' . $i] = 'value_' . $i;
//	  }
//	  $storage = $this->container->get('entity_type.manager')->getStorage('entity_test_rev');
//	  $entity = $storage->create($values);
//	  $entity->save();
//	  $id = $entity->id();
//	  $storage->resetCache();
//	  $entity = $storage->load($id);
//	  for ($i = 1; $i <= $fieldCount; $i++) {
//	    $this->assertSame("value_$i", $entity->get("field_test_$i")->value);
//	  }
//	  $revision_id = $entity->getRevisionId();
//	  $storage->resetCache();
//	  $revision = $storage->loadRevision($revision_id);
//	  for ($i = 1; $i <= $fieldCount; $i++) {
//	    $this->assertSame("value_$i", $revision->get("field_test_$i")->value);
//	  }
//	}
func SqlContentEntityStorageTest_testEntityWithManyFieldsLoad(t *testing.T, a testkit.Args) {
	cardinality := a.Int(0)
	fieldCount := 71
	createStringFields(t, fieldCount, cardinality)

	values := phparray.Of("name", "Test entity", "bundle", "entity_test_rev")
	for i := 1; i <= fieldCount; i++ {
		values.Set(fmt.Sprintf("field_test_%d", i), fmt.Sprintf("value_%d", i))
	}
	storage := sk.Storage("entity_test_rev")
	e := sk.Create("entity_test_rev", values)
	sk.Save(e)
	id := e.ID()
	storage.ResetCache(nil)
	loaded := sk.Load("entity_test_rev", id)
	for i := 1; i <= fieldCount; i++ {
		assert.Same(t, fmt.Sprintf("value_%d", i), loaded.ContentEntity().FieldValue(fmt.Sprintf("field_test_%d", i), "value"))
	}
	revisionID := loaded.ContentEntity().RevisionID()
	storage.ResetCache(nil)
	r, err := storage.LoadRevision(sk.Ctx, revisionID)
	assert.NoError(t, err)
	revision := r.(entity.ContentEntityInterface)
	for i := 1; i <= fieldCount; i++ {
		assert.Same(t, fmt.Sprintf("value_%d", i), revision.ContentEntity().FieldValue(fmt.Sprintf("field_test_%d", i), "value"))
	}
}
