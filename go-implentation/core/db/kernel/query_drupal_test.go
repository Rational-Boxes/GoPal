// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/QueryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// QueryTest_testArraySubstitution ports:
//
//	public function testArraySubstitution(): void {
//	  $names = $this->connection
//	    ->query('SELECT [name] FROM {test} WHERE [age] IN ( :ages[] ) ORDER BY [age]', [':ages[]' => [25, 26, 27]])
//	    ->fetchAll();
//	  $this->assertCount(3, $names, 'Correct number of names returned');
//
//	  $names = $this->connection
//	    ->query('SELECT [name] FROM {test} WHERE [age] IN ( :ages[] ) ORDER BY [age]', [':ages[]' => [25]])
//	    ->fetchAll();
//	  $this->assertCount(1, $names, 'Correct number of names returned');
//	}
func QueryTest_testArraySubstitution(t *testing.T) {
	names := fetchAll(t, query(t, "SELECT [name] FROM {test} WHERE [age] IN ( :ages[] ) ORDER BY [age]", arr(":ages[]", list(int64(25), int64(26), int64(27)))))
	assert.Len(t, 3, names, "Correct number of names returned")
	names = fetchAll(t, query(t, "SELECT [name] FROM {test} WHERE [age] IN ( :ages[] ) ORDER BY [age]", arr(":ages[]", list(int64(25)))))
	assert.Len(t, 1, names, "Correct number of names returned")
}

// QueryTest_testScalarSubstitution ports:
//
//	public function testScalarSubstitution(): void {
//	  try {
//	    $this->connection->query('SELECT [name] FROM {test} WHERE [age] IN ( :ages[] ) ORDER BY [age]', [':ages[]' => 25])->fetchAll();
//	    $this->fail('Array placeholder with scalar argument should result in an exception.');
//	  }
//	  catch (\Exception $e) {
//	    $this->assertInstanceOf(\InvalidArgumentException::class, $e);
//	  }
//
//	}
func QueryTest_testScalarSubstitution(t *testing.T) {
	_, err := connection.Query(ctx, "SELECT [name] FROM {test} WHERE [age] IN ( :ages[] ) ORDER BY [age]", arr(":ages[]", int64(25)), nil)
	assert.ErrorIs(t, err, db.ErrInvalidArgument, "Array placeholder with scalar argument should result in an exception.")
}

// QueryTest_testArrayArgumentsSQLInjection ports:
//
//	public function testArrayArgumentsSQLInjection(): void {
//	  // Attempt SQL injection and verify that it does not work.
//	  $condition = [
//	    "1 ;INSERT INTO {test} (name) VALUES ('test12345678'); -- " => '',
//	    '1' => '',
//	  ];
//	  try {
//	    $this->connection->query("SELECT * FROM {test} WHERE [name] = :name", [':name' => $condition])->fetchObject();
//	    $this->fail('SQL injection attempt via array arguments should result in a database exception.');
//	  }
//	  catch (\InvalidArgumentException) {
//	    // Expected exception; just continue testing.
//	  }
//
//	  // Test that the insert query that was used in the SQL injection attempt did
//	  // not result in a row being inserted in the database.
//	  $result = $this->connection->select('test')
//	    ->condition('name', 'test12345678')
//	    ->countQuery()
//	    ->execute()
//	    ->fetchField();
//	  $this->assertEquals(0, $result, 'SQL injection attempt did not result in a row being inserted in the database table.');
//	}
func QueryTest_testArrayArgumentsSQLInjection(t *testing.T) {
	// Attempt SQL injection and verify that it does not work.
	condition := arr(
		"1 ;INSERT INTO {test} (name) VALUES ('test12345678'); -- ", "",
		"1", "",
	)
	_, err := connection.Query(ctx, "SELECT * FROM {test} WHERE [name] = :name", arr(":name", condition), nil)
	assert.ErrorIs(t, err, db.ErrInvalidArgument, "SQL injection attempt via array arguments should result in a database exception.")
	// Test that the insert query that was used in the SQL injection attempt did
	// not result in a row being inserted in the database.
	q := connection.Select("test", "", nil)
	must(q.Condition("name", "test12345678", ""))
	result := fetchFieldOf(t, execute(t, q.CountQuery()))
	assertEquals(t, 0, result, "SQL injection attempt did not result in a row being inserted in the database table.")
}

// QueryTest_testConditionOperatorArgumentsSQLInjection ports:
//
//	public function testConditionOperatorArgumentsSQLInjection(): void {
//	  $injection = "IS NOT NULL) ;INSERT INTO {test} (name) VALUES ('test12345678'); -- ";
//
//	  try {
//	    $result = $this->connection->select('test', 't')
//	      ->fields('t')
//	      ->condition('name', 1, $injection)
//	      ->execute();
//	    $this->fail('Should not be able to attempt SQL injection via condition operator.');
//	  }
//	  catch (InvalidQueryException $e) {
//	    $this->assertSame("Invalid characters in query operator: $injection", $e->getMessage());
//	    // Expected exception; just continue testing.
//	  }
//
//	  // Test that the insert query that was used in the SQL injection attempt did
//	  // not result in a row being inserted in the database.
//	  $result = $this->connection->select('test')
//	    ->condition('name', 'test12345678')
//	    ->countQuery()
//	    ->execute()
//	    ->fetchField();
//	  $this->assertEquals(0, $result, 'SQL injection attempt did not result in a row being inserted in the database table.');
//
//	  // Attempt SQLi via union query with no unsafe characters.
//	  $this->enableModules(['user']);
//	  $this->installEntitySchema('user');
//	  $this->connection->insert('test')
//	    ->fields(['name' => '123456'])
//	    ->execute();
//	  $injection = "= 1 UNION ALL SELECT password FROM user WHERE uid =";
//
//	  try {
//	    $result = $this->connection->select('test', 't')
//	      ->fields('t', ['name', 'name'])
//	      ->condition('name', 1, $injection)
//	      ->execute();
//	    $this->fail('Should not be able to attempt SQL injection via operator.');
//	  }
//	  catch (InvalidQueryException $e) {
//	    $this->assertSame("Invalid characters in query operator: $injection", $e->getMessage());
//	    // Expected exception; just continue testing.
//	  }
//
//	  // Attempt SQLi via union query - uppercase tablename.
//	  $this->connection->insert('TEST_UPPERCASE')
//	    ->fields(['name' => 'secrets'])
//	    ->execute();
//	  $injection = "IS NOT NULL) UNION ALL SELECT name FROM {TEST_UPPERCASE} -- ";
//
//	  try {
//	    $result = $this->connection->select('test', 't')
//	      ->fields('t', ['name'])
//	      ->condition('name', 1, $injection)
//	      ->execute();
//	    $this->fail('Should not be able to attempt SQL injection via operator.');
//	  }
//	  catch (InvalidQueryException $e) {
//	    $this->assertSame("Invalid characters in query operator: $injection", $e->getMessage());
//	    // Expected exception; just continue testing.
//	  }
//	}
func QueryTest_testConditionOperatorArgumentsSQLInjection(t *testing.T) {
	// selectWithOperator is select('test', 't')->fields(...)->condition('name', 1, $injection)
	// ->execute(): the exception of the condition or of the execution.
	selectWithOperator := func(injection string, fields ...string) error {
		q := connection.Select("test", "t", nil).AddFields("t", fields...)
		if _, err := q.Condition("name", int64(1), injection); err != nil {
			return err
		}
		_, err := q.Execute(ctx)
		return err
	}
	injection := "IS NOT NULL) ;INSERT INTO {test} (name) VALUES ('test12345678'); -- "
	err := selectWithOperator(injection)
	if assert.ErrorIs(t, err, db.ErrInvalidQuery, "Should not be able to attempt SQL injection via condition operator.") {
		assert.Same(t, "Invalid characters in query operator: "+injection, err.Error())
	}
	// Test that the insert query that was used in the SQL injection attempt did
	// not result in a row being inserted in the database.
	q := connection.Select("test", "", nil)
	must(q.Condition("name", "test12345678", ""))
	result := fetchFieldOf(t, execute(t, q.CountQuery()))
	assertEquals(t, 0, result, "SQL injection attempt did not result in a row being inserted in the database table.")
	// Attempt SQLi via union query with no unsafe characters.
	// adapt: the user module and its entity schema are not ported; the operator is refused
	// before any SQL runs, so the user table the injection reads is never needed.
	must(connection.Insert("test", nil).Fields(arr("name", "123456"), nil).Execute(ctx))
	injection = "= 1 UNION ALL SELECT password FROM user WHERE uid ="
	err = selectWithOperator(injection, "name", "name")
	if assert.ErrorIs(t, err, db.ErrInvalidQuery, "Should not be able to attempt SQL injection via operator.") {
		assert.Same(t, "Invalid characters in query operator: "+injection, err.Error())
	}
	// Attempt SQLi via union query - uppercase tablename.
	must(connection.Insert("TEST_UPPERCASE", nil).Fields(arr("name", "secrets"), nil).Execute(ctx))
	injection = "IS NOT NULL) UNION ALL SELECT name FROM {TEST_UPPERCASE} -- "
	err = selectWithOperator(injection, "name")
	if assert.ErrorIs(t, err, db.ErrInvalidQuery, "Should not be able to attempt SQL injection via operator.") {
		assert.Same(t, "Invalid characters in query operator: "+injection, err.Error())
	}
}

// QueryTest_testNumericExpressionSubstitution ports:
//
//	public function testNumericExpressionSubstitution(): void {
//	  $count_expected = $this->connection->query('SELECT COUNT(*) + 3 FROM {test}')->fetchField();
//
//	  $count = $this->connection->query('SELECT COUNT(*) + :count FROM {test}', [
//	    ':count' => 3,
//	  ])->fetchField();
//	  $this->assertEquals($count_expected, $count);
//	}
func QueryTest_testNumericExpressionSubstitution(t *testing.T) {
	countExpected := fetchField(t, "SELECT COUNT(*) + 3 FROM {test}", nil)
	count := fetchField(t, "SELECT COUNT(*) + :count FROM {test}", arr(
		":count", int64(3),
	))
	assertEquals(t, countExpected, count)
}

// QueryTest_testQuotingIdentifiers ports:
//
//	public function testQuotingIdentifiers(): void {
//	  // Use the table named an ANSI SQL reserved word with a column that is as
//	  // well.
//	  $result = $this->connection->query('SELECT [update] FROM {select}')->fetchObject();
//	  $this->assertEquals('Update value 1', $result->update);
//	}
func QueryTest_testQuotingIdentifiers(t *testing.T) {
	// Use the table named an ANSI SQL reserved word with a column that is as
	// well.
	result := fetchObject(t, query(t, "SELECT [update] FROM {select}", nil))
	assertEquals(t, "Update value 1", prop(result, "update"))
}
