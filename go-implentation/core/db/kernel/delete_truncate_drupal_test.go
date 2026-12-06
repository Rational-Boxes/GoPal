// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/DeleteTruncateTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// DeleteTruncateTest_testSubselectDelete ports:
//
//	public function testSubselectDelete(): void {
//	  $num_records_before = $this->connection->query('SELECT COUNT(*) FROM {test_task}')->fetchField();
//	  $pid_to_delete = $this->connection->query("SELECT * FROM {test_task} WHERE [task] = 'sleep' ORDER BY [tid]")->fetchField();
//
//	  $subquery = $this->connection->select('test', 't')
//	    ->fields('t', ['id'])
//	    ->condition('t.id', [$pid_to_delete], 'IN');
//	  $delete = $this->connection->delete('test_task')
//	    ->condition('task', 'sleep')
//	    ->condition('pid', $subquery, 'IN');
//
//	  $num_deleted = $delete->execute();
//	  $this->assertEquals(1, $num_deleted, 'Deleted 1 record.');
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {test_task}')->fetchField();
//	  $this->assertEquals($num_records_before, $num_records_after + $num_deleted, 'Deletion adds up.');
//	}
func DeleteTruncateTest_testSubselectDelete(t *testing.T) {
	before := fetchField(t, "SELECT COUNT(*) FROM {test_task}", nil)
	pidToDelete := fetchField(t, "SELECT * FROM {test_task} WHERE [task] = 'sleep' ORDER BY [tid]", nil)
	subquery := connection.Select("test", "t", nil).AddFields("t", "id")
	must(subquery.Condition("t.id", list(pidToDelete), "IN"))
	del := connection.Delete("test_task", nil)
	must(del.AddCondition("task", "sleep", ""))
	must(del.AddCondition("pid", subquery, "IN"))
	numDeleted := must(del.Execute(ctx))
	assert.True(t, phparray.LooseEqual(int64(1), numDeleted), "Deleted 1 record.")
	after := fetchField(t, "SELECT COUNT(*) FROM {test_task}", nil)
	assert.True(t, phparray.LooseEqual(before, phparray.ToInt(after)+numDeleted), "Deletion adds up.")
}

// DeleteTruncateTest_testSimpleDelete ports:
//
//	public function testSimpleDelete(): void {
//	  $num_records_before = $this->connection->query('SELECT COUNT(*) FROM {test}')->fetchField();
//
//	  $num_deleted = $this->connection->delete('test')
//	    ->condition('id', 1)
//	    ->execute();
//	  $this->assertSame(1, $num_deleted, 'Deleted 1 record.');
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {test}')->fetchField();
//	  $this->assertEquals($num_records_before, $num_records_after + $num_deleted, 'Deletion adds up.');
//	}
func DeleteTruncateTest_testSimpleDelete(t *testing.T) {
	before := fetchField(t, "SELECT COUNT(*) FROM {test}", nil)
	del := connection.Delete("test", nil)
	must(del.AddCondition("id", int64(1), ""))
	numDeleted := must(del.Execute(ctx))
	assert.Same(t, int64(1), numDeleted, "Deleted 1 record.")
	after := fetchField(t, "SELECT COUNT(*) FROM {test}", nil)
	assert.True(t, phparray.LooseEqual(before, phparray.ToInt(after)+numDeleted), "Deletion adds up.")
}

// DeleteTruncateTest_testTruncate ports:
//
//	public function testTruncate(): void {
//	  $num_records_before = $this->connection->query("SELECT COUNT(*) FROM {test}")->fetchField();
//	  $this->assertNotEmpty($num_records_before);
//
//	  $this->connection->truncate('test')->execute();
//
//	  $num_records_after = $this->connection->query("SELECT COUNT(*) FROM {test}")->fetchField();
//	  $this->assertEquals(0, $num_records_after, 'Truncate really deletes everything.');
//	}
func DeleteTruncateTest_testTruncate(t *testing.T) {
	before := fetchField(t, "SELECT COUNT(*) FROM {test}", nil)
	assert.True(t, phparray.ToBool(before), "assertNotEmpty")
	must(connection.Truncate("test", nil).Execute(ctx))
	after := fetchField(t, "SELECT COUNT(*) FROM {test}", nil)
	assert.True(t, phparray.LooseEqual(int64(0), after), "Truncate really deletes everything.")
}

// DeleteTruncateTest_testTruncateInTransaction ports:
//
//	public function testTruncateInTransaction(): void {
//	  $num_records_before = $this->connection->select('test')->countQuery()->execute()->fetchField();
//	  $this->assertGreaterThan(0, $num_records_before, 'The table is not empty.');
//
//	  $transaction = $this->connection->startTransaction('test_truncate_in_transaction');
//	  $this->connection->insert('test')
//	    ->fields([
//	      'name' => 'Freddie',
//	      'age' => 45,
//	      'job' => 'Great singer',
//	    ])
//	    ->execute();
//	  $num_records_after_insert = $this->connection->select('test')->countQuery()->execute()->fetchField();
//	  $this->assertEquals($num_records_before + 1, $num_records_after_insert);
//
//	  $this->connection->truncate('test')->execute();
//
//	  // Checks that there are no records left in the table, and transaction is
//	  // still active.
//	  $this->assertTrue($this->connection->inTransaction());
//	  $num_records_after = $this->connection->select('test')->countQuery()->execute()->fetchField();
//	  $this->assertEquals(0, $num_records_after);
//
//	  // Commit the transaction, and check that there are still no records in the
//	  // table.
//	  $transaction->commitOrRelease();
//	  $this->assertFalse($this->connection->inTransaction());
//	  $num_records_after = $this->connection->select('test')->countQuery()->execute()->fetchField();
//	  $this->assertEquals(0, $num_records_after);
//	}
func DeleteTruncateTest_testTruncateInTransaction(t *testing.T) {
	before := countRows(t, "test")
	assert.True(t, phparray.ToInt(before) > 0, "The table is not empty.")
	_, transaction, err := connection.StartTransaction(ctx, "test_truncate_in_transaction")
	must(0, err)
	defer transaction.Close() //nolint:errcheck // the handle going out of scope
	must(connection.Insert("test", nil).Fields(arr("name", "Freddie", "age", int64(45), "job", "Great singer"), nil).Execute(ctx))
	assert.True(t, phparray.LooseEqual(phparray.ToInt(before)+1, countRows(t, "test")))
	must(connection.Truncate("test", nil).Execute(ctx))
	assert.True(t, connection.InTransaction(ctx))
	assert.True(t, phparray.LooseEqual(int64(0), countRows(t, "test")))
	must(0, transaction.CommitOrRelease())
	assert.False(t, connection.InTransaction(ctx))
	assert.True(t, phparray.LooseEqual(int64(0), countRows(t, "test")))
}

// DeleteTruncateTest_testTruncateTransactionRollback ports:
//
//	public function testTruncateTransactionRollback(): void {
//	  $num_records_before = $this->connection->select('test')->countQuery()->execute()->fetchField();
//	  $this->assertGreaterThan(0, $num_records_before, 'The table is not empty.');
//
//	  $transaction = $this->connection->startTransaction('test_truncate_in_transaction');
//	  $this->connection->insert('test')
//	    ->fields([
//	      'name' => 'Freddie',
//	      'age' => 45,
//	      'job' => 'Great singer',
//	    ])
//	    ->execute();
//	  $num_records_after_insert = $this->connection->select('test')->countQuery()->execute()->fetchField();
//	  $this->assertEquals($num_records_before + 1, $num_records_after_insert);
//
//	  $this->connection->truncate('test')->execute();
//
//	  // Checks that there are no records left in the table, and transaction is
//	  // still active.
//	  $this->assertTrue($this->connection->inTransaction());
//	  $num_records_after = $this->connection->select('test')->countQuery()->execute()->fetchField();
//	  $this->assertEquals(0, $num_records_after);
//
//	  // Roll back the transaction, and check that we are back to status before
//	  // insert and truncate.
//	  $transaction->rollBack();
//	  $this->assertFalse($this->connection->inTransaction());
//	  $num_records_after = $this->connection->select('test')->countQuery()->execute()->fetchField();
//	  $this->assertEquals($num_records_before, $num_records_after);
//	}
func DeleteTruncateTest_testTruncateTransactionRollback(t *testing.T) {
	before := countRows(t, "test")
	assert.True(t, phparray.ToInt(before) > 0, "The table is not empty.")
	_, transaction, err := connection.StartTransaction(ctx, "test_truncate_in_transaction")
	must(0, err)
	defer transaction.Close() //nolint:errcheck // the handle going out of scope
	must(connection.Insert("test", nil).Fields(arr("name", "Freddie", "age", int64(45), "job", "Great singer"), nil).Execute(ctx))
	assert.True(t, phparray.LooseEqual(phparray.ToInt(before)+1, countRows(t, "test")))
	must(connection.Truncate("test", nil).Execute(ctx))
	assert.True(t, connection.InTransaction(ctx))
	assert.True(t, phparray.LooseEqual(int64(0), countRows(t, "test")))
	must(0, transaction.Rollback())
	assert.False(t, connection.InTransaction(ctx))
	assert.True(t, phparray.LooseEqual(before, countRows(t, "test")))
}

// DeleteTruncateTest_testSpecialColumnDelete ports:
//
//	public function testSpecialColumnDelete(): void {
//	  $num_records_before = $this->connection->query('SELECT COUNT(*) FROM {select}')->fetchField();
//
//	  $num_deleted = $this->connection->delete('select')
//	    ->condition('update', 'Update value 1')
//	    ->execute();
//	  $this->assertEquals(1, $num_deleted, 'Deleted 1 special column record.');
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {select}')->fetchField();
//	  $this->assertEquals($num_records_before, $num_records_after + $num_deleted, 'Deletion adds up.');
//	}
func DeleteTruncateTest_testSpecialColumnDelete(t *testing.T) {
	before := fetchField(t, "SELECT COUNT(*) FROM {select}", nil)
	del := connection.Delete("select", nil)
	must(del.AddCondition("update", "Update value 1", ""))
	numDeleted := must(del.Execute(ctx))
	assert.True(t, phparray.LooseEqual(int64(1), numDeleted), "Deleted 1 special column record.")
	after := fetchField(t, "SELECT COUNT(*) FROM {select}", nil)
	assert.True(t, phparray.LooseEqual(before, phparray.ToInt(after)+numDeleted), "Deletion adds up.")
}

// DeleteTruncateTest_testDeleteFromNonExistingTable ports:
//
//	public function testDeleteFromNonExistingTable(): void {
//	  $this->expectException(DatabaseExceptionWrapper::class);
//	  $this->connection->delete('a-table-that-does-not-exist')->execute();
//	}
func DeleteTruncateTest_testDeleteFromNonExistingTable(t *testing.T) {
	_, err := connection.Delete("a-table-that-does-not-exist", nil).Execute(ctx)
	assert.ErrorIs(t, err, db.ErrDatabase)
}

// DeleteTruncateTest_testTruncateNonExistingTable ports:
//
//	public function testTruncateNonExistingTable(): void {
//	  $this->expectException(DatabaseExceptionWrapper::class);
//	  $this->connection->truncate('a-table-that-does-not-exist')->execute();
//	}
func DeleteTruncateTest_testTruncateNonExistingTable(t *testing.T) {
	_, err := connection.Truncate("a-table-that-does-not-exist", nil).Execute(ctx)
	assert.ErrorIs(t, err, db.ErrDatabase)
}
