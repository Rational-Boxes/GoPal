// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/FetchLegacyTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FetchLegacyTest_testQueryFetchObject ports:
//
//	#[IgnoreDeprecations]
//	public function testQueryFetchObject(): void {
//	  $this->expectUserDeprecationMessage("Passing the 'fetch' key as an integer to \$options in query() is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Use a case of \Drupal\Core\Database\Statement\FetchAs enum instead. See https://www.drupal.org/node/3488338");
//	  $this->expectUserDeprecationMessage("Passing the 'fetch' key as an integer to \$options in prepareStatement() is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Use a case of \Drupal\Core\Database\Statement\FetchAs enum instead. See https://www.drupal.org/node/3488338");
//	  $this->expectUserDeprecationMessage("Passing the 'fetch' key as an integer to \$options in execute() is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Use a case of \Drupal\Core\Database\Statement\FetchAs enum instead. See https://www.drupal.org/node/3488338");
//	  $records = [];
//	  $result = $this->connection->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25], ['fetch' => \PDO::FETCH_OBJ]);
//	  foreach ($result as $record) {
//	    $records[] = $record;
//	    $this->assertIsObject($record);
//	    $this->assertSame('John', $record->name);
//	  }
//
//	  $this->assertCount(1, $records, 'There is only one record.');
//	}
func FetchLegacyTest_testQueryFetchObject(t *testing.T) {
	// adapt: Go has no integer fetch modes to deprecate; the PDO constant converts through
	// pdoToFetchAs(), as the deprecated code path does, without the deprecation messages.
	records := []any{}
	fetchMode := must(db.PDOToFetchAs(db.PDOFetchObj))
	result := must(connection.Query(ctx, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(25)), &db.QueryOptions{Fetch: fetchMode}))
	for _, record := range rows(t, result) {
		records = append(records, record)
		assert.True(t, isObject(record))
		assert.Same(t, "John", prop(record, "name"))
	}
	assert.Len(t, 1, records, "There is only one record.")
}

// FetchLegacyTest_testQueryFetchArray ports:
//
//	#[IgnoreDeprecations]
//	public function testQueryFetchArray(): void {
//	  $this->expectUserDeprecationMessage("Passing the 'fetch' key as an integer to \$options in query() is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Use a case of \Drupal\Core\Database\Statement\FetchAs enum instead. See https://www.drupal.org/node/3488338");
//	  $this->expectUserDeprecationMessage("Passing the 'fetch' key as an integer to \$options in prepareStatement() is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Use a case of \Drupal\Core\Database\Statement\FetchAs enum instead. See https://www.drupal.org/node/3488338");
//	  $this->expectUserDeprecationMessage("Passing the 'fetch' key as an integer to \$options in execute() is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Use a case of \Drupal\Core\Database\Statement\FetchAs enum instead. See https://www.drupal.org/node/3488338");
//	  $records = [];
//	  $result = $this->connection->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25], ['fetch' => \PDO::FETCH_ASSOC]);
//	  foreach ($result as $record) {
//	    $records[] = $record;
//	    $this->assertIsArray($record);
//	    $this->assertArrayHasKey('name', $record);
//	    $this->assertSame('John', $record['name']);
//	  }
//
//	  $this->assertCount(1, $records, 'There is only one record.');
//	}
func FetchLegacyTest_testQueryFetchArray(t *testing.T) {
	// adapt: Go has no integer fetch modes to deprecate; the PDO constant converts through
	// pdoToFetchAs(), as the deprecated code path does, without the deprecation messages.
	records := []any{}
	fetchMode := must(db.PDOToFetchAs(db.PDOFetchAssoc))
	result := must(connection.Query(ctx, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(25)), &db.QueryOptions{Fetch: fetchMode}))
	for _, record := range rows(t, result) {
		records = append(records, record)
		row, isArray := record.(*phparray.Array)
		if assert.True(t, isArray) {
			assert.True(t, row.Has("name"))
			assert.Same(t, "John", row.Value("name"))
		}
	}
	assert.Len(t, 1, records, "There is only one record.")
}

// FetchLegacyTest_testQueryFetchNum ports:
//
//	#[IgnoreDeprecations]
//	public function testQueryFetchNum(): void {
//	  $this->expectUserDeprecationMessage("Passing the 'fetch' key as an integer to \$options in query() is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Use a case of \Drupal\Core\Database\Statement\FetchAs enum instead. See https://www.drupal.org/node/3488338");
//	  $this->expectUserDeprecationMessage("Passing the 'fetch' key as an integer to \$options in prepareStatement() is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Use a case of \Drupal\Core\Database\Statement\FetchAs enum instead. See https://www.drupal.org/node/3488338");
//	  $this->expectUserDeprecationMessage("Passing the 'fetch' key as an integer to \$options in execute() is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Use a case of \Drupal\Core\Database\Statement\FetchAs enum instead. See https://www.drupal.org/node/3488338");
//	  $records = [];
//	  $result = $this->connection->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25], ['fetch' => \PDO::FETCH_NUM]);
//	  foreach ($result as $record) {
//	    $records[] = $record;
//	    $this->assertIsArray($record);
//	    $this->assertArrayHasKey(0, $record);
//	    $this->assertSame('John', $record[0]);
//	  }
//
//	  $this->assertCount(1, $records, 'There is only one record');
//	}
func FetchLegacyTest_testQueryFetchNum(t *testing.T) {
	// adapt: Go has no integer fetch modes to deprecate; the PDO constant converts through
	// pdoToFetchAs(), as the deprecated code path does, without the deprecation messages.
	records := []any{}
	fetchMode := must(db.PDOToFetchAs(db.PDOFetchNum))
	result := must(connection.Query(ctx, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(25)), &db.QueryOptions{Fetch: fetchMode}))
	for _, record := range rows(t, result) {
		records = append(records, record)
		row, isArray := record.([]any)
		if assert.True(t, isArray) && assert.True(t, len(row) > 0) {
			assert.Same(t, "John", row[0])
		}
	}
	assert.Len(t, 1, records, "There is only one record")
}

// FetchLegacyTest_testQueryFetchAllColumn ports:
//
//	#[IgnoreDeprecations]
//	public function testQueryFetchAllColumn(): void {
//	  $this->expectUserDeprecationMessage("Passing the \$mode argument as an integer to fetchAll() is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Use a case of \Drupal\Core\Database\Statement\FetchAs enum instead. See https://www.drupal.org/node/3488338");
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'name');
//	  $query->orderBy('name');
//	  $query_result = $query->execute()->fetchAll(\PDO::FETCH_COLUMN);
//
//	  $expected_result = ['George', 'John', 'Paul', 'Ringo'];
//	  $this->assertEquals($expected_result, $query_result, 'Returned the correct result.');
//	}
func FetchLegacyTest_testQueryFetchAllColumn(t *testing.T) {
	// adapt: Go has no integer fetch modes to deprecate; the PDO constant converts through
	// pdoToFetchAs(), as the deprecated code path does, without the deprecation message.
	query := connection.Select("test", "", nil)
	query.AddField("test", "name", "")
	query.OrderBy("name", "")
	fetchMode := must(db.PDOToFetchAs(db.PDOFetchColumn))
	queryResult := must(execute(t, query).FetchAll(&fetchMode, -1, nil))
	expectedResult := []any{"George", "John", "Paul", "Ringo"}
	assert.Equal(t, expectedResult, queryResult, "Returned the correct result.")
}

// FetchLegacyTest_testQueryFetchAllAssoc ports:
//
//	#[IgnoreDeprecations]
//	public function testQueryFetchAllAssoc(): void {
//	  $this->expectUserDeprecationMessage("Passing the \$fetch argument as an integer to fetchAllAssoc() is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Use a case of \Drupal\Core\Database\Statement\FetchAs enum instead. See https://www.drupal.org/node/3488338");
//	  $expected_result = [
//	    "Singer" => [
//	      "id" => "2",
//	      "name" => "George",
//	      "age" => "27",
//	      "job" => "Singer",
//	    ],
//	    "Drummer" => [
//	      "id" => "3",
//	      "name" => "Ringo",
//	      "age" => "28",
//	      "job" => "Drummer",
//	    ],
//	  ];
//
//	  $statement = $this->connection->query('SELECT * FROM {test} WHERE [age] > :age', [':age' => 26]);
//	  $result = $statement->fetchAllAssoc('job', \PDO::FETCH_ASSOC);
//	  $this->assertSame($expected_result, $result);
//
//	  $statement = $this->connection->query('SELECT * FROM {test} WHERE [age] > :age', [':age' => 26]);
//	  $result = $statement->fetchAllAssoc('job', \PDO::FETCH_OBJ);
//	  $this->assertEquals((object) $expected_result['Singer'], $result['Singer']);
//	  $this->assertEquals((object) $expected_result['Drummer'], $result['Drummer']);
//	}
func FetchLegacyTest_testQueryFetchAllAssoc(t *testing.T) {
	// adapt: Go has no integer fetch modes to deprecate; the PDO constant converts through
	// pdoToFetchAs(), as the deprecated code path does, without the deprecation message.
	expectedResult := arr(
		"Singer", arr(
			"id", "2",
			"name", "George",
			"age", "27",
			"job", "Singer",
		),
		"Drummer", arr(
			"id", "3",
			"name", "Ringo",
			"age", "28",
			"job", "Drummer",
		),
	)
	statement := query(t, "SELECT * FROM {test} WHERE [age] > :age", arr(":age", int64(26)))
	fetchMode := must(db.PDOToFetchAs(db.PDOFetchAssoc))
	result := must(statement.FetchAllAssoc("job", &fetchMode))
	assert.Same(t, expectedResult, result)
	statement = query(t, "SELECT * FROM {test} WHERE [age] > :age", arr(":age", int64(26)))
	fetchMode = must(db.PDOToFetchAs(db.PDOFetchObj))
	result = must(statement.FetchAllAssoc("job", &fetchMode))
	assertEquals(t, expectedResult.Value("Singer"), result.Value("Singer"))
	assertEquals(t, expectedResult.Value("Drummer"), result.Value("Drummer"))
}

// FetchLegacyTest_testQueryFetchColumn ports:
//
//	#[IgnoreDeprecations]
//	public function testQueryFetchColumn(): void {
//	  $statement = $this->connection
//	    ->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25]);
//	  $statement->setFetchMode(\PDO::FETCH_COLUMN, 0);
//	  $this->assertSame('John', $statement->fetch());
//	}
func FetchLegacyTest_testQueryFetchColumn(t *testing.T) {
	statement := query(t, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(25)))
	must(0, statement.SetFetchModePDO(db.PDOFetchColumn, 0, nil))
	assert.Same(t, "John", fetch(t, statement))
}

// FetchLegacyTest_testQueryFetchColumnOutOfRange ports:
//
//	#[IgnoreDeprecations]
//	public function testQueryFetchColumnOutOfRange(): void {
//	  $this->expectException(\ValueError::class);
//	  $this->expectExceptionMessage('Invalid column index');
//	  $statement = $this->connection
//	    ->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25]);
//	  $statement->setFetchMode(\PDO::FETCH_COLUMN, 200);
//	  $statement->fetch();
//	}
func FetchLegacyTest_testQueryFetchColumnOutOfRange(t *testing.T) {
	// adapt: \ValueError is the ErrInvalidColumn sentinel.
	statement := query(t, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(25)))
	must(0, statement.SetFetchModePDO(db.PDOFetchColumn, 200, nil))
	_, _, err := statement.Fetch(nil)
	assert.ErrorIs(t, err, db.ErrInvalidColumn)
	assert.ErrorContains(t, err, "Invalid column index")
}
