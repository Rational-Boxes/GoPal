// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/BasicSyntaxTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// BasicSyntaxTest_testConcatLiterals ports:
//
//	public function testConcatLiterals(): void {
//	  $result = $this->connection->query('SELECT CONCAT(:a1, CONCAT(:a2, CONCAT(:a3, CONCAT(:a4, :a5))))', [
//	    ':a1' => 'This',
//	    ':a2' => ' ',
//	    ':a3' => 'is',
//	    ':a4' => ' a ',
//	    ':a5' => 'test.',
//	  ]);
//	  $this->assertSame('This is a test.', $result->fetchField(), 'Basic CONCAT works.');
//	}
func BasicSyntaxTest_testConcatLiterals(t *testing.T) {
	result := query(t, "SELECT CONCAT(:a1, CONCAT(:a2, CONCAT(:a3, CONCAT(:a4, :a5))))", arr(
		":a1", "This",
		":a2", " ",
		":a3", "is",
		":a4", " a ",
		":a5", "test.",
	))
	assert.Same(t, "This is a test.", fetchFieldOf(t, result), "Basic CONCAT works.")
}

// BasicSyntaxTest_testConcatFields ports:
//
//	public function testConcatFields(): void {
//	  $result = $this->connection->query(
//	    'SELECT CONCAT(:a1, CONCAT([job], CONCAT(:a2, CONCAT([age], :a3)))) FROM {test} WHERE [age] = :age', [
//	      ':a1' => 'The age of ',
//	      ':a2' => ' is ',
//	      ':a3' => '.',
//	      ':age' => 25,
//	    ]
//	  );
//	  $this->assertSame('The age of Singer is 25.', $result->fetchField(), 'Field CONCAT works.');
//	}
func BasicSyntaxTest_testConcatFields(t *testing.T) {
	result := query(t, "SELECT CONCAT(:a1, CONCAT([job], CONCAT(:a2, CONCAT([age], :a3)))) FROM {test} WHERE [age] = :age", arr(
		":a1", "The age of ",
		":a2", " is ",
		":a3", ".",
		":age", int64(25),
	))
	assert.Same(t, "The age of Singer is 25.", fetchFieldOf(t, result), "Field CONCAT works.")
}

// BasicSyntaxTest_testConcatWsLiterals ports:
//
//	public function testConcatWsLiterals(): void {
//	  $result = $this->connection->query("SELECT CONCAT_WS(', ', :a1, NULL, :a2, :a3, :a4)", [
//	    ':a1' => 'Hello',
//	    ':a2' => NULL,
//	    ':a3' => '',
//	    ':a4' => 'world.',
//	  ]);
//	  $this->assertSame('Hello, , world.', $result->fetchField());
//	}
func BasicSyntaxTest_testConcatWsLiterals(t *testing.T) {
	result := query(t, "SELECT CONCAT_WS(', ', :a1, NULL, :a2, :a3, :a4)", arr(
		":a1", "Hello",
		":a2", nil,
		":a3", "",
		":a4", "world.",
	))
	assert.Same(t, "Hello, , world.", fetchFieldOf(t, result))
}

// BasicSyntaxTest_testLikeEscape ports:
//
//	public function testLikeEscape(): void {
//	  $this->connection->insert('test')
//	    ->fields([
//	      'name' => 'Ring_',
//	    ])
//	    ->execute();
//
//	  // Match both "Ringo" and "Ring_".
//	  $num_matches = $this->connection->select('test', 't')
//	    ->condition('name', 'Ring_', 'LIKE')
//	    ->countQuery()
//	    ->execute()
//	    ->fetchField();
//	  $this->assertSame('2', $num_matches, 'Found 2 records.');
//	  // Match only "Ring_" using a LIKE expression with no wildcards.
//	  $num_matches = $this->connection->select('test', 't')
//	    ->condition('name', $this->connection->escapeLike('Ring_'), 'LIKE')
//	    ->countQuery()
//	    ->execute()
//	    ->fetchField();
//	  $this->assertSame('1', $num_matches, 'Found 1 record.');
//	}
func BasicSyntaxTest_testLikeEscape(t *testing.T) {
	must(connection.Insert("test", nil).Fields(arr("name", "Ring_"), nil).Execute(ctx))
	// Match both "Ringo" and "Ring_".
	q := connection.Select("test", "t", nil)
	must(q.Condition("name", "Ring_", "LIKE"))
	numMatches := fetchFieldOf(t, execute(t, q.CountQuery()))
	assert.Same(t, "2", numMatches, "Found 2 records.")
	// Match only "Ring_" using a LIKE expression with no wildcards.
	q = connection.Select("test", "t", nil)
	must(q.Condition("name", db.EscapeLike("Ring_"), "LIKE"))
	numMatches = fetchFieldOf(t, execute(t, q.CountQuery()))
	assert.Same(t, "1", numMatches, "Found 1 record.")
}

// BasicSyntaxTest_testLikeBackslash ports:
//
//	public function testLikeBackslash(): void {
//	  $this->connection->insert('test')
//	    ->fields(['name'])
//	    ->values([
//	      'name' => 'abcde\f',
//	    ])
//	    ->values([
//	      'name' => 'abc%\_',
//	    ])
//	    ->execute();
//
//	  // Match both rows using a LIKE expression with two wildcards and a verbatim
//	  // backslash.
//	  $num_matches = $this->connection->select('test', 't')
//	    ->condition('name', 'abc%\\\\_', 'LIKE')
//	    ->countQuery()
//	    ->execute()
//	    ->fetchField();
//	  $this->assertSame('2', $num_matches, 'Found 2 records.');
//	  // Match only the former using a LIKE expression with no wildcards.
//	  $num_matches = $this->connection->select('test', 't')
//	    ->condition('name', $this->connection->escapeLike('abc%\_'), 'LIKE')
//	    ->countQuery()
//	    ->execute()
//	    ->fetchField();
//	  $this->assertSame('1', $num_matches, 'Found 1 record.');
//	}
func BasicSyntaxTest_testLikeBackslash(t *testing.T) {
	must(connection.Insert("test", nil).
		Fields(list("name"), nil).
		Values(arr("name", `abcde\f`)).
		Values(arr("name", `abc%\_`)).
		Execute(ctx))
	// Match both rows using a LIKE expression with two wildcards and a verbatim
	// backslash.
	q := connection.Select("test", "t", nil)
	must(q.Condition("name", `abc%\\_`, "LIKE"))
	numMatches := fetchFieldOf(t, execute(t, q.CountQuery()))
	assert.Same(t, "2", numMatches, "Found 2 records.")
	// Match only the former using a LIKE expression with no wildcards.
	q = connection.Select("test", "t", nil)
	must(q.Condition("name", db.EscapeLike(`abc%\_`), "LIKE"))
	numMatches = fetchFieldOf(t, execute(t, q.CountQuery()))
	assert.Same(t, "1", numMatches, "Found 1 record.")
}

// BasicSyntaxTest_testGetFullQualifiedTableName ports:
//
//	public function testGetFullQualifiedTableName(): void {
//	  $database = \Drupal::database();
//	  $num_matches = $database->select($database->getFullQualifiedTableName('test'), 't')
//	    ->countQuery()
//	    ->execute()
//	    ->fetchField();
//	  $this->assertSame('4', $num_matches, 'Found 4 records.');
//	}
func BasicSyntaxTest_testGetFullQualifiedTableName(t *testing.T) {
	database := connection
	numMatches := fetchFieldOf(t, execute(t, database.Select(database.FullQualifiedTableName("test"), "t", nil).CountQuery()))
	assert.Same(t, "4", numMatches, "Found 4 records.")
}
