// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/UpsertTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UpsertTest_testUpsert ports:
//
//	public function testUpsert(): void {
//	  $connection = Database::getConnection();
//	  $num_records_before = $connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//
//	  $upsert = $connection->upsert('test_people')
//	    ->key('job')
//	    ->fields(['job', 'age', 'name']);
//
//	  // Add a new row.
//	  $upsert->values([
//	    'job' => 'Presenter',
//	    'age' => 31,
//	    'name' => 'Tiffany',
//	  ]);
//
//	  // Update an existing row.
//	  $upsert->values([
//	    'job' => 'Speaker',
//	    // The initial age was 30.
//	    'age' => 32,
//	    'name' => 'Meredith',
//	  ]);
//
//	  $result = $upsert->execute();
//	  $this->assertIsInt($result);
//	  $this->assertGreaterThanOrEqual(2, $result, 'The result of the upsert operation should report that at least two rows were affected.');
//
//	  $num_records_after = $connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//	  $this->assertEquals($num_records_before + 1, $num_records_after, 'Rows were inserted and updated properly.');
//
//	  $person = $connection->query('SELECT * FROM {test_people} WHERE [job] = :job', [':job' => 'Presenter'])->fetch();
//	  $this->assertEquals('Presenter', $person->job, 'Job set correctly.');
//	  $this->assertEquals(31, $person->age, 'Age set correctly.');
//	  $this->assertEquals('Tiffany', $person->name, 'Name set correctly.');
//
//	  $person = $connection->query('SELECT * FROM {test_people} WHERE [job] = :job', [':job' => 'Speaker'])->fetch();
//	  $this->assertEquals('Speaker', $person->job, 'Job was not changed.');
//	  $this->assertEquals(32, $person->age, 'Age updated correctly.');
//	  $this->assertEquals('Meredith', $person->name, 'Name was not changed.');
//	}
func UpsertTest_testUpsert(t *testing.T) {
	before := fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)
	upsert := connection.Upsert("test_people", nil).SetKey("job").Fields(list("job", "age", "name"), nil)
	upsert.Values(arr("job", "Presenter", "age", int64(31), "name", "Tiffany"))
	upsert.Values(arr("job", "Speaker", "age", int64(32), "name", "Meredith"))
	result := must(upsert.Execute(ctx))
	n, isInt := result.(int64)
	assert.True(t, isInt, "assertIsInt")
	assert.True(t, n >= 2, "The result of the upsert operation should report that at least two rows were affected.")
	assert.True(t, phparray.LooseEqual(phparray.ToInt(before)+1, fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)), "Rows were inserted and updated properly.")
	var person *phparray.Array
	person = fetchRow(t, "SELECT * FROM {test_people} WHERE [job] = :job", arr(":job", "Presenter"))
	assert.True(t, phparray.LooseEqual("Presenter", person.Value("job")), "Job set correctly.")
	assert.True(t, phparray.LooseEqual(int64(31), person.Value("age")), "Age set correctly.")
	assert.True(t, phparray.LooseEqual("Tiffany", person.Value("name")), "Name set correctly.")
	person = fetchRow(t, "SELECT * FROM {test_people} WHERE [job] = :job", arr(":job", "Speaker"))
	assert.True(t, phparray.LooseEqual("Speaker", person.Value("job")), "Job was not changed.")
	assert.True(t, phparray.LooseEqual(int64(32), person.Value("age")), "Age updated correctly.")
	assert.True(t, phparray.LooseEqual("Meredith", person.Value("name")), "Name was not changed.")
}

// UpsertTest_testUpsertWithKeywords ports:
//
//	public function testUpsertWithKeywords(): void {
//	  $num_records_before = $this->connection->query('SELECT COUNT(*) FROM {select}')->fetchField();
//
//	  $upsert = $this->connection->upsert('select')
//	    ->key('id')
//	    ->fields(['id', 'update']);
//
//	  // Add a new row.
//	  $upsert->values([
//	    // Test a non sequence ID for better testing of the default return value.
//	    'id' => 3,
//	    'update' => 'Update value 2',
//	  ]);
//
//	  // Update an existing row.
//	  $upsert->values([
//	    'id' => 1,
//	    'update' => 'Update value 1 updated',
//	  ]);
//
//	  $result = $upsert->execute();
//	  $this->assertIsInt($result);
//	  // The upsert returns the number of rows affected. For MySQL the return
//	  // value is 3 because the affected-rows value per row is 1 if the row is
//	  // inserted as a new row, 2 if an existing row is updated. See
//	  // https://dev.mysql.com/doc/c-api/8.0/en/mysql-affected-rows.html.
//	  $this->assertGreaterThanOrEqual(2, $result, 'The result of the upsert operation should report that at least two rows were affected.');
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {select}')->fetchField();
//	  $this->assertEquals($num_records_before + 1, $num_records_after, 'Rows were inserted and updated properly.');
//
//	  $record = $this->connection->query('SELECT * FROM {select} WHERE [id] = :id', [':id' => 1])->fetch();
//	  $this->assertEquals('Update value 1 updated', $record->update);
//
//	  $record = $this->connection->query('SELECT * FROM {select} WHERE [id] = :id', [':id' => 3])->fetch();
//	  $this->assertEquals('Update value 2', $record->update);
//
//	  // An upsert should be re-usable.
//	  $upsert->values([
//	    'id' => 4,
//	    'update' => 'Another value',
//	  ]);
//	  $return_value = $upsert->execute();
//	  $this->assertSame(1, $return_value);
//	  $record = $this->connection->query('SELECT * FROM {select} WHERE [id] = :id', [':id' => 4])->fetch();
//	  $this->assertEquals('Another value', $record->update);
//	}
func UpsertTest_testUpsertWithKeywords(t *testing.T) {
	before := fetchField(t, "SELECT COUNT(*) FROM {select}", nil)
	upsert := connection.Upsert("select", nil).SetKey("id").Fields(list("id", "update"), nil)
	upsert.Values(arr("id", int64(3), "update", "Update value 2"))
	upsert.Values(arr("id", int64(1), "update", "Update value 1 updated"))
	result := must(upsert.Execute(ctx))
	n, isInt := result.(int64)
	assert.True(t, isInt, "assertIsInt")
	assert.True(t, n >= 2, "The result of the upsert operation should report that at least two rows were affected.")
	assert.True(t, phparray.LooseEqual(phparray.ToInt(before)+1, fetchField(t, "SELECT COUNT(*) FROM {select}", nil)), "Rows were inserted and updated properly.")
	var person *phparray.Array
	person = fetchRow(t, "SELECT * FROM {select} WHERE [id] = :id", arr(":id", int64(1)))
	assert.True(t, phparray.LooseEqual("Update value 1 updated", person.Value("update")), "")
	person = fetchRow(t, "SELECT * FROM {select} WHERE [id] = :id", arr(":id", int64(3)))
	assert.True(t, phparray.LooseEqual("Update value 2", person.Value("update")), "")
	upsert.Values(arr("id", int64(4), "update", "Another value"))
	assert.Same(t, int64(1), must(upsert.Execute(ctx)))
	person = fetchRow(t, "SELECT * FROM {select} WHERE [id] = :id", arr(":id", int64(4)))
	assert.True(t, phparray.LooseEqual("Another value", person.Value("update")), "")
}

// UpsertTest_testUpsertNonExistingTable ports:
//
//	public function testUpsertNonExistingTable(): void {
//	  $this->expectException(DatabaseExceptionWrapper::class);
//	  $upsert = $this->connection->upsert('a-table-that-does-not-exist')
//	    ->key('id')
//	    ->fields(['id', 'update']);
//	  $upsert->values([
//	    'id' => 1,
//	    'update' => 'Update value 1 updated',
//	  ]);
//	  $upsert->execute();
//	}
func UpsertTest_testUpsertNonExistingTable(t *testing.T) {
	upsert := connection.Upsert("a-table-that-does-not-exist", nil).SetKey("id").Fields(list("id", "update"), nil)
	upsert.Values(arr("id", int64(1), "update", "Update value 1 updated"))
	_, err := upsert.Execute(ctx)
	assert.ErrorIs(t, err, db.ErrDatabase)
}

// UpsertTest_testCompositeKeyUpsert ports:
//
//	public function testCompositeKeyUpsert(): void {
//	  $connection = Database::getConnection();
//	  $this->installSchema('database_test', ['test_composite_primary']);
//
//	  // Add some initial test data.
//	  $connection->insert('test_composite_primary')
//	    ->fields(['name', 'age', 'job'])
//	    ->values([
//	      'name' => 'Tiffany',
//	      'age' => 31,
//	      'job' => 'Presenter',
//	    ])
//	    ->values([
//	      'name' => 'Meredith',
//	      'age' => 30,
//	      'job' => 'Speaker',
//	    ])
//	    ->execute();
//
//	  $num_records_before = $connection->query('SELECT COUNT(*) FROM {test_composite_primary}')->fetchField();
//
//	  $upsert = $connection->upsert('test_composite_primary')
//	    ->key(['name', 'age'])
//	    // Add a new row directly from ::fields().
//	    ->fields([
//	      'name' => 'Kate',
//	      'age' => 25,
//	      'job' => 'Volunteer',
//	    ]);
//
//	  // Add a new row.
//	  $upsert->values([
//	    'name' => 'Karen',
//	    'age' => 35,
//	    'job' => 'Manager',
//	  ]);
//
//	  // Update an existing row.
//	  $upsert->values([
//	    'name' => 'Meredith',
//	    'age' => 30,
//	    // The initial job was 'Speaker'.
//	    'job' => 'Organizer',
//	  ]);
//
//	  // Add a new row by reusing a name but with a different age. This won't
//	  // match the composite primary key constraint.
//	  $upsert->values([
//	    'name' => 'Meredith',
//	    'age' => 40,
//	    'job' => 'Supervisor',
//	  ]);
//
//	  $upsert->execute();
//
//	  $num_records_after = $connection->query('SELECT COUNT(*) FROM {test_composite_primary}')->fetchField();
//	  $this->assertEquals($num_records_before + 3, $num_records_after, 'Rows were inserted and updated properly.');
//
//	  $person = $connection->query('SELECT * FROM {test_composite_primary} WHERE [job] = :job', [':job' => 'Volunteer'])->fetch();
//	  $this->assertEquals('Volunteer', $person->job, 'Job set correctly.');
//	  $this->assertEquals(25, $person->age, 'Age set correctly.');
//	  $this->assertEquals('Kate', $person->name, 'Name set correctly.');
//
//	  $person = $connection->query('SELECT * FROM {test_composite_primary} WHERE [job] = :job', [':job' => 'Manager'])->fetch();
//	  $this->assertEquals('Manager', $person->job, 'Job set correctly.');
//	  $this->assertEquals(35, $person->age, 'Age set correctly.');
//	  $this->assertEquals('Karen', $person->name, 'Name set correctly.');
//
//	  $person = $connection->query('SELECT * FROM {test_composite_primary} WHERE [job] = :job', [':job' => 'Organizer'])->fetch();
//	  $this->assertEquals('Organizer', $person->job, 'Job set correctly.');
//	  $this->assertEquals(30, $person->age, 'Age set correctly.');
//	  $this->assertEquals('Meredith', $person->name, 'Name set correctly.');
//
//	  $person = $connection->query('SELECT * FROM {test_composite_primary} WHERE [job] = :job', [':job' => 'Supervisor'])->fetch();
//	  $this->assertEquals('Supervisor', $person->job, 'Job set correctly.');
//	  $this->assertEquals(40, $person->age, 'Age set correctly.');
//	  $this->assertEquals('Meredith', $person->name, 'Name set correctly.');
//	}
func UpsertTest_testCompositeKeyUpsert(t *testing.T) {
	installSchema(t, "database_test", "test_composite_primary")
	must(connection.Insert("test_composite_primary", nil).
		Fields(list("name", "age", "job"), nil).
		Values(arr("name", "Tiffany", "age", int64(31), "job", "Presenter")).
		Values(arr("name", "Meredith", "age", int64(30), "job", "Speaker")).
		Execute(ctx))
	before := fetchField(t, "SELECT COUNT(*) FROM {test_composite_primary}", nil)
	upsert := connection.Upsert("test_composite_primary", nil).SetKey("name", "age").
		Fields(arr("name", "Kate", "age", int64(25), "job", "Volunteer"), nil)
	upsert.Values(arr("name", "Karen", "age", int64(35), "job", "Manager"))
	upsert.Values(arr("name", "Meredith", "age", int64(30), "job", "Organizer"))
	upsert.Values(arr("name", "Meredith", "age", int64(40), "job", "Supervisor"))
	must(upsert.Execute(ctx))
	assert.True(t, phparray.LooseEqual(phparray.ToInt(before)+3, fetchField(t, "SELECT COUNT(*) FROM {test_composite_primary}", nil)), "Rows were inserted and updated properly.")
	var person *phparray.Array
	person = fetchRow(t, "SELECT * FROM {test_composite_primary} WHERE [job] = :job", arr(":job", "Volunteer"))
	assert.True(t, phparray.LooseEqual("Volunteer", person.Value("job")), "Job set correctly.")
	assert.True(t, phparray.LooseEqual(int64(25), person.Value("age")), "Age set correctly.")
	assert.True(t, phparray.LooseEqual("Kate", person.Value("name")), "Name set correctly.")
	person = fetchRow(t, "SELECT * FROM {test_composite_primary} WHERE [job] = :job", arr(":job", "Manager"))
	assert.True(t, phparray.LooseEqual("Manager", person.Value("job")), "Job set correctly.")
	assert.True(t, phparray.LooseEqual(int64(35), person.Value("age")), "Age set correctly.")
	assert.True(t, phparray.LooseEqual("Karen", person.Value("name")), "Name set correctly.")
	person = fetchRow(t, "SELECT * FROM {test_composite_primary} WHERE [job] = :job", arr(":job", "Organizer"))
	assert.True(t, phparray.LooseEqual("Organizer", person.Value("job")), "Job set correctly.")
	assert.True(t, phparray.LooseEqual(int64(30), person.Value("age")), "Age set correctly.")
	assert.True(t, phparray.LooseEqual("Meredith", person.Value("name")), "Name set correctly.")
	person = fetchRow(t, "SELECT * FROM {test_composite_primary} WHERE [job] = :job", arr(":job", "Supervisor"))
	assert.True(t, phparray.LooseEqual("Supervisor", person.Value("job")), "Job set correctly.")
	assert.True(t, phparray.LooseEqual(int64(40), person.Value("age")), "Age set correctly.")
	assert.True(t, phparray.LooseEqual("Meredith", person.Value("name")), "Name set correctly.")
}

// UpsertTest_testDegeneratedSingleValueUpsert ports:
//
//	public function testDegeneratedSingleValueUpsert(): void {
//	  $this->assertSame('1', $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField());
//
//	  // An upsert that only adds a record.
//	  $this->connection->upsert('test_people')
//	    ->key('job')
//	    ->fields(['job'])
//	    ->values(['Plumber'])
//	    ->execute();
//
//	  $this->assertSame('2', $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField());
//
//	  // Do the same upsert, should be a no-op.
//	  $this->connection->upsert('test_people')
//	    ->key('job')
//	    ->fields(['job'])
//	    ->values(['Plumber'])
//	    ->execute();
//
//	  // No records added.
//	  $this->assertSame('2', $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField());
//	}
func UpsertTest_testDegeneratedSingleValueUpsert(t *testing.T) {
	assert.Same(t, "1", fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil))
	for range 2 {
		must(connection.Upsert("test_people", nil).SetKey("job").Fields(list("job"), nil).Values(list("Plumber")).Execute(ctx))
		assert.Same(t, "2", fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil))
	}
}

// UpsertTest_testDegeneratedMultiValueUpsert ports:
//
//	public function testDegeneratedMultiValueUpsert(): void {
//	  $this->assertSame('1', $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField());
//
//	  // An upsert that only adds a record.
//	  $this->connection->upsert('test_people')
//	    ->key('job')
//	    ->fields(['job'])
//	    ->values(['Plumber'])
//	    ->execute();
//
//	  $this->assertSame('2', $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField());
//
//	  // Do a multi-value upsert that should add two more records.
//	  $this->connection->upsert('test_people')
//	    ->key('job')
//	    ->fields(['job'])
//	    ->values(['Plumber'])
//	    ->values(['Carpenter'])
//	    ->values(['GalacticHitchhiker'])
//	    ->execute();
//
//	  // Two records added, for a total of four.
//	  $this->assertSame('4', $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField());
//	}
func UpsertTest_testDegeneratedMultiValueUpsert(t *testing.T) {
	assert.Same(t, "1", fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil))
	must(connection.Upsert("test_people", nil).SetKey("job").Fields(list("job"), nil).Values(list("Plumber")).Execute(ctx))
	assert.Same(t, "2", fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil))
	must(connection.Upsert("test_people", nil).SetKey("job").Fields(list("job"), nil).
		Values(list("Plumber")).
		Values(list("Carpenter")).
		Values(list("GalacticHitchhiker")).
		Execute(ctx))
	assert.Same(t, "4", fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil))
}

// UpsertTest_testDegeneratedCompositeKeyUpsert ports:
//
//	public function testDegeneratedCompositeKeyUpsert(): void {
//	  $this->installSchema('database_test', ['test_composite_primary']);
//
//	  // Insert two new rows.
//	  $this->connection->insert('test_composite_primary')
//	    ->fields([
//	      'name' => 'Kate',
//	      'age' => 25,
//	      'job' => 'Volunteer',
//	    ])
//	    ->values([
//	      'name' => 'Bertie',
//	      'age' => 6,
//	      'job' => 'Puppet',
//	    ])
//	    ->execute();
//
//	  $this->assertSame('2', $this->connection->query('SELECT COUNT(*) FROM {test_composite_primary}')->fetchField());
//
//	  // Performing an upsert with the same composite key should be a no-op.
//	  $this->connection->upsert('test_composite_primary')
//	    ->key(['name', 'age'])
//	    // Add a new row directly from ::fields().
//	    ->fields([
//	      'name' => 'Kate',
//	      'age' => 25,
//	    ])
//	    ->values([
//	      'name' => 'Bertie',
//	      'age' => 6,
//	    ])
//	    ->execute();
//
//	  $this->assertSame('2', $this->connection->query('SELECT COUNT(*) FROM {test_composite_primary}')->fetchField());
//
//	  // Different composite keys should insert other rows.
//	  $this->connection->upsert('test_composite_primary')
//	    ->key(['name', 'age'])
//	    // Add a new row directly from ::fields().
//	    ->fields(['name', 'age'])
//	    ->values([
//	      'name' => 'Kate',
//	      'age' => 25,
//	    ])
//	    ->values([
//	      'name' => 'Arthur',
//	      'age' => 30,
//	    ])
//	    ->values([
//	      'name' => 'Bertie',
//	      'age' => 6,
//	    ])
//	    ->values([
//	      'name' => 'Zaphod',
//	      'age' => 200,
//	    ])
//	    ->execute();
//
//	  $this->assertSame('4', $this->connection->query('SELECT COUNT(*) FROM {test_composite_primary}')->fetchField());
//	}
func UpsertTest_testDegeneratedCompositeKeyUpsert(t *testing.T) {
	installSchema(t, "database_test", "test_composite_primary")
	must(connection.Insert("test_composite_primary", nil).
		Fields(arr("name", "Kate", "age", int64(25), "job", "Volunteer"), nil).
		Values(arr("name", "Bertie", "age", int64(6), "job", "Puppet")).
		Execute(ctx))
	assert.Same(t, "2", fetchField(t, "SELECT COUNT(*) FROM {test_composite_primary}", nil))
	must(connection.Upsert("test_composite_primary", nil).SetKey("name", "age").
		Fields(arr("name", "Kate", "age", int64(25)), nil).
		Values(arr("name", "Bertie", "age", int64(6))).
		Execute(ctx))
	assert.Same(t, "2", fetchField(t, "SELECT COUNT(*) FROM {test_composite_primary}", nil))
	must(connection.Upsert("test_composite_primary", nil).SetKey("name", "age").
		Fields(list("name", "age"), nil).
		Values(arr("name", "Kate", "age", int64(25))).
		Values(arr("name", "Arthur", "age", int64(30))).
		Values(arr("name", "Bertie", "age", int64(6))).
		Values(arr("name", "Zaphod", "age", int64(200))).
		Execute(ctx))
	assert.Same(t, "4", fetchField(t, "SELECT COUNT(*) FROM {test_composite_primary}", nil))
}

// UpsertTest_testUpsertNullBlob ports:
//
//	public function testUpsertNullBlob(): void {
//	  $id = $this->connection->insert('test_one_blob')
//	    ->fields(['blob1' => 'test'])
//	    ->execute();
//	  $r = $this->connection->query('SELECT * FROM {test_one_blob} WHERE [id] = :id', [':id' => $id])->fetchAssoc();
//	  $this->assertSame('test', $r['blob1']);
//
//	  $this->connection->upsert('test_one_blob')
//	    ->key('id')
//	    ->fields(['id', 'blob1'])
//	    ->values(['id' => $id, 'blob1' => NULL])
//	    ->values(['id' => $id + 1, 'blob1' => NULL])
//	    ->execute();
//	  $r = $this->connection->query('SELECT * FROM {test_one_blob} WHERE [id] = :id', [':id' => $id])->fetchAssoc();
//	  $this->assertNull($r['blob1']);
//	  $r = $this->connection->query('SELECT * FROM {test_one_blob} WHERE [id] = :id', [':id' => $id + 1])->fetchAssoc();
//	  $this->assertNull($r['blob1']);
//	}
func UpsertTest_testUpsertNullBlob(t *testing.T) {
	id := must(connection.Insert("test_one_blob", nil).Fields(arr("blob1", "test"), nil).Execute(ctx))
	blob := func(id any) any {
		r, _, err := query(t, "SELECT * FROM {test_one_blob} WHERE [id] = :id", arr(":id", id)).FetchAssoc()
		return must(r, err).Value("blob1")
	}
	assert.Same(t, "test", blob(id))
	next := phparray.ToInt(id) + 1
	must(connection.Upsert("test_one_blob", nil).SetKey("id").Fields(list("id", "blob1"), nil).
		Values(arr("id", id, "blob1", nil)).
		Values(arr("id", next, "blob1", nil)).
		Execute(ctx))
	assert.Nil(t, blob(id))
	assert.Nil(t, blob(next))
}
