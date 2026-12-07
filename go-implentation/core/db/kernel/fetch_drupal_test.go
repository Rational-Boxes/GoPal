// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/FetchTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"errors"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FetchTest_testQueryFetchDefault ports:
//
//	public function testQueryFetchDefault(): void {
//	  $records = [];
//	  $result = $this->connection->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25]);
//	  $this->assertInstanceOf(StatementInterface::class, $result);
//	  foreach ($result as $record) {
//	    $records[] = $record;
//	    $this->assertIsObject($record);
//	    $this->assertSame('John', $record->name);
//	  }
//
//	  $this->assertCount(1, $records, 'There is only one record.');
//	}
func FetchTest_testQueryFetchDefault(t *testing.T) {
	records := []any{}
	result := query(t, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(25)))
	assert.True(t, result != nil)
	for _, record := range rows(t, result) {
		records = append(records, record)
		assert.True(t, isObject(record))
		assert.Same(t, "John", prop(record, "name"))
	}
	assert.Len(t, 1, records, "There is only one record.")
}

// FetchTest_testQueryFetchColumn ports:
//
//	public function testQueryFetchColumn(): void {
//	  $statement = $this->connection
//	    ->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25]);
//	  $statement->setFetchMode(FetchAs::Column, 0);
//	  $this->assertSame('John', $statement->fetch());
//	}
func FetchTest_testQueryFetchColumn(t *testing.T) {
	statement := query(t, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(25)))
	statement.SetFetchMode(db.FetchColumn, 0, nil)
	assert.Same(t, "John", fetch(t, statement))
}

// FetchTest_testQueryFetchColumnOutOfRange ports:
//
//	public function testQueryFetchColumnOutOfRange(): void {
//	  $this->expectException(\ValueError::class);
//	  $this->expectExceptionMessage('Invalid column index');
//	  $statement = $this->connection
//	    ->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25]);
//	  $statement->setFetchMode(FetchAs::Column, 200);
//	  $statement->fetch();
//	}
func FetchTest_testQueryFetchColumnOutOfRange(t *testing.T) {
	// adapt: \ValueError is the ErrInvalidColumn sentinel.
	statement := query(t, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(25)))
	statement.SetFetchMode(db.FetchColumn, 200, nil)
	_, _, err := statement.Fetch(nil)
	assert.ErrorIs(t, err, db.ErrInvalidColumn)
	assert.ErrorContains(t, err, "Invalid column index")
}

// FetchTest_testQueryFetchObject ports:
//
//	public function testQueryFetchObject(): void {
//	  $records = [];
//	  $result = $this->connection->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25], ['fetch' => FetchAs::Object]);
//	  foreach ($result as $record) {
//	    $records[] = $record;
//	    $this->assertIsObject($record);
//	    $this->assertSame('John', $record->name);
//	  }
//
//	  $this->assertCount(1, $records, 'There is only one record.');
//	}
func FetchTest_testQueryFetchObject(t *testing.T) {
	records := []any{}
	result := must(connection.Query(ctx, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(25)), &db.QueryOptions{Fetch: db.FetchObject}))
	for _, record := range rows(t, result) {
		records = append(records, record)
		assert.True(t, isObject(record))
		assert.Same(t, "John", prop(record, "name"))
	}
	assert.Len(t, 1, records, "There is only one record.")
}

// FetchTest_testQueryFetchArray ports:
//
//	public function testQueryFetchArray(): void {
//	  $records = [];
//	  $result = $this->connection->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25], ['fetch' => FetchAs::Associative]);
//	  foreach ($result as $record) {
//	    $records[] = $record;
//	    $this->assertIsArray($record);
//	    $this->assertArrayHasKey('name', $record);
//	    $this->assertSame('John', $record['name']);
//	  }
//
//	  $this->assertCount(1, $records, 'There is only one record.');
//	}
func FetchTest_testQueryFetchArray(t *testing.T) {
	records := []any{}
	result := must(connection.Query(ctx, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(25)), &db.QueryOptions{Fetch: db.FetchAssociative}))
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

// FetchTest_testQueryFetchClass ports:
//
//	public function testQueryFetchClass(): void {
//	  $records = [];
//	  $result = $this->connection->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25], ['fetch' => FakeRecord::class]);
//	  foreach ($result as $record) {
//	    $records[] = $record;
//	    $this->assertInstanceOf(FakeRecord::class, $record);
//	    $this->assertSame('John', $record->name);
//	  }
//
//	  $this->assertCount(1, $records, 'There is only one record.');
//	}
func FetchTest_testQueryFetchClass(t *testing.T) {
	records := []any{}
	result := must(connection.Query(ctx, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(25)), &db.QueryOptions{FetchClass: newFakeRecord}))
	for _, record := range rows(t, result) {
		records = append(records, record)
		r, isFakeRecord := record.(*FakeRecord)
		if assert.True(t, isFakeRecord) {
			assert.Same(t, "John", r.Name)
		}
	}
	assert.Len(t, 1, records, "There is only one record.")
}

// FetchTest_testQueryFetchObjectClass ports:
//
//	public function testQueryFetchObjectClass(): void {
//	  $records = 0;
//	  $query = $this->connection->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25]);
//	  while ($result = $query->fetchObject(FakeRecord::class, [1])) {
//	    $records += 1;
//	    $this->assertInstanceOf(FakeRecord::class, $result);
//	    $this->assertSame('John', $result->name, '25 year old is John.');
//	    $this->assertSame(1, $result->fakeArg, 'The record has received an argument through its constructor.');
//	  }
//	  $this->assertSame(1, $records, 'There is only one record.');
//	}
func FetchTest_testQueryFetchObjectClass(t *testing.T) {
	records := int64(0)
	query := query(t, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(25)))
	for {
		result, ok, err := query.FetchObject(newFakeRecord, []any{int64(1)})
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			break
		}
		records += 1
		r, isFakeRecord := result.(*FakeRecord)
		if assert.True(t, isFakeRecord) {
			assert.Same(t, "John", r.Name, "25 year old is John.")
			assert.Same(t, int64(1), r.FakeArg, "The record has received an argument through its constructor.")
		}
	}
	assert.Same(t, int64(1), records, "There is only one record.")
}

// FetchTest_testQueryFetchObjectClassNoConstructorArgs ports:
//
//	public function testQueryFetchObjectClassNoConstructorArgs(): void {
//	  $records = 0;
//	  $query = $this->connection->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25]);
//	  while ($result = $query->fetchObject(FakeRecord::class)) {
//	    $records += 1;
//	    $this->assertInstanceOf(FakeRecord::class, $result);
//	    $this->assertSame('John', $result->name);
//	    $this->assertSame(0, $result->fakeArg);
//	  }
//	  $this->assertSame(1, $records);
//	}
func FetchTest_testQueryFetchObjectClassNoConstructorArgs(t *testing.T) {
	records := int64(0)
	query := query(t, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(25)))
	for {
		result, ok, err := query.FetchObject(newFakeRecord, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			break
		}
		records += 1
		r, isFakeRecord := result.(*FakeRecord)
		if assert.True(t, isFakeRecord) {
			assert.Same(t, "John", r.Name)
			assert.Same(t, int64(0), r.FakeArg)
		}
	}
	assert.Same(t, int64(1), records)
}

// FetchTest_testQueryFetchNum ports:
//
//	public function testQueryFetchNum(): void {
//	  $records = [];
//	  $result = $this->connection->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25], ['fetch' => FetchAs::List]);
//	  foreach ($result as $record) {
//	    $records[] = $record;
//	    $this->assertIsArray($record);
//	    $this->assertArrayHasKey(0, $record);
//	    $this->assertSame('John', $record[0]);
//	  }
//
//	  $this->assertCount(1, $records, 'There is only one record');
//	}
func FetchTest_testQueryFetchNum(t *testing.T) {
	records := []any{}
	result := must(connection.Query(ctx, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(25)), &db.QueryOptions{Fetch: db.FetchList}))
	for _, record := range rows(t, result) {
		records = append(records, record)
		row, isArray := record.([]any)
		if assert.True(t, isArray) && assert.True(t, len(row) > 0) {
			assert.Same(t, "John", row[0])
		}
	}
	assert.Len(t, 1, records, "There is only one record")
}

// FetchTest_testQueryFetchAllColumn ports:
//
//	public function testQueryFetchAllColumn(): void {
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'name');
//	  $query->orderBy('name');
//	  $query_result = $query->execute()->fetchAll(FetchAs::Column);
//
//	  $expected_result = ['George', 'John', 'Paul', 'Ringo'];
//	  $this->assertEquals($expected_result, $query_result, 'Returned the correct result.');
//	}
func FetchTest_testQueryFetchAllColumn(t *testing.T) {
	query := connection.Select("test", "", nil)
	query.AddField("test", "name", "")
	query.OrderBy("name", "")
	fetchMode := db.FetchColumn
	queryResult := must(execute(t, query).FetchAll(&fetchMode, -1, nil))
	expectedResult := []any{"George", "John", "Paul", "Ringo"}
	assert.Equal(t, expectedResult, queryResult, "Returned the correct result.")
}

// FetchTest_testQueryFetchAllAsClassInstances ports:
//
//	public function testQueryFetchAllAsClassInstances(): void {
//	  $query = $this->connection->select(table: 'test', options: ['fetch' => FakeRecord::class]);
//	  $query->addField('test', 'name');
//	  $query->orderBy('name');
//	  $query_result = $query->execute()->fetchAll();
//
//	  $this->assertContainsOnlyInstancesOf(FakeRecord::class, $query_result);
//	  $names = array_map(fn(FakeRecord $record) => $record->name, $query_result);
//	  $expected_names = ['George', 'John', 'Paul', 'Ringo'];
//	  $this->assertEquals($expected_names, $names);
//	}
func FetchTest_testQueryFetchAllAsClassInstances(t *testing.T) {
	query := connection.Select("test", "", arr("fetch", db.ClassBuilder(newFakeRecord)))
	query.AddField("test", "name", "")
	query.OrderBy("name", "")
	queryResult := fetchAll(t, execute(t, query))
	names := []any{}
	for _, record := range queryResult {
		r, isFakeRecord := record.(*FakeRecord)
		if !assert.True(t, isFakeRecord) {
			return
		}
		names = append(names, r.Name)
	}
	expectedNames := []any{"George", "John", "Paul", "Ringo"}
	assert.Equal(t, expectedNames, names)
}

// FetchTest_testQueryFetchAllAsFetchModeClassInstances ports:
//
//	public function testQueryFetchAllAsFetchModeClassInstances(): void {
//	  $query = $this->connection->query('SELECT [name] FROM {test} ORDER BY [name]');
//	  $query->setFetchMode(FetchAs::ClassObject, FakeRecord::class, [
//	    // Test custom constructor arguments.
//	    'fakeArg' => 10,
//	  ]);
//
//	  $query_result = $query->fetchAll();
//
//	  $arrayed = array_map(fn (FakeRecord $record) => \get_object_vars($record), $query_result);
//	  $this->assertEquals(['George', 'John', 'Paul', 'Ringo'], array_column($arrayed, 'name'));
//	  $this->assertEquals([10, 10, 10, 10], array_column($arrayed, 'fakeArg'));
//	}
func FetchTest_testQueryFetchAllAsFetchModeClassInstances(t *testing.T) {
	query := query(t, "SELECT [name] FROM {test} ORDER BY [name]", nil)
	// adapt: the named constructor argument 'fakeArg' => 10 is passed by position.
	query.SetFetchMode(db.FetchClassObject, db.ClassBuilder(newFakeRecord), []any{
		// Test custom constructor arguments.
		int64(10),
	})
	queryResult := fetchAll(t, query)
	var names, fakeArgs []any
	for _, record := range queryResult {
		r, isFakeRecord := record.(*FakeRecord)
		if !assert.True(t, isFakeRecord) {
			return
		}
		names = append(names, r.Name)
		fakeArgs = append(fakeArgs, r.FakeArg)
	}
	assert.Equal(t, []any{"George", "John", "Paul", "Ringo"}, names)
	assert.Equal(t, []any{int64(10), int64(10), int64(10), int64(10)}, fakeArgs)
}

// FetchTest_testQueryFetchCol ports:
//
//	public function testQueryFetchCol(): void {
//	  $result = $this->connection->query('SELECT [name] FROM {test} WHERE [age] > :age', [':age' => 25]);
//	  $column = $result->fetchCol();
//	  $this->assertCount(3, $column, 'fetchCol() returns the right number of records.');
//
//	  $result = $this->connection->query('SELECT [name] FROM {test} WHERE [age] > :age', [':age' => 25]);
//	  $i = 0;
//	  foreach ($result as $record) {
//	    $this->assertSame($column[$i++], $record->name, 'Column matches direct access.');
//	  }
//	}
func FetchTest_testQueryFetchCol(t *testing.T) {
	result := query(t, "SELECT [name] FROM {test} WHERE [age] > :age", arr(":age", int64(25)))
	column := fetchCol(t, result)
	assert.Len(t, 3, column, "fetchCol() returns the right number of records.")
	result = query(t, "SELECT [name] FROM {test} WHERE [age] > :age", arr(":age", int64(25)))
	i := 0
	for _, record := range rows(t, result) {
		assert.Same(t, column[i], prop(record, "name"), "Column matches direct access.")
		i++
	}
}

// FetchTest_testQueryFetchColEdgeCases ports:
//
//	public function testQueryFetchColEdgeCases(): void {
//	  $this->connection->insert('test_null')
//	    ->fields([
//	      'name' => 'Foo',
//	      'age' => 0,
//	    ])
//	    ->execute();
//
//	  $this->connection->insert('test_null')
//	    ->fields([
//	      'name' => 'Bar',
//	      'age' => NULL,
//	    ])
//	    ->execute();
//
//	  $this->connection->insert('test_null')
//	    ->fields([
//	      'name' => 'Qux',
//	      'age' => (int) FALSE,
//	    ])
//	    ->execute();
//
//	  $statement = $this->connection->select('test_null')
//	    ->fields('test_null', ['age'])
//	    ->orderBy('id')
//	    ->execute();
//
//	  $this->assertSame(['0', NULL, '0'], $statement->fetchCol());
//
//	  // Additional fetch returns FALSE since the result set is finished.
//	  $this->assertFalse($statement->fetchField());
//	}
func FetchTest_testQueryFetchColEdgeCases(t *testing.T) {
	must(connection.Insert("test_null", nil).Fields(arr("name", "Foo", "age", int64(0)), nil).Execute(ctx))
	must(connection.Insert("test_null", nil).Fields(arr("name", "Bar", "age", nil), nil).Execute(ctx))
	must(connection.Insert("test_null", nil).Fields(arr("name", "Qux", "age", phparray.ToInt(false)), nil).Execute(ctx))
	q := connection.Select("test_null", "", nil).AddFields("test_null", "age")
	q.OrderBy("id", "")
	statement := execute(t, q)
	assert.Same(t, []any{"0", nil, "0"}, fetchCol(t, statement))
	// Additional fetch returns FALSE since the result set is finished.
	assert.Same(t, false, fetchFieldOf(t, statement))
}

// FetchTest_testQueryFetchColIndexOutOfRange ports:
//
//	public function testQueryFetchColIndexOutOfRange(): void {
//	  $this->expectException(\ValueError::class);
//	  $this->expectExceptionMessage('Invalid column index');
//	  $this->connection
//	    ->query('SELECT [name] FROM {test} WHERE [age] > :age', [':age' => 25])
//	    ->fetchCol(200);
//	}
func FetchTest_testQueryFetchColIndexOutOfRange(t *testing.T) {
	// adapt: \ValueError is the ErrInvalidColumn sentinel.
	_, err := query(t, "SELECT [name] FROM {test} WHERE [age] > :age", arr(":age", int64(25))).FetchCol(200)
	assert.ErrorIs(t, err, db.ErrInvalidColumn)
	assert.ErrorContains(t, err, "Invalid column index")
}

// FetchTest_testQueryFetchColIndexOutOfRangeOnEmptyResultSet ports:
//
//	public function testQueryFetchColIndexOutOfRangeOnEmptyResultSet(): void {
//	  $this->assertSame([], $this->connection
//	    ->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 255])
//	    ->fetchCol(200));
//	}
func FetchTest_testQueryFetchColIndexOutOfRangeOnEmptyResultSet(t *testing.T) {
	assert.Same(t, []any{}, must(query(t, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(255))).FetchCol(200)))
}

// FetchTest_testQueryFetchAllAssoc ports:
//
//	public function testQueryFetchAllAssoc(): void {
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
//	  $result = $statement->fetchAllAssoc('job', FetchAs::Associative);
//	  $this->assertSame($expected_result, $result);
//
//	  $statement = $this->connection->query('SELECT * FROM {test} WHERE [age] > :age', [':age' => 26]);
//	  $result = $statement->fetchAllAssoc('job', FetchAs::Object);
//	  $this->assertEquals((object) $expected_result['Singer'], $result['Singer']);
//	  $this->assertEquals((object) $expected_result['Drummer'], $result['Drummer']);
//	}
func FetchTest_testQueryFetchAllAssoc(t *testing.T) {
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
	fetchMode := db.FetchAssociative
	result := must(statement.FetchAllAssoc("job", &fetchMode))
	assert.Same(t, expectedResult, result)
	statement = query(t, "SELECT * FROM {test} WHERE [age] > :age", arr(":age", int64(26)))
	fetchMode = db.FetchObject
	result = must(statement.FetchAllAssoc("job", &fetchMode))
	assertEquals(t, expectedResult.Value("Singer"), result.Value("Singer"))
	assertEquals(t, expectedResult.Value("Drummer"), result.Value("Drummer"))
}

// FetchTest_testQueryFetchField ports:
//
//	public function testQueryFetchField(): void {
//	  $this->connection->insert('test')
//	    ->fields([
//	      'name' => 'Foo',
//	      'age' => 0,
//	      'job' => 'Dummy',
//	    ])
//	    ->execute();
//
//	  $this->connection->insert('test')
//	    ->fields([
//	      'name' => 'Kurt',
//	      'age' => 27,
//	      'job' => 'Singer',
//	    ])
//	    ->execute();
//
//	  $expectedResults = ['25', '27', '28', '26', '0', '27'];
//
//	  $statement = $this->connection->select('test')
//	    ->fields('test', ['age'])
//	    ->orderBy('id')
//	    ->execute();
//
//	  $actualResults = [];
//	  while (TRUE) {
//	    $result = $statement->fetchField();
//	    if ($result === FALSE) {
//	      break;
//	    }
//	    $this->assertIsNumeric($result);
//	    $actualResults[] = $result;
//	  }
//
//	  $this->assertSame($expectedResults, $actualResults);
//	}
func FetchTest_testQueryFetchField(t *testing.T) {
	must(connection.Insert("test", nil).Fields(arr("name", "Foo", "age", int64(0), "job", "Dummy"), nil).Execute(ctx))
	must(connection.Insert("test", nil).Fields(arr("name", "Kurt", "age", int64(27), "job", "Singer"), nil).Execute(ctx))
	expectedResults := []any{"25", "27", "28", "26", "0", "27"}
	q := connection.Select("test", "", nil).AddFields("test", "age")
	q.OrderBy("id", "")
	statement := execute(t, q)
	actualResults := []any{}
	for {
		result := fetchFieldOf(t, statement)
		if result == false {
			break
		}
		assert.True(t, phparray.IsNumeric(result))
		actualResults = append(actualResults, result)
	}
	assert.Same(t, expectedResults, actualResults)
}

// FetchTest_testQueryFetchFieldEdgeCases ports:
//
//	public function testQueryFetchFieldEdgeCases(): void {
//	  $this->connection->insert('test_null')
//	    ->fields([
//	      'name' => 'Foo',
//	      'age' => 0,
//	    ])
//	    ->execute();
//
//	  $this->connection->insert('test_null')
//	    ->fields([
//	      'name' => 'Bar',
//	      'age' => NULL,
//	    ])
//	    ->execute();
//
//	  $this->connection->insert('test_null')
//	    ->fields([
//	      'name' => 'Qux',
//	      'age' => (int) FALSE,
//	    ])
//	    ->execute();
//
//	  $statement = $this->connection->select('test_null')
//	    ->fields('test_null', ['age'])
//	    ->orderBy('id')
//	    ->execute();
//
//	  // First fetch returns '0' since an existing value is always a string.
//	  $this->assertSame('0', $statement->fetchField());
//
//	  // Second fetch returns NULL since NULL was inserted.
//	  $this->assertNull($statement->fetchField());
//
//	  // Third fetch returns '0' since a FALSE bool cast to int was inserted.
//	  $this->assertSame('0', $statement->fetchField());
//
//	  // Fourth fetch returns FALSE since no row was available.
//	  $this->assertFalse($statement->fetchField());
//	}
func FetchTest_testQueryFetchFieldEdgeCases(t *testing.T) {
	must(connection.Insert("test_null", nil).Fields(arr("name", "Foo", "age", int64(0)), nil).Execute(ctx))
	must(connection.Insert("test_null", nil).Fields(arr("name", "Bar", "age", nil), nil).Execute(ctx))
	must(connection.Insert("test_null", nil).Fields(arr("name", "Qux", "age", phparray.ToInt(false)), nil).Execute(ctx))
	q := connection.Select("test_null", "", nil).AddFields("test_null", "age")
	q.OrderBy("id", "")
	statement := execute(t, q)
	// First fetch returns '0' since an existing value is always a string.
	assert.Same(t, "0", fetchFieldOf(t, statement))
	// Second fetch returns NULL since NULL was inserted.
	assert.Nil(t, fetchFieldOf(t, statement))
	// Third fetch returns '0' since a FALSE bool cast to int was inserted.
	assert.Same(t, "0", fetchFieldOf(t, statement))
	// Fourth fetch returns FALSE since no row was available.
	assert.Same(t, false, fetchFieldOf(t, statement))
}

// FetchTest_testQueryFetchFieldIndexOutOfRange ports:
//
//	public function testQueryFetchFieldIndexOutOfRange(): void {
//	  $this->expectException(\ValueError::class);
//	  $this->expectExceptionMessage('Invalid column index');
//	  $this->connection
//	    ->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25])
//	    ->fetchField(200);
//	}
func FetchTest_testQueryFetchFieldIndexOutOfRange(t *testing.T) {
	// adapt: \ValueError is the ErrInvalidColumn sentinel.
	_, _, err := query(t, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(25))).FetchField(200)
	assert.ErrorIs(t, err, db.ErrInvalidColumn)
	assert.ErrorContains(t, err, "Invalid column index")
}

// FetchTest_testQueryFetchFieldIndexOutOfRangeOnEmptyResultSet ports:
//
//	public function testQueryFetchFieldIndexOutOfRangeOnEmptyResultSet(): void {
//	  $this->assertFalse($this->connection
//	    ->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 255])
//	    ->fetchField(200));
//	}
func FetchTest_testQueryFetchFieldIndexOutOfRangeOnEmptyResultSet(t *testing.T) {
	v, ok, err := query(t, "SELECT [name] FROM {test} WHERE [age] = :age", arr(":age", int64(255))).FetchField(200)
	assert.NoError(t, err)
	assert.False(t, ok)
	assert.Nil(t, v)
}

// FetchTest_testRowCount ports:
//
//	public function testRowCount(): void {
//	  $result = $this->connection->query('SELECT [name] FROM {test}');
//	  try {
//	    $result->rowCount();
//	    $exception = FALSE;
//	  }
//	  catch (RowCountException) {
//	    $exception = TRUE;
//	  }
//	  $this->assertTrue($exception, 'Exception was thrown');
//	}
func FetchTest_testRowCount(t *testing.T) {
	result := query(t, "SELECT [name] FROM {test}", nil)
	_, err := result.RowCount()
	exception := errors.Is(err, db.ErrRowCount)
	assert.True(t, exception, "Exception was thrown")
}

// FetchTest_testLegacyFetchColumn ports:
//
//	#[IgnoreDeprecations]
//	public function testLegacyFetchColumn(): void {
//	  $statement = $this->connection->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 25]);
//	  if (!$statement instanceof StatementPrefetchIterator) {
//	    $this->markTestSkipped('This test is for StatementPrefetchIterator statements only.');
//	  }
//
//	  $this->expectUserDeprecationMessage('Drupal\Core\Database\StatementPrefetchIterator::fetchColumn() is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Use ::fetchField() instead. See https://www.drupal.org/node/3490312');
//	  $statement->fetchColumn();
//	}
func FetchTest_testLegacyFetchColumn(t *testing.T) {
	// The pgsql driver's statements are StatementWrapperIterator objects, so PHP skips this
	// test on PostgreSQL; Go has no fetchColumn().
	testkit.Skip(t, "This test is for StatementPrefetchIterator statements only.")
}

// FakeRecord ports Drupal\Tests\system\Functional\Database\FakeRecord:
//
//	class FakeRecord {
//	  public $fakeArg;
//	  public string $name;
//	  public string $job;
//	  public function __construct($fakeArg = 0) {
//	    $this->fakeArg = $fakeArg;
//	  }
//	}
type FakeRecord struct {
	FakeArg   any
	Name, Job string
}

// newFakeRecord builds a FakeRecord as PDO::FETCH_CLASS does: the columns are set, then the
// constructor runs.
func newFakeRecord(row *phparray.Array, constructorArgs []any) any {
	r := &FakeRecord{}
	r.Name, _ = row.Value("name").(string)
	r.Job, _ = row.Value("job").(string)
	r.FakeArg = int64(0)
	if len(constructorArgs) > 0 {
		r.FakeArg = constructorArgs[0]
	}
	return r
}
