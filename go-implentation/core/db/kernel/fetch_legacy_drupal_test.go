// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/FetchLegacyTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}
