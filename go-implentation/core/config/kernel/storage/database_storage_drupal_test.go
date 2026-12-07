// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Config/Storage/DatabaseStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package storage_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// DatabaseStorageTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->storage = new DatabaseStorage($this->container->get('database'), 'config');
//	  $this->invalidStorage = new DatabaseStorage($this->container->get('database'), 'invalid');
//	}
func DatabaseStorageTest_setUp(t *testing.T) {
	conn := pgtest.Open(t)
	dbConnection = conn
	storage = config.NewDatabaseStorage(conn, "config", nil, config.DefaultCollection)
	invalidStorage = config.NewDatabaseStorage(conn, "invalid", nil, config.DefaultCollection)
	// adapt: a kernel test's container has written to config.storage, so the "config"
	// table exists.
	if err := storage.(*config.DatabaseStorage).EnsureTableExists(t.Context()); err != nil {
		t.Fatal(err)
	}
	readRaw = func(t *testing.T, name string) any {
		t.Helper()
		q := conn.Select("config", "c", nil).AddFields("c", "data")
		if _, err := q.Condition("name", name, "="); err != nil {
			t.Fatal(err)
		}
		st, err := q.Execute(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		data, _, err := st.FetchField(0)
		if err != nil {
			t.Fatal(err)
		}
		v, err := serialization.PHPUnserialize(phparray.ScalarString(data))
		if err != nil {
			return false
		}
		return v
	}
}

// DatabaseStorageTest_testExceptionIsThrownIfQueryFails ports:
//
//	public function testExceptionIsThrownIfQueryFails(): void {
//	  $connection = Database::getConnection();
//	  if ($connection->databaseType() === 'sqlite') {
//	    // See: https://www.drupal.org/project/drupal/issues/3349286
//	    $this->markTestSkipped('SQLite cannot allow detection of exceptions due to double quoting.');
//	    return;
//	  }
//
//	  Database::getConnection()->schema()->dropTable('config');
//	  // In order to simulate database issue create a table with an incorrect
//	  // specification.
//	  $table_specification = [
//	    'fields' => [
//	      'id'  => [
//	        'type' => 'int',
//	        'default' => NULL,
//	      ],
//	    ],
//	  ];
//	  Database::getConnection()->schema()->createTable('config', $table_specification);
//
//	  try {
//	    $this->storage->exists('config.settings');
//	    $this->fail('Expected exception not thrown from exists()');
//	  }
//	  catch (DatabaseExceptionWrapper) {
//	    // Exception was expected.
//	  }
//
//	  try {
//	    $this->storage->read('config.settings');
//	    $this->fail('Expected exception not thrown from read()');
//	  }
//	  catch (DatabaseExceptionWrapper) {
//	    // Exception was expected.
//	  }
//
//	  try {
//	    $this->storage->readMultiple(['config.settings', 'config.settings2']);
//	    $this->fail('Expected exception not thrown from readMultiple()');
//	  }
//	  catch (DatabaseExceptionWrapper) {
//	    // Exception was expected.
//	  }
//
//	  try {
//	    $this->storage->write('config.settings', ['data' => '']);
//	    $this->fail('Expected exception not thrown from deleteAll()');
//	  }
//	  catch (DatabaseExceptionWrapper) {
//	    // Exception was expected.
//	  }
//
//	  try {
//	    $this->storage->listAll();
//	    $this->fail('Expected exception not thrown from listAll()');
//	  }
//	  catch (DatabaseExceptionWrapper) {
//	    // Exception was expected.
//	  }
//
//	  try {
//	    $this->storage->deleteAll();
//	    $this->fail('Expected exception not thrown from deleteAll()');
//	  }
//	  catch (DatabaseExceptionWrapper) {
//	    // Exception was expected.
//	  }
//
//	  try {
//	    $this->storage->getAllCollectionNames();
//	    $this->fail('Expected exception not thrown from getAllCollectionNames()');
//	  }
//	  catch (DatabaseExceptionWrapper) {
//	    // Exception was expected.
//	  }
//
//	  $this->assertTrue(TRUE);
//	}
func DatabaseStorageTest_testExceptionIsThrownIfQueryFails(t *testing.T) {
	ctx := t.Context()
	connection := dbConnection
	if connection.Driver().DatabaseType() == "sqlite" {
		t.Skip("markTestSkipped(): SQLite cannot allow detection of exceptions due to double quoting.")
	}

	if _, err := connection.Schema().DropTable(ctx, "config"); err != nil {
		t.Fatal(err)
	}
	// In order to simulate database issue create a table with an incorrect specification.
	tableSpecification := phparray.Of("fields", phparray.Of("id", phparray.Of("type", "int", "default", nil)))
	if err := connection.Schema().CreateTable(ctx, "config", tableSpecification); err != nil {
		t.Fatal(err)
	}

	_, err := storage.Exists(ctx, "config.settings")
	assert.ErrorIs(t, err, db.ErrDatabase, "Expected exception not thrown from exists()")

	_, err = storage.Read(ctx, "config.settings")
	assert.ErrorIs(t, err, db.ErrDatabase, "Expected exception not thrown from read()")

	_, err = storage.ReadMultiple(ctx, []string{"config.settings", "config.settings2"})
	assert.ErrorIs(t, err, db.ErrDatabase, "Expected exception not thrown from readMultiple()")

	_, err = storage.Write(ctx, "config.settings", phparray.Of("data", ""))
	assert.ErrorIs(t, err, db.ErrDatabase, "Expected exception not thrown from deleteAll()")

	_, err = storage.ListAll(ctx, "")
	assert.ErrorIs(t, err, db.ErrDatabase, "Expected exception not thrown from listAll()")

	_, err = storage.DeleteAll(ctx, "")
	assert.ErrorIs(t, err, db.ErrDatabase, "Expected exception not thrown from deleteAll()")

	_, err = storage.AllCollectionNames(ctx)
	assert.ErrorIs(t, err, db.ErrDatabase, "Expected exception not thrown from getAllCollectionNames()")

	assert.True(t, true)
}

// dbConnection is Database::getConnection().
var dbConnection *db.Connection
