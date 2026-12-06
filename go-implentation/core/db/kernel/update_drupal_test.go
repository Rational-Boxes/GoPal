// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/UpdateTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UpdateTest_testSimpleUpdate ports:
//
//	public function testSimpleUpdate(): void {
//	  $num_updated = $this->connection->update('test')
//	    ->fields(['name' => 'Tiffany'])
//	    ->condition('id', 1)
//	    ->execute();
//	  $this->assertSame(1, $num_updated, 'Updated 1 record.');
//
//	  $saved_name = $this->connection->query('SELECT [name] FROM {test} WHERE [id] = :id', [':id' => 1])->fetchField();
//	  $this->assertSame('Tiffany', $saved_name, 'Updated name successfully.');
//	}
func UpdateTest_testSimpleUpdate(t *testing.T) {
	q := connection.Update("test", nil).Fields(arr("name", "Tiffany"))
	must(q.AddCondition("id", int64(1), ""))
	assert.Same(t, int64(1), must(q.Execute(ctx)), "Updated 1 record.")
	assert.Same(t, "Tiffany", fetchField(t, "SELECT [name] FROM {test} WHERE [id] = :id", arr(":id", int64(1))), "Updated name successfully.")
}

// UpdateTest_testSimpleNullUpdate ports:
//
//	public function testSimpleNullUpdate(): void {
//	  $this->ensureSampleDataNull();
//	  $num_updated = $this->connection->update('test_null')
//	    ->fields(['age' => NULL])
//	    ->condition('name', 'Kermit')
//	    ->execute();
//	  $this->assertSame(1, $num_updated, 'Updated 1 record.');
//
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test_null} WHERE [name] = :name', [':name' => 'Kermit'])->fetchField();
//	  $this->assertNull($saved_age, 'Updated name successfully.');
//	}
func UpdateTest_testSimpleNullUpdate(t *testing.T) {
	ensureSampleDataNull(t)
	q := connection.Update("test_null", nil).Fields(arr("age", nil))
	must(q.AddCondition("name", "Kermit", ""))
	assert.Same(t, int64(1), must(q.Execute(ctx)), "Updated 1 record.")
	assert.Nil(t, fetchField(t, "SELECT [age] FROM {test_null} WHERE [name] = :name", arr(":name", "Kermit")), "Updated name successfully.")
}

// UpdateTest_testMultiUpdate ports:
//
//	public function testMultiUpdate(): void {
//	  $num_updated = $this->connection->update('test')
//	    ->fields(['job' => 'Musician'])
//	    ->condition('job', 'Singer')
//	    ->execute();
//	  $this->assertSame(2, $num_updated, 'Updated 2 records.');
//
//	  $num_matches = $this->connection->query('SELECT COUNT(*) FROM {test} WHERE [job] = :job', [':job' => 'Musician'])->fetchField();
//	  $this->assertSame('2', $num_matches, 'Updated fields successfully.');
//	}
func UpdateTest_testMultiUpdate(t *testing.T) {
	q := connection.Update("test", nil).Fields(arr("job", "Musician"))
	must(q.AddCondition("job", "Singer", ""))
	assert.Same(t, int64(2), must(q.Execute(ctx)), "Updated 2 records.")
	assert.Same(t, "2", fetchField(t, "SELECT COUNT(*) FROM {test} WHERE [job] = :job", arr(":job", "Musician")), "Updated fields successfully.")
}

// UpdateTest_testMultiGTUpdate ports:
//
//	public function testMultiGTUpdate(): void {
//	  $num_updated = $this->connection->update('test')
//	    ->fields(['job' => 'Musician'])
//	    ->condition('age', 26, '>')
//	    ->execute();
//	  $this->assertSame(2, $num_updated, 'Updated 2 records.');
//
//	  $num_matches = $this->connection->query('SELECT COUNT(*) FROM {test} WHERE [job] = :job', [':job' => 'Musician'])->fetchField();
//	  $this->assertSame('2', $num_matches, 'Updated fields successfully.');
//	}
func UpdateTest_testMultiGTUpdate(t *testing.T) {
	q := connection.Update("test", nil).Fields(arr("job", "Musician"))
	must(q.AddCondition("age", int64(26), ">"))
	assert.Same(t, int64(2), must(q.Execute(ctx)), "Updated 2 records.")
	assert.Same(t, "2", fetchField(t, "SELECT COUNT(*) FROM {test} WHERE [job] = :job", arr(":job", "Musician")), "Updated fields successfully.")
}

// UpdateTest_testWhereUpdate ports:
//
//	public function testWhereUpdate(): void {
//	  $num_updated = $this->connection->update('test')
//	    ->fields(['job' => 'Musician'])
//	    ->where('[age] > :age', [':age' => 26])
//	    ->execute();
//	  $this->assertSame(2, $num_updated, 'Updated 2 records.');
//
//	  $num_matches = $this->connection->query('SELECT COUNT(*) FROM {test} WHERE [job] = :job', [':job' => 'Musician'])->fetchField();
//	  $this->assertSame('2', $num_matches, 'Updated fields successfully.');
//	}
func UpdateTest_testWhereUpdate(t *testing.T) {
	q := connection.Update("test", nil).Fields(arr("job", "Musician")).Where("[age] > :age", arr(":age", int64(26)))
	assert.Same(t, int64(2), must(q.Execute(ctx)), "Updated 2 records.")
	assert.Same(t, "2", fetchField(t, "SELECT COUNT(*) FROM {test} WHERE [job] = :job", arr(":job", "Musician")), "Updated fields successfully.")
}

// UpdateTest_testWhereAndConditionUpdate ports:
//
//	public function testWhereAndConditionUpdate(): void {
//	  $update = $this->connection->update('test')
//	    ->fields(['job' => 'Musician'])
//	    ->where('[age] > :age', [':age' => 26])
//	    ->condition('name', 'Ringo');
//	  $num_updated = $update->execute();
//	  $this->assertSame(1, $num_updated, 'Updated 1 record.');
//
//	  $num_matches = $this->connection->query('SELECT COUNT(*) FROM {test} WHERE [job] = :job', [':job' => 'Musician'])->fetchField();
//	  $this->assertSame('1', $num_matches, 'Updated fields successfully.');
//	}
func UpdateTest_testWhereAndConditionUpdate(t *testing.T) {
	update := connection.Update("test", nil).Fields(arr("job", "Musician")).Where("[age] > :age", arr(":age", int64(26)))
	must(update.AddCondition("name", "Ringo", ""))
	assert.Same(t, int64(1), must(update.Execute(ctx)), "Updated 1 record.")
	assert.Same(t, "1", fetchField(t, "SELECT COUNT(*) FROM {test} WHERE [job] = :job", arr(":job", "Musician")), "Updated fields successfully.")
}

// UpdateTest_testExpressionUpdate ports:
//
//	public function testExpressionUpdate(): void {
//	  // Ensure that expressions are handled properly. This should set every
//	  // record's age to a square of itself.
//	  $num_rows = $this->connection->update('test')
//	    ->expression('age', '[age] * [age]')
//	    ->execute();
//	  $this->assertSame(4, $num_rows, 'Updated 4 records.');
//
//	  $saved_name = $this->connection->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => pow(26, 2)])->fetchField();
//	  $this->assertSame('Paul', $saved_name, 'Successfully updated values using an algebraic expression.');
//	}
func UpdateTest_testExpressionUpdate(t *testing.T) {
	numRows := must(connection.Update("test", nil).Expression("age", "[age] * [age]", nil).Execute(ctx))
	assert.Same(t, int64(4), numRows, "Updated 4 records.")
	assert.Same(t, "Paul", fetchField(t, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(26*26))), "Successfully updated values using an algebraic expression.")
}

// UpdateTest_testUpdateAffectedRows ports:
//
//	public function testUpdateAffectedRows(): void {
//	  // At 5am in the morning, all band members but those with a priority 1 task
//	  // are sleeping. So we set their tasks to 'sleep'. 5 records match the
//	  // condition and therefore are affected by the query, even though two of
//	  // them actually don't have to be changed because their value was already
//	  // 'sleep'. Still, execute() should return 5 affected rows, not only 3,
//	  // because that's cross-db expected behavior.
//	  $num_rows = $this->connection->update('test_task')
//	    ->condition('priority', 1, '<>')
//	    ->fields(['task' => 'sleep'])
//	    ->execute();
//	  $this->assertSame(5, $num_rows, 'Correctly returned 5 affected rows.');
//	}
func UpdateTest_testUpdateAffectedRows(t *testing.T) {
	q := connection.Update("test_task", nil)
	must(q.AddCondition("priority", int64(1), "<>"))
	q.Fields(arr("task", "sleep"))
	assert.Same(t, int64(5), must(q.Execute(ctx)), "Correctly returned 5 affected rows.")
}

// UpdateTest_testSpecialColumnUpdate ports:
//
//	public function testSpecialColumnUpdate(): void {
//	  $num_updated = $this->connection->update('select')
//	    ->fields([
//	      'update' => 'New update value',
//	    ])
//	    ->condition('id', 1)
//	    ->execute();
//	  $this->assertSame(1, $num_updated, 'Updated 1 special column record.');
//
//	  $saved_value = $this->connection->query('SELECT [update] FROM {select} WHERE [id] = :id', [':id' => 1])->fetchField();
//	  $this->assertEquals('New update value', $saved_value);
//	}
func UpdateTest_testSpecialColumnUpdate(t *testing.T) {
	q := connection.Update("select", nil).Fields(arr("update", "New update value"))
	must(q.AddCondition("id", int64(1), ""))
	assert.Same(t, int64(1), must(q.Execute(ctx)), "Updated 1 special column record.")
	assert.Equal[any](t, "New update value", fetchField(t, "SELECT [update] FROM {select} WHERE [id] = :id", arr(":id", int64(1))))
}

// UpdateTest_testUpdateNonExistingTable ports:
//
//	public function testUpdateNonExistingTable(): void {
//	  $this->expectException(DatabaseExceptionWrapper::class);
//	  $this->connection->update('a-table-that-does-not-exist')
//	    ->fields([
//	      'update' => 'New update value',
//	    ])
//	    ->condition('id', 1)
//	    ->execute();
//	}
func UpdateTest_testUpdateNonExistingTable(t *testing.T) {
	q := connection.Update("a-table-that-does-not-exist", nil).Fields(arr("update", "New update value"))
	must(q.AddCondition("id", int64(1), ""))
	_, err := q.Execute(ctx)
	assert.ErrorIs(t, err, db.ErrDatabase)
}

// UpdateTest_testUpdateValueInSerial ports:
//
//	public function testUpdateValueInSerial(): void {
//	  $this->expectException(IntegrityConstraintViolationException::class);
//	  $this->connection->update('test')
//	    ->fields(['id' => 2])
//	    ->condition('id', 1)
//	    ->execute();
//	}
func UpdateTest_testUpdateValueInSerial(t *testing.T) {
	q := connection.Update("test", nil).Fields(arr("id", int64(2)))
	must(q.AddCondition("id", int64(1), ""))
	_, err := q.Execute(ctx)
	assert.ErrorIs(t, err, db.ErrIntegrityConstraintViolation)
}

// UpdateTest_testToString ports:
//
//	public function testToString(): void {
//	  // Prepare query for testing.
//	  $query = $this->connection->update('test')
//	    ->fields(['a' => 27, 'b' => 42])
//	    ->condition('c', [1, 2], 'IN');
//
//	  // Confirm placeholders are present.
//	  $query_string = (string) $query;
//	  $this->assertStringContainsString(':db_update_placeholder_0', $query_string);
//	  $this->assertStringContainsString(':db_update_placeholder_1', $query_string);
//	  $this->assertStringContainsString(':db_condition_placeholder_0', $query_string);
//	  $this->assertStringContainsString(':db_condition_placeholder_1', $query_string);
//
//	  // Test arguments.
//	  $expected = [
//	    ':db_update_placeholder_0' => 27,
//	    ':db_update_placeholder_1' => 42,
//	    ':db_condition_placeholder_0' => 1,
//	    ':db_condition_placeholder_1' => 2,
//	  ];
//	  $this->assertEquals($expected, $query->arguments());
//	}
func UpdateTest_testToString(t *testing.T) {
	q := connection.Update("test", nil).Fields(arr("a", int64(27), "b", int64(42)))
	must(q.AddCondition("c", list(int64(1), int64(2)), "IN"))
	queryString := must(q.SQL())
	assert.Contains(t, ":db_update_placeholder_0", queryString)
	assert.Contains(t, ":db_update_placeholder_1", queryString)
	assert.Contains(t, ":db_condition_placeholder_0", queryString)
	assert.Contains(t, ":db_condition_placeholder_1", queryString)
	expected := arr(
		":db_update_placeholder_0", int64(27),
		":db_update_placeholder_1", int64(42),
		":db_condition_placeholder_0", int64(1),
		":db_condition_placeholder_1", int64(2),
	)
	assert.Equal(t, expected, must(q.Arguments()))
}
