// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/TransactionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db/dialect/pgsql"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TransactionTest's state: $postTransactionCallbackAction, and executeDDLStatement()'s
// static $count (per test, as each runs in its own PHP process).
var (
	postTransactionCallbackAction any
	ddlCount                      int
)

// noErr panics on err, as an uncaught PHP exception would fail the test.
func noErr(err error) {
	if err != nil {
		panic(err)
	}
}

func stackDepth() int { return connection.TransactionManager(ctx).StackDepth() }

// startTransaction is $this->connection->startTransaction($name).
func startTransaction(name string) *db.Transaction {
	_, tx, err := connection.StartTransaction(ctx, name)
	noErr(err)
	return tx
}

// createRootTransaction ports TransactionTest::createRootTransaction().
func createRootTransaction(t *testing.T, name string, insert bool) *db.Transaction {
	t.Helper()
	assert.False(t, connection.InTransaction(ctx))
	assert.Same(t, 0, stackDepth())
	transaction := startTransaction(name)
	assert.True(t, connection.InTransaction(ctx))
	assert.Same(t, 1, stackDepth())
	if insert {
		insertRow("David")
		assertRowPresent(t, "David")
	}
	return transaction
}

// createFirstSavepointTransaction ports TransactionTest::createFirstSavepointTransaction().
func createFirstSavepointTransaction(t *testing.T, name string, insert bool) *db.Transaction {
	t.Helper()
	assert.True(t, connection.InTransaction(ctx))
	assert.Same(t, 1, stackDepth())
	savepoint := startTransaction(name)
	assert.True(t, connection.InTransaction(ctx))
	assert.Same(t, 2, stackDepth())
	if insert {
		insertRow("Roger")
		assertRowPresent(t, "Roger")
	}
	return savepoint
}

// transactionOuterLayer ports TransactionTest::transactionOuterLayer(); its $txn ends
// with the function.
func transactionOuterLayer(t *testing.T, suffix string) {
	t.Helper()
	txn := startTransaction("")
	defer txn.Close() //nolint:errcheck // the handle going out of scope
	must(connection.Insert("test", nil).Fields(arr("name", "David"+suffix, "age", "24"), nil).Execute(ctx))
	assert.True(t, connection.InTransaction(ctx), "In transaction before calling nested transaction.")
	transactionInnerLayer(t, suffix)
	assert.True(t, connection.InTransaction(ctx), "In transaction after calling nested transaction.")
	noErr(txn.CommitOrRelease())
}

// transactionInnerLayer ports TransactionTest::transactionInnerLayer().
func transactionInnerLayer(t *testing.T, suffix string) {
	t.Helper()
	depth := stackDepth()
	txn := startTransaction("")
	defer txn.Close() //nolint:errcheck // the handle going out of scope
	depth2 := stackDepth()
	assert.Same(t, depth+1, depth2, "Transaction depth has increased with new transaction.")
	must(connection.Insert("test", nil).Fields(arr("name", "Daniel"+suffix, "age", "19"), nil).Execute(ctx))
	assert.True(t, connection.InTransaction(ctx), "In transaction inside nested transaction.")
	noErr(txn.CommitOrRelease())
}

// insertRow ports TransactionTest::insertRow().
func insertRow(name string) {
	must(connection.Insert("test", nil).Fields(arr("name", name), nil).Execute(ctx))
}

// executeDDLStatement ports TransactionTest::executeDDLStatement().
func executeDDLStatement() {
	ddlCount++
	table := arr(
		"fields", arr("id", arr("type", "serial", "unsigned", true, "not null", true)),
		"primary key", list("id"),
	)
	noErr(connection.Schema().CreateTable(ctx, "database_test_"+strconv.Itoa(ddlCount), table))
}

// cleanUp ports TransactionTest::cleanUp().
func cleanUp(t *testing.T) {
	t.Helper()
	must(connection.Truncate("test", nil).Execute(ctx))
	postTransactionCallbackAction = nil
	assert.Same(t, 0, stackDepth())
}

func rowPresent(name string) bool {
	st := must(connection.Query(ctx, "SELECT 1 FROM {test} WHERE [name] = :name", arr(":name", name), nil))
	v, _, err := st.FetchField(0)
	return phparray.ToBool(must(v, err))
}

// assertRowPresent ports TransactionTest::assertRowPresent().
func assertRowPresent(t *testing.T, name string) {
	t.Helper()
	assert.True(t, rowPresent(name), "Row '", name, "' should be present, but it actually does not exist.")
}

// assertRowAbsent ports TransactionTest::assertRowAbsent().
func assertRowAbsent(t *testing.T, name string) {
	t.Helper()
	assert.False(t, rowPresent(name), "Row '", name, "' should be absent, but it actually exists.")
}

// rootTransactionCallback ports TransactionTest::rootTransactionCallback().
func rootTransactionCallback(_ context.Context, success bool) {
	action := "rtcRollback"
	if success {
		action = "rtcCommit"
	}
	postTransactionCallbackAction = action
	insertRow(action)
}

// expectException is expectException($class) with expectExceptionMessageMatches($re).
func expectException(t *testing.T, err, class error, re string) {
	t.Helper()
	if assert.ErrorIs(t, err, class) {
		assert.True(t, regexp.MustCompile(re).MatchString(err.Error()), "message ", err.Error(), " does not match ", re)
	}
}

// ddlCommitWarning is the warning a commit gives after DDL ended a transaction on a
// database without transactional DDL.
const ddlCommitWarning = "Transaction::commitOrRelease() was not processed because a prior execution of a DDL statement already committed the transaction."

// commitAfterDDL is the tests' commit after a DDL statement: plain with transactional DDL,
// otherwise expecting ddlCommitWarning (PHP turns it into an ErrorException).
func commitAfterDDL(t *testing.T, transaction *db.Transaction) {
	t.Helper()
	if connection.SupportsTransactionalDDL() {
		noErr(transaction.CommitOrRelease())
		return
	}
	expectWarning(t, ddlCommitWarning, transaction.CommitOrRelease)
}

// expectWarning runs fn with the manager's warnings captured, as set_error_handler() does,
// and checks the warning given.
func expectWarning(t *testing.T, want string, fn func() error) {
	t.Helper()
	m := connection.TransactionManager(ctx)
	saved := m.Warn
	var got []string
	m.Warn = func(msg string) { got = append(got, msg) }
	defer func() { m.Warn = saved }()
	noErr(fn())
	if assert.True(t, len(got) > 0, "no warning") {
		assert.Same(t, want, got[0])
	}
}

// TransactionTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // Set the transaction manager to trigger warnings when appropriate.
//	  $this->connection->transactionManager()->triggerWarningWhenUnpilingOnVoidTransaction = TRUE;
//	}
func TransactionTest_setUp(t *testing.T) {
	DatabaseTestBase_setUp(t)
	m := connection.TransactionManager(ctx)
	m.TriggerWarningWhenUnpilingOnVoidTransaction = true
	// Drupal's phpunit.xml.dist sets failOnWarning.
	m.Warn = func(msg string) { t.Errorf("warning: %s", msg) }
	postTransactionCallbackAction = nil
	ddlCount = 0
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
	transaction := createRootTransaction(t, "", true)
	noErr(transaction.Rollback())
	assertRowAbsent(t, "David")
	assert.False(t, connection.InTransaction(ctx))
	assert.Same(t, 0, stackDepth())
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
	transaction := createRootTransaction(t, "", true)
	savepoint := createFirstSavepointTransaction(t, "", true)
	noErr(savepoint.Rollback())
	assertRowPresent(t, "David")
	assertRowAbsent(t, "Roger")
	assert.True(t, connection.InTransaction(ctx))
	assert.Same(t, 1, stackDepth())
	noErr(transaction.Rollback())
	assertRowAbsent(t, "David")
	assertRowAbsent(t, "Roger")
	assert.False(t, connection.InTransaction(ctx))
	assert.Same(t, 0, stackDepth())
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
	transaction := createRootTransaction(t, "", true)
	createFirstSavepointTransaction(t, "", true)
	expectException(t, transaction.Rollback(), db.ErrTransactionOutOfOrder, `^Error attempting rollback of .*\\drupal_transaction\. Active stack: .*\\drupal_transaction > .*\\savepoint_1`)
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
	transaction := createRootTransaction(t, "", true)
	savepoint := createFirstSavepointTransaction(t, "", true)
	noErr(savepoint.Rollback())
	assertRowPresent(t, "David")
	assertRowAbsent(t, "Roger")
	assert.True(t, connection.InTransaction(ctx))
	assert.Same(t, 1, stackDepth())
	insertRow("Syd")
	noErr(transaction.CommitOrRelease())
	assertRowPresent(t, "David")
	assertRowAbsent(t, "Roger")
	assertRowPresent(t, "Syd")
	assert.False(t, connection.InTransaction(ctx))
	assert.Same(t, 0, stackDepth())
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
	transaction := createRootTransaction(t, "", true)
	savepoint := createFirstSavepointTransaction(t, "", true)
	noErr(savepoint.Rollback())
	assertRowPresent(t, "David")
	assertRowAbsent(t, "Roger")
	assert.True(t, connection.InTransaction(ctx))
	assert.Same(t, 1, stackDepth())
	insertRow("Syd")
	expectException(t, savepoint.CommitOrRelease(), db.ErrTransactionOutOfOrder, `^Error attempting commit of .*\\savepoint_1\. Active stack: .*\\drupal_transaction`)
	assertRowPresent(t, "David")
	assertRowAbsent(t, "Roger")
	assertRowPresent(t, "Syd")
	assert.True(t, connection.InTransaction(ctx))
	assert.Same(t, 1, stackDepth())
	noErr(transaction.CommitOrRelease())
	assertRowPresent(t, "David")
	assertRowAbsent(t, "Roger")
	assertRowPresent(t, "Syd")
	assert.False(t, connection.InTransaction(ctx))
	assert.Same(t, 0, stackDepth())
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
	transaction := createRootTransaction(t, "", true)
	savepoint := createFirstSavepointTransaction(t, "", true)
	noErr(savepoint.CommitOrRelease())
	assertRowPresent(t, "David")
	assertRowPresent(t, "Roger")
	assert.True(t, connection.InTransaction(ctx))
	assert.Same(t, 1, stackDepth())
	insertRow("Syd")
	expectException(t, savepoint.Rollback(), db.ErrTransactionOutOfOrder, `^Error attempting rollback of .*\\savepoint_1\. Active stack: .*\\drupal_transaction`)
	assertRowPresent(t, "David")
	assertRowPresent(t, "Roger")
	assertRowPresent(t, "Syd")
	assert.True(t, connection.InTransaction(ctx))
	assert.Same(t, 1, stackDepth())
	noErr(transaction.CommitOrRelease())
	assertRowPresent(t, "David")
	assertRowPresent(t, "Roger")
	assertRowPresent(t, "Syd")
	assert.False(t, connection.InTransaction(ctx))
	assert.Same(t, 0, stackDepth())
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
	createRootTransaction(t, "", true)
	savepoint := createFirstSavepointTransaction(t, "", true)
	noErr(savepoint.Rollback())
	assertRowPresent(t, "David")
	assertRowAbsent(t, "Roger")
	assert.True(t, connection.InTransaction(ctx))
	assert.Same(t, 1, stackDepth())
	insertRow("Syd")
	expectException(t, savepoint.Rollback(), db.ErrTransactionOutOfOrder, `^Error attempting rollback of .*\\savepoint_1\. Active stack: .*\\drupal_transaction`)
	assertRowPresent(t, "David")
	assertRowAbsent(t, "Roger")
	assertRowPresent(t, "Syd")
	assert.True(t, connection.InTransaction(ctx))
	assert.Same(t, 1, stackDepth())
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
	createRootTransaction(t, "", true)
	savepoint1 := createFirstSavepointTransaction(t, "", true)
	startTransaction("")
	assert.True(t, connection.InTransaction(ctx))
	assert.Same(t, 3, stackDepth())
	insertRow("Syd")
	assertRowPresent(t, "David")
	assertRowPresent(t, "Roger")
	assertRowPresent(t, "Syd")
	expectException(t, savepoint1.Rollback(), db.ErrTransactionOutOfOrder, `^Error attempting rollback of .*\\savepoint_1\. Active stack: .*\\drupal_transaction > .*\\savepoint_1 > .*\\savepoint_2`)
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
	transaction := createRootTransaction(t, "", true)
	savepoint := createFirstSavepointTransaction(t, "", true)
	executeDDLStatement()
	assertRowPresent(t, "David")
	assertRowPresent(t, "Roger")
	if connection.SupportsTransactionalDDL() {
		assert.True(t, connection.InTransaction(ctx))
		assert.Same(t, 2, stackDepth())
	} else {
		assert.False(t, connection.InTransaction(ctx))
	}
	assertRowPresent(t, "David")
	assertRowPresent(t, "Roger")
	if connection.SupportsTransactionalDDL() {
		noErr(savepoint.CommitOrRelease())
		assert.True(t, connection.InTransaction(ctx))
		assert.Same(t, 1, stackDepth())
	} else {
		expectWarning(t, ddlCommitWarning, savepoint.CommitOrRelease)
		assert.False(t, connection.InTransaction(ctx))
	}
	commitAfterDDL(t, transaction)
	assertRowPresent(t, "David")
	assertRowPresent(t, "Roger")
	assert.False(t, connection.InTransaction(ctx))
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
	transactionOuterLayer(t, "A")
	assert.Same(t, "24", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "DavidA")), "Can retrieve DavidA row after commit.")
	assert.Same(t, "19", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "DanielA")), "Can retrieve DanielA row after commit.")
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
	// Only a DDL statement in a transaction.
	transaction := createRootTransaction(t, "", false)
	insertRow("row")
	executeDDLStatement()
	commitAfterDDL(t, transaction)
	assertRowPresent(t, "row")
	noErr(transaction.Close())
	cleanUp(t)

	// A DDL statement before a regular one.
	transaction = createRootTransaction(t, "", false)
	executeDDLStatement()
	insertRow("row")
	commitAfterDDL(t, transaction)
	assertRowPresent(t, "row")
	noErr(transaction.Close())
	cleanUp(t)

	// A savepoint committed after DDL, a later savepoint committed.
	transaction = createRootTransaction(t, "", false)
	transaction2 := createFirstSavepointTransaction(t, "", false)
	executeDDLStatement()
	commitAfterDDL(t, transaction2)
	transaction3 := startTransaction("")
	insertRow("row")
	noErr(transaction3.CommitOrRelease())
	noErr(transaction.CommitOrRelease())
	assertRowPresent(t, "row")
	noErr(transaction.Close())
	noErr(transaction2.Close())
	noErr(transaction3.Close())
	cleanUp(t)

	// A savepoint committed after DDL, a later savepoint rolled back.
	transaction = createRootTransaction(t, "", false)
	transaction2 = createFirstSavepointTransaction(t, "", false)
	executeDDLStatement()
	commitAfterDDL(t, transaction2)
	transaction3 = startTransaction("")
	insertRow("row")
	noErr(transaction3.Rollback())
	if connection.SupportsTransactionalDDL() {
		noErr(transaction.CommitOrRelease())
	} else {
		assert.ErrorIs(t, transaction.CommitOrRelease(), db.ErrTransactionOutOfOrder, "TransactionOutOfOrderException was expected, but did not throw.")
	}
	assertRowAbsent(t, "row")
	noErr(transaction.Close())
	noErr(transaction2.Close())
	noErr(transaction3.Close())
	cleanUp(t)

	if connection.SupportsTransactionalDDL() {
		// Rollback after DDL.
		transaction = createRootTransaction(t, "", false)
		insertRow("row")
		executeDDLStatement()
		noErr(transaction.Rollback())
		assertRowAbsent(t, "row")
		cleanUp(t)

		// A savepoint after DDL, then a root rollback.
		previous := transaction
		transaction = createRootTransaction(t, "", false)
		noErr(previous.Close()) // the assignment destructs the old handle
		transaction2 = createFirstSavepointTransaction(t, "", false)
		executeDDLStatement()
		noErr(transaction2.CommitOrRelease())
		transaction3 = startTransaction("")
		insertRow("row")
		noErr(transaction3.CommitOrRelease())
		assertRowPresent(t, "row")
		noErr(transaction.Rollback())
		assertRowAbsent(t, "row")
	}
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
	if connection.SupportsTransactionalDDL() {
		t.Skip("This test only works for database that do not support transactional DDL.")
	}
	t.Fatal("Gopal has no driver without transactional DDL yet")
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
	// Standard case: popped in reverse order.
	transaction := createRootTransaction(t, "", false)
	insertRow("outer")
	transaction2 := createFirstSavepointTransaction(t, "", false)
	insertRow("inner")
	noErr(transaction2.CommitOrRelease())
	assert.True(t, connection.InTransaction(ctx), "Still in a transaction after popping the inner transaction")
	noErr(transaction.CommitOrRelease())
	assert.False(t, connection.InTransaction(ctx), "Transaction closed after popping the outer transaction")
	assertRowPresent(t, "outer")
	assertRowPresent(t, "inner")

	// Rollback the inner transaction.
	cleanUp(t)
	previous, previous2 := transaction, transaction2
	transaction = createRootTransaction(t, "", false)
	noErr(previous.Close()) // the assignments destruct the old handles
	insertRow("outer")
	transaction2 = createFirstSavepointTransaction(t, "", false)
	noErr(previous2.Close())
	insertRow("inner")
	noErr(transaction2.Rollback())
	assert.True(t, connection.InTransaction(ctx), "Still in a transaction after popping the outer transaction")
	insertRow("outer-after-inner-rollback")
	noErr(transaction.CommitOrRelease())
	assert.False(t, connection.InTransaction(ctx), "Transaction closed after popping the inner transaction")
	assertRowPresent(t, "outer")
	assertRowAbsent(t, "inner")
	assertRowPresent(t, "outer-after-inner-rollback")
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
	transaction := createRootTransaction(t, "test_transaction", false)
	must(connection.Schema().DropTable(ctx, "test"))

	// Each of these queries fails: the table is gone.
	_, err := connection.Query(ctx, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "David"), nil)
	assert.Error(t, err, "Using the query method should have failed.")
	_, err = connection.Select("test", "", nil).AddFields("test", "name").Execute(ctx)
	assert.Error(t, err, "Select query should have failed.")
	_, err = connection.Insert("test", nil).Fields(arr("name", "David", "age", "24"), nil).Execute(ctx)
	assert.Error(t, err, "Insert query should have failed.")
	update := connection.Update("test", nil).Fields(arr("name", "Tiffany"))
	must(update.AddCondition("id", int64(1), ""))
	_, err = update.Execute(ctx)
	assert.Error(t, err, "Update query should have failed.")
	del := connection.Delete("test", nil)
	must(del.AddCondition("id", int64(1), ""))
	_, err = del.Execute(ctx)
	assert.Error(t, err, "Delete query should have failed.")
	_, err = must(connection.Merge("test", nil).Key("job", "Presenter")).Fields(arr("age", "31", "name", "Tiffany"), nil).Execute(ctx)
	assert.Error(t, err, "Merge query should have failed.")
	_, err = connection.Upsert("test", nil).SetKey("job").Fields(list("job", "age", "name"), nil).
		Values(arr("job", "Presenter", "age", int64(31), "name", "Tiffany")).Execute(ctx)
	assert.Error(t, err, "Upsert query should have failed.")

	// The transaction is still usable.
	installSchema(t, "database_test", "test")
	must(connection.Insert("test", nil).Fields(arr("name", "David", "age", "24"), nil).Execute(ctx))
	commitAfterDDL(t, transaction)
	assert.Equal[any](t, "24", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "David")))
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
	transaction := createRootTransaction(t, "", true)
	savepoint1 := createFirstSavepointTransaction(t, "", false)
	savepoint2 := startTransaction("")
	assert.Same(t, 3, stackDepth())
	startTransaction("")
	assert.Same(t, 4, stackDepth())
	startTransaction("")
	assert.Same(t, 5, stackDepth())
	insertRow("row")
	// Commit a savepoint transaction: it and the later ones are released.
	noErr(savepoint2.CommitOrRelease())
	assert.Same(t, 2, stackDepth())
	assertRowPresent(t, "row")
	noErr(savepoint1.CommitOrRelease())
	noErr(transaction.CommitOrRelease())
	assert.False(t, connection.InTransaction(ctx))
	assertRowPresent(t, "row")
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
	transaction := createRootTransaction(t, "", true)
	// Starting a savepoint transaction: depth 2.
	createFirstSavepointTransaction(t, "", false)
	savepoint2 := startTransaction("")
	assert.Same(t, 3, stackDepth())
	insertRow("row")
	// Commit the root transaction: the stack is emptied.
	noErr(transaction.CommitOrRelease())
	assert.Same(t, 0, stackDepth())
	assert.False(t, connection.InTransaction(ctx))
	assertRowPresent(t, "row")
	// Trying to release the inner (voided) transaction is a no-op.
	noErr(savepoint2.CommitOrRelease())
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
	transaction := createRootTransaction(t, "", false)
	assert.Same(t, "drupal_transaction", transaction.Name())
	savepoint1 := createFirstSavepointTransaction(t, "", false)
	assert.Same(t, "savepoint_1", savepoint1.Name())
	_, _, err := connection.StartTransaction(ctx, "savepoint_1")
	if assert.ErrorIs(t, err, db.ErrTransactionNameNonUnique) {
		assert.Contains(t, "savepoint_1 is already in use.", err.Error())
	}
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
	transaction := createRootTransaction(t, "TinkyWinky", false)
	// Despite setting a name, the root transaction is always named
	// 'drupal_transaction'.
	assert.Same(t, "drupal_transaction", transaction.Name())
	savepoint1 := createFirstSavepointTransaction(t, "Dipsy", false)
	assert.Same(t, "Dipsy", savepoint1.Name())
	_, _, err := connection.StartTransaction(ctx, "Dipsy")
	if assert.ErrorIs(t, err, db.ErrTransactionNameNonUnique) {
		assert.Contains(t, "Dipsy is already in use.", err.Error())
	}
}

// TransactionTest_testRootTransactionEndCallbackAddedWithoutTransaction ports:
//
//	public function testRootTransactionEndCallbackAddedWithoutTransaction(): void {
//	  $this->expectException(\LogicException::class);
//	  $this->connection->transactionManager()->addPostTransactionCallback([$this, 'rootTransactionCallback']);
//	}
func TransactionTest_testRootTransactionEndCallbackAddedWithoutTransaction(t *testing.T) {
	err := connection.TransactionManager(ctx).AddPostTransactionCallback(rootTransactionCallback)
	assert.ErrorIs(t, err, db.ErrNoActiveTransaction)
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
	transaction := createRootTransaction(t, "", false)
	noErr(connection.TransactionManager(ctx).AddPostTransactionCallback(rootTransactionCallback))
	insertRow("row")
	assert.Nil(t, postTransactionCallbackAction)
	assertRowAbsent(t, "rtcCommit")
	// Callbacks are only called once the transaction handle is destructed.
	noErr(transaction.CommitOrRelease())
	assert.Nil(t, postTransactionCallbackAction)
	assertRowPresent(t, "row")
	assertRowAbsent(t, "rtcCommit")
	noErr(transaction.Close())
	assert.Same(t, "rtcCommit", postTransactionCallbackAction)
	assertRowPresent(t, "row")
	assertRowPresent(t, "rtcCommit")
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
	transaction := createRootTransaction(t, "", false)
	noErr(connection.TransactionManager(ctx).AddPostTransactionCallback(rootTransactionCallback))
	insertRow("row")
	assert.Nil(t, postTransactionCallbackAction)
	// Callbacks are only called once the transaction handle is destructed.
	noErr(transaction.Rollback())
	assert.Nil(t, postTransactionCallbackAction)
	assertRowAbsent(t, "rtcCommit")
	assertRowAbsent(t, "rtcRollback")
	assertRowAbsent(t, "row")
	noErr(transaction.Close())
	assert.Same(t, "rtcRollback", postTransactionCallbackAction)
	assertRowAbsent(t, "rtcCommit")
	assertRowPresent(t, "rtcRollback")
	assertRowAbsent(t, "row")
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
	transaction := createRootTransaction(t, "", false)
	noErr(connection.TransactionManager(ctx).AddPostTransactionCallback(rootTransactionCallback))
	insertRow("row")
	assert.Nil(t, postTransactionCallbackAction)
	// Callbacks are processed only when destructing the transaction.
	// Executing a DDL statement is not sufficient itself.
	must(connection.Schema().DropTable(ctx, "test_people"))
	assert.Nil(t, postTransactionCallbackAction)
	assertRowAbsent(t, "rtcCommit")
	assertRowAbsent(t, "rtcRollback")
	assertRowPresent(t, "row")
	commitAfterDDL(t, transaction)
	noErr(transaction.Close())
	assert.Same(t, "rtcCommit", postTransactionCallbackAction)
	assertRowPresent(t, "rtcCommit")
	assertRowAbsent(t, "rtcRollback")
	assertRowPresent(t, "row")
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
	if !connection.SupportsTransactionalDDL() {
		t.Skip("This test only works for database supporting transactional DDL.")
	}
	transaction := createRootTransaction(t, "", false)
	noErr(connection.TransactionManager(ctx).AddPostTransactionCallback(rootTransactionCallback))
	insertRow("row")
	assert.Nil(t, postTransactionCallbackAction)
	must(connection.Schema().DropTable(ctx, "test_people"))
	assert.Nil(t, postTransactionCallbackAction)
	assertRowAbsent(t, "rtcCommit")
	assertRowAbsent(t, "rtcRollback")
	assertRowPresent(t, "row")
	noErr(transaction.Rollback())
	assert.Nil(t, postTransactionCallbackAction)
	assertRowAbsent(t, "rtcCommit")
	assertRowAbsent(t, "rtcRollback")
	assertRowAbsent(t, "row")
	noErr(transaction.Close())
	assert.Same(t, "rtcRollback", postTransactionCallbackAction)
	assertRowAbsent(t, "rtcCommit")
	assertRowPresent(t, "rtcRollback")
	assertRowAbsent(t, "row")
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
	if connection.SupportsTransactionalDDL() {
		t.Skip("This test only works for database that do not support transactional DDL.")
	}
	t.Fatal("Gopal has no driver without transactional DDL yet")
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
	transaction := createRootTransaction(t, "", false)
	noErr(connection.TransactionManager(ctx).AddPostTransactionCallback(rootTransactionCallback))
	insertRow("row")
	assert.Nil(t, postTransactionCallbackAction)
	assertRowAbsent(t, "rtcCommit")

	// Database::closeConnection() calls commitAll() on the connection before dropping it.
	// In Gopal transactions belong to the context, so its manager commits them, and then
	// the connection is closed.
	if connection.InTransaction(ctx) {
		noErr(connection.TransactionManager(ctx).CommitAll(ctx))
	}
	connection.Close()
	noErr(transaction.Close())
	connection = must(pgsql.Open(context.Background(), connectionInfo))
	t.Cleanup(connection.Close)
	ctx = connection.WithTransactionManager(context.Background())

	assert.Same(t, "rtcCommit", postTransactionCallbackAction)
	assertRowPresent(t, "row")
	assertRowPresent(t, "rtcCommit")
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
	// Database::addConnectionInfo('default', 'test_fail', …) and getConnection('test_fail').
	testConnection := must(pgsql.Open(context.Background(), connectionInfo))
	defer testConnection.Close()
	manager := testConnection.TransactionManager(testConnection.WithTransactionManager(context.Background()))

	// Ensure that a pending stack item causes an assertion failure on destruction. PHP also
	// sets the connection's state to Active by reflection; Destruct() does not read it.
	manager.AddStackItem("bar", db.StackItem{Name: "qux", Type: db.StackItemRoot})
	err := manager.Destruct()
	if assert.ErrorIs(t, err, db.ErrAssertion, "Expected AssertionError error not thrown") {
		assert.True(t, strings.HasPrefix(err.Error(), `Transaction $stack was not empty. Active stack: bar\qux`), err.Error())
	}
	// PHP empties the stack by reflection so that the real destructor passes; a Go manager
	// is never destructed implicitly.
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
	testkit.Skip(t, "it builds PHPUnit mocks of Connection and Transaction to check the constructor; a Go Transaction is made only by StartTransaction")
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
	testkit.Skip(t, "it checks that unserialize() refuses a Transaction (a PHP object-injection gadget chain); Go has no unserialize() of Transaction values")
}
