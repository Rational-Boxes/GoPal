// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/TransactionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// TransactionTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // Set the transaction manager to trigger warnings when appropriate.
//	  $this->connection->transactionManager()->triggerWarningWhenUnpilingOnVoidTransaction = TRUE;
//	}
func TransactionTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testRollbackRoot ports:
//
//	public function testRollbackRoot(): void {
//	  $transaction = $this->createRootTransaction();
//
//	  // Rollback. Since we are at the root, the transaction is closed.
//	  // Corresponds to 'ROLLBACK' on the database.
//	  $transaction->rollBack();
//	  $this->assertRowAbsent('David');
//	  $this->assertFalse($this->connection->inTransaction());
//	  $this->assertSame(0, $this->connection->transactionManager()->stackDepth());
//	}
func TransactionTest_testRollbackRoot(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testRollbackRootAfterSavepointRollback ports:
//
//	public function testRollbackRootAfterSavepointRollback(): void {
//	  $transaction = $this->createRootTransaction();
//	  $savepoint = $this->createFirstSavepointTransaction();
//
//	  // Rollback savepoint. It should get released too. Corresponds to 'ROLLBACK
//	  // TO savepoint_1' plus 'RELEASE savepoint_1' on the database.
//	  $savepoint->rollBack();
//	  $this->assertRowPresent('David');
//	  $this->assertRowAbsent('Roger');
//	  $this->assertTrue($this->connection->inTransaction());
//	  $this->assertSame(1, $this->connection->transactionManager()->stackDepth());
//
//	  // Try to rollback root. No savepoint is active, this should succeed.
//	  $transaction->rollBack();
//	  $this->assertRowAbsent('David');
//	  $this->assertRowAbsent('Roger');
//	  $this->assertFalse($this->connection->inTransaction());
//	  $this->assertSame(0, $this->connection->transactionManager()->stackDepth());
//	}
func TransactionTest_testRollbackRootAfterSavepointRollback(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testRollbackRootWithActiveSavepoint ports:
//
//	public function testRollbackRootWithActiveSavepoint(): void {
//	  $transaction = $this->createRootTransaction();
//	  // phpcs:ignore DrupalPractice.CodeAnalysis.VariableAnalysis
//	  $savepoint = $this->createFirstSavepointTransaction();
//
//	  // Try to rollback root. Since a savepoint is active, this should fail.
//	  $this->expectException(TransactionOutOfOrderException::class);
//	  $this->expectExceptionMessageMatches("/^Error attempting rollback of .*\\\\drupal_transaction\\. Active stack: .*\\\\drupal_transaction > .*\\\\savepoint_1/");
//	  $transaction->rollBack();
//	}
func TransactionTest_testRollbackRootWithActiveSavepoint(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testRollbackSavepoint ports:
//
//	public function testRollbackSavepoint(): void {
//	  $transaction = $this->createRootTransaction();
//	  $savepoint = $this->createFirstSavepointTransaction();
//
//	  // Rollback savepoint. It should get released too. Corresponds to 'ROLLBACK
//	  // TO savepoint_1' plus 'RELEASE savepoint_1' on the database.
//	  $savepoint->rollBack();
//	  $this->assertRowPresent('David');
//	  $this->assertRowAbsent('Roger');
//	  $this->assertTrue($this->connection->inTransaction());
//	  $this->assertSame(1, $this->connection->transactionManager()->stackDepth());
//
//	  // Insert a row.
//	  $this->insertRow('Syd');
//
//	  // Commit root.
//	  $transaction->commitOrRelease();
//	  $this->assertRowPresent('David');
//	  $this->assertRowAbsent('Roger');
//	  $this->assertRowPresent('Syd');
//	  $this->assertFalse($this->connection->inTransaction());
//	  $this->assertSame(0, $this->connection->transactionManager()->stackDepth());
//	}
func TransactionTest_testRollbackSavepoint(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testCommitAfterRollbackSameSavepoint ports:
//
//	public function testCommitAfterRollbackSameSavepoint(): void {
//	  $transaction = $this->createRootTransaction();
//	  $savepoint = $this->createFirstSavepointTransaction();
//
//	  // Rollback savepoint. It should get released too. Corresponds to 'ROLLBACK
//	  // TO savepoint_1' plus 'RELEASE savepoint_1' on the database.
//	  $savepoint->rollBack();
//	  $this->assertRowPresent('David');
//	  $this->assertRowAbsent('Roger');
//	  $this->assertTrue($this->connection->inTransaction());
//	  $this->assertSame(1, $this->connection->transactionManager()->stackDepth());
//
//	  // Insert a row.
//	  $this->insertRow('Syd');
//
//	  // Try releasing savepoint. Should fail since it was released already.
//	  try {
//	    $savepoint->commitOrRelease();
//	    $this->fail('Expected TransactionOutOfOrderException was not thrown');
//	  }
//	  catch (\Exception $e) {
//	    $this->assertInstanceOf(TransactionOutOfOrderException::class, $e);
//	    $this->assertMatchesRegularExpression("/^Error attempting commit of .*\\\\savepoint_1\\. Active stack: .*\\\\drupal_transaction/", $e->getMessage());
//	  }
//	  $this->assertRowPresent('David');
//	  $this->assertRowAbsent('Roger');
//	  $this->assertRowPresent('Syd');
//	  $this->assertTrue($this->connection->inTransaction());
//	  $this->assertSame(1, $this->connection->transactionManager()->stackDepth());
//
//	  // Commit root.
//	  $transaction->commitOrRelease();
//	  $this->assertRowPresent('David');
//	  $this->assertRowAbsent('Roger');
//	  $this->assertRowPresent('Syd');
//	  $this->assertFalse($this->connection->inTransaction());
//	  $this->assertSame(0, $this->connection->transactionManager()->stackDepth());
//	}
func TransactionTest_testCommitAfterRollbackSameSavepoint(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testRollbackAfterCommitSameSavepoint ports:
//
//	public function testRollbackAfterCommitSameSavepoint(): void {
//	  $transaction = $this->createRootTransaction();
//	  $savepoint = $this->createFirstSavepointTransaction();
//
//	  // Release savepoint. Corresponds to 'RELEASE savepoint_1' on the database.
//	  $savepoint->commitOrRelease();
//	  $this->assertRowPresent('David');
//	  $this->assertRowPresent('Roger');
//	  $this->assertTrue($this->connection->inTransaction());
//	  $this->assertSame(1, $this->connection->transactionManager()->stackDepth());
//
//	  // Insert a row.
//	  $this->insertRow('Syd');
//
//	  // Try rolling back savepoint. Should fail since it was released already.
//	  try {
//	    $savepoint->rollback();
//	    $this->fail('Expected TransactionOutOfOrderException was not thrown');
//	  }
//	  catch (\Exception $e) {
//	    $this->assertInstanceOf(TransactionOutOfOrderException::class, $e);
//	    $this->assertMatchesRegularExpression("/^Error attempting rollback of .*\\\\savepoint_1\\. Active stack: .*\\\\drupal_transaction/", $e->getMessage());
//	  }
//	  $this->assertRowPresent('David');
//	  $this->assertRowPresent('Roger');
//	  $this->assertRowPresent('Syd');
//	  $this->assertTrue($this->connection->inTransaction());
//	  $this->assertSame(1, $this->connection->transactionManager()->stackDepth());
//
//	  // Commit root.
//	  $transaction->commitOrRelease();
//	  $this->assertRowPresent('David');
//	  $this->assertRowPresent('Roger');
//	  $this->assertRowPresent('Syd');
//	  $this->assertFalse($this->connection->inTransaction());
//	  $this->assertSame(0, $this->connection->transactionManager()->stackDepth());
//	}
func TransactionTest_testRollbackAfterCommitSameSavepoint(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testRollbackTwiceSameSavepoint ports:
//
//	public function testRollbackTwiceSameSavepoint(): void {
//	  // phpcs:ignore DrupalPractice.CodeAnalysis.VariableAnalysis
//	  $transaction = $this->createRootTransaction();
//	  $savepoint = $this->createFirstSavepointTransaction();
//
//	  // Rollback savepoint. It should get released too. Corresponds to 'ROLLBACK
//	  // TO savepoint_1' plus 'RELEASE savepoint_1' on the database.
//	  $savepoint->rollBack();
//	  $this->assertRowPresent('David');
//	  $this->assertRowAbsent('Roger');
//	  $this->assertTrue($this->connection->inTransaction());
//	  $this->assertSame(1, $this->connection->transactionManager()->stackDepth());
//
//	  // Insert a row.
//	  $this->insertRow('Syd');
//
//	  // Rollback savepoint again. Should fail since it was released already.
//	  try {
//	    $savepoint->rollBack();
//	    $this->fail('Expected TransactionOutOfOrderException was not thrown');
//	  }
//	  catch (\Exception $e) {
//	    $this->assertInstanceOf(TransactionOutOfOrderException::class, $e);
//	    $this->assertMatchesRegularExpression("/^Error attempting rollback of .*\\\\savepoint_1\\. Active stack: .*\\\\drupal_transaction/", $e->getMessage());
//	  }
//	  $this->assertRowPresent('David');
//	  $this->assertRowAbsent('Roger');
//	  $this->assertRowPresent('Syd');
//	  $this->assertTrue($this->connection->inTransaction());
//	  $this->assertSame(1, $this->connection->transactionManager()->stackDepth());
//	}
func TransactionTest_testRollbackTwiceSameSavepoint(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testRollbackSavepointWithLaterSavepoint ports:
//
//	public function testRollbackSavepointWithLaterSavepoint(): void {
//	  // phpcs:ignore DrupalPractice.CodeAnalysis.VariableAnalysis
//	  $transaction = $this->createRootTransaction();
//	  $savepoint1 = $this->createFirstSavepointTransaction();
//
//	  // Starts another savepoint transaction. Corresponds to 'SAVEPOINT
//	  // savepoint_2' on the database.
//	  // phpcs:ignore DrupalPractice.CodeAnalysis.VariableAnalysis
//	  $savepoint2 = $this->connection->startTransaction();
//	  $this->assertTrue($this->connection->inTransaction());
//	  $this->assertSame(3, $this->connection->transactionManager()->stackDepth());
//
//	  // Insert a row.
//	  $this->insertRow('Syd');
//	  $this->assertRowPresent('David');
//	  $this->assertRowPresent('Roger');
//	  $this->assertRowPresent('Syd');
//
//	  // Try to rollback to savepoint 1. Out of order.
//	  $this->expectException(TransactionOutOfOrderException::class);
//	  $this->expectExceptionMessageMatches("/^Error attempting rollback of .*\\\\savepoint_1\\. Active stack: .*\\\\drupal_transaction > .*\\\\savepoint_1 > .*\\\\savepoint_2/");
//	  $savepoint1->rollBack();
//	}
func TransactionTest_testRollbackSavepointWithLaterSavepoint(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testCommitAfterDdl ports:
//
//	public function testCommitAfterDdl(): void {
//	  $transaction = $this->createRootTransaction();
//	  $savepoint = $this->createFirstSavepointTransaction();
//
//	  $this->executeDDLStatement();
//
//	  $this->assertRowPresent('David');
//	  $this->assertRowPresent('Roger');
//	  if ($this->connection->supportsTransactionalDDL()) {
//	    $this->assertTrue($this->connection->inTransaction());
//	    $this->assertSame(2, $this->connection->transactionManager()->stackDepth());
//	  }
//	  else {
//	    $this->assertFalse($this->connection->inTransaction());
//	  }
//
//	  $this->assertRowPresent('David');
//	  $this->assertRowPresent('Roger');
//	  if ($this->connection->supportsTransactionalDDL()) {
//	    $savepoint->commitOrRelease();
//	    $this->assertTrue($this->connection->inTransaction());
//	    $this->assertSame(1, $this->connection->transactionManager()->stackDepth());
//	  }
//	  else {
//	    set_error_handler(static function (int $errno, string $errstr): bool {
//	      throw new \ErrorException($errstr);
//	    });
//	    try {
//	      $savepoint->commitOrRelease();
//	    }
//	    catch (\ErrorException $e) {
//	      $this->assertSame('Transaction::commitOrRelease() was not processed because a prior execution of a DDL statement already committed the transaction.', $e->getMessage());
//	    }
//	    finally {
//	      restore_error_handler();
//	    }
//	    $this->assertFalse($this->connection->inTransaction());
//	  }
//
//	  if ($this->connection->supportsTransactionalDDL()) {
//	    $transaction->commitOrRelease();
//	  }
//	  else {
//	    set_error_handler(static function (int $errno, string $errstr): bool {
//	      throw new \ErrorException($errstr);
//	    });
//	    try {
//	      $transaction->commitOrRelease();
//	    }
//	    catch (\ErrorException $e) {
//	      $this->assertSame('Transaction::commitOrRelease() was not processed because a prior execution of a DDL statement already committed the transaction.', $e->getMessage());
//	    }
//	    finally {
//	      restore_error_handler();
//	    }
//	  }
//	  $this->assertRowPresent('David');
//	  $this->assertRowPresent('Roger');
//	  $this->assertFalse($this->connection->inTransaction());
//	}
func TransactionTest_testCommitAfterDdl(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testCommittedTransaction ports:
//
//	public function testCommittedTransaction(): void {
//	  // Create two nested transactions. The changes should be committed.
//	  $this->transactionOuterLayer('A');
//
//	  // Because we committed, both of the inserted rows should be present.
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'DavidA'])->fetchField();
//	  $this->assertSame('24', $saved_age, 'Can retrieve DavidA row after commit.');
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'DanielA'])->fetchField();
//	  $this->assertSame('19', $saved_age, 'Can retrieve DanielA row after commit.');
//	}
func TransactionTest_testCommittedTransaction(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testTransactionWithDdlStatement ports:
//
//	public function testTransactionWithDdlStatement(): void {
//	  // First, test that a commit works normally, even with DDL statements.
//	  $transaction = $this->createRootTransaction('', FALSE);
//	  $this->insertRow('row');
//	  $this->executeDDLStatement();
//	  if ($this->connection->supportsTransactionalDDL()) {
//	    $transaction->commitOrRelease();
//	  }
//	  else {
//	    set_error_handler(static function (int $errno, string $errstr): bool {
//	      throw new \ErrorException($errstr);
//	    });
//	    try {
//	      $transaction->commitOrRelease();
//	    }
//	    catch (\ErrorException $e) {
//	      $this->assertSame('Transaction::commitOrRelease() was not processed because a prior execution of a DDL statement already committed the transaction.', $e->getMessage());
//	    }
//	    finally {
//	      restore_error_handler();
//	    }
//	  }
//	  $this->assertRowPresent('row');
//	  unset($transaction);
//	  $this->cleanUp();
//
//	  // Even in different order.
//	  $transaction = $this->createRootTransaction('', FALSE);
//	  $this->executeDDLStatement();
//	  $this->insertRow('row');
//	  if ($this->connection->supportsTransactionalDDL()) {
//	    $transaction->commitOrRelease();
//	  }
//	  else {
//	    set_error_handler(static function (int $errno, string $errstr): bool {
//	      throw new \ErrorException($errstr);
//	    });
//	    try {
//	      $transaction->commitOrRelease();
//	    }
//	    catch (\ErrorException $e) {
//	      $this->assertSame('Transaction::commitOrRelease() was not processed because a prior execution of a DDL statement already committed the transaction.', $e->getMessage());
//	    }
//	    finally {
//	      restore_error_handler();
//	    }
//	  }
//	  $this->assertRowPresent('row');
//	  unset($transaction);
//	  $this->cleanUp();
//
//	  // Even with stacking.
//	  $transaction = $this->createRootTransaction('', FALSE);
//	  $transaction2 = $this->createFirstSavepointTransaction('', FALSE);
//	  $this->executeDDLStatement();
//	  if ($this->connection->supportsTransactionalDDL()) {
//	    $transaction2->commitOrRelease();
//	  }
//	  else {
//	    set_error_handler(static function (int $errno, string $errstr): bool {
//	      throw new \ErrorException($errstr);
//	    });
//	    try {
//	      $transaction2->commitOrRelease();
//	    }
//	    catch (\ErrorException $e) {
//	      $this->assertSame('Transaction::commitOrRelease() was not processed because a prior execution of a DDL statement already committed the transaction.', $e->getMessage());
//	    }
//	    finally {
//	      restore_error_handler();
//	    }
//	  }
//	  $transaction3 = $this->connection->startTransaction();
//	  $this->insertRow('row');
//	  $transaction3->commitOrRelease();
//
//	  // If this is running on a database supporting transactional DDL,
//	  // $transaction is still active. Otherwise, the initial root
//	  // transaction's commit is a no-op now since the DDL statement forced a
//	  // commit and then $transaction3 was fully committed too: we do not raise
//	  // any error in this case.
//	  $transaction->commitOrRelease();
//
//	  $this->assertRowPresent('row');
//	  unset($transaction, $transaction2, $transaction3);
//	  $this->cleanUp();
//
//	  // A transaction after a DDL statement should still work the same.
//	  $transaction = $this->createRootTransaction('', FALSE);
//	  $transaction2 = $this->createFirstSavepointTransaction('', FALSE);
//	  $this->executeDDLStatement();
//	  if ($this->connection->supportsTransactionalDDL()) {
//	    $transaction2->commitOrRelease();
//	  }
//	  else {
//	    set_error_handler(static function (int $errno, string $errstr): bool {
//	      throw new \ErrorException($errstr);
//	    });
//	    try {
//	      $transaction2->commitOrRelease();
//	    }
//	    catch (\ErrorException $e) {
//	      $this->assertSame('Transaction::commitOrRelease() was not processed because a prior execution of a DDL statement already committed the transaction.', $e->getMessage());
//	    }
//	    finally {
//	      restore_error_handler();
//	    }
//	  }
//	  $transaction3 = $this->connection->startTransaction();
//	  $this->insertRow('row');
//	  $transaction3->rollBack();
//	  if ($this->connection->supportsTransactionalDDL()) {
//	    $transaction->commitOrRelease();
//	  }
//	  else {
//	    try {
//	      $transaction->commitOrRelease();
//	      $this->fail('TransactionOutOfOrderException was expected, but did not throw.');
//	    }
//	    catch (TransactionOutOfOrderException) {
//	      // Just continue, this is out or order since $transaction3 started a
//	      // new root.
//	    }
//	  }
//	  $this->assertRowAbsent('row');
//	  unset($transaction, $transaction2, $transaction3);
//	  $this->cleanUp();
//
//	  // The behavior of a rollback depends on the type of database server.
//	  if ($this->connection->supportsTransactionalDDL()) {
//	    // For database servers that support transactional DDL, a rollback
//	    // of a transaction including DDL statements should be possible.
//	    $transaction = $this->createRootTransaction('', FALSE);
//	    $this->insertRow('row');
//	    $this->executeDDLStatement();
//	    $transaction->rollBack();
//	    $this->assertRowAbsent('row');
//
//	    // Including with stacking.
//	    $this->cleanUp();
//	    $transaction = $this->createRootTransaction('', FALSE);
//	    $transaction2 = $this->createFirstSavepointTransaction('', FALSE);
//	    $this->executeDDLStatement();
//	    $transaction2->commitOrRelease();
//	    $transaction3 = $this->connection->startTransaction();
//	    $this->insertRow('row');
//	    $transaction3->commitOrRelease();
//	    $this->assertRowPresent('row');
//	    $transaction->rollBack();
//	    $this->assertRowAbsent('row');
//	  }
//	}
func TransactionTest_testTransactionWithDdlStatement(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testRollbackAfterDdlStatementForNonTransactionalDdlDatabase ports:
//
//	public function testRollbackAfterDdlStatementForNonTransactionalDdlDatabase(): void {
//	  if ($this->connection->supportsTransactionalDDL()) {
//	    $this->markTestSkipped('This test only works for database that do not support transactional DDL.');
//	  }
//
//	  // For database servers that do not support transactional DDL,
//	  // the DDL statement should commit the transaction stack.
//	  $this->cleanUp();
//	  $transaction = $this->createRootTransaction('', FALSE);
//	  $reflectionMethod = new \ReflectionMethod(get_class($this->connection->transactionManager()), 'getConnectionTransactionState');
//	  $this->assertSame(1, $this->connection->transactionManager()->stackDepth());
//	  $this->assertEquals(ClientConnectionTransactionState::Active, $reflectionMethod->invoke($this->connection->transactionManager()));
//	  $this->insertRow('row');
//	  $this->executeDDLStatement();
//	  $this->assertSame(0, $this->connection->transactionManager()->stackDepth());
//	  $this->assertEquals(ClientConnectionTransactionState::Voided, $reflectionMethod->invoke($this->connection->transactionManager()));
//
//	  // Try to rollback the root transaction. Since the DDL already committed
//	  // it, it should fail.
//	  set_error_handler(static function (int $errno, string $errstr): bool {
//	    throw new \ErrorException($errstr);
//	  });
//	  try {
//	    $transaction->rollBack();
//	  }
//	  catch (\ErrorException $e) {
//	    $this->assertSame('Transaction::rollBack() failed because of a prior execution of a DDL statement.', $e->getMessage());
//	  }
//	  finally {
//	    restore_error_handler();
//	  }
//
//	  try {
//	    $transaction->commitOrRelease();
//	    $this->fail('TransactionOutOfOrderException was expected, but did not throw.');
//	  }
//	  catch (TransactionOutOfOrderException) {
//	    // Just continue, the attempted rollback made the overall state to
//	    // ClientConnectionTransactionState::RollbackFailed.
//	  }
//
//	  $manager = $this->connection->transactionManager();
//	  $this->assertSame(0, $manager->stackDepth());
//	  $reflectedTransactionState = new \ReflectionMethod($manager, 'getConnectionTransactionState');
//	  $this->assertSame(ClientConnectionTransactionState::RollbackFailed, $reflectedTransactionState->invoke($manager));
//	  $this->assertRowPresent('row');
//	}
func TransactionTest_testRollbackAfterDdlStatementForNonTransactionalDdlDatabase(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testTransactionStacking ports:
//
//	public function testTransactionStacking(): void {
//	  // Standard case: pop the inner transaction before the outer transaction.
//	  $transaction = $this->createRootTransaction('', FALSE);
//	  $this->insertRow('outer');
//	  $transaction2 = $this->createFirstSavepointTransaction('', FALSE);
//	  $this->insertRow('inner');
//	  // Pop the inner transaction.
//	  $transaction2->commitOrRelease();
//	  $this->assertTrue($this->connection->inTransaction(), 'Still in a transaction after popping the inner transaction');
//	  // Pop the outer transaction.
//	  $transaction->commitOrRelease();
//	  $this->assertFalse($this->connection->inTransaction(), 'Transaction closed after popping the outer transaction');
//	  $this->assertRowPresent('outer');
//	  $this->assertRowPresent('inner');
//
//	  // Rollback the inner transaction.
//	  $this->cleanUp();
//	  $transaction = $this->createRootTransaction('', FALSE);
//	  $this->insertRow('outer');
//	  $transaction2 = $this->createFirstSavepointTransaction('', FALSE);
//	  $this->insertRow('inner');
//	  // Now rollback the inner transaction.
//	  $transaction2->rollBack();
//	  $this->assertTrue($this->connection->inTransaction(), 'Still in a transaction after popping the outer transaction');
//	  // Pop the outer transaction, it should commit.
//	  $this->insertRow('outer-after-inner-rollback');
//	  $transaction->commitOrRelease();
//	  $this->assertFalse($this->connection->inTransaction(), 'Transaction closed after popping the inner transaction');
//	  $this->assertRowPresent('outer');
//	  $this->assertRowAbsent('inner');
//	  $this->assertRowPresent('outer-after-inner-rollback');
//	}
func TransactionTest_testTransactionStacking(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testQueryFailureInTransaction ports:
//
//	public function testQueryFailureInTransaction(): void {
//	  $transaction = $this->createRootTransaction('test_transaction', FALSE);
//	  $this->connection->schema()->dropTable('test');
//
//	  // Test a failed query using the query() method.
//	  try {
//	    $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'David'])->fetchField();
//	    $this->fail('Using the query method should have failed.');
//	  }
//	  catch (\Exception) {
//	    // Just continue testing.
//	  }
//
//	  // Test a failed select query.
//	  try {
//	    $this->connection->select('test')
//	      ->fields('test', ['name'])
//	      ->execute();
//
//	    $this->fail('Select query should have failed.');
//	  }
//	  catch (\Exception) {
//	    // Just continue testing.
//	  }
//
//	  // Test a failed insert query.
//	  try {
//	    $this->connection->insert('test')
//	      ->fields([
//	        'name' => 'David',
//	        'age' => '24',
//	      ])
//	      ->execute();
//
//	    $this->fail('Insert query should have failed.');
//	  }
//	  catch (\Exception) {
//	    // Just continue testing.
//	  }
//
//	  // Test a failed update query.
//	  try {
//	    $this->connection->update('test')
//	      ->fields(['name' => 'Tiffany'])
//	      ->condition('id', 1)
//	      ->execute();
//
//	    $this->fail('Update query should have failed.');
//	  }
//	  catch (\Exception) {
//	    // Just continue testing.
//	  }
//
//	  // Test a failed delete query.
//	  try {
//	    $this->connection->delete('test')
//	      ->condition('id', 1)
//	      ->execute();
//
//	    $this->fail('Delete query should have failed.');
//	  }
//	  catch (\Exception) {
//	    // Just continue testing.
//	  }
//
//	  // Test a failed merge query.
//	  try {
//	    $this->connection->merge('test')
//	      ->key('job', 'Presenter')
//	      ->fields([
//	        'age' => '31',
//	        'name' => 'Tiffany',
//	      ])
//	      ->execute();
//
//	    $this->fail('Merge query should have failed.');
//	  }
//	  catch (\Exception) {
//	    // Just continue testing.
//	  }
//
//	  // Test a failed upsert query.
//	  try {
//	    $this->connection->upsert('test')
//	      ->key('job')
//	      ->fields(['job', 'age', 'name'])
//	      ->values([
//	        'job' => 'Presenter',
//	        'age' => 31,
//	        'name' => 'Tiffany',
//	      ])
//	      ->execute();
//
//	    $this->fail('Upsert query should have failed.');
//	  }
//	  catch (\Exception) {
//	    // Just continue testing.
//	  }
//
//	  // Create the missing schema and insert a row.
//	  $this->installSchema('database_test', ['test']);
//	  $this->connection->insert('test')
//	    ->fields([
//	      'name' => 'David',
//	      'age' => '24',
//	    ])
//	    ->execute();
//
//	  // Commit the transaction.
//	  if ($this->connection->supportsTransactionalDDL()) {
//	    $transaction->commitOrRelease();
//	  }
//	  else {
//	    set_error_handler(static function (int $errno, string $errstr): bool {
//	      throw new \ErrorException($errstr);
//	    });
//	    try {
//	      $transaction->commitOrRelease();
//	    }
//	    catch (\ErrorException $e) {
//	      $this->assertSame('Transaction::commitOrRelease() was not processed because a prior execution of a DDL statement already committed the transaction.', $e->getMessage());
//	    }
//	    finally {
//	      restore_error_handler();
//	    }
//	  }
//
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'David'])->fetchField();
//	  $this->assertEquals('24', $saved_age);
//	}
func TransactionTest_testQueryFailureInTransaction(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testReleaseIntermediateSavepoint ports:
//
//	public function testReleaseIntermediateSavepoint(): void {
//	  $transaction = $this->createRootTransaction();
//	  $savepoint1 = $this->createFirstSavepointTransaction('', FALSE);
//
//	  // Starts a savepoint transaction. Corresponds to 'SAVEPOINT savepoint_2'
//	  // on the database.
//	  $savepoint2 = $this->connection->startTransaction();
//	  $this->assertSame(3, $this->connection->transactionManager()->stackDepth());
//	  // Starts a savepoint transaction. Corresponds to 'SAVEPOINT savepoint_3'
//	  // on the database.
//	  // phpcs:ignore DrupalPractice.CodeAnalysis.VariableAnalysis
//	  $savepoint3 = $this->connection->startTransaction();
//	  $this->assertSame(4, $this->connection->transactionManager()->stackDepth());
//	  // Starts a savepoint transaction. Corresponds to 'SAVEPOINT savepoint_4'
//	  // on the database.
//	  // phpcs:ignore DrupalPractice.CodeAnalysis.VariableAnalysis
//	  $savepoint4 = $this->connection->startTransaction();
//	  $this->assertSame(5, $this->connection->transactionManager()->stackDepth());
//
//	  $this->insertRow('row');
//
//	  // Release savepoint transaction. Corresponds to 'RELEASE SAVEPOINT
//	  // savepoint_2' on the database.
//	  $savepoint2->commitOrRelease();
//	  // Since we have committed an intermediate savepoint Transaction object,
//	  // the savepoints created later have been dropped by the database already.
//	  $this->assertSame(2, $this->connection->transactionManager()->stackDepth());
//	  $this->assertRowPresent('row');
//
//	  // Commit the remaining Transaction objects. The client transaction is
//	  // eventually committed.
//	  $savepoint1->commitOrRelease();
//	  $transaction->commitOrRelease();
//	  $this->assertFalse($this->connection->inTransaction());
//	  $this->assertRowPresent('row');
//	}
func TransactionTest_testReleaseIntermediateSavepoint(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testCommitWithActiveSavepoint ports:
//
//	public function testCommitWithActiveSavepoint(): void {
//	  $transaction = $this->createRootTransaction();
//	  // phpcs:ignore DrupalPractice.CodeAnalysis.VariableAnalysis
//	  $savepoint1 = $this->createFirstSavepointTransaction('', FALSE);
//
//	  // Starts a savepoint transaction. Corresponds to 'SAVEPOINT savepoint_2'
//	  // on the database.
//	  $savepoint2 = $this->connection->startTransaction();
//	  $this->assertSame(3, $this->connection->transactionManager()->stackDepth());
//
//	  $this->insertRow('row');
//
//	  // Commit the root transaction.
//	  $transaction->commitOrRelease();
//	  // Since we have committed the outer (root) Transaction object, the inner
//	  // (savepoint) ones have been dropped by the database already, and we are
//	  // no longer in an active transaction state.
//	  $this->assertSame(0, $this->connection->transactionManager()->stackDepth());
//	  $this->assertFalse($this->connection->inTransaction());
//	  $this->assertRowPresent('row');
//	  // Trying to release the inner (savepoint) Transaction object is a no-op
//	  // at this point since the root transaction was fully committed already; we
//	  // do not raise any error in this case.
//	  $savepoint2->commitOrRelease();
//	}
func TransactionTest_testCommitWithActiveSavepoint(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testTransactionName ports:
//
//	public function testTransactionName(): void {
//	  $transaction = $this->createRootTransaction('', FALSE);
//	  $this->assertSame('drupal_transaction', $transaction->name());
//
//	  $savepoint1 = $this->createFirstSavepointTransaction('', FALSE);
//	  $this->assertSame('savepoint_1', $savepoint1->name());
//
//	  $this->expectException(TransactionNameNonUniqueException::class);
//	  $this->expectExceptionMessage("savepoint_1 is already in use.");
//	  $this->connection->startTransaction('savepoint_1');
//	}
func TransactionTest_testTransactionName(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testArbitraryTransactionNames ports:
//
//	public function testArbitraryTransactionNames(): void {
//	  $transaction = $this->createRootTransaction('TinkyWinky', FALSE);
//	  // Despite setting a name, the root transaction is always named
//	  // 'drupal_transaction'.
//	  $this->assertSame('drupal_transaction', $transaction->name());
//
//	  $savepoint1 = $this->createFirstSavepointTransaction('Dipsy', FALSE);
//	  $this->assertSame('Dipsy', $savepoint1->name());
//
//	  $this->expectException(TransactionNameNonUniqueException::class);
//	  $this->expectExceptionMessage("Dipsy is already in use.");
//	  $this->connection->startTransaction('Dipsy');
//	}
func TransactionTest_testArbitraryTransactionNames(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testRootTransactionEndCallbackAddedWithoutTransaction ports:
//
//	public function testRootTransactionEndCallbackAddedWithoutTransaction(): void {
//	  $this->expectException(\LogicException::class);
//	  $this->connection->transactionManager()->addPostTransactionCallback([$this, 'rootTransactionCallback']);
//	}
func TransactionTest_testRootTransactionEndCallbackAddedWithoutTransaction(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testRootTransactionEndCallbackCalledOnCommit ports:
//
//	public function testRootTransactionEndCallbackCalledOnCommit(): void {
//	  $transaction = $this->createRootTransaction('', FALSE);
//	  $this->connection->transactionManager()->addPostTransactionCallback([$this, 'rootTransactionCallback']);
//	  $this->insertRow('row');
//	  $this->assertNull($this->postTransactionCallbackAction);
//	  $this->assertRowAbsent('rtcCommit');
//
//	  // Callbacks are processed only when destructing the transaction.
//	  // Executing a commit is not sufficient by itself.
//	  $transaction->commitOrRelease();
//	  $this->assertNull($this->postTransactionCallbackAction);
//	  $this->assertRowPresent('row');
//	  $this->assertRowAbsent('rtcCommit');
//
//	  // Destruct the transaction.
//	  unset($transaction);
//
//	  // The post-transaction callback should now have inserted a 'rtcCommit'
//	  // row.
//	  $this->assertSame('rtcCommit', $this->postTransactionCallbackAction);
//	  $this->assertRowPresent('row');
//	  $this->assertRowPresent('rtcCommit');
//	}
func TransactionTest_testRootTransactionEndCallbackCalledOnCommit(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testRootTransactionEndCallbackCalledAfterRollbackAndDestruction ports:
//
//	public function testRootTransactionEndCallbackCalledAfterRollbackAndDestruction(): void {
//	  $transaction = $this->createRootTransaction('', FALSE);
//	  $this->connection->transactionManager()->addPostTransactionCallback([$this, 'rootTransactionCallback']);
//	  $this->insertRow('row');
//	  $this->assertNull($this->postTransactionCallbackAction);
//
//	  // Callbacks are processed only when destructing the transaction.
//	  // Executing a rollback is not sufficient by itself.
//	  $transaction->rollBack();
//	  $this->assertNull($this->postTransactionCallbackAction);
//	  $this->assertRowAbsent('rtcCommit');
//	  $this->assertRowAbsent('rtcRollback');
//	  $this->assertRowAbsent('row');
//
//	  // Destruct the transaction.
//	  unset($transaction);
//
//	  // The post-transaction callback should now have inserted a 'rtcRollback'
//	  // row.
//	  $this->assertSame('rtcRollback', $this->postTransactionCallbackAction);
//	  $this->assertRowAbsent('rtcCommit');
//	  $this->assertRowPresent('rtcRollback');
//	  $this->assertRowAbsent('row');
//	}
func TransactionTest_testRootTransactionEndCallbackCalledAfterRollbackAndDestruction(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testRootTransactionEndCallbackCalledAfterDdlAndDestruction ports:
//
//	public function testRootTransactionEndCallbackCalledAfterDdlAndDestruction(): void {
//	  $transaction = $this->createRootTransaction('', FALSE);
//	  $this->connection->transactionManager()->addPostTransactionCallback([$this, 'rootTransactionCallback']);
//	  $this->insertRow('row');
//	  $this->assertNull($this->postTransactionCallbackAction);
//
//	  // Callbacks are processed only when destructing the transaction.
//	  // Executing a DDL statement is not sufficient itself.
//	  // We cannot use truncate here, since it has protective code to fall back
//	  // to a transactional delete when in transaction. We drop an unrelated
//	  // table instead.
//	  $this->connection->schema()->dropTable('test_people');
//	  $this->assertNull($this->postTransactionCallbackAction);
//	  $this->assertRowAbsent('rtcCommit');
//	  $this->assertRowAbsent('rtcRollback');
//	  $this->assertRowPresent('row');
//
//	  // Commit and destruct the transaction. Non-transactional DDL database
//	  // will have committed already, so the explicit commit would be a no-op in
//	  // that case.
//	  if ($this->connection->supportsTransactionalDDL()) {
//	    $transaction->commitOrRelease();
//	  }
//	  else {
//	    set_error_handler(static function (int $errno, string $errstr): bool {
//	      throw new \ErrorException($errstr);
//	    });
//	    try {
//	      $transaction->commitOrRelease();
//	    }
//	    catch (\ErrorException $e) {
//	      $this->assertSame('Transaction::commitOrRelease() was not processed because a prior execution of a DDL statement already committed the transaction.', $e->getMessage());
//	    }
//	    finally {
//	      restore_error_handler();
//	    }
//	  }
//	  unset($transaction);
//
//	  // The post-transaction callback should now have inserted a 'rtcCommit'
//	  // row.
//	  $this->assertSame('rtcCommit', $this->postTransactionCallbackAction);
//	  $this->assertRowPresent('rtcCommit');
//	  $this->assertRowAbsent('rtcRollback');
//	  $this->assertRowPresent('row');
//	}
func TransactionTest_testRootTransactionEndCallbackCalledAfterDdlAndDestruction(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testRootTransactionEndCallbackCalledAfterDdlAndRollbackForTransactionalDdlDatabase ports:
//
//	public function testRootTransactionEndCallbackCalledAfterDdlAndRollbackForTransactionalDdlDatabase(): void {
//	  if (!$this->connection->supportsTransactionalDDL()) {
//	    $this->markTestSkipped('This test only works for database supporting transactional DDL.');
//	  }
//
//	  $transaction = $this->createRootTransaction('', FALSE);
//	  $this->connection->transactionManager()->addPostTransactionCallback([$this, 'rootTransactionCallback']);
//	  $this->insertRow('row');
//	  $this->assertNull($this->postTransactionCallbackAction);
//
//	  // Callbacks are processed only when destructing the transaction.
//	  // Executing a DDL statement is not sufficient itself.
//	  // We cannot use truncate here, since it has protective code to fall back
//	  // to a transactional delete when in transaction. We drop an unrelated
//	  // table instead.
//	  $this->connection->schema()->dropTable('test_people');
//	  $this->assertNull($this->postTransactionCallbackAction);
//	  $this->assertRowAbsent('rtcCommit');
//	  $this->assertRowAbsent('rtcRollback');
//	  $this->assertRowPresent('row');
//
//	  // Callbacks are processed only when destructing the transaction.
//	  // Executing the rollback is not sufficient by itself.
//	  $transaction->rollBack();
//	  $this->assertNull($this->postTransactionCallbackAction);
//	  $this->assertRowAbsent('rtcCommit');
//	  $this->assertRowAbsent('rtcRollback');
//	  $this->assertRowAbsent('row');
//
//	  // Destruct the transaction.
//	  unset($transaction);
//
//	  // The post-transaction callback should now have inserted a 'rtcRollback'
//	  // row.
//	  $this->assertSame('rtcRollback', $this->postTransactionCallbackAction);
//	  $this->assertRowAbsent('rtcCommit');
//	  $this->assertRowPresent('rtcRollback');
//	  $this->assertRowAbsent('row');
//	}
func TransactionTest_testRootTransactionEndCallbackCalledAfterDdlAndRollbackForTransactionalDdlDatabase(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testRootTransactionEndCallbackFailureUponDdlAndRollbackForNonTransactionalDdlDatabase ports:
//
//	public function testRootTransactionEndCallbackFailureUponDdlAndRollbackForNonTransactionalDdlDatabase(): void {
//	  if ($this->connection->supportsTransactionalDDL()) {
//	    $this->markTestSkipped('This test only works for database that do not support transactional DDL.');
//	  }
//
//	  $transaction = $this->createRootTransaction('', FALSE);
//	  $this->connection->transactionManager()->addPostTransactionCallback([$this, 'rootTransactionCallback']);
//	  $this->insertRow('row');
//	  $this->assertNull($this->postTransactionCallbackAction);
//
//	  // Callbacks are processed only when destructing the transaction.
//	  // Executing a DDL statement is not sufficient itself.
//	  // We cannot use truncate here, since it has protective code to fall back
//	  // to a transactional delete when in transaction. We drop an unrelated
//	  // table instead.
//	  $this->connection->schema()->dropTable('test_people');
//	  $this->assertNull($this->postTransactionCallbackAction);
//	  $this->assertRowAbsent('rtcCommit');
//	  $this->assertRowAbsent('rtcRollback');
//	  $this->assertRowPresent('row');
//
//	  set_error_handler(static function (int $errno, string $errstr): bool {
//	    throw new \ErrorException($errstr);
//	  });
//	  try {
//	    $transaction->rollBack();
//	  }
//	  catch (\ErrorException $e) {
//	    $this->assertSame('Transaction::rollBack() failed because of a prior execution of a DDL statement.', $e->getMessage());
//	  }
//	  finally {
//	    restore_error_handler();
//	  }
//
//	  unset($transaction);
//
//	  // The post-transaction callback should now have inserted a 'rtcRollback'
//	  // row.
//	  $this->assertSame('rtcRollback', $this->postTransactionCallbackAction);
//	  $this->assertRowAbsent('rtcCommit');
//	  $this->assertRowPresent('rtcRollback');
//	  $manager = $this->connection->transactionManager();
//	  $this->assertSame(0, $manager->stackDepth());
//	  $reflectedTransactionState = new \ReflectionMethod($manager, 'getConnectionTransactionState');
//	  $this->assertSame(ClientConnectionTransactionState::RollbackFailed, $reflectedTransactionState->invoke($manager));
//	  $this->assertRowPresent('row');
//	}
func TransactionTest_testRootTransactionEndCallbackFailureUponDdlAndRollbackForNonTransactionalDdlDatabase(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testPostTransactionsAlwaysExecutedBeforeConnectionIsDestroyed ports:
//
//	public function testPostTransactionsAlwaysExecutedBeforeConnectionIsDestroyed(): void {
//	  $transaction = $this->createRootTransaction('', FALSE);
//	  $this->connection->transactionManager()->addPostTransactionCallback([$this, 'rootTransactionCallback']);
//	  $this->insertRow('row');
//	  $this->assertNull($this->postTransactionCallbackAction);
//	  $this->assertRowAbsent('rtcCommit');
//
//	  Database::closeConnection();
//	  unset($this->connection);
//	  unset($transaction);
//
//	  // Reopen the database connection so we can continue running assertions.
//	  $this->connection = Database::getConnection();
//
//	  // The post-transaction callback should now have inserted a 'rtcCommit'
//	  // row.
//	  $this->assertSame('rtcCommit', $this->postTransactionCallbackAction);
//	  $this->assertRowPresent('row');
//	  $this->assertRowPresent('rtcCommit');
//	}
func TransactionTest_testPostTransactionsAlwaysExecutedBeforeConnectionIsDestroyed(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testTransactionManagerFailureOnPendingStackItems ports:
//
//	public function testTransactionManagerFailureOnPendingStackItems(): void {
//	  $connectionInfo = Database::getConnectionInfo();
//	  Database::addConnectionInfo('default', 'test_fail', $connectionInfo['default']);
//	  $testConnection = Database::getConnection('test_fail');
//
//	  // Add a fake item to the stack.
//	  $manager = $testConnection->transactionManager();
//	  $reflectionMethod = new \ReflectionMethod($manager, 'addStackItem');
//	  $reflectionMethod->invoke($manager, 'bar', new StackItem('qux', StackItemType::Root));
//	  // Ensure transaction state can be determined during object destruction.
//	  // This is necessary for the test to pass when xdebug.mode has the 'develop'
//	  // option enabled.
//	  $reflectionProperty = new \ReflectionProperty(TransactionManagerBase::class, 'connectionTransactionState');
//	  $reflectionProperty->setValue($manager, ClientConnectionTransactionState::Active);
//
//	  // Ensure that __destruct() results in an assertion error. Note that this
//	  // will normally be called by PHP during the object's destruction but Drupal
//	  // will commit all transactions when a database is closed thereby making
//	  // this impossible to test unless it is called directly.
//	  try {
//	    $manager->__destruct();
//	    $this->fail("Expected AssertionError error not thrown");
//	  }
//	  catch (\AssertionError $e) {
//	    $this->assertStringStartsWith('Transaction $stack was not empty. Active stack: bar\\qux', $e->getMessage());
//	  }
//
//	  // Clean up.
//	  $reflectionProperty = new \ReflectionProperty(TransactionManagerBase::class, 'stack');
//	  $reflectionProperty->setValue($manager, []);
//	  unset($testConnection);
//	  Database::closeConnection('test_fail');
//	}
func TransactionTest_testTransactionManagerFailureOnPendingStackItems(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testMockTransaction ports:
//
//	public function testMockTransaction(): void {
//	  $connection = $this->getMockBuilder(Connection::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->getMockBuilder(Transaction::class)
//	    ->setConstructorArgs([$connection, '', ''])
//	    ->getMock();
//	  $this->assertTrue(TRUE);
//	}
func TransactionTest_testMockTransaction(t *testing.T) {
	testkit.TODO(t)
}

// TransactionTest_testTransactionGadgetChain ports:
//
//	#[IgnoreDeprecations]
//	public function testTransactionGadgetChain(): void {
//	  // e.g. ./phpggc -pub Drupal/RCE4 system id
//	  $payload = 'O:32:"Drupal\Core\Database\Transaction":3:{s:10:"connection";O:45:"Drupal\mysql\Driver\Database\mysql\Connection":1:{s:18:"transactionManager";O:53:"Drupal\mysql\Driver\Database\mysql\TransactionManager":6:{s:6:"rootId";s:1:"x";s:5:"stack";a:0:{}s:11:"voidedItems";a:1:{s:1:"x";O:42:"Drupal\Core\Database\Transaction\StackItem":2:{s:4:"name";s:8:"whatever";s:4:"type";E:51:"Drupal\Core\Database\Transaction\StackItemType:Root";}}s:24:"postTransactionCallbacks";a:1:{i:0;a:2:{i:0;O:46:"Drupal\Component\DependencyInjection\Container":7:{s:10:"parameters";a:0:{}s:7:"aliases";a:0:{}s:18:"serviceDefinitions";a:1:{i:1;a:2:{s:7:"factory";s:6:"system";s:9:"arguments";a:1:{i:0;s:2:"id";}}}s:8:"services";a:0:{}s:15:"privateServices";a:0:{}s:7:"loading";a:0:{}s:6:"frozen";b:0;}i:1;s:3:"get";}}s:26:"connectionTransactionState";E:75:"Drupal\Core\Database\Transaction\ClientConnectionTransactionState:Committed";s:9:"container";N;}}s:4:"name";s:1:"a";s:2:"id";s:1:"x";}';
//
//	  // The Gadget Chain itself may trigger a deprecation before the Exception
//	  // that prevents the payload from executing is thrown, so we ignore
//	  // deprecations for this test.
//	  $this->expectException(\BadMethodCallException::class);
//	  $this->expectExceptionMessage('Cannot unserialize Drupal\Core\Database\Transaction');
//	  unserialize($payload);
//	}
func TransactionTest_testTransactionGadgetChain(t *testing.T) {
	testkit.TODO(t)
}
