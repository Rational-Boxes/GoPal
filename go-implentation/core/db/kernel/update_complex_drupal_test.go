// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/UpdateComplexTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UpdateComplexTest_testOrConditionUpdate ports:
//
//	public function testOrConditionUpdate(): void {
//	  $update = $this->connection->update('test')
//	    ->fields(['job' => 'Musician'])
//	    ->condition(($this->connection->condition('OR'))
//	      ->condition('name', 'John')
//	      ->condition('name', 'Paul')
//	    );
//	  $num_updated = $update->execute();
//	  $this->assertSame(2, $num_updated, 'Updated 2 records.');
//
//	  $num_matches = $this->connection->query('SELECT COUNT(*) FROM {test} WHERE [job] = :job', [':job' => 'Musician'])->fetchField();
//	  $this->assertSame('2', $num_matches, 'Updated fields successfully.');
//	}
func UpdateComplexTest_testOrConditionUpdate(t *testing.T) {
	or := connection.Condition("OR")
	must(or.Condition("name", "John", ""))
	must(or.Condition("name", "Paul", ""))
	update := connection.Update("test", nil).Fields(arr("job", "Musician"))
	must(update.AddCondition(or, nil, ""))
	assert.Same(t, int64(2), must(update.Execute(ctx)), "Updated 2 records.")
	assert.Same(t, "2", fetchField(t, "SELECT COUNT(*) FROM {test} WHERE [job] = :job", arr(":job", "Musician")), "Updated fields successfully.")
}

// UpdateComplexTest_testInConditionUpdate ports:
//
//	public function testInConditionUpdate(): void {
//	  $num_updated = $this->connection->update('test')
//	    ->fields(['job' => 'Musician'])
//	    ->condition('name', ['John', 'Paul'], 'IN')
//	    ->execute();
//	  $this->assertSame(2, $num_updated, 'Updated 2 records.');
//
//	  $num_matches = $this->connection->query('SELECT COUNT(*) FROM {test} WHERE [job] = :job', [':job' => 'Musician'])->fetchField();
//	  $this->assertSame('2', $num_matches, 'Updated fields successfully.');
//	}
func UpdateComplexTest_testInConditionUpdate(t *testing.T) {
	q := connection.Update("test", nil).Fields(arr("job", "Musician"))
	must(q.AddCondition("name", list("John", "Paul"), "IN"))
	assert.Same(t, int64(2), must(q.Execute(ctx)), "Updated 2 records.")
	assert.Same(t, "2", fetchField(t, "SELECT COUNT(*) FROM {test} WHERE [job] = :job", arr(":job", "Musician")), "Updated fields successfully.")
}

// UpdateComplexTest_testNotInConditionUpdate ports:
//
//	public function testNotInConditionUpdate(): void {
//	  // The o is lowercase in the 'NoT IN' operator, to make sure the operators
//	  // work in mixed case.
//	  $num_updated = $this->connection->update('test')
//	    ->fields(['job' => 'Musician'])
//	    ->condition('name', ['John', 'Paul', 'George'], 'NoT IN')
//	    ->execute();
//	  $this->assertSame(1, $num_updated, 'Updated 1 record.');
//
//	  $num_matches = $this->connection->query('SELECT COUNT(*) FROM {test} WHERE [job] = :job', [':job' => 'Musician'])->fetchField();
//	  $this->assertSame('1', $num_matches, 'Updated fields successfully.');
//	}
func UpdateComplexTest_testNotInConditionUpdate(t *testing.T) {
	q := connection.Update("test", nil).Fields(arr("job", "Musician"))
	must(q.AddCondition("name", list("John", "Paul", "George"), "NoT IN"))
	assert.Same(t, int64(1), must(q.Execute(ctx)), "Updated 1 record.")
	assert.Same(t, "1", fetchField(t, "SELECT COUNT(*) FROM {test} WHERE [job] = :job", arr(":job", "Musician")), "Updated fields successfully.")
}

// UpdateComplexTest_testBetweenConditionUpdate ports:
//
//	public function testBetweenConditionUpdate(): void {
//	  $num_updated = $this->connection->update('test')
//	    ->fields(['job' => 'Musician'])
//	    ->condition('age', [25, 26], 'BETWEEN')
//	    ->execute();
//	  $this->assertSame(2, $num_updated, 'Updated 2 records.');
//
//	  $num_matches = $this->connection->query('SELECT COUNT(*) FROM {test} WHERE [job] = :job', [':job' => 'Musician'])->fetchField();
//	  $this->assertSame('2', $num_matches, 'Updated fields successfully.');
//	}
func UpdateComplexTest_testBetweenConditionUpdate(t *testing.T) {
	q := connection.Update("test", nil).Fields(arr("job", "Musician"))
	must(q.AddCondition("age", list(int64(25), int64(26)), "BETWEEN"))
	assert.Same(t, int64(2), must(q.Execute(ctx)), "Updated 2 records.")
	assert.Same(t, "2", fetchField(t, "SELECT COUNT(*) FROM {test} WHERE [job] = :job", arr(":job", "Musician")), "Updated fields successfully.")
}

// UpdateComplexTest_testLikeConditionUpdate ports:
//
//	public function testLikeConditionUpdate(): void {
//	  $num_updated = $this->connection->update('test')
//	    ->fields(['job' => 'Musician'])
//	    ->condition('name', '%ge%', 'LIKE')
//	    ->execute();
//	  $this->assertSame(1, $num_updated, 'Updated 1 record.');
//
//	  $num_matches = $this->connection->query('SELECT COUNT(*) FROM {test} WHERE [job] = :job', [':job' => 'Musician'])->fetchField();
//	  $this->assertSame('1', $num_matches, 'Updated fields successfully.');
//	}
func UpdateComplexTest_testLikeConditionUpdate(t *testing.T) {
	q := connection.Update("test", nil).Fields(arr("job", "Musician"))
	must(q.AddCondition("name", "%ge%", "LIKE"))
	assert.Same(t, int64(1), must(q.Execute(ctx)), "Updated 1 record.")
	assert.Same(t, "1", fetchField(t, "SELECT COUNT(*) FROM {test} WHERE [job] = :job", arr(":job", "Musician")), "Updated fields successfully.")
}

// UpdateComplexTest_testUpdateExpression ports:
//
//	public function testUpdateExpression(): void {
//	  $before_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Ringo'])->fetchField();
//	  $num_updated = $this->connection->update('test')
//	    ->condition('name', 'Ringo')
//	    ->fields(['job' => 'Musician'])
//	    ->expression('age', '[age] + :age', [':age' => 4])
//	    ->execute();
//	  $this->assertSame(1, $num_updated, 'Updated 1 record.');
//
//	  $num_matches = $this->connection->query('SELECT COUNT(*) FROM {test} WHERE [job] = :job', [':job' => 'Musician'])->fetchField();
//	  $this->assertSame('1', $num_matches, 'Updated fields successfully.');
//
//	  $person = $this->connection->query('SELECT * FROM {test} WHERE [name] = :name', [':name' => 'Ringo'])->fetch();
//	  $this->assertEquals('Ringo', $person->name, 'Name set correctly.');
//	  $this->assertEquals($before_age + 4, $person->age, 'Age set correctly.');
//	  $this->assertEquals('Musician', $person->job, 'Job set correctly.');
//	}
func UpdateComplexTest_testUpdateExpression(t *testing.T) {
	beforeAge := fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Ringo"))
	q := connection.Update("test", nil)
	must(q.AddCondition("name", "Ringo", ""))
	q.Fields(arr("job", "Musician")).Expression("age", "[age] + :age", arr(":age", int64(4)))
	assert.Same(t, int64(1), must(q.Execute(ctx)), "Updated 1 record.")
	assert.Same(t, "1", fetchField(t, "SELECT COUNT(*) FROM {test} WHERE [job] = :job", arr(":job", "Musician")), "Updated fields successfully.")
	row, _, err := query(t, "SELECT * FROM {test} WHERE [name] = :name", arr(":name", "Ringo")).Fetch(nil)
	person := must(row, err).(*phparray.Array)
	assert.True(t, phparray.LooseEqual("Ringo", person.Value("name")), "Name set correctly.")
	assert.True(t, phparray.LooseEqual(phparray.ToInt(beforeAge)+4, person.Value("age")), "Age set correctly.")
	assert.True(t, phparray.LooseEqual("Musician", person.Value("job")), "Job set correctly.")
}

// UpdateComplexTest_testUpdateOnlyExpression ports:
//
//	public function testUpdateOnlyExpression(): void {
//	  $before_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Ringo'])->fetchField();
//	  $num_updated = $this->connection->update('test')
//	    ->condition('name', 'Ringo')
//	    ->expression('age', '[age] + :age', [':age' => 4])
//	    ->execute();
//	  $this->assertSame(1, $num_updated, 'Updated 1 record.');
//
//	  $after_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Ringo'])->fetchField();
//	  $this->assertEquals($before_age + 4, $after_age, 'Age updated correctly');
//	}
func UpdateComplexTest_testUpdateOnlyExpression(t *testing.T) {
	beforeAge := fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Ringo"))
	q := connection.Update("test", nil)
	must(q.AddCondition("name", "Ringo", ""))
	q.Expression("age", "[age] + :age", arr(":age", int64(4)))
	assert.Same(t, int64(1), must(q.Execute(ctx)), "Updated 1 record.")
	afterAge := fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Ringo"))
	assert.True(t, phparray.LooseEqual(phparray.ToInt(beforeAge)+4, afterAge), "Age updated correctly")
}

// UpdateComplexTest_testSubSelectUpdate ports:
//
//	public function testSubSelectUpdate(): void {
//	  $subselect = $this->connection->select('test_task', 't');
//	  $subselect->addExpression('MAX([priority]) + :increment', 'max_priority', [':increment' => 30]);
//	  // Clone this to make sure we are running a different query when
//	  // asserting.
//	  $select = clone $subselect;
//	  $query = $this->connection->update('test')
//	    ->expression('age', $subselect)
//	    ->condition('name', 'Ringo');
//	  // Save the number of rows that updated for assertion later.
//	  $num_updated = $query->execute();
//	  $after_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Ringo'])->fetchField();
//	  $expected_age = $select->execute()->fetchField();
//	  $this->assertEquals($expected_age, $after_age);
//	  // Expect 1 row to be updated.
//	  $this->assertEquals(1, $num_updated);
//	}
func UpdateComplexTest_testSubSelectUpdate(t *testing.T) {
	subselect := connection.Select("test_task", "t", nil)
	subselect.AddExpression("MAX([priority]) + :increment", "max_priority", arr(":increment", int64(30)))
	sel := subselect.Clone()
	q := connection.Update("test", nil).Expression("age", subselect, nil)
	must(q.AddCondition("name", "Ringo", ""))
	numUpdated := must(q.Execute(ctx))
	afterAge := fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Ringo"))
	expected, _, err := must(sel.Execute(ctx)).FetchField(0)
	must(0, err)
	assert.True(t, phparray.LooseEqual(expected, afterAge), expected, " == ", afterAge)
	assert.True(t, phparray.LooseEqual(int64(1), numUpdated))
}
