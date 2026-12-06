// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/MergeTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// MergeTest_testMergeInsert ports:
//
//	public function testMergeInsert(): void {
//	  $num_records_before = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//
//	  $result = $this->connection->merge('test_people')
//	    ->key('job', 'Presenter')
//	    ->fields([
//	      'age' => 31,
//	      'name' => 'Tiffany',
//	    ])
//	    ->execute();
//
//	  $this->assertEquals(Merge::STATUS_INSERT, $result, 'Insert status returned.');
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//	  $this->assertEquals($num_records_before + 1, $num_records_after, 'Merge inserted properly.');
//
//	  $person = $this->connection->query('SELECT * FROM {test_people} WHERE [job] = :job', [':job' => 'Presenter'])->fetch();
//	  $this->assertEquals('Tiffany', $person->name, 'Name set correctly.');
//	  $this->assertEquals(31, $person->age, 'Age set correctly.');
//	  $this->assertEquals('Presenter', $person->job, 'Job set correctly.');
//	}
func MergeTest_testMergeInsert(t *testing.T) {
	before := fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)
	result := must(must(connection.Merge("test_people", nil).Key("job", "Presenter")).Fields(arr("age", int64(31), "name", "Tiffany"), nil).Execute(ctx))
	assert.True(t, phparray.LooseEqual(db.MergeStatusInsert, result), "Insert status returned.")
	assert.True(t, phparray.LooseEqual(phparray.ToInt(before)+1, fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)), "Merge inserted properly.")
	var person *phparray.Array
	person = fetchRow(t, "SELECT * FROM {test_people} WHERE [job] = :job", arr(":job", "Presenter"))
	assert.True(t, phparray.LooseEqual("Tiffany", person.Value("name")), "Name set correctly.")
	assert.True(t, phparray.LooseEqual(int64(31), person.Value("age")), "Age set correctly.")
	assert.True(t, phparray.LooseEqual("Presenter", person.Value("job")), "Job set correctly.")
}

// MergeTest_testMergeUpdate ports:
//
//	public function testMergeUpdate(): void {
//	  $num_records_before = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//
//	  $result = $this->connection->merge('test_people')
//	    ->key('job', 'Speaker')
//	    ->fields([
//	      'age' => 31,
//	      'name' => 'Tiffany',
//	    ])
//	    ->execute();
//
//	  $this->assertEquals(Merge::STATUS_UPDATE, $result, 'Update status returned.');
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//	  $this->assertEquals($num_records_before, $num_records_after, 'Merge updated properly.');
//
//	  $person = $this->connection->query('SELECT * FROM {test_people} WHERE [job] = :job', [':job' => 'Speaker'])->fetch();
//	  $this->assertEquals('Tiffany', $person->name, 'Name set correctly.');
//	  $this->assertEquals(31, $person->age, 'Age set correctly.');
//	  $this->assertEquals('Speaker', $person->job, 'Job set correctly.');
//	}
func MergeTest_testMergeUpdate(t *testing.T) {
	before := fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)
	result := must(must(connection.Merge("test_people", nil).Key("job", "Speaker")).Fields(arr("age", int64(31), "name", "Tiffany"), nil).Execute(ctx))
	assert.True(t, phparray.LooseEqual(db.MergeStatusUpdate, result), "Update status returned.")
	assert.True(t, phparray.LooseEqual(before, fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)), "Merge updated properly.")
	var person *phparray.Array
	person = fetchRow(t, "SELECT * FROM {test_people} WHERE [job] = :job", arr(":job", "Speaker"))
	assert.True(t, phparray.LooseEqual("Tiffany", person.Value("name")), "Name set correctly.")
	assert.True(t, phparray.LooseEqual(int64(31), person.Value("age")), "Age set correctly.")
	assert.True(t, phparray.LooseEqual("Speaker", person.Value("job")), "Job set correctly.")
}

// MergeTest_testMergeUpdateExcept ports:
//
//	public function testMergeUpdateExcept(): void {
//	  $num_records_before = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//
//	  $this->connection->merge('test_people')
//	    ->key('job', 'Speaker')
//	    ->insertFields(['age' => 31])
//	    ->updateFields(['name' => 'Tiffany'])
//	    ->execute();
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//	  $this->assertEquals($num_records_before, $num_records_after, 'Merge updated properly.');
//
//	  $person = $this->connection->query('SELECT * FROM {test_people} WHERE [job] = :job', [':job' => 'Speaker'])->fetch();
//	  $this->assertEquals('Tiffany', $person->name, 'Name set correctly.');
//	  $this->assertEquals(30, $person->age, 'Age skipped correctly.');
//	  $this->assertEquals('Speaker', $person->job, 'Job set correctly.');
//	}
func MergeTest_testMergeUpdateExcept(t *testing.T) {
	before := fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)
	must(must(connection.Merge("test_people", nil).Key("job", "Speaker")).
		InsertFields(arr("age", int64(31)), nil).
		UpdateFields(arr("name", "Tiffany")).
		Execute(ctx))
	assert.True(t, phparray.LooseEqual(before, fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)), "Merge updated properly.")
	var person *phparray.Array
	person = fetchRow(t, "SELECT * FROM {test_people} WHERE [job] = :job", arr(":job", "Speaker"))
	assert.True(t, phparray.LooseEqual("Tiffany", person.Value("name")), "Name set correctly.")
	assert.True(t, phparray.LooseEqual(int64(30), person.Value("age")), "Age skipped correctly.")
	assert.True(t, phparray.LooseEqual("Speaker", person.Value("job")), "Job set correctly.")
}

// MergeTest_testMergeUpdateExplicit ports:
//
//	public function testMergeUpdateExplicit(): void {
//	  $num_records_before = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//
//	  $this->connection->merge('test_people')
//	    ->key('job', 'Speaker')
//	    ->insertFields([
//	      'age' => 31,
//	      'name' => 'Tiffany',
//	    ])
//	    ->updateFields([
//	      'name' => 'Joe',
//	    ])
//	    ->execute();
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//	  $this->assertEquals($num_records_before, $num_records_after, 'Merge updated properly.');
//
//	  $person = $this->connection->query('SELECT * FROM {test_people} WHERE [job] = :job', [':job' => 'Speaker'])->fetch();
//	  $this->assertEquals('Joe', $person->name, 'Name set correctly.');
//	  $this->assertEquals(30, $person->age, 'Age skipped correctly.');
//	  $this->assertEquals('Speaker', $person->job, 'Job set correctly.');
//	}
func MergeTest_testMergeUpdateExplicit(t *testing.T) {
	before := fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)
	must(must(connection.Merge("test_people", nil).Key("job", "Speaker")).
		InsertFields(arr("age", int64(31), "name", "Tiffany"), nil).
		UpdateFields(arr("name", "Joe")).
		Execute(ctx))
	assert.True(t, phparray.LooseEqual(before, fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)), "Merge updated properly.")
	var person *phparray.Array
	person = fetchRow(t, "SELECT * FROM {test_people} WHERE [job] = :job", arr(":job", "Speaker"))
	assert.True(t, phparray.LooseEqual("Joe", person.Value("name")), "Name set correctly.")
	assert.True(t, phparray.LooseEqual(int64(30), person.Value("age")), "Age skipped correctly.")
	assert.True(t, phparray.LooseEqual("Speaker", person.Value("job")), "Job set correctly.")
}

// MergeTest_testMergeUpdateExpression ports:
//
//	public function testMergeUpdateExpression(): void {
//	  $num_records_before = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//
//	  $age_before = $this->connection->query('SELECT [age] FROM {test_people} WHERE [job] = :job', [':job' => 'Speaker'])->fetchField();
//
//	  // This is a very contrived example, as I have no idea why you'd want to
//	  // change age this way, but that's beside the point.
//	  // Note that we are also double-setting age here, once as a literal and
//	  // once as an expression. This test will only pass if the expression wins,
//	  // which is what is supposed to happen.
//	  $this->connection->merge('test_people')
//	    ->key('job', 'Speaker')
//	    ->fields(['name' => 'Tiffany'])
//	    ->insertFields(['age' => 31])
//	    ->expression('age', '[age] + :age', [':age' => 4])
//	    ->execute();
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//	  $this->assertEquals($num_records_before, $num_records_after, 'Merge updated properly.');
//
//	  $person = $this->connection->query('SELECT * FROM {test_people} WHERE [job] = :job', [':job' => 'Speaker'])->fetch();
//	  $this->assertEquals('Tiffany', $person->name, 'Name set correctly.');
//	  $this->assertEquals($age_before + 4, $person->age, 'Age updated correctly.');
//	  $this->assertEquals('Speaker', $person->job, 'Job set correctly.');
//	}
func MergeTest_testMergeUpdateExpression(t *testing.T) {
	before := fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)
	ageBefore := fetchField(t, "SELECT [age] FROM {test_people} WHERE [job] = :job", arr(":job", "Speaker"))
	must(must(connection.Merge("test_people", nil).Key("job", "Speaker")).
		Fields(arr("name", "Tiffany"), nil).
		InsertFields(arr("age", int64(31)), nil).
		Expression("age", "[age] + :age", arr(":age", int64(4))).
		Execute(ctx))
	assert.True(t, phparray.LooseEqual(before, fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)), "Merge updated properly.")
	var person *phparray.Array
	person = fetchRow(t, "SELECT * FROM {test_people} WHERE [job] = :job", arr(":job", "Speaker"))
	assert.True(t, phparray.LooseEqual("Tiffany", person.Value("name")), "Name set correctly.")
	assert.True(t, phparray.LooseEqual(phparray.ToInt(ageBefore)+4, person.Value("age")), "Age updated correctly.")
	assert.True(t, phparray.LooseEqual("Speaker", person.Value("job")), "Job set correctly.")
}

// MergeTest_testMergeInsertWithoutUpdate ports:
//
//	public function testMergeInsertWithoutUpdate(): void {
//	  $num_records_before = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//
//	  $this->connection->merge('test_people')
//	    ->key('job', 'Presenter')
//	    ->execute();
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//	  $this->assertEquals($num_records_before + 1, $num_records_after, 'Merge inserted properly.');
//
//	  $person = $this->connection->query('SELECT * FROM {test_people} WHERE [job] = :job', [':job' => 'Presenter'])->fetch();
//	  $this->assertEquals('', $person->name, 'Name set correctly.');
//	  $this->assertEquals(0, $person->age, 'Age set correctly.');
//	  $this->assertEquals('Presenter', $person->job, 'Job set correctly.');
//	}
func MergeTest_testMergeInsertWithoutUpdate(t *testing.T) {
	before := fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)
	must(must(connection.Merge("test_people", nil).Key("job", "Presenter")).Execute(ctx))
	assert.True(t, phparray.LooseEqual(phparray.ToInt(before)+1, fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)), "Merge inserted properly.")
	var person *phparray.Array
	person = fetchRow(t, "SELECT * FROM {test_people} WHERE [job] = :job", arr(":job", "Presenter"))
	assert.True(t, phparray.LooseEqual("", person.Value("name")), "Name set correctly.")
	assert.True(t, phparray.LooseEqual(int64(0), person.Value("age")), "Age set correctly.")
	assert.True(t, phparray.LooseEqual("Presenter", person.Value("job")), "Job set correctly.")
}

// MergeTest_testMergeUpdateWithoutUpdate ports:
//
//	public function testMergeUpdateWithoutUpdate(): void {
//	  $num_records_before = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//
//	  $this->connection->merge('test_people')
//	    ->key('job', 'Speaker')
//	    ->execute();
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//	  $this->assertEquals($num_records_before, $num_records_after, 'Merge skipped properly.');
//
//	  $person = $this->connection->query('SELECT * FROM {test_people} WHERE [job] = :job', [':job' => 'Speaker'])->fetch();
//	  $this->assertEquals('Meredith', $person->name, 'Name skipped correctly.');
//	  $this->assertEquals(30, $person->age, 'Age skipped correctly.');
//	  $this->assertEquals('Speaker', $person->job, 'Job skipped correctly.');
//
//	  $this->connection->merge('test_people')
//	    ->key('job', 'Speaker')
//	    ->insertFields(['age' => 31])
//	    ->execute();
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
//	  $this->assertEquals($num_records_before, $num_records_after, 'Merge skipped properly.');
//
//	  $person = $this->connection->query('SELECT * FROM {test_people} WHERE [job] = :job', [':job' => 'Speaker'])->fetch();
//	  $this->assertEquals('Meredith', $person->name, 'Name skipped correctly.');
//	  $this->assertEquals(30, $person->age, 'Age skipped correctly.');
//	  $this->assertEquals('Speaker', $person->job, 'Job skipped correctly.');
//	}
func MergeTest_testMergeUpdateWithoutUpdate(t *testing.T) {
	before := fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)
	must(must(connection.Merge("test_people", nil).Key("job", "Speaker")).Execute(ctx))
	assert.True(t, phparray.LooseEqual(before, fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)), "Merge skipped properly.")
	var person *phparray.Array
	person = fetchRow(t, "SELECT * FROM {test_people} WHERE [job] = :job", arr(":job", "Speaker"))
	assert.True(t, phparray.LooseEqual("Meredith", person.Value("name")), "Name skipped correctly.")
	assert.True(t, phparray.LooseEqual(int64(30), person.Value("age")), "Age skipped correctly.")
	assert.True(t, phparray.LooseEqual("Speaker", person.Value("job")), "Job skipped correctly.")
	must(must(connection.Merge("test_people", nil).Key("job", "Speaker")).InsertFields(arr("age", int64(31)), nil).Execute(ctx))
	assert.True(t, phparray.LooseEqual(before, fetchField(t, "SELECT COUNT(*) FROM {test_people}", nil)), "Merge skipped properly.")
	person = fetchRow(t, "SELECT * FROM {test_people} WHERE [job] = :job", arr(":job", "Speaker"))
	assert.True(t, phparray.LooseEqual("Meredith", person.Value("name")), "Name skipped correctly.")
	assert.True(t, phparray.LooseEqual(int64(30), person.Value("age")), "Age skipped correctly.")
	assert.True(t, phparray.LooseEqual("Speaker", person.Value("job")), "Job skipped correctly.")
}

// MergeTest_testInvalidMerge ports:
//
//	public function testInvalidMerge(): void {
//	  $this->expectException(InvalidMergeQueryException::class);
//	  // This merge will fail because there is no key field specified.
//	  $this->connection
//	    ->merge('test_people')
//	    ->fields(['age' => 31, 'name' => 'Tiffany'])
//	    ->execute();
//	}
func MergeTest_testInvalidMerge(t *testing.T) {
	_, err := connection.Merge("test_people", nil).Fields(arr("age", int64(31), "name", "Tiffany"), nil).Execute(ctx)
	assert.ErrorIs(t, err, db.ErrInvalidMergeQuery)
}

// MergeTest_testMergeWithReservedWords ports:
//
//	public function testMergeWithReservedWords(): void {
//	  $num_records_before = $this->connection->query('SELECT COUNT(*) FROM {select}')->fetchField();
//
//	  $this->connection->merge('select')
//	    ->key('id', 2)
//	    ->execute();
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {select}')->fetchField();
//	  $this->assertEquals($num_records_before + 1, $num_records_after, 'Merge inserted properly.');
//
//	  $person = $this->connection->query('SELECT * FROM {select} WHERE [id] = :id', [':id' => 2])->fetch();
//	  $this->assertEquals('', $person->update);
//	  $this->assertEquals('2', $person->id);
//	}
func MergeTest_testMergeWithReservedWords(t *testing.T) {
	before := fetchField(t, "SELECT COUNT(*) FROM {select}", nil)
	must(must(connection.Merge("select", nil).Key("id", int64(2))).Execute(ctx))
	assert.True(t, phparray.LooseEqual(phparray.ToInt(before)+1, fetchField(t, "SELECT COUNT(*) FROM {select}", nil)), "Merge inserted properly.")
	person := fetchRow(t, "SELECT * FROM {select} WHERE [id] = :id", arr(":id", int64(2)))
	assert.True(t, phparray.LooseEqual("", person.Value("update")))
	assert.True(t, phparray.LooseEqual("2", person.Value("id")))
}

// MergeTest_testMergeToString ports:
//
//	public function testMergeToString(): void {
//	  $this->expectException(\BadMethodCallException::class);
//	  $this->expectExceptionMessage('The merge query can not be converted to a string');
//	  (string) $this->connection->merge('test_people');
//	}
func MergeTest_testMergeToString(t *testing.T) {
	_, err := connection.Merge("test_people", nil).SQL()
	if assert.ErrorIs(t, err, db.ErrBadMethodCall) {
		assert.Equal(t, "The merge query can not be converted to a string", err.Error())
	}
}
