// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Entity/EntityQueryAggregateTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/query"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/field/fieldtest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// fk is the field kernel of the running test method (EntityKernelTestBase with field and
// field_test); k is its entity test kernel.
var fk *fieldtest.Kernel

// aggQueryResult is $this->queryResult.
var aggQueryResult *phparray.Array

// aggQuery is $this->entityStorage->getAggregateQuery($conjunction)->accessCheck(FALSE).
func aggQuery(conjunction string) *query.Query {
	return fk.AggregateQuery("entity_test", conjunction).AccessCheck(false).(*query.Query)
}

// aggExecute is $this->queryResult = $query->execute().
func aggExecute(t *testing.T, q *query.Query) {
	t.Helper()
	r, err := q.Execute(fk.Ctx)
	assert.NoError(t, err)
	aggQueryResult, _ = r.(*phparray.Array)
	if aggQueryResult == nil {
		aggQueryResult = phparray.New()
	}
}

// row is a result row literal.
func row(pairs ...any) *phparray.Array { return phparray.Of(pairs...) }

// sameRow is !array_diff_assoc($a, $b) && !array_diff_assoc($b, $a): the same keys with
// the same string values.
func sameRow(a, b *phparray.Array) bool {
	if a.Len() != b.Len() {
		return false
	}
	for k, v := range a.All() {
		if !b.Has(k) || phparray.ScalarString(b.Value(k)) != phparray.ScalarString(v) {
			return false
		}
	}
	return true
}

// assertAggResults is assertResults($expected, $sorted).
func assertAggResults(t *testing.T, expected []*phparray.Array, sorted bool) {
	t.Helper()
	found := true
	i := 0
	for _, r := range aggQueryResult.Values() {
		got, _ := r.(*phparray.Array)
		match := false
		if sorted {
			match = i < len(expected) && got != nil && sameRow(got, expected[i])
		} else {
			for _, e := range expected {
				if got != nil && sameRow(got, e) {
					match = true
					break
				}
			}
		}
		i++
		if !match {
			found = false
			break
		}
	}
	assert.True(t, found, fmt.Sprintf("%v expected, %s found", expected, phparray.PrintR(aggQueryResult)))
}

// assertAggSortedResults is assertSortedResults($expected).
func assertAggSortedResults(t *testing.T, expected []*phparray.Array) {
	t.Helper()
	assertAggResults(t, expected, true)
}

// EntityQueryAggregateTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->entityStorage = $this->entityTypeManager->getStorage('entity_test');
//
//	  // Add some fieldapi fields to be used in the test.
//	  for ($i = 1; $i <= 2; $i++) {
//	    $field_name = 'field_test_' . $i;
//	    FieldStorageConfig::create([
//	      'field_name' => $field_name,
//	      'entity_type' => 'entity_test',
//	      'type' => 'integer',
//	      'cardinality' => 2,
//	    ])->save();
//	    FieldConfig::create([
//	      'field_name' => $field_name,
//	      'entity_type' => 'entity_test',
//	      'bundle' => 'entity_test',
//	    ])->save();
//	  }
//
//	  $entity = $this->entityStorage->create([
//	    'id' => 1,
//	    'user_id' => 1,
//	    'field_test_1' => 1,
//	    'field_test_2' => 2,
//	  ]);
//	  $entity->enforceIsNew();
//	  $entity->save();
//
//	  $entity = $this->entityStorage->create([
//	    'id' => 2,
//	    'user_id' => 2,
//	    'field_test_1' => 1,
//	    'field_test_2' => 7,
//	  ]);
//	  $entity->enforceIsNew();
//	  $entity->save();
//	  $entity = $this->entityStorage->create([
//	    'id' => 3,
//	    'user_id' => 2,
//	    'field_test_1' => 2,
//	    'field_test_2' => 1,
//	  ]);
//	  $entity->enforceIsNew();
//	  $entity->save();
//	  $entity = $this->entityStorage->create([
//	    'id' => 4,
//	    'user_id' => 2,
//	    'field_test_1' => 2,
//	    'field_test_2' => 8,
//	  ]);
//	  $entity->enforceIsNew();
//	  $entity->save();
//	  $entity = $this->entityStorage->create([
//	    'id' => 5,
//	    'user_id' => 3,
//	    'field_test_1' => 2,
//	    'field_test_2' => 2,
//	  ]);
//	  $entity->enforceIsNew();
//	  $entity->save();
//	  $entity = $this->entityStorage->create([
//	    'id' => 6,
//	    'user_id' => 3,
//	    'field_test_1' => 3,
//	    'field_test_2' => 8,
//	  ]);
//	  $entity->enforceIsNew();
//	  $entity->save();
//
//	}
func EntityQueryAggregateTest_setUp(t *testing.T) {
	fk = fieldtest.NewKernel(t)
	k = fk.Kernel
	for i := 1; i <= 2; i++ {
		name := fmt.Sprintf("field_test_%d", i)
		fk.SaveConfig(fk.CreateFieldStorage(phparray.Of("field_name", name, "entity_type", "entity_test", "type", "integer", "cardinality", int64(2))))
		fk.SaveConfig(fk.CreateField(phparray.Of("field_name", name, "entity_type", "entity_test", "bundle", "entity_test")))
	}
	for _, v := range [][4]int64{{1, 1, 1, 2}, {2, 2, 1, 7}, {3, 2, 2, 1}, {4, 2, 2, 8}, {5, 3, 2, 2}, {6, 3, 3, 8}} {
		e := k.Create("entity_test", phparray.Of("id", v[0], "user_id", v[1], "field_test_1", v[2], "field_test_2", v[3]))
		e.EnforceIsNew(true)
		k.Save(e)
	}
}

// EntityQueryAggregateTest_testAggregation ports:
//
//	public function testAggregation(): void {
//	  // Apply a simple group by.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->groupBy('user_id')
//	    ->execute();
//
//	  $this->assertResults([
//	    ['user_id' => 1],
//	    ['user_id' => 2],
//	    ['user_id' => 3],
//	  ]);
//
//	  $function_expected = [];
//	  $function_expected['count'] = [['id_count' => 6]];
//	  $function_expected['min'] = [['id_min' => 1]];
//	  $function_expected['max'] = [['id_max' => 6]];
//	  $function_expected['sum'] = [['id_sum' => 21]];
//	  $function_expected['avg'] = [['id_avg' => (21.0 / 6.0)]];
//
//	  // Apply a simple aggregation for different aggregation functions.
//	  foreach ($function_expected as $aggregation_function => $expected) {
//	    $query = $this->entityStorage->getAggregateQuery()
//	      ->accessCheck(FALSE)
//	      ->aggregate('id', $aggregation_function);
//	    $this->queryResult = $query->execute();
//	    // We need to check that a character exists before and after the table,
//	    // column and alias identifiers. These would be the quote characters
//	    // specific for each database system.
//	    $this->assertMatchesRegularExpression('/' . $aggregation_function . '\(.*base_table.\..id.\).* AS .id_' . $aggregation_function . './', (string) $query, 'The argument to the aggregation function should be a quoted field.');
//	    $this->assertEquals($expected, $this->queryResult);
//	  }
//
//	  // Apply aggregation and group by on the same query.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('id', 'COUNT')
//	    ->groupBy('user_id')
//	    ->execute();
//	  $this->assertResults([
//	    ['user_id' => 1, 'id_count' => 1],
//	    ['user_id' => 2, 'id_count' => 3],
//	    ['user_id' => 3, 'id_count' => 2],
//	  ]);
//
//	  // Apply aggregation and a condition which matches.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('id', 'COUNT')
//	    ->groupBy('id')
//	    ->conditionAggregate('id', 'COUNT', 8)
//	    ->execute();
//	  $this->assertResults([]);
//
//	  // Don't call aggregate to test the implicit aggregate call.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->groupBy('id')
//	    ->conditionAggregate('id', 'COUNT', 8)
//	    ->execute();
//	  $this->assertResults([]);
//
//	  // Apply aggregation and a condition which matches.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('id', 'count')
//	    ->groupBy('id')
//	    ->conditionAggregate('id', 'COUNT', 6)
//	    ->execute();
//	  $this->assertResults([['id_count' => 6]]);
//
//	  // Apply aggregation, a group by and a condition which matches partially via
//	  // the operator '='.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('id', 'count')
//	    ->conditionAggregate('id', 'count', 2)
//	    ->groupBy('user_id')
//	    ->execute();
//	  $this->assertResults([['id_count' => 2, 'user_id' => 3]]);
//
//	  // Apply aggregation, a group by and a condition which matches partially via
//	  // the operator '>'.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('id', 'count')
//	    ->conditionAggregate('id', 'COUNT', 1, '>')
//	    ->groupBy('user_id')
//	    ->execute();
//	  $this->assertResults([
//	    ['id_count' => 2, 'user_id' => 3],
//	    ['id_count' => 3, 'user_id' => 2],
//	  ]);
//
//	  // Apply aggregation and a sort. This might not be useful, but have a proper
//	  // test coverage.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('id', 'COUNT')
//	    ->sortAggregate('id', 'COUNT')
//	    ->execute();
//	  $this->assertSortedResults([['id_count' => 6]]);
//
//	  // Don't call aggregate to test the implicit aggregate call.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->sortAggregate('id', 'COUNT')
//	    ->execute();
//	  $this->assertSortedResults([['id_count' => 6]]);
//
//	  // Apply aggregation, group by and a sort descending.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('id', 'COUNT')
//	    ->groupBy('user_id')
//	    ->sortAggregate('id', 'COUNT', 'DESC')
//	    ->execute();
//	  $this->assertSortedResults([
//	    ['user_id' => 2, 'id_count' => 3],
//	    ['user_id' => 3, 'id_count' => 2],
//	    ['user_id' => 1, 'id_count' => 1],
//	  ]);
//
//	  // Apply aggregation, group by and a sort ascending.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('id', 'COUNT')
//	    ->groupBy('user_id')
//	    ->sortAggregate('id', 'COUNT', 'ASC')
//	    ->execute();
//	  $this->assertSortedResults([
//	    ['user_id' => 1, 'id_count' => 1],
//	    ['user_id' => 3, 'id_count' => 2],
//	    ['user_id' => 2, 'id_count' => 3],
//	  ]);
//
//	  // Apply aggregation, group by, an aggregation condition and a sort with the
//	  // operator '='.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('id', 'COUNT')
//	    ->groupBy('user_id')
//	    ->sortAggregate('id', 'COUNT')
//	    ->conditionAggregate('id', 'COUNT', 2)
//	    ->execute();
//	  $this->assertSortedResults([['id_count' => 2, 'user_id' => 3]]);
//
//	  // Apply aggregation, group by, an aggregation condition and a sort with the
//	  // operator '<' and order ASC.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('id', 'COUNT')
//	    ->groupBy('user_id')
//	    ->sortAggregate('id', 'COUNT', 'ASC')
//	    ->conditionAggregate('id', 'COUNT', 3, '<')
//	    ->execute();
//	  $this->assertSortedResults([
//	    ['id_count' => 1, 'user_id' => 1],
//	    ['id_count' => 2, 'user_id' => 3],
//	  ]);
//
//	  // Apply aggregation, group by, an aggregation condition and a sort with the
//	  // operator '<' and order DESC.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('id', 'COUNT')
//	    ->groupBy('user_id')
//	    ->sortAggregate('id', 'COUNT', 'DESC')
//	    ->conditionAggregate('id', 'COUNT', 3, '<')
//	    ->execute();
//	  $this->assertSortedResults([
//	    ['id_count' => 2, 'user_id' => 3],
//	    ['id_count' => 1, 'user_id' => 1],
//	  ]);
//
//	  // Test aggregation/group by support for fieldapi fields.
//
//	  // Just group by a fieldapi field.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->groupBy('field_test_1')
//	    ->execute();
//	  $this->assertResults([
//	    ['field_test_1' => 1],
//	    ['field_test_1' => 2],
//	    ['field_test_1' => 3],
//	  ]);
//
//	  // Group by a fieldapi field and aggregate a normal property.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('user_id', 'COUNT')
//	    ->groupBy('field_test_1')
//	    ->execute();
//
//	  $this->assertResults([
//	    ['field_test_1' => 1, 'user_id_count' => 2],
//	    ['field_test_1' => 2, 'user_id_count' => 3],
//	    ['field_test_1' => 3, 'user_id_count' => 1],
//	  ]);
//
//	  // Group by a normal property and aggregate a fieldapi field.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('field_test_1', 'COUNT')
//	    ->groupBy('user_id')
//	    ->execute();
//
//	  $this->assertResults([
//	    ['user_id' => 1, 'field_test_1_count' => 1],
//	    ['user_id' => 2, 'field_test_1_count' => 3],
//	    ['user_id' => 3, 'field_test_1_count' => 2],
//	  ]);
//
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('field_test_1', 'SUM')
//	    ->groupBy('user_id')
//	    ->execute();
//	  $this->assertResults([
//	    ['user_id' => 1, 'field_test_1_sum' => 1],
//	    ['user_id' => 2, 'field_test_1_sum' => 5],
//	    ['user_id' => 3, 'field_test_1_sum' => 5],
//	  ]);
//
//	  // Aggregate by two different fieldapi fields.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('field_test_1', 'SUM')
//	    ->aggregate('field_test_2', 'SUM')
//	    ->groupBy('user_id')
//	    ->execute();
//	  $this->assertResults([
//	    ['user_id' => 1, 'field_test_1_sum' => 1, 'field_test_2_sum' => 2],
//	    ['user_id' => 2, 'field_test_1_sum' => 5, 'field_test_2_sum' => 16],
//	    ['user_id' => 3, 'field_test_1_sum' => 5, 'field_test_2_sum' => 10],
//	  ]);
//
//	  // This time aggregate the same field twice.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('field_test_1', 'SUM')
//	    ->aggregate('field_test_1', 'COUNT')
//	    ->groupBy('user_id')
//	    ->execute();
//	  $this->assertResults([
//	    ['user_id' => 1, 'field_test_1_sum' => 1, 'field_test_1_count' => 1],
//	    ['user_id' => 2, 'field_test_1_sum' => 5, 'field_test_1_count' => 3],
//	    ['user_id' => 3, 'field_test_1_sum' => 5, 'field_test_1_count' => 2],
//	  ]);
//
//	  // Group by and aggregate by a fieldapi field.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->groupBy('field_test_1')
//	    ->aggregate('field_test_2', 'COUNT')
//	    ->execute();
//	  $this->assertResults([
//	    ['field_test_1' => 1, 'field_test_2_count' => 2],
//	    ['field_test_1' => 2, 'field_test_2_count' => 3],
//	    ['field_test_1' => 3, 'field_test_2_count' => 1],
//	  ]);
//
//	  // Group by and aggregate by a fieldapi field and use multiple aggregate
//	  // functions.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->groupBy('field_test_1')
//	    ->aggregate('field_test_2', 'COUNT')
//	    ->aggregate('field_test_2', 'SUM')
//	    ->execute();
//	  $this->assertResults([
//	    ['field_test_1' => 1, 'field_test_2_count' => 2, 'field_test_2_sum' => 9],
//	    ['field_test_1' => 2, 'field_test_2_count' => 3, 'field_test_2_sum' => 11],
//	    ['field_test_1' => 3, 'field_test_2_count' => 1, 'field_test_2_sum' => 8],
//	  ]);
//
//	  // Apply an aggregate condition for a fieldapi field and group by a simple
//	  // property.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->conditionAggregate('field_test_1', 'COUNT', 3)
//	    ->groupBy('user_id')
//	    ->execute();
//	  $this->assertResults([
//	    ['user_id' => 2, 'field_test_1_count' => 3],
//	    ['user_id' => 3, 'field_test_1_count' => 2],
//	  ]);
//
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('field_test_1', 'SUM')
//	    ->conditionAggregate('field_test_1', 'COUNT', 2, '>')
//	    ->groupBy('user_id')
//	    ->execute();
//	  $this->assertResults([
//	    ['user_id' => 2, 'field_test_1_sum' => 5, 'field_test_1_count' => 3],
//	    ['user_id' => 3, 'field_test_1_sum' => 5, 'field_test_1_count' => 2],
//	  ]);
//
//	  // Apply an aggregate condition for a simple property and a group by a
//	  // fieldapi field.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->conditionAggregate('user_id', 'COUNT', 2)
//	    ->groupBy('field_test_1')
//	    ->execute();
//	  $this->assertResults([
//	    ['field_test_1' => 1, 'user_id_count' => 2],
//	  ]);
//
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->conditionAggregate('user_id', 'COUNT', 2, '>')
//	    ->groupBy('field_test_1')
//	    ->execute();
//	  $this->assertResults([
//	    ['field_test_1' => 1, 'user_id_count' => 2],
//	    ['field_test_1' => 2, 'user_id_count' => 3],
//	  ]);
//
//	  // Apply an aggregate condition and a group by fieldapi fields.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->groupBy('field_test_1')
//	    ->conditionAggregate('field_test_2', 'COUNT', 2)
//	    ->execute();
//	  $this->assertResults([
//	    ['field_test_1' => 1, 'field_test_2_count' => 2],
//	  ]);
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->groupBy('field_test_1')
//	    ->conditionAggregate('field_test_2', 'COUNT', 2, '>')
//	    ->execute();
//	  $this->assertResults([
//	    ['field_test_1' => 1, 'field_test_2_count' => 2],
//	    ['field_test_1' => 2, 'field_test_2_count' => 3],
//	  ]);
//
//	  // Apply an aggregate condition and a group by fieldapi fields with multiple
//	  // conditions via AND.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->groupBy('field_test_1')
//	    ->conditionAggregate('field_test_2', 'COUNT', 2)
//	    ->conditionAggregate('field_test_2', 'SUM', 8)
//	    ->execute();
//	  $this->assertResults([]);
//
//	  // Apply an aggregate condition and a group by fieldapi fields with multiple
//	  // conditions via OR.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery('OR')
//	    ->accessCheck(FALSE)
//	    ->groupBy('field_test_1')
//	    ->conditionAggregate('field_test_2', 'COUNT', 2)
//	    ->conditionAggregate('field_test_2', 'SUM', 8)
//	    ->execute();
//	  $this->assertResults([
//	    ['field_test_1' => 1, 'field_test_2_count' => 2, 'field_test_2_sum' => 9],
//	    ['field_test_1' => 3, 'field_test_2_count' => 1, 'field_test_2_sum' => 8],
//	  ]);
//
//	  // Group by a normal property and aggregate a fieldapi field and sort by the
//	  // group by field.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('field_test_1', 'COUNT')
//	    ->groupBy('user_id')
//	    ->sort('user_id', 'DESC')
//	    ->execute();
//	  $this->assertSortedResults([
//	    ['user_id' => 3, 'field_test_1_count' => 2],
//	    ['user_id' => 2, 'field_test_1_count' => 3],
//	    ['user_id' => 1, 'field_test_1_count' => 1],
//	  ]);
//
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('field_test_1', 'COUNT')
//	    ->groupBy('user_id')
//	    ->sort('user_id', 'ASC')
//	    ->execute();
//	  $this->assertSortedResults([
//	    ['user_id' => 1, 'field_test_1_count' => 1],
//	    ['user_id' => 2, 'field_test_1_count' => 3],
//	    ['user_id' => 3, 'field_test_1_count' => 2],
//	  ]);
//
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->conditionAggregate('field_test_1', 'COUNT', 2, '>')
//	    ->groupBy('user_id')
//	    ->sort('user_id', 'ASC')
//	    ->execute();
//	  $this->assertSortedResults([
//	    ['user_id' => 2, 'field_test_1_count' => 3],
//	    ['user_id' => 3, 'field_test_1_count' => 2],
//	  ]);
//
//	  // Group by a normal property, aggregate a fieldapi field, and sort by the
//	  // aggregated field.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->sortAggregate('field_test_1', 'COUNT', 'DESC')
//	    ->groupBy('user_id')
//	    ->execute();
//	  $this->assertSortedResults([
//	    ['user_id' => 2, 'field_test_1_count' => 3],
//	    ['user_id' => 3, 'field_test_1_count' => 2],
//	    ['user_id' => 1, 'field_test_1_count' => 1],
//	  ]);
//
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->sortAggregate('field_test_1', 'COUNT', 'ASC')
//	    ->groupBy('user_id')
//	    ->execute();
//	  $this->assertSortedResults([
//	    ['user_id' => 1, 'field_test_1_count' => 1],
//	    ['user_id' => 3, 'field_test_1_count' => 2],
//	    ['user_id' => 2, 'field_test_1_count' => 3],
//	  ]);
//
//	  // Group by and aggregate by fieldapi field, and sort by the group by field.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->groupBy('field_test_1')
//	    ->aggregate('field_test_2', 'COUNT')
//	    ->sort('field_test_1', 'ASC')
//	    ->execute();
//	  $this->assertSortedResults([
//	    ['field_test_1' => 1, 'field_test_2_count' => 2],
//	    ['field_test_1' => 2, 'field_test_2_count' => 3],
//	    ['field_test_1' => 3, 'field_test_2_count' => 1],
//	  ]);
//
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->groupBy('field_test_1')
//	    ->aggregate('field_test_2', 'COUNT')
//	    ->sort('field_test_1', 'DESC')
//	    ->execute();
//	  $this->assertSortedResults([
//	    ['field_test_1' => 3, 'field_test_2_count' => 1],
//	    ['field_test_1' => 2, 'field_test_2_count' => 3],
//	    ['field_test_1' => 1, 'field_test_2_count' => 2],
//	  ]);
//
//	  // Group by and aggregate by Field API field, and sort by the aggregated
//	  // field.
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->groupBy('field_test_1')
//	    ->sortAggregate('field_test_2', 'COUNT', 'DESC')
//	    ->execute();
//	  $this->assertSortedResults([
//	    ['field_test_1' => 2, 'field_test_2_count' => 3],
//	    ['field_test_1' => 1, 'field_test_2_count' => 2],
//	    ['field_test_1' => 3, 'field_test_2_count' => 1],
//	  ]);
//
//	  $this->queryResult = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->groupBy('field_test_1')
//	    ->sortAggregate('field_test_2', 'COUNT', 'ASC')
//	    ->execute();
//	  $this->assertSortedResults([
//	    ['field_test_1' => 3, 'field_test_2_count' => 1],
//	    ['field_test_1' => 1, 'field_test_2_count' => 2],
//	    ['field_test_1' => 2, 'field_test_2_count' => 3],
//	  ]);
//
//	}
func EntityQueryAggregateTest_testAggregation(t *testing.T) {
	aggExecute(t, aggQuery("").GroupBy("user_id", ""))
	assertAggResults(t, []*phparray.Array{row("user_id", 1), row("user_id", 2), row("user_id", 3)}, false)

	functionExpected := []struct {
		fn       string
		expected any
	}{{"count", 6}, {"min", 1}, {"max", 6}, {"sum", 21}, {"avg", 21.0 / 6.0}}
	for _, f := range functionExpected {
		q := aggQuery("").Aggregate("id", f.fn, "", "")
		aggExecute(t, q)
		// We need to check that a character exists before and after the table, column and
		// alias identifiers. adapt: decision 10 — entity_test has a {t}_field_data table in
		// Go, so the aggregated id is the joined entity_test_field_data's (Drupal: the
		// base table's, entity_test having no data table). The quoting checked is the same.
		re := regexp.MustCompile(f.fn + `\(.*(base_table|entity_test_field_data).\..id.\).* AS .id_` + f.fn + `.`)
		assert.True(t, re.MatchString(q.String()), "The argument to the aggregation function should be a quoted field.")
		// assertEquals([['id_FN' => N]], $result): loose comparison of the value.
		assert.Equal(t, 1, aggQueryResult.Len())
		got, _ := aggQueryResult.Values()[0].(*phparray.Array)
		assert.True(t, got != nil && got.Len() == 1 && phparray.LooseEqual(got.Value("id_"+f.fn), f.expected), phparray.PrintR(aggQueryResult))
	}

	aggExecute(t, aggQuery("").Aggregate("id", "COUNT", "", "").GroupBy("user_id", ""))
	assertAggResults(t, []*phparray.Array{row("user_id", 1, "id_count", 1), row("user_id", 2, "id_count", 3), row("user_id", 3, "id_count", 2)}, false)

	aggExecute(t, aggQuery("").Aggregate("id", "COUNT", "", "").GroupBy("id", "").ConditionAggregate("id", "COUNT", 8, "=", ""))
	assertAggResults(t, nil, false)

	// Don't call aggregate to test the implicit aggregate call.
	aggExecute(t, aggQuery("").GroupBy("id", "").ConditionAggregate("id", "COUNT", 8, "=", ""))
	assertAggResults(t, nil, false)

	aggExecute(t, aggQuery("").Aggregate("id", "count", "", "").GroupBy("id", "").ConditionAggregate("id", "COUNT", 6, "=", ""))
	assertAggResults(t, []*phparray.Array{row("id_count", 6)}, false)

	aggExecute(t, aggQuery("").Aggregate("id", "count", "", "").ConditionAggregate("id", "count", 2, "=", "").GroupBy("user_id", ""))
	assertAggResults(t, []*phparray.Array{row("id_count", 2, "user_id", 3)}, false)

	aggExecute(t, aggQuery("").Aggregate("id", "count", "", "").ConditionAggregate("id", "COUNT", 1, ">", "").GroupBy("user_id", ""))
	assertAggResults(t, []*phparray.Array{row("id_count", 2, "user_id", 3), row("id_count", 3, "user_id", 2)}, false)

	aggExecute(t, aggQuery("").Aggregate("id", "COUNT", "", "").SortAggregate("id", "COUNT", "", ""))
	assertAggSortedResults(t, []*phparray.Array{row("id_count", 6)})

	aggExecute(t, aggQuery("").SortAggregate("id", "COUNT", "", ""))
	assertAggSortedResults(t, []*phparray.Array{row("id_count", 6)})

	aggExecute(t, aggQuery("").Aggregate("id", "COUNT", "", "").GroupBy("user_id", "").SortAggregate("id", "COUNT", "DESC", ""))
	assertAggSortedResults(t, []*phparray.Array{row("user_id", 2, "id_count", 3), row("user_id", 3, "id_count", 2), row("user_id", 1, "id_count", 1)})

	aggExecute(t, aggQuery("").Aggregate("id", "COUNT", "", "").GroupBy("user_id", "").SortAggregate("id", "COUNT", "ASC", ""))
	assertAggSortedResults(t, []*phparray.Array{row("user_id", 1, "id_count", 1), row("user_id", 3, "id_count", 2), row("user_id", 2, "id_count", 3)})

	aggExecute(t, aggQuery("").Aggregate("id", "COUNT", "", "").GroupBy("user_id", "").SortAggregate("id", "COUNT", "", "").ConditionAggregate("id", "COUNT", 2, "=", ""))
	assertAggSortedResults(t, []*phparray.Array{row("id_count", 2, "user_id", 3)})

	aggExecute(t, aggQuery("").Aggregate("id", "COUNT", "", "").GroupBy("user_id", "").SortAggregate("id", "COUNT", "ASC", "").ConditionAggregate("id", "COUNT", 3, "<", ""))
	assertAggSortedResults(t, []*phparray.Array{row("id_count", 1, "user_id", 1), row("id_count", 2, "user_id", 3)})

	aggExecute(t, aggQuery("").Aggregate("id", "COUNT", "", "").GroupBy("user_id", "").SortAggregate("id", "COUNT", "DESC", "").ConditionAggregate("id", "COUNT", 3, "<", ""))
	assertAggSortedResults(t, []*phparray.Array{row("id_count", 2, "user_id", 3), row("id_count", 1, "user_id", 1)})

	// Test aggregation/group by support for fieldapi fields.
	aggExecute(t, aggQuery("").GroupBy("field_test_1", ""))
	assertAggResults(t, []*phparray.Array{row("field_test_1", 1), row("field_test_1", 2), row("field_test_1", 3)}, false)

	aggExecute(t, aggQuery("").Aggregate("user_id", "COUNT", "", "").GroupBy("field_test_1", ""))
	assertAggResults(t, []*phparray.Array{row("field_test_1", 1, "user_id_count", 2), row("field_test_1", 2, "user_id_count", 3), row("field_test_1", 3, "user_id_count", 1)}, false)

	aggExecute(t, aggQuery("").Aggregate("field_test_1", "COUNT", "", "").GroupBy("user_id", ""))
	assertAggResults(t, []*phparray.Array{row("user_id", 1, "field_test_1_count", 1), row("user_id", 2, "field_test_1_count", 3), row("user_id", 3, "field_test_1_count", 2)}, false)

	aggExecute(t, aggQuery("").Aggregate("field_test_1", "SUM", "", "").GroupBy("user_id", ""))
	assertAggResults(t, []*phparray.Array{row("user_id", 1, "field_test_1_sum", 1), row("user_id", 2, "field_test_1_sum", 5), row("user_id", 3, "field_test_1_sum", 5)}, false)

	aggExecute(t, aggQuery("").Aggregate("field_test_1", "SUM", "", "").Aggregate("field_test_2", "SUM", "", "").GroupBy("user_id", ""))
	assertAggResults(t, []*phparray.Array{
		row("user_id", 1, "field_test_1_sum", 1, "field_test_2_sum", 2),
		row("user_id", 2, "field_test_1_sum", 5, "field_test_2_sum", 16),
		row("user_id", 3, "field_test_1_sum", 5, "field_test_2_sum", 10)}, false)

	aggExecute(t, aggQuery("").Aggregate("field_test_1", "SUM", "", "").Aggregate("field_test_1", "COUNT", "", "").GroupBy("user_id", ""))
	assertAggResults(t, []*phparray.Array{
		row("user_id", 1, "field_test_1_sum", 1, "field_test_1_count", 1),
		row("user_id", 2, "field_test_1_sum", 5, "field_test_1_count", 3),
		row("user_id", 3, "field_test_1_sum", 5, "field_test_1_count", 2)}, false)

	aggExecute(t, aggQuery("").GroupBy("field_test_1", "").Aggregate("field_test_2", "COUNT", "", ""))
	assertAggResults(t, []*phparray.Array{row("field_test_1", 1, "field_test_2_count", 2), row("field_test_1", 2, "field_test_2_count", 3), row("field_test_1", 3, "field_test_2_count", 1)}, false)

	aggExecute(t, aggQuery("").GroupBy("field_test_1", "").Aggregate("field_test_2", "COUNT", "", "").Aggregate("field_test_2", "SUM", "", ""))
	assertAggResults(t, []*phparray.Array{
		row("field_test_1", 1, "field_test_2_count", 2, "field_test_2_sum", 9),
		row("field_test_1", 2, "field_test_2_count", 3, "field_test_2_sum", 11),
		row("field_test_1", 3, "field_test_2_count", 1, "field_test_2_sum", 8)}, false)

	aggExecute(t, aggQuery("").ConditionAggregate("field_test_1", "COUNT", 3, "=", "").GroupBy("user_id", ""))
	assertAggResults(t, []*phparray.Array{row("user_id", 2, "field_test_1_count", 3), row("user_id", 3, "field_test_1_count", 2)}, false)

	aggExecute(t, aggQuery("").Aggregate("field_test_1", "SUM", "", "").ConditionAggregate("field_test_1", "COUNT", 2, ">", "").GroupBy("user_id", ""))
	assertAggResults(t, []*phparray.Array{
		row("user_id", 2, "field_test_1_sum", 5, "field_test_1_count", 3),
		row("user_id", 3, "field_test_1_sum", 5, "field_test_1_count", 2)}, false)

	aggExecute(t, aggQuery("").ConditionAggregate("user_id", "COUNT", 2, "=", "").GroupBy("field_test_1", ""))
	assertAggResults(t, []*phparray.Array{row("field_test_1", 1, "user_id_count", 2)}, false)

	aggExecute(t, aggQuery("").ConditionAggregate("user_id", "COUNT", 2, ">", "").GroupBy("field_test_1", ""))
	assertAggResults(t, []*phparray.Array{row("field_test_1", 1, "user_id_count", 2), row("field_test_1", 2, "user_id_count", 3)}, false)

	aggExecute(t, aggQuery("").GroupBy("field_test_1", "").ConditionAggregate("field_test_2", "COUNT", 2, "=", ""))
	assertAggResults(t, []*phparray.Array{row("field_test_1", 1, "field_test_2_count", 2)}, false)

	aggExecute(t, aggQuery("").GroupBy("field_test_1", "").ConditionAggregate("field_test_2", "COUNT", 2, ">", ""))
	assertAggResults(t, []*phparray.Array{row("field_test_1", 1, "field_test_2_count", 2), row("field_test_1", 2, "field_test_2_count", 3)}, false)

	aggExecute(t, aggQuery("").GroupBy("field_test_1", "").ConditionAggregate("field_test_2", "COUNT", 2, "=", "").ConditionAggregate("field_test_2", "SUM", 8, "=", ""))
	assertAggResults(t, nil, false)

	aggExecute(t, aggQuery("OR").GroupBy("field_test_1", "").ConditionAggregate("field_test_2", "COUNT", 2, "=", "").ConditionAggregate("field_test_2", "SUM", 8, "=", ""))
	assertAggResults(t, []*phparray.Array{
		row("field_test_1", 1, "field_test_2_count", 2, "field_test_2_sum", 9),
		row("field_test_1", 3, "field_test_2_count", 1, "field_test_2_sum", 8)}, false)

	q := aggQuery("").Aggregate("field_test_1", "COUNT", "", "").GroupBy("user_id", "")
	q.Sort("user_id", "DESC", "")
	aggExecute(t, q)
	assertAggSortedResults(t, []*phparray.Array{row("user_id", 3, "field_test_1_count", 2), row("user_id", 2, "field_test_1_count", 3), row("user_id", 1, "field_test_1_count", 1)})

	q = aggQuery("").Aggregate("field_test_1", "COUNT", "", "").GroupBy("user_id", "")
	q.Sort("user_id", "ASC", "")
	aggExecute(t, q)
	assertAggSortedResults(t, []*phparray.Array{row("user_id", 1, "field_test_1_count", 1), row("user_id", 2, "field_test_1_count", 3), row("user_id", 3, "field_test_1_count", 2)})

	q = aggQuery("").ConditionAggregate("field_test_1", "COUNT", 2, ">", "").GroupBy("user_id", "")
	q.Sort("user_id", "ASC", "")
	aggExecute(t, q)
	assertAggSortedResults(t, []*phparray.Array{row("user_id", 2, "field_test_1_count", 3), row("user_id", 3, "field_test_1_count", 2)})

	aggExecute(t, aggQuery("").SortAggregate("field_test_1", "COUNT", "DESC", "").GroupBy("user_id", ""))
	assertAggSortedResults(t, []*phparray.Array{row("user_id", 2, "field_test_1_count", 3), row("user_id", 3, "field_test_1_count", 2), row("user_id", 1, "field_test_1_count", 1)})

	aggExecute(t, aggQuery("").SortAggregate("field_test_1", "COUNT", "ASC", "").GroupBy("user_id", ""))
	assertAggSortedResults(t, []*phparray.Array{row("user_id", 1, "field_test_1_count", 1), row("user_id", 3, "field_test_1_count", 2), row("user_id", 2, "field_test_1_count", 3)})

	q = aggQuery("").GroupBy("field_test_1", "").Aggregate("field_test_2", "COUNT", "", "")
	q.Sort("field_test_1", "ASC", "")
	aggExecute(t, q)
	assertAggSortedResults(t, []*phparray.Array{row("field_test_1", 1, "field_test_2_count", 2), row("field_test_1", 2, "field_test_2_count", 3), row("field_test_1", 3, "field_test_2_count", 1)})

	q = aggQuery("").GroupBy("field_test_1", "").Aggregate("field_test_2", "COUNT", "", "")
	q.Sort("field_test_1", "DESC", "")
	aggExecute(t, q)
	assertAggSortedResults(t, []*phparray.Array{row("field_test_1", 3, "field_test_2_count", 1), row("field_test_1", 2, "field_test_2_count", 3), row("field_test_1", 1, "field_test_2_count", 2)})

	aggExecute(t, aggQuery("").GroupBy("field_test_1", "").SortAggregate("field_test_2", "COUNT", "DESC", ""))
	assertAggSortedResults(t, []*phparray.Array{row("field_test_1", 2, "field_test_2_count", 3), row("field_test_1", 1, "field_test_2_count", 2), row("field_test_1", 3, "field_test_2_count", 1)})

	aggExecute(t, aggQuery("").GroupBy("field_test_1", "").SortAggregate("field_test_2", "COUNT", "ASC", ""))
	assertAggSortedResults(t, []*phparray.Array{row("field_test_1", 3, "field_test_2_count", 1), row("field_test_1", 1, "field_test_2_count", 2), row("field_test_1", 2, "field_test_2_count", 3)})
}

// EntityQueryAggregateTest_testRepeatedExecution ports:
//
//	public function testRepeatedExecution(): void {
//	  $query = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->groupBy('user_id');
//
//	  $this->queryResult = $query->execute();
//	  $this->assertResults([
//	    ['user_id' => 1],
//	    ['user_id' => 2],
//	    ['user_id' => 3],
//	  ]);
//
//	  $entity = $this->entityStorage->create([
//	    'id' => 7,
//	    'user_id' => 4,
//	    'field_test_1' => 42,
//	    'field_test_2' => 68,
//	  ]);
//	  $entity->enforceIsNew();
//	  $entity->save();
//
//	  $this->queryResult = $query->execute();
//	  $this->assertResults([
//	    ['user_id' => 1],
//	    ['user_id' => 2],
//	    ['user_id' => 3],
//	    ['user_id' => 4],
//	  ]);
//	}
func EntityQueryAggregateTest_testRepeatedExecution(t *testing.T) {
	q := aggQuery("").GroupBy("user_id", "")
	aggExecute(t, q)
	assertAggResults(t, []*phparray.Array{row("user_id", 1), row("user_id", 2), row("user_id", 3)}, false)

	e := k.Create("entity_test", phparray.Of("id", 7, "user_id", 4, "field_test_1", 42, "field_test_2", 68))
	e.EnforceIsNew(true)
	k.Save(e)

	aggExecute(t, q)
	assertAggResults(t, []*phparray.Array{row("user_id", 1), row("user_id", 2), row("user_id", 3), row("user_id", 4)}, false)
}

// EntityQueryAggregateTest_testAlterHook ports:
//
//	public function testAlterHook(): void {
//	  $basicQuery = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->groupBy('id');
//
//	  // Verify assumptions about the unaltered result.
//	  $query = clone $basicQuery;
//	  $this->queryResult = $query->execute();
//	  $this->assertResults([
//	    ['id' => 1],
//	    ['id' => 2],
//	    ['id' => 3],
//	    ['id' => 4],
//	    ['id' => 5],
//	    ['id' => 6],
//	  ]);
//
//	  // field_test_entity_query_alter() removes the entity with id '5'.
//	  $query = clone $basicQuery;
//	  $this->queryResult = $query
//	    // Add a tag that no hook function matches.
//	    ->addTag('entity_query_alter_hook_test')
//	    ->execute();
//	  $this->assertResults([
//	    ['id' => 1],
//	    ['id' => 2],
//	    ['id' => 3],
//	    ['id' => 4],
//	    ['id' => 6],
//	  ]);
//	}
func EntityQueryAggregateTest_testAlterHook(t *testing.T) {
	basicQuery := aggQuery("").GroupBy("id", "")

	// Verify assumptions about the unaltered result.
	aggExecute(t, basicQuery.Clone())
	assertAggResults(t, []*phparray.Array{row("id", 1), row("id", 2), row("id", 3), row("id", 4), row("id", 5), row("id", 6)}, false)

	// field_test_entity_query_alter() removes the entity with id '5'.
	q := basicQuery.Clone()
	q.AddTag("entity_query_alter_hook_test")
	aggExecute(t, q)
	assertAggResults(t, []*phparray.Array{row("id", 1), row("id", 2), row("id", 3), row("id", 4), row("id", 6)}, false)
}

// EntityQueryAggregateTest_testCloneAggregateIsolation ports:
//
//	public function testCloneAggregateIsolation(): void {
//	  // Original query: groups with id count > 1 are user 2 (3 rows) and user 3
//	  // (2 rows).
//	  $original = $this->entityStorage->getAggregateQuery()
//	    ->accessCheck(FALSE)
//	    ->aggregate('id', 'count')
//	    ->groupBy('user_id')
//	    ->conditionAggregate('id', 'count', 1, '>');
//
//	  $clone = clone $original;
//	  // Tightening the clone must not affect the original's conditions.
//	  $clone->conditionAggregate('id', 'count', 2, '>');
//
//	  $this->queryResult = $original->execute();
//	  $this->assertCount(2, $this->queryResult);
//	  $this->assertResults([
//	    ['user_id' => 2, 'id_count' => 3],
//	    ['user_id' => 3, 'id_count' => 2],
//	  ]);
//
//	  $this->queryResult = $clone->execute();
//	  $this->assertCount(1, $this->queryResult);
//	  $this->assertResults([
//	    ['user_id' => 2, 'id_count' => 3],
//	  ]);
//	}
func EntityQueryAggregateTest_testCloneAggregateIsolation(t *testing.T) {
	original := aggQuery("").Aggregate("id", "count", "", "").GroupBy("user_id", "").ConditionAggregate("id", "count", 1, ">", "")
	clone := original.Clone()
	// Tightening the clone must not affect the original's conditions.
	clone.ConditionAggregate("id", "count", 2, ">", "")

	aggExecute(t, original)
	assert.Equal(t, 2, aggQueryResult.Len())
	assertAggResults(t, []*phparray.Array{row("user_id", 2, "id_count", 3), row("user_id", 3, "id_count", 2)}, false)

	aggExecute(t, clone)
	assert.Equal(t, 1, aggQueryResult.Len())
	assertAggResults(t, []*phparray.Array{row("user_id", 2, "id_count", 3)}, false)
}
