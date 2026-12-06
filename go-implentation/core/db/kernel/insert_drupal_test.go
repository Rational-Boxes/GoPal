// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/InsertTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// InsertTest_testSimpleInsert ports:
//
//	public function testSimpleInsert(): void {
//	  $num_records_before = $this->connection->query('SELECT COUNT(*) FROM {test}')->fetchField();
//
//	  $query = $this->connection->insert('test');
//	  $query->fields([
//	    'name' => 'Yoko',
//	    'age' => '29',
//	  ]);
//
//	  // Check how many records are queued for insertion.
//	  $this->assertCount(1, $query, 'One record is queued for insertion.');
//	  $query->execute();
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {test}')->fetchField();
//	  $this->assertSame($num_records_before + 1, (int) $num_records_after, 'Record inserts correctly.');
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Yoko'])->fetchField();
//	  $this->assertSame('29', $saved_age, 'Can retrieve after inserting.');
//	}
func InsertTest_testSimpleInsert(t *testing.T) {
	before := phparray.ToInt(fetchField(t, "SELECT COUNT(*) FROM {test}", nil))
	q := connection.Insert("test", nil)
	q.Fields(arr("name", "Yoko", "age", "29"), nil)
	assert.Same(t, 1, q.Count(), "One record is queued for insertion.")
	must(q.Execute(ctx))
	assert.Same(t, before+1, phparray.ToInt(fetchField(t, "SELECT COUNT(*) FROM {test}", nil)), "Record inserts correctly.")
	assert.Same(t, "29", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Yoko")), "Can retrieve after inserting.")
}

// InsertTest_testMultiInsert ports:
//
//	public function testMultiInsert(): void {
//	  $num_records_before = (int) $this->connection->query('SELECT COUNT(*) FROM {test}')->fetchField();
//
//	  $query = $this->connection->insert('test');
//	  $query->fields([
//	    'name' => 'Larry',
//	    'age' => '30',
//	  ]);
//
//	  // We should be able to specify values in any order if named.
//	  $query->values([
//	    'age' => '31',
//	    'name' => 'Curly',
//	  ]);
//
//	  // Check how many records are queued for insertion.
//	  $this->assertCount(2, $query, 'Two records are queued for insertion.');
//
//	  // We should be able to say "use the field order".
//	  // This is not the recommended mechanism for most cases, but it should work.
//	  $query->values(['Moe', '32']);
//
//	  // Check how many records are queued for insertion.
//	  $this->assertCount(3, $query, 'Three records are queued for insertion.');
//	  $query->execute();
//
//	  $num_records_after = (int) $this->connection->query('SELECT COUNT(*) FROM {test}')->fetchField();
//	  $this->assertSame($num_records_before + 3, $num_records_after, 'Record inserts correctly.');
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Larry'])->fetchField();
//	  $this->assertSame('30', $saved_age, 'Can retrieve after inserting.');
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Curly'])->fetchField();
//	  $this->assertSame('31', $saved_age, 'Can retrieve after inserting.');
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Moe'])->fetchField();
//	  $this->assertSame('32', $saved_age, 'Can retrieve after inserting.');
//	}
func InsertTest_testMultiInsert(t *testing.T) {
	before := phparray.ToInt(fetchField(t, "SELECT COUNT(*) FROM {test}", nil))
	q := connection.Insert("test", nil)
	q.Fields(arr("name", "Larry", "age", "30"), nil)
	q.Values(arr("age", "31", "name", "Curly"))
	assert.Same(t, 2, q.Count(), "Two records are queued for insertion.")
	q.Values(list("Moe", "32"))
	assert.Same(t, 3, q.Count(), "Three records are queued for insertion.")
	must(q.Execute(ctx))
	assert.Same(t, before+3, phparray.ToInt(fetchField(t, "SELECT COUNT(*) FROM {test}", nil)), "Record inserts correctly.")
	assert.Same(t, "30", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Larry")), "Can retrieve after inserting.")
	assert.Same(t, "31", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Curly")), "Can retrieve after inserting.")
	assert.Same(t, "32", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Moe")), "Can retrieve after inserting.")
}

// InsertTest_testRepeatedInsert ports:
//
//	public function testRepeatedInsert(): void {
//	  $num_records_before = $this->connection->query('SELECT COUNT(*) FROM {test}')->fetchField();
//
//	  $query = $this->connection->insert('test');
//
//	  $query->fields([
//	    'name' => 'Larry',
//	    'age' => '30',
//	  ]);
//	  // Check how many records are queued for insertion.
//	  $this->assertCount(1, $query, 'One record is queued for insertion.');
//	  // This should run the insert, but leave the fields intact.
//	  $query->execute();
//
//	  // We should be able to specify values in any order if named.
//	  $query->values([
//	    'age' => '31',
//	    'name' => 'Curly',
//	  ]);
//	  // Check how many records are queued for insertion.
//	  $this->assertCount(1, $query, 'One record is queued for insertion.');
//	  $query->execute();
//
//	  // We should be able to say "use the field order".
//	  $query->values(['Moe', '32']);
//
//	  // Check how many records are queued for insertion.
//	  $this->assertCount(1, $query, 'One record is queued for insertion.');
//	  $query->execute();
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {test}')->fetchField();
//	  $this->assertSame((int) $num_records_before + 3, (int) $num_records_after, 'Record inserts correctly.');
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Larry'])->fetchField();
//	  $this->assertSame('30', $saved_age, 'Can retrieve after inserting.');
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Curly'])->fetchField();
//	  $this->assertSame('31', $saved_age, 'Can retrieve after inserting.');
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Moe'])->fetchField();
//	  $this->assertSame('32', $saved_age, 'Can retrieve after inserting.');
//	}
func InsertTest_testRepeatedInsert(t *testing.T) {
	before := phparray.ToInt(fetchField(t, "SELECT COUNT(*) FROM {test}", nil))
	q := connection.Insert("test", nil)
	q.Fields(arr("name", "Larry", "age", "30"), nil)
	assert.Same(t, 1, q.Count(), "One record is queued for insertion.")
	must(q.Execute(ctx))
	q.Values(arr("age", "31", "name", "Curly"))
	assert.Same(t, 1, q.Count(), "One record is queued for insertion.")
	must(q.Execute(ctx))
	q.Values(list("Moe", "32"))
	assert.Same(t, 1, q.Count(), "One record is queued for insertion.")
	must(q.Execute(ctx))
	assert.Same(t, before+3, phparray.ToInt(fetchField(t, "SELECT COUNT(*) FROM {test}", nil)), "Record inserts correctly.")
	assert.Same(t, "30", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Larry")), "Can retrieve after inserting.")
	assert.Same(t, "31", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Curly")), "Can retrieve after inserting.")
	assert.Same(t, "32", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Moe")), "Can retrieve after inserting.")
}

// InsertTest_testInsertFieldOnlyDefinition ports:
//
//	public function testInsertFieldOnlyDefinition(): void {
//	  // This is useful for importers, when we want to create a query and define
//	  // its fields once, then loop over a multi-insert execution.
//	  $this->connection->insert('test')
//	    ->fields(['name', 'age'])
//	    ->values(['Larry', '30'])
//	    ->values(['Curly', '31'])
//	    ->values(['Moe', '32'])
//	    ->execute();
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Larry'])->fetchField();
//	  $this->assertSame('30', $saved_age, 'Can retrieve after inserting.');
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Curly'])->fetchField();
//	  $this->assertSame('31', $saved_age, 'Can retrieve after inserting.');
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Moe'])->fetchField();
//	  $this->assertSame('32', $saved_age, 'Can retrieve after inserting.');
//	}
func InsertTest_testInsertFieldOnlyDefinition(t *testing.T) {
	must(connection.Insert("test", nil).
		Fields(list("name", "age"), nil).
		Values(list("Larry", "30")).
		Values(list("Curly", "31")).
		Values(list("Moe", "32")).
		Execute(ctx))
	assert.Same(t, "30", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Larry")), "Can retrieve after inserting.")
	assert.Same(t, "31", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Curly")), "Can retrieve after inserting.")
	assert.Same(t, "32", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Moe")), "Can retrieve after inserting.")
}

// InsertTest_testInsertLastInsertID ports:
//
//	public function testInsertLastInsertID(): void {
//	  $id = $this->connection->insert('test')
//	    ->fields([
//	      'name' => 'Larry',
//	      'age' => '30',
//	    ])
//	    ->execute();
//
//	  $this->assertSame('5', $id, 'Auto-increment ID returned successfully.');
//	}
func InsertTest_testInsertLastInsertID(t *testing.T) {
	id := must(connection.Insert("test", nil).Fields(arr("name", "Larry", "age", "30"), nil).Execute(ctx))
	assert.Same(t, "5", id, "Auto-increment ID returned successfully.")
}

// InsertTest_testInsertSelectFields ports:
//
//	public function testInsertSelectFields(): void {
//	  $query = $this->connection->select('test_people', 'tp');
//	  // The query builder will always append expressions after fields.
//	  // Add the expression first to test that the insert fields are correctly
//	  // re-ordered.
//	  $query->addExpression('[tp].[age]', 'age');
//	  $query
//	    ->fields('tp', ['name', 'job'])
//	    ->condition('tp.name', 'Meredith');
//
//	  // The resulting query should be equivalent to:
//	  // INSERT INTO test (age, name, job)
//	  // SELECT tp.age AS age, tp.name AS name, tp.job AS job
//	  // FROM test_people tp
//	  // WHERE tp.name = 'Meredith'.
//	  $this->connection->insert('test')
//	    ->from($query)
//	    ->execute();
//
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Meredith'])->fetchField();
//	  $this->assertSame('30', $saved_age, 'Can retrieve after inserting.');
//	}
func InsertTest_testInsertSelectFields(t *testing.T) {
	q := connection.Select("test_people", "tp", nil)
	q.AddExpression("[tp].[age]", "age", nil)
	q.AddFields("tp", "name", "job")
	must(q.Condition("tp.name", "Meredith", ""))
	must(connection.Insert("test", nil).From(q).Execute(ctx))
	assert.Same(t, "30", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Meredith")), "Can retrieve after inserting.")
}

// InsertTest_testInsertSelectAll ports:
//
//	public function testInsertSelectAll(): void {
//	  $query = $this->connection->select('test_people', 'tp')
//	    ->fields('tp')
//	    ->condition('tp.name', 'Meredith');
//
//	  // The resulting query should be equivalent to:
//	  // INSERT INTO test_people_copy
//	  // SELECT *
//	  // FROM test_people tp
//	  // WHERE tp.name = 'Meredith'.
//	  $this->connection->insert('test_people_copy')
//	    ->from($query)
//	    ->execute();
//
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test_people_copy} WHERE [name] = :name', [':name' => 'Meredith'])->fetchField();
//	  $this->assertSame('30', $saved_age, 'Can retrieve after inserting.');
//	}
func InsertTest_testInsertSelectAll(t *testing.T) {
	q := connection.Select("test_people", "tp", nil).AddFields("tp")
	must(q.Condition("tp.name", "Meredith", ""))
	must(connection.Insert("test_people_copy", nil).From(q).Execute(ctx))
	assert.Same(t, "30", fetchField(t, "SELECT [age] FROM {test_people_copy} WHERE [name] = :name", arr(":name", "Meredith")), "Can retrieve after inserting.")
}

// InsertTest_testSpecialColumnInsert ports:
//
//	public function testSpecialColumnInsert(): void {
//	  $this->connection->insert('select')
//	    ->fields([
//	      'id' => 2,
//	      'update' => 'Update value 2',
//	    ])
//	    ->execute();
//	  $saved_value = $this->connection->query('SELECT [update] FROM {select} WHERE [id] = :id', [':id' => 2])->fetchField();
//	  $this->assertEquals('Update value 2', $saved_value);
//	}
func InsertTest_testSpecialColumnInsert(t *testing.T) {
	must(connection.Insert("select", nil).Fields(arr("id", int64(2), "update", "Update value 2"), nil).Execute(ctx))
	assert.Equal[any](t, "Update value 2", fetchField(t, "SELECT [update] FROM {select} WHERE [id] = :id", arr(":id", int64(2))))
}

// InsertTest_testInsertIntegrityViolation ports:
//
//	public function testInsertIntegrityViolation(): void {
//	  // Remove the default from the 'age' column, so that inserting a record
//	  // without its value specified will lead to integrity failure.
//	  $this->connection->schema()->changeField('test', 'age', 'age', [
//	    'description' => "The person's age",
//	    'type' => 'int',
//	    'unsigned' => TRUE,
//	    'not null' => TRUE,
//	  ]);
//
//	  // Try inserting a record that misses the value for the 'age' column,
//	  // should raise an IntegrityConstraintViolationException.
//	  $this->expectException(IntegrityConstraintViolationException::class);
//	  $this->connection->insert('test')
//	    ->fields(['name'])
//	    ->values(['name' => 'Elvis'])
//	    ->execute();
//	}
func InsertTest_testInsertIntegrityViolation(t *testing.T) {
	must(0, connection.Schema().ChangeField(ctx, "test", "age", "age", arr(
		"description", "The person's age",
		"type", "int",
		"unsigned", true,
		"not null", true,
	), nil))
	_, err := connection.Insert("test", nil).
		Fields(list("name"), nil).
		Values(arr("name", "Elvis")).
		Execute(ctx)
	assert.ErrorIs(t, err, db.ErrIntegrityConstraintViolation)
}

// InsertTest_testInsertFromWithSerialKey ports:
//
//	public function testInsertFromWithSerialKey(): void {
//	  // Create a copy of the test table.
//	  $schema = database_test_schema();
//	  $this->connection->schema()->createTable('test_backup', $schema['test']);
//
//	  $this->connection->insert('test_backup')->from($this->connection->select('test')->fields('test'))->execute();
//	  $this->assertSame(4, (int) $this->connection->select('test_backup')->countQuery()->execute()->fetchField());
//	  $this->connection->insert('test_backup')->fields([
//	    'name' => 'Larry',
//	    'age' => '30',
//	  ])->execute();
//	  $this->assertSame(5, (int) $this->connection->select('test_backup')->countQuery()->execute()->fetchField());
//
//	  // Recreate table to reset the serial counters.
//	  $this->connection->schema()->dropTable('test_backup');
//	  $this->connection->schema()->createTable('test_backup', $schema['test']);
//
//	  // Add fields to the select query, so that the primary key is included.
//	  $this->connection->insert('test_backup')->from($this->connection->select('test')->fields('test', ['id', 'name']))->execute();
//	  $this->assertSame(4, (int) $this->connection->select('test_backup')->countQuery()->execute()->fetchField());
//	  $this->connection->insert('test_backup')->fields([
//	    'name' => 'Larry',
//	    'age' => '30',
//	  ])->execute();
//	  $this->assertSame(5, (int) $this->connection->select('test_backup')->countQuery()->execute()->fetchField());
//
//	  // Recreate table to reset the serial counters.
//	  $this->connection->schema()->dropTable('test_backup');
//	  $this->connection->schema()->createTable('test_backup', $schema['test']);
//
//	  // Add fields to the select query, so that the primary key is included.
//	  $this->connection->insert('test_backup')->from($this->connection->select('test')->fields('test', ['name']))->execute();
//	  $this->assertSame(4, (int) $this->connection->select('test_backup')->countQuery()->execute()->fetchField());
//	  $this->connection->insert('test_backup')->fields([
//	    'name' => 'Larry',
//	    'age' => '30',
//	  ])->execute();
//	  $this->assertSame(5, (int) $this->connection->select('test_backup')->countQuery()->execute()->fetchField());
//	}
func InsertTest_testInsertFromWithSerialKey(t *testing.T) {
	schema := moduleSchema(t, "database_test")
	spec := schema.Value("test").(*phparray.Array)
	count := func() int64 {
		st := must(connection.Select("test_backup", "", nil).CountQuery().Execute(ctx))
		v, _, err := st.FetchField(0)
		return phparray.ToInt(must(v, err))
	}
	for _, fields := range [][]string{nil, {"id", "name"}, {"name"}} {
		if fields != nil {
			must(connection.Schema().DropTable(ctx, "test_backup"))
		}
		must(0, connection.Schema().CreateTable(ctx, "test_backup", spec))
		must(connection.Insert("test_backup", nil).From(connection.Select("test", "", nil).AddFields("test", fields...)).Execute(ctx))
		assert.Same(t, int64(4), count())
		must(connection.Insert("test_backup", nil).Fields(arr("name", "Larry", "age", "30"), nil).Execute(ctx))
		assert.Same(t, int64(5), count())
	}
}
