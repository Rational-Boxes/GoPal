// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/StatementTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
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
	numRecordsBefore := fetchFieldOf(t, execute(t, connection.Select("test", "", nil).CountQuery()))
	sql := "INSERT INTO {test} ([name], [age]) VALUES (:name, :age)"
	args := arr(
		":name", "Larry",
		":age", "30",
	)
	options := db.QueryOptions{
		AllowSquareBrackets: false,
	}
	stmt := must(connection.PrepareStatement(ctx, sql, options, false))
	assert.True(t, stmt != nil)
	assert.NoError(t, stmt.Execute(ctx, args))
	// We should be able to specify values in any order if named.
	args = arr(
		":age", "31",
		":name", "Curly",
	)
	assert.NoError(t, stmt.Execute(ctx, args))
	numRecordsAfter := fetchFieldOf(t, execute(t, connection.Select("test", "", nil).CountQuery()))
	assertEquals(t, phparray.ToInt(numRecordsBefore)+2, numRecordsAfter)
	assert.Same(t, "30", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Larry")))
	assert.Same(t, "31", fetchField(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Curly")))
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
	statement := query(t, "SELECT * FROM {test}", nil)
	for _, row := range rows(t, statement) {
		assert.True(t, row != nil)
	}
	assert.Same(t, []any{}, fetchAll(t, statement))
	assert.Same(t, arr(), must(statement.FetchAllKeyed(0, 1)))
	assert.Same(t, arr(), must(statement.FetchAllAssoc("age", nil)))
	assert.Same(t, []any{}, fetchCol(t, statement))
	assert.Same(t, false, fetch(t, statement))
	assert.Same(t, false, fetchObject(t, statement))
	_, ok, err := statement.FetchAssoc()
	assert.NoError(t, err)
	assert.False(t, ok)
	assert.Same(t, false, fetchFieldOf(t, statement))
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
	statement := query(t, "SELECT * FROM {test}", nil)
	for i := 0; i < 2; i++ {
		fetch(t, statement)
	}
	expected := []any{
		arr(
			"id", "3",
			"name", "Ringo",
			"age", "28",
			"job", "Drummer",
		),
		arr(
			"id", "4",
			"name", "Paul",
			"age", "26",
			"job", "Songwriter",
		),
	}
	assert.Equal(t, list(expected...), list(fetchAll(t, statement)...))
	assert.Same(t, []any{}, fetchAll(t, statement))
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
	statement := query(t, "SELECT * FROM {test}", nil)
	for i := 0; i < 2; i++ {
		fetch(t, statement)
	}
	expected := arr(
		"3", "Ringo",
		"4", "Paul",
	)
	assert.Same(t, expected, must(statement.FetchAllKeyed(0, 1)))
	assert.Same(t, arr(), must(statement.FetchAllKeyed(0, 1)))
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
	statement := query(t, "SELECT * FROM {test}", nil)
	for i := 0; i < 2; i++ {
		fetch(t, statement)
	}
	expected := arr(
		"28", arr(
			"id", "3",
			"name", "Ringo",
			"age", "28",
			"job", "Drummer",
		),
		"26", arr(
			"id", "4",
			"name", "Paul",
			"age", "26",
			"job", "Songwriter",
		),
	)
	assert.Equal(t, expected, must(statement.FetchAllAssoc("age", nil)))
	assert.Same(t, arr(), must(statement.FetchAllAssoc("age", nil)))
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
	statement := query(t, "SELECT * FROM {test}", nil)
	for i := 0; i < 2; i++ {
		fetch(t, statement)
	}
	expected := []any{"3", "4"}
	assert.Same(t, expected, fetchCol(t, statement))
	assert.Same(t, []any{}, fetchCol(t, statement))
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
	statement := query(t, "SELECT * FROM {test}", nil)
	for _, row := range rows(t, statement) {
		assert.True(t, row != nil)
	}
	// Trying to iterate through the same statement again should fail.
	err := statement.Each(func(_ int, row any) bool {
		assert.True(t, row != nil)
		return true
	})
	assert.ErrorIs(t, err, db.ErrDatabase)
	assert.ErrorContains(t, err, "Attempted rewinding a StatementInterface object when fetching has already started. Refactor your code to avoid rewinding statement objects.")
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
	statement := query(t, "SELECT * FROM {test} WHERE 1 = 0", nil)
	count := 0
	count += len(rows(t, statement))
	count += len(rows(t, statement))
	assertEquals(t, 0, count)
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
	statement := query(t, "SELECT * FROM {test}", nil)
	rowCount := len(rows(t, statement))
	assert.Same(t, 4, rowCount)
	err := statement.Each(func(int, any) bool { return true })
	assert.ErrorIs(t, err, db.ErrDatabase)
	assert.ErrorContains(t, err, "Attempted rewinding a StatementInterface object when fetching has already started. Refactor your code to avoid rewinding statement objects.")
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
	statement := query(t, "SELECT * FROM {test} WHERE 1 = 0", nil)
	rowCount := len(rows(t, statement))
	assert.Same(t, 0, rowCount)
	rowCount = len(rows(t, statement))
	assert.Same(t, 0, rowCount)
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
	statement := query(t, "SELECT * FROM {test}", nil)
	count := 0
	must(0, statement.Each(func(_ int, row any) bool {
		count++
		assert.True(t, row != nil)
		return count <= 2
	}))
	assert.Same(t, 3, count)
	// Restart iterating through the same statement. The foreach loop will try
	// rewinding the statement which should fail, and the counter should not be
	// increased.
	err := statement.Each(func(int, any) bool { return true })
	assert.ErrorIs(t, err, db.ErrDatabase)
	assert.ErrorContains(t, err, "Attempted rewinding a StatementInterface object when fetching has already started. Refactor your code to avoid rewinding statement objects.")
}
