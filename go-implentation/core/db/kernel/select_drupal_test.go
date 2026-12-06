// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/SelectTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// SelectTest_testSimpleSelect ports:
//
//	public function testSimpleSelect(): void {
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'name');
//	  $query->addField('test', 'age', 'age');
//	  $num_records = $query->countQuery()->execute()->fetchField();
//
//	  $this->assertEquals(4, $num_records, 'Returned the correct number of rows.');
//	}
func SelectTest_testSimpleSelect(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testSimpleComment ports:
//
//	public function testSimpleComment(): void {
//	  $query = $this->connection->select('test')->comment('Testing query comments');
//	  $query->addField('test', 'name');
//	  $query->addField('test', 'age', 'age');
//	  $result = $query->execute();
//
//	  $records = $result->fetchAll();
//
//	  $query = (string) $query;
//	  $expected = "/* Testing query comments */";
//
//	  $this->assertCount(4, $records, 'Returned the correct number of rows.');
//	  $this->assertStringContainsString($expected, $query, 'The flattened query contains the comment string.');
//	}
func SelectTest_testSimpleComment(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testVulnerableComment ports:
//
//	public function testVulnerableComment(): void {
//	  $query = $this->connection->select('test')->comment('Testing query comments */ SELECT nid FROM {node}; --');
//	  $query->addField('test', 'name');
//	  $query->addField('test', 'age', 'age');
//	  $result = $query->execute();
//
//	  $records = $result->fetchAll();
//
//	  $query = (string) $query;
//	  $expected = "/* Testing query comments  * / SELECT nid FROM {node}. -- */";
//
//	  // Check the returned number of rows.
//	  $this->assertCount(4, $records);
//	  // Check that the flattened query contains the sanitized comment string.
//	  $this->assertStringContainsString($expected, $query);
//
//	  $connection = Database::getConnection();
//	  foreach ($this->makeCommentsProvider() as $test_set) {
//	    [$expected, $comments] = $test_set;
//	    $this->assertEquals($expected, $connection->makeComment($comments));
//	  }
//	}
func SelectTest_testVulnerableComment(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testSimpleSelectConditional ports:
//
//	public function testSimpleSelectConditional(): void {
//	  $query = $this->connection->select('test');
//	  $name_field = $query->addField('test', 'name');
//	  $age_field = $query->addField('test', 'age', 'age');
//	  $query->condition('age', 27);
//	  $result = $query->execute();
//
//	  // Check that the aliases are being created the way we want.
//	  $this->assertEquals('name', $name_field, 'Name field alias is correct.');
//	  $this->assertEquals('age', $age_field, 'Age field alias is correct.');
//
//	  // Ensure that we got the right record.
//	  $record = $result->fetch();
//	  $this->assertEquals('George', $record->{$name_field}, 'Fetched name is correct.');
//	  $this->assertEquals(27, $record->{$age_field}, 'Fetched age is correct.');
//	}
func SelectTest_testSimpleSelectConditional(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testSimpleSelectExpression ports:
//
//	public function testSimpleSelectExpression(): void {
//	  $query = $this->connection->select('test');
//	  $name_field = $query->addField('test', 'name');
//	  $age_field = $query->addExpression("[age]*2", 'double_age');
//	  $query->condition('age', 27);
//	  $result = $query->execute();
//
//	  // Check that the aliases are being created the way we want.
//	  $this->assertEquals('name', $name_field, 'Name field alias is correct.');
//	  $this->assertEquals('double_age', $age_field, 'Age field alias is correct.');
//
//	  // Ensure that we got the right record.
//	  $record = $result->fetch();
//	  $this->assertEquals('George', $record->{$name_field}, 'Fetched name is correct.');
//	  $this->assertEquals(27 * 2, $record->{$age_field}, 'Fetched age expression is correct.');
//	}
func SelectTest_testSimpleSelectExpression(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testSimpleSelectExpressionMultiple ports:
//
//	public function testSimpleSelectExpressionMultiple(): void {
//	  $query = $this->connection->select('test');
//	  $name_field = $query->addField('test', 'name');
//	  $age_double_field = $query->addExpression("[age]*2");
//	  $age_triple_field = $query->addExpression("[age]*3");
//	  $query->condition('age', 27);
//	  $result = $query->execute();
//
//	  // Check that the aliases are being created the way we want.
//	  $this->assertEquals('expression', $age_double_field, 'Double age field alias is correct.');
//	  $this->assertEquals('expression_2', $age_triple_field, 'Triple age field alias is correct.');
//
//	  // Ensure that we got the right record.
//	  $record = $result->fetch();
//	  $this->assertEquals('George', $record->{$name_field}, 'Fetched name is correct.');
//	  $this->assertEquals(27 * 2, $record->{$age_double_field}, 'Fetched double age expression is correct.');
//	  $this->assertEquals(27 * 3, $record->{$age_triple_field}, 'Fetched triple age expression is correct.');
//	}
func SelectTest_testSimpleSelectExpressionMultiple(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testSimpleSelectMultipleFields ports:
//
//	public function testSimpleSelectMultipleFields(): void {
//	  $record = $this->connection->select('test')
//	    ->fields('test', ['id', 'name', 'age', 'job'])
//	    ->condition('age', 27)
//	    ->execute()->fetchObject();
//
//	  // Check that all fields we asked for are present.
//	  $this->assertNotNull($record->id, 'ID field is present.');
//	  $this->assertNotNull($record->name, 'Name field is present.');
//	  $this->assertNotNull($record->age, 'Age field is present.');
//	  $this->assertNotNull($record->job, 'Job field is present.');
//
//	  // Ensure that we got the right record.
//	  // Check that all fields we asked for are present.
//	  $this->assertEquals(2, $record->id, 'ID field has the correct value.');
//	  $this->assertEquals('George', $record->name, 'Name field has the correct value.');
//	  $this->assertEquals(27, $record->age, 'Age field has the correct value.');
//	  $this->assertEquals('Singer', $record->job, 'Job field has the correct value.');
//	}
func SelectTest_testSimpleSelectMultipleFields(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testSimpleSelectAllFields ports:
//
//	public function testSimpleSelectAllFields(): void {
//	  $record = $this->connection->select('test')
//	    ->fields('test')
//	    ->condition('age', 27)
//	    ->execute()->fetchObject();
//
//	  // Check that all fields we asked for are present.
//	  $this->assertNotNull($record->id, 'ID field is present.');
//	  $this->assertNotNull($record->name, 'Name field is present.');
//	  $this->assertNotNull($record->age, 'Age field is present.');
//	  $this->assertNotNull($record->job, 'Job field is present.');
//
//	  // Ensure that we got the right record.
//	  // Check that all fields we asked for are present.
//	  $this->assertEquals(2, $record->id, 'ID field has the correct value.');
//	  $this->assertEquals('George', $record->name, 'Name field has the correct value.');
//	  $this->assertEquals(27, $record->age, 'Age field has the correct value.');
//	  $this->assertEquals('Singer', $record->job, 'Job field has the correct value.');
//	}
func SelectTest_testSimpleSelectAllFields(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testNullCondition ports:
//
//	public function testNullCondition(): void {
//	  $this->ensureSampleDataNull();
//
//	  $names = $this->connection->select('test_null', 'tn')
//	    ->fields('tn', ['name'])
//	    ->condition('age', NULL)
//	    ->execute()->fetchCol();
//
//	  $this->assertCount(0, $names, 'No records found when comparing to NULL.');
//	}
func SelectTest_testNullCondition(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testIsNullCondition ports:
//
//	public function testIsNullCondition(): void {
//	  $this->ensureSampleDataNull();
//
//	  $names = $this->connection->select('test_null', 'tn')
//	    ->fields('tn', ['name'])
//	    ->isNull('age')
//	    ->execute()->fetchCol();
//
//	  $this->assertCount(1, $names, 'Correct number of records found with NULL age.');
//	  $this->assertEquals('Ernie', $names[0], 'Correct record returned for NULL age.');
//	}
func SelectTest_testIsNullCondition(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testIsNotNullCondition ports:
//
//	public function testIsNotNullCondition(): void {
//	  $this->ensureSampleDataNull();
//
//	  $names = $this->connection->select('test_null', 'tn')
//	    ->fields('tn', ['name'])
//	    ->isNotNull('tn.age')
//	    ->orderBy('name')
//	    ->execute()->fetchCol();
//
//	  $this->assertCount(2, $names, 'Correct number of records found withNOT NULL age.');
//	  $this->assertEquals('Gonzo', $names[0], 'Correct record returned for NOT NULL age.');
//	  $this->assertEquals('Kermit', $names[1], 'Correct record returned for NOT NULL age.');
//	}
func SelectTest_testIsNotNullCondition(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testAlwaysFalseCondition ports:
//
//	public function testAlwaysFalseCondition(): void {
//	  $names = $this->connection->select('test', 'test')
//	    ->fields('test', ['name'])
//	    ->condition('age', 27)
//	    ->execute()->fetchCol();
//
//	  $this->assertCount(1, $names);
//	  $this->assertSame($names[0], 'George');
//
//	  $names = $this->connection->select('test', 'test')
//	    ->fields('test', ['name'])
//	    ->condition('age', 27)
//	    ->alwaysFalse()
//	    ->execute()->fetchCol();
//
//	  $this->assertCount(0, $names);
//	}
func SelectTest_testAlwaysFalseCondition(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testExtenderAlwaysFalseCondition ports:
//
//	public function testExtenderAlwaysFalseCondition(): void {
//	  $names = $this->connection->select('test', 'test')
//	    ->extend(SelectExtender::class)
//	    ->fields('test', ['name'])
//	    ->condition('age', 27)
//	    ->execute()->fetchCol();
//
//	  $this->assertCount(1, $names);
//	  $this->assertSame($names[0], 'George');
//
//	  $names = $this->connection->select('test', 'test')
//	    ->extend(SelectExtender::class)
//	    ->fields('test', ['name'])
//	    ->condition('age', 27)
//	    ->alwaysFalse()
//	    ->execute()->fetchCol();
//
//	  $this->assertCount(0, $names);
//	}
func SelectTest_testExtenderAlwaysFalseCondition(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testUnion ports:
//
//	public function testUnion(): void {
//	  $query_1 = $this->connection->select('test', 't')
//	    ->fields('t', ['name'])
//	    ->condition('age', [27, 28], 'IN');
//
//	  $query_2 = $this->connection->select('test', 't')
//	    ->fields('t', ['name'])
//	    ->condition('age', 28);
//
//	  $query_1->union($query_2);
//
//	  $names = $query_1->execute()->fetchCol();
//
//	  // Ensure we only get 2 records.
//	  $this->assertCount(2, $names, 'UNION correctly discarded duplicates.');
//
//	  $this->assertEqualsCanonicalizing(['George', 'Ringo'], $names);
//	}
func SelectTest_testUnion(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testUnionAll ports:
//
//	public function testUnionAll(): void {
//	  $query_1 = $this->connection->select('test', 't')
//	    ->fields('t', ['name'])
//	    ->condition('age', [27, 28], 'IN');
//
//	  $query_2 = $this->connection->select('test', 't')
//	    ->fields('t', ['name'])
//	    ->condition('age', 28);
//
//	  $query_1->union($query_2, 'ALL');
//
//	  $names = $query_1->execute()->fetchCol();
//
//	  // Ensure we get all 3 records.
//	  $this->assertCount(3, $names, 'UNION ALL correctly preserved duplicates.');
//
//	  $this->assertEquals('George', $names[0], 'First query returned correct first name.');
//	  $this->assertEquals('Ringo', $names[1], 'Second query returned correct second name.');
//	  $this->assertEquals('Ringo', $names[2], 'Third query returned correct name.');
//	}
func SelectTest_testUnionAll(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testUnionCount ports:
//
//	public function testUnionCount(): void {
//	  $query_1 = $this->connection->select('test', 't')
//	    ->fields('t', ['name', 'age'])
//	    ->condition('age', [27, 28], 'IN');
//
//	  $query_2 = $this->connection->select('test', 't')
//	    ->fields('t', ['name', 'age'])
//	    ->condition('age', 28);
//
//	  $query_1->union($query_2, 'ALL');
//	  $names = $query_1->execute()->fetchCol();
//	  $count = (int) $query_1->countQuery()->execute()->fetchField();
//
//	  // Ensure the counts match.
//	  $this->assertSame(count($names), $count, "The count query's result matched the number of rows in the UNION query.");
//	}
func SelectTest_testUnionCount(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testUnionOrder ports:
//
//	public function testUnionOrder(): void {
//	  // This gives George and Ringo.
//	  $query_1 = $this->connection->select('test', 't')
//	    ->fields('t', ['name'])
//	    ->condition('age', [27, 28], 'IN');
//
//	  // This gives Paul.
//	  $query_2 = $this->connection->select('test', 't')
//	    ->fields('t', ['name'])
//	    ->condition('age', 26);
//
//	  $query_1->union($query_2);
//	  $query_1->orderBy('name', 'DESC');
//
//	  $names = $query_1->execute()->fetchCol();
//
//	  // Ensure we get all 3 records.
//	  $this->assertCount(3, $names, 'UNION returned rows from both queries.');
//
//	  // Ensure that the names are in the correct reverse alphabetical order,
//	  // regardless of which query they came from.
//	  $this->assertEquals('Ringo', $names[0], 'First query returned correct name.');
//	  $this->assertEquals('Paul', $names[1], 'Second query returned correct name.');
//	  $this->assertEquals('George', $names[2], 'Third query returned correct name.');
//	}
func SelectTest_testUnionOrder(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testUnionOrderLimit ports:
//
//	public function testUnionOrderLimit(): void {
//	  // This gives George and Ringo.
//	  $query_1 = $this->connection->select('test', 't')
//	    ->fields('t', ['name'])
//	    ->condition('age', [27, 28], 'IN');
//
//	  // This gives Paul.
//	  $query_2 = $this->connection->select('test', 't')
//	    ->fields('t', ['name'])
//	    ->condition('age', 26);
//
//	  $query_1->union($query_2);
//	  $query_1->orderBy('name', 'DESC');
//	  $query_1->range(0, 2);
//
//	  $names = $query_1->execute()->fetchCol();
//
//	  // Ensure we get all only 2 of the 3 records.
//	  $this->assertCount(2, $names, 'UNION with a limit returned rows from both queries.');
//
//	  // Ensure that the names are in the correct reverse alphabetical order,
//	  // regardless of which query they came from.
//	  $this->assertEquals('Ringo', $names[0], 'First query returned correct name.');
//	  $this->assertEquals('Paul', $names[1], 'Second query returned correct name.');
//	}
func SelectTest_testUnionOrderLimit(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testRandomOrder ports:
//
//	public function testRandomOrder(): void {
//	  // Use 52 items, so the chance that this test fails by accident will be the
//	  // same as the chance that a deck of cards will come out in the same order
//	  // after shuffling it (in other words, nearly impossible).
//	  $number_of_items = 52;
//	  while ($this->connection->query("SELECT MAX([id]) FROM {test}")->fetchField() < $number_of_items) {
//	    $this->connection->insert('test')->fields(['name' => $this->randomMachineName()])->execute();
//	  }
//
//	  // First select the items in order and make sure we get an ordered list.
//	  $expected_ids = range(1, $number_of_items);
//	  $ordered_ids = $this->connection->select('test', 't')
//	    ->fields('t', ['id'])
//	    ->range(0, $number_of_items)
//	    ->orderBy('id')
//	    ->execute()
//	    ->fetchCol();
//	  $this->assertEquals($expected_ids, $ordered_ids, 'A query without random ordering returns IDs in the correct order.');
//
//	  // Now perform the same query, but instead choose a random ordering. We
//	  // expect this to contain a differently ordered version of the original
//	  // result.
//	  $randomized_ids = $this->connection->select('test', 't')
//	    ->fields('t', ['id'])
//	    ->range(0, $number_of_items)
//	    ->orderRandom()
//	    ->execute()
//	    ->fetchCol();
//	  $this->assertNotEquals($ordered_ids, $randomized_ids, 'A query with random ordering returns an unordered set of IDs.');
//	  $sorted_ids = $randomized_ids;
//	  sort($sorted_ids);
//	  $this->assertEquals($ordered_ids, $sorted_ids, 'After sorting the random list, the result matches the original query.');
//
//	  // Now perform the exact same query again, and make sure the order is
//	  // different.
//	  $randomized_ids_second_set = $this->connection->select('test', 't')
//	    ->fields('t', ['id'])
//	    ->range(0, $number_of_items)
//	    ->orderRandom()
//	    ->execute()
//	    ->fetchCol();
//	  $this->assertNotEquals($randomized_ids, $randomized_ids_second_set, 'Performing the query with random ordering a second time returns IDs in a different order.');
//	  $sorted_ids_second_set = $randomized_ids_second_set;
//	  sort($sorted_ids_second_set);
//	  $this->assertEquals($sorted_ids, $sorted_ids_second_set, 'After sorting the second random list, the result matches the sorted version of the first random list.');
//	}
func SelectTest_testRandomOrder(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testRegularExpressionCondition ports:
//
//	#[DataProvider('providerRegularExpressionCondition')]
//	public function testRegularExpressionCondition($expected, $column, $pattern, $operator): void {
//	  $database = $this->container->get('database');
//	  $database->insert('test')
//	    ->fields([
//	      'name' => 'Pete',
//	      'age' => 26,
//	      'job' => '#Drummer',
//	    ])
//	    ->execute();
//
//	  $query = $database->select('test', 't');
//	  $query->addField('t', 'name');
//	  $query->condition("t.$column", $pattern, $operator);
//	  $result = $query->execute()->fetchCol();
//	  sort($result);
//
//	  $this->assertEquals($expected, $result);
//	}
func SelectTest_testRegularExpressionCondition(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// SelectTest_testSelectDuplicateAlias ports:
//
//	public function testSelectDuplicateAlias(): void {
//	  $query = $this->connection->select('test', 't');
//	  $alias1 = $query->addField('t', 'name', 'the_alias');
//	  $alias2 = $query->addField('t', 'age', 'the_alias');
//	  $this->assertNotSame($alias1, $alias2, 'Duplicate aliases are renamed.');
//	}
func SelectTest_testSelectDuplicateAlias(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testInvalidSelectCount ports:
//
//	public function testInvalidSelectCount(): void {
//	  $this->expectException(DatabaseExceptionWrapper::class);
//	  // This query will fail because the table does not exist.
//	  $this->connection->select('some_table_that_does_not_exist', 't')
//	    ->fields('t')
//	    ->countQuery()
//	    ->execute();
//	}
func SelectTest_testInvalidSelectCount(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testEmptyInCondition ports:
//
//	public function testEmptyInCondition(): void {
//	  try {
//	    $this->connection->select('test', 't')
//	      ->fields('t')
//	      ->condition('age', [], 'IN')
//	      ->execute();
//
//	    $this->fail('Expected exception not thrown');
//	  }
//	  catch (InvalidQueryException $e) {
//	    $this->assertEquals("Query condition 'age IN ()' cannot be empty.", $e->getMessage());
//	  }
//
//	  try {
//	    $this->connection->select('test', 't')
//	      ->fields('t')
//	      ->condition('age', [], 'NOT IN')
//	      ->execute();
//
//	    $this->fail('Expected exception not thrown');
//	  }
//	  catch (InvalidQueryException $e) {
//	    $this->assertEquals("Query condition 'age NOT IN ()' cannot be empty.", $e->getMessage());
//	  }
//	}
func SelectTest_testEmptyInCondition(t *testing.T) {
	testkit.TODO(t)
}

// SelectTest_testNonArrayOperatorWithArrayValueCondition ports:
//
//	#[DataProvider('providerNonArrayOperatorWithArrayValueCondition')]
//	public function testNonArrayOperatorWithArrayValueCondition($operator, $operator_in_exception_message): void {
//	  $this->expectException(InvalidQueryException::class);
//	  $this->expectExceptionMessage("Query condition 'age " . $operator_in_exception_message . " 26, 27' must have an array compatible operator.");
//
//	  $this->connection->select('test', 't')
//	    ->fields('t')
//	    ->condition('age', [26, 27], $operator)
//	    ->execute();
//	}
func SelectTest_testNonArrayOperatorWithArrayValueCondition(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}
