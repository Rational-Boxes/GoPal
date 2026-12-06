// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/FetchTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// FetchTest_testQueryFetchColIndexOutOfRangeOnEmptyResultSet ports:
//
//	public function testQueryFetchColIndexOutOfRangeOnEmptyResultSet(): void {
//	  $this->assertSame([], $this->connection
//	    ->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 255])
//	    ->fetchCol(200));
//	}
func FetchTest_testQueryFetchColIndexOutOfRangeOnEmptyResultSet(t *testing.T) {
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// FetchTest_testQueryFetchFieldIndexOutOfRangeOnEmptyResultSet ports:
//
//	public function testQueryFetchFieldIndexOutOfRangeOnEmptyResultSet(): void {
//	  $this->assertFalse($this->connection
//	    ->query('SELECT [name] FROM {test} WHERE [age] = :age', [':age' => 255])
//	    ->fetchField(200));
//	}
func FetchTest_testQueryFetchFieldIndexOutOfRangeOnEmptyResultSet(t *testing.T) {
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}
