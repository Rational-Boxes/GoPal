// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/InvalidDataTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// InvalidDataTest_testInsertDuplicateData ports:
//
//	public function testInsertDuplicateData(): void {
//	  // Try to insert multiple records where at least one has bad data.
//	  $this->expectException(IntegrityConstraintViolationException::class);
//	  try {
//	    $this->connection->insert('test')
//	      ->fields(['name', 'age', 'job'])
//	      ->values([
//	        'name' => 'Elvis',
//	        'age' => 63,
//	        'job' => 'Singer',
//	      ])
//	      ->values([
//	        // Duplicate value 'John' on unique field 'name'.
//	        'name' => 'John',
//	        'age' => 17,
//	        'job' => 'Consultant',
//	      ])
//	      ->values([
//	        'name' => 'Frank',
//	        'age' => 75,
//	        'job' => 'Singer',
//	      ])
//	      ->execute();
//	    $this->fail('Insert succeeded when it should not have.');
//	  }
//	  catch (IntegrityConstraintViolationException $e) {
//	    // Ensure the whole transaction is rolled back when a duplicate key
//	    // insert occurs.
//	    $this->assertFalse($this->connection->select('test')
//	      ->fields('test', ['name', 'age'])
//	      ->condition('age', [63, 17, 75], 'IN')
//	      ->execute()->fetchObject());
//	    throw $e;
//	  }
//	}
func InvalidDataTest_testInsertDuplicateData(t *testing.T) {
	// Try to insert multiple records where at least one has bad data.
	_, err := connection.Insert("test", nil).
		Fields(list("name", "age", "job"), nil).
		Values(arr(
			"name", "Elvis",
			"age", int64(63),
			"job", "Singer",
		)).
		Values(arr(
			// Duplicate value 'John' on unique field 'name'.
			"name", "John",
			"age", int64(17),
			"job", "Consultant",
		)).
		Values(arr(
			"name", "Frank",
			"age", int64(75),
			"job", "Singer",
		)).
		Execute(ctx)
	if !assert.ErrorIs(t, err, db.ErrIntegrityConstraintViolation, "Insert succeeded when it should not have.") {
		return
	}
	// Ensure the whole transaction is rolled back when a duplicate key
	// insert occurs.
	q := connection.Select("test", "", nil).AddFields("test", "name", "age")
	must(q.Condition("age", list(int64(63), int64(17), int64(75)), "IN"))
	assert.Same(t, false, fetchObject(t, execute(t, q)))
}

// InvalidDataTest_testInsertDuplicateDataFromSelect ports:
//
//	public function testInsertDuplicateDataFromSelect(): void {
//	  // Insert multiple records in 'test_people' where one has bad data
//	  // (duplicate key). A 'Meredith' record has already been inserted
//	  // in ::setUp.
//	  $this->connection->insert('test_people')
//	    ->fields(['name', 'age', 'job'])
//	    ->values([
//	      'name' => 'Elvis',
//	      'age' => 63,
//	      'job' => 'Singer',
//	    ])
//	    ->values([
//	      // Duplicate value 'John' on unique field 'name' for later INSERT in
//	      // 'test' table.
//	      'name' => 'John',
//	      'age' => 17,
//	      'job' => 'Consultant',
//	    ])
//	    ->values([
//	      'name' => 'Frank',
//	      'age' => 75,
//	      'job' => 'Bass',
//	    ])
//	    ->execute();
//
//	  // Define the subselect query. Add ORDER BY to ensure we have consistent
//	  // order in results. Will return:
//	  // 0 => [name] => Elvis, [age] => 63, [job] => Singer
//	  // 1 => [name] => Frank, [age] => 75, [job] => Bass
//	  // 2 => [name] => John, [age] => 17, [job] => Consultant
//	  // 3 => [name] => Meredith, [age] => 30, [job] => Speaker
//	  // Records 0 and 1 should pass, record 2 should lead to integrity
//	  // constraint violation.
//	  $query = $this->connection->select('test_people', 'tp')
//	    ->fields('tp', ['name', 'age', 'job'])
//	    ->orderBy('name');
//
//	  // Try inserting from the subselect.
//	  $this->expectException(IntegrityConstraintViolationException::class);
//	  try {
//	    $this->connection->insert('test')
//	      ->from($query)
//	      ->execute();
//	    $this->fail('Insert succeeded when it should not have.');
//	  }
//	  catch (IntegrityConstraintViolationException $e) {
//	    // Ensure the whole transaction is rolled back when a duplicate key
//	    // insert occurs.
//	    $this->assertFalse($this->connection->select('test')
//	      ->fields('test', ['name', 'age'])
//	      ->condition('age', [63, 75, 17, 30], 'IN')
//	      ->execute()->fetchObject());
//	    throw $e;
//	  }
//	}
func InvalidDataTest_testInsertDuplicateDataFromSelect(t *testing.T) {
	// Insert multiple records in 'test_people' where one has bad data
	// (duplicate key). A 'Meredith' record has already been inserted
	// in ::setUp.
	must(connection.Insert("test_people", nil).
		Fields(list("name", "age", "job"), nil).
		Values(arr(
			"name", "Elvis",
			"age", int64(63),
			"job", "Singer",
		)).
		Values(arr(
			// Duplicate value 'John' on unique field 'name' for later INSERT in
			// 'test' table.
			"name", "John",
			"age", int64(17),
			"job", "Consultant",
		)).
		Values(arr(
			"name", "Frank",
			"age", int64(75),
			"job", "Bass",
		)).
		Execute(ctx))
	// Define the subselect query. Add ORDER BY to ensure we have consistent
	// order in results. Will return:
	// 0 => [name] => Elvis, [age] => 63, [job] => Singer
	// 1 => [name] => Frank, [age] => 75, [job] => Bass
	// 2 => [name] => John, [age] => 17, [job] => Consultant
	// 3 => [name] => Meredith, [age] => 30, [job] => Speaker
	// Records 0 and 1 should pass, record 2 should lead to integrity
	// constraint violation.
	query := connection.Select("test_people", "tp", nil).AddFields("tp", "name", "age", "job").OrderBy("name", "")
	// Try inserting from the subselect.
	_, err := connection.Insert("test", nil).From(query).Execute(ctx)
	if !assert.ErrorIs(t, err, db.ErrIntegrityConstraintViolation, "Insert succeeded when it should not have.") {
		return
	}
	// Ensure the whole transaction is rolled back when a duplicate key
	// insert occurs.
	q := connection.Select("test", "", nil).AddFields("test", "name", "age")
	must(q.Condition("age", list(int64(63), int64(75), int64(17), int64(30)), "IN"))
	assert.Same(t, false, fetchObject(t, execute(t, q)))
}
