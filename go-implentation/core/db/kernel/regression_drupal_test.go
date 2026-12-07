// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/RegressionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RegressionTest_testRegression_310447 ports:
//
//	public function testRegression_310447(): void {
//	  // That's a 255 character UTF-8 string.
//	  $job = str_repeat("é", 255);
//	  $this->connection
//	    ->insert('test')
//	    ->fields([
//	      'name' => $this->randomMachineName(),
//	      'age' => 20,
//	      'job' => $job,
//	    ])->execute();
//
//	  $from_database = $this->connection->query('SELECT [job] FROM {test} WHERE [job] = :job', [':job' => $job])->fetchField();
//	  $this->assertSame($job, $from_database, 'The database handles UTF-8 characters cleanly.');
//	}
func RegressionTest_testRegression_310447(t *testing.T) {
	// That's a 255 character UTF-8 string.
	job := strings.Repeat("é", 255)
	must(connection.Insert("test", nil).Fields(arr(
		"name", testkit.RandomMachineName(t, 8),
		"age", int64(20),
		"job", job,
	), nil).Execute(ctx))
	fromDatabase := fetchField(t, "SELECT [job] FROM {test} WHERE [job] = :job", arr(":job", job))
	assert.Same(t, job, fromDatabase, "The database handles UTF-8 characters cleanly.")
}

// RegressionTest_testDBTableExists ports:
//
//	public function testDBTableExists(): void {
//	  $this->assertTrue($this->connection->schema()->tableExists('test'), 'Returns true for existent table.');
//	  $this->assertFalse($this->connection->schema()->tableExists('no_such_table'), 'Returns false for nonexistent table.');
//	}
func RegressionTest_testDBTableExists(t *testing.T) {
	assert.True(t, must(connection.Schema().TableExists(ctx, "test", true)), "Returns true for existent table.")
	assert.False(t, must(connection.Schema().TableExists(ctx, "no_such_table", true)), "Returns false for nonexistent table.")
}

// RegressionTest_testDBFieldExists ports:
//
//	public function testDBFieldExists(): void {
//	  $schema = $this->connection->schema();
//	  $this->assertTrue($schema->fieldExists('test', 'name'), 'Returns true for existent column.');
//	  $this->assertFalse($schema->fieldExists('test', 'no_such_column'), 'Returns false for nonexistent column.');
//	}
func RegressionTest_testDBFieldExists(t *testing.T) {
	schema := connection.Schema()
	assert.True(t, must(schema.FieldExists(ctx, "test", "name")), "Returns true for existent column.")
	assert.False(t, must(schema.FieldExists(ctx, "test", "no_such_column")), "Returns false for nonexistent column.")
}

// RegressionTest_testDBIndexExists ports:
//
//	public function testDBIndexExists(): void {
//	  $this->assertTrue($this->connection->schema()->indexExists('test', 'ages'), 'Returns true for existent index.');
//	  $this->assertFalse($this->connection->schema()->indexExists('test', 'no_such_index'), 'Returns false for nonexistent index.');
//	}
func RegressionTest_testDBIndexExists(t *testing.T) {
	assert.True(t, must(connection.Schema().IndexExists(ctx, "test", "ages")), "Returns true for existent index.")
	assert.False(t, must(connection.Schema().IndexExists(ctx, "test", "no_such_index")), "Returns false for nonexistent index.")
}
