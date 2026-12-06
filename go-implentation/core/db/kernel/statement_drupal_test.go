// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/StatementTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// StatementTest_testRepeatedInsertStatementReuse ports:
//
//	public function testRepeatedInsertStatementReuse(): void {
//	  $num_records_before = $this->connection->select('test')->countQuery()->execute()->fetchField();
//
//	  $sql = "INSERT INTO {test} ([name], [age]) VALUES (:name, :age)";
//	  $args = [
//	    ':name' => 'Larry',
//	    ':age' => '30',
//	  ];
//	  $options = [
//	    'allow_square_brackets' => FALSE,
//	  ];
//
//	  $stmt = $this->connection->prepareStatement($sql, $options);
//	  $this->assertInstanceOf(StatementInterface::class, $stmt);
//	  $this->assertTrue($stmt->execute($args, $options));
//
//	  // We should be able to specify values in any order if named.
//	  $args = [
//	    ':age' => '31',
//	    ':name' => 'Curly',
//	  ];
//	  $this->assertTrue($stmt->execute($args, $options));
//
//	  $num_records_after = $this->connection->select('test')->countQuery()->execute()->fetchField();
//	  $this->assertEquals($num_records_before + 2, $num_records_after);
//	  $this->assertSame('30', $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Larry'])->fetchField());
//	  $this->assertSame('31', $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Curly'])->fetchField());
//	}
func StatementTest_testRepeatedInsertStatementReuse(t *testing.T) {
	testkit.TODO(t)
}

// StatementTest_testIteratedStatementFetch ports:
//
//	public function testIteratedStatementFetch(): void {
//	  $statement = $this->connection->query('SELECT * FROM {test}');
//
//	  foreach ($statement as $row) {
//	    $this->assertNotNull($row);
//	  }
//
//	  $this->assertSame([], $statement->fetchAll());
//	  $this->assertSame([], $statement->fetchAllKeyed());
//	  $this->assertSame([], $statement->fetchAllAssoc('age'));
//	  $this->assertSame([], $statement->fetchCol());
//
//	  $this->assertFalse($statement->fetch());
//	  $this->assertFalse($statement->fetchObject());
//	  $this->assertFalse($statement->fetchAssoc());
//	  $this->assertFalse($statement->fetchField());
//	}
func StatementTest_testIteratedStatementFetch(t *testing.T) {
	testkit.TODO(t)
}

// StatementTest_testPartiallyIteratedStatementFetchAll ports:
//
//	public function testPartiallyIteratedStatementFetchAll(): void {
//	  $statement = $this->connection->query('SELECT * FROM {test}');
//
//	  for ($i = 0; $i < 2; $i++) {
//	    $statement->fetch();
//	  }
//
//	  $expected = [
//	    0 => (object) [
//	      "id" => "3",
//	      "name" => "Ringo",
//	      "age" => "28",
//	      "job" => "Drummer",
//	    ],
//	    1 => (object) [
//	      "id" => "4",
//	      "name" => "Paul",
//	      "age" => "26",
//	      "job" => "Songwriter",
//	    ],
//	  ];
//
//	  $this->assertEquals($expected, $statement->fetchAll());
//	  $this->assertSame([], $statement->fetchAll());
//	}
func StatementTest_testPartiallyIteratedStatementFetchAll(t *testing.T) {
	testkit.TODO(t)
}

// StatementTest_testPartiallyIteratedStatementFetchAllKeyed ports:
//
//	public function testPartiallyIteratedStatementFetchAllKeyed(): void {
//	  $statement = $this->connection->query('SELECT * FROM {test}');
//
//	  for ($i = 0; $i < 2; $i++) {
//	    $statement->fetch();
//	  }
//
//	  $expected = [
//	    "3" => "Ringo",
//	    "4" => "Paul",
//	  ];
//
//	  $this->assertSame($expected, $statement->fetchAllKeyed());
//	  $this->assertSame([], $statement->fetchAllKeyed());
//	}
func StatementTest_testPartiallyIteratedStatementFetchAllKeyed(t *testing.T) {
	testkit.TODO(t)
}

// StatementTest_testPartiallyIteratedStatementFetchAllAssoc ports:
//
//	public function testPartiallyIteratedStatementFetchAllAssoc(): void {
//	  $statement = $this->connection->query('SELECT * FROM {test}');
//
//	  for ($i = 0; $i < 2; $i++) {
//	    $statement->fetch();
//	  }
//
//	  $expected = [
//	    "28" => (object) [
//	      "id" => "3",
//	      "name" => "Ringo",
//	      "age" => "28",
//	      "job" => "Drummer",
//	    ],
//	    "26" => (object) [
//	      "id" => "4",
//	      "name" => "Paul",
//	      "age" => "26",
//	      "job" => "Songwriter",
//	    ],
//	  ];
//
//	  $this->assertEquals($expected, $statement->fetchAllAssoc('age'));
//	  $this->assertSame([], $statement->fetchAllAssoc('age'));
//	}
func StatementTest_testPartiallyIteratedStatementFetchAllAssoc(t *testing.T) {
	testkit.TODO(t)
}

// StatementTest_testPartiallyIteratedStatementFetchCol ports:
//
//	public function testPartiallyIteratedStatementFetchCol(): void {
//	  $statement = $this->connection->query('SELECT * FROM {test}');
//
//	  for ($i = 0; $i < 2; $i++) {
//	    $statement->fetch();
//	  }
//
//	  $expected = ["3", "4"];
//
//	  $this->assertSame($expected, $statement->fetchCol());
//	  $this->assertSame([], $statement->fetchCol());
//	}
func StatementTest_testPartiallyIteratedStatementFetchCol(t *testing.T) {
	testkit.TODO(t)
}

// StatementTest_testStatementRewind ports:
//
//	public function testStatementRewind(): void {
//	  $statement = $this->connection->query('SELECT * FROM {test}');
//
//	  foreach ($statement as $row) {
//	    $this->assertNotNull($row);
//	  }
//
//	  // Trying to iterate through the same statement again should fail.
//	  $this->expectException(DatabaseExceptionWrapper::class);
//	  $this->expectExceptionMessage('Attempted rewinding a StatementInterface object when fetching has already started. Refactor your code to avoid rewinding statement objects.');
//	  foreach ($statement as $row) {
//	    $this->assertNotNull($row);
//	  }
//	}
func StatementTest_testStatementRewind(t *testing.T) {
	testkit.TODO(t)
}

// StatementTest_testEmptyStatementRewind ports:
//
//	public function testEmptyStatementRewind(): void {
//	  $statement = $this->connection->query('SELECT * FROM {test} WHERE 1 = 0');
//
//	  $count = 0;
//
//	  // phpcs:ignore DrupalPractice.CodeAnalysis.VariableAnalysis
//	  foreach ($statement as $row) {
//	    $count++;
//	  }
//	  // phpcs:ignore DrupalPractice.CodeAnalysis.VariableAnalysis
//	  foreach ($statement as $row) {
//	    $count++;
//	  }
//
//	  $this->assertEquals(0, $count);
//	}
func StatementTest_testEmptyStatementRewind(t *testing.T) {
	testkit.TODO(t)
}

// StatementTest_testStatementCountTwice ports:
//
//	public function testStatementCountTwice(): void {
//	  $statement = $this->connection->query('SELECT * FROM {test}');
//	  $rowCount = iterator_count($statement);
//	  $this->assertSame(4, $rowCount);
//
//	  $this->expectException(DatabaseExceptionWrapper::class);
//	  $this->expectExceptionMessage('Attempted rewinding a StatementInterface object when fetching has already started. Refactor your code to avoid rewinding statement objects.');
//	  iterator_count($statement);
//	}
func StatementTest_testStatementCountTwice(t *testing.T) {
	testkit.TODO(t)
}

// StatementTest_testEmptyStatementCountTwice ports:
//
//	public function testEmptyStatementCountTwice(): void {
//	  $statement = $this->connection->query('SELECT * FROM {test} WHERE 1 = 0');
//	  $rowCount = iterator_count($statement);
//	  $this->assertSame(0, $rowCount);
//	  $rowCount = iterator_count($statement);
//	  $this->assertSame(0, $rowCount);
//	}
func StatementTest_testEmptyStatementCountTwice(t *testing.T) {
	testkit.TODO(t)
}

// StatementTest_testStatementForeachTwice ports:
//
//	public function testStatementForeachTwice(): void {
//	  $statement = $this->connection->query('SELECT * FROM {test}');
//
//	  $count = 0;
//	  foreach ($statement as $row) {
//	    $count++;
//	    $this->assertNotNull($row);
//	    if ($count > 2) {
//	      break;
//	    }
//	  }
//	  $this->assertSame(3, $count);
//
//	  // Restart iterating through the same statement. The foreach loop will try
//	  // rewinding the statement which should fail, and the counter should not be
//	  // increased.
//	  $this->expectException(DatabaseExceptionWrapper::class);
//	  $this->expectExceptionMessage('Attempted rewinding a StatementInterface object when fetching has already started. Refactor your code to avoid rewinding statement objects.');
//	  foreach ($statement as $row) {
//	    // No-op.
//	  }
//	}
func StatementTest_testStatementForeachTwice(t *testing.T) {
	testkit.TODO(t)
}
