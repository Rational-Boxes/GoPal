// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/SelectCloneTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// SelectCloneTest_testSelectConditionSubQueryCloning ports:
//
//	public function testSelectConditionSubQueryCloning(): void {
//	  $subquery = $this->connection->select('test', 't');
//	  $subquery->addField('t', 'id', 'id');
//	  $subquery->condition('age', 28, '<');
//
//	  $query = $this->connection->select('test', 't');
//	  $query->addField('t', 'name', 'name');
//	  $query->condition('id', $subquery, 'IN');
//
//	  $clone = clone $query;
//
//	  // Cloned query should have a different unique identifier.
//	  $this->assertNotEquals($query->uniqueIdentifier(), $clone->uniqueIdentifier());
//
//	  // Cloned query should not be altered by the following modification
//	  // happening on original query.
//	  $subquery->condition('age', 25, '>');
//
//	  $clone_result = $clone->countQuery()->execute()->fetchField();
//	  $query_result = $query->countQuery()->execute()->fetchField();
//
//	  // Make sure the cloned query has not been modified.
//	  $this->assertEquals(3, $clone_result, 'The cloned query returns the expected number of rows');
//	  $this->assertEquals(2, $query_result, 'The query returns the expected number of rows');
//	}
func SelectCloneTest_testSelectConditionSubQueryCloning(t *testing.T) {
	subquery := connection.Select("test", "t", nil)
	subquery.AddField("t", "id", "id")
	must(subquery.Condition("age", int64(28), "<"))
	query := connection.Select("test", "t", nil)
	query.AddField("t", "name", "name")
	must(query.Condition("id", subquery, "IN"))
	clone := query.Clone()
	// Cloned query should have a different unique identifier.
	assert.NotEqual(t, query.UniqueIdentifier(), clone.UniqueIdentifier())
	// Cloned query should not be altered by the following modification
	// happening on original query.
	must(subquery.Condition("age", int64(25), ">"))
	cloneResult := fetchFieldOf(t, execute(t, clone.CountQuery()))
	queryResult := fetchFieldOf(t, execute(t, query.CountQuery()))
	// Make sure the cloned query has not been modified.
	assertEquals(t, 3, cloneResult, "The cloned query returns the expected number of rows")
	assertEquals(t, 2, queryResult, "The query returns the expected number of rows")
}

// SelectCloneTest_testNestedQueryCloning ports:
//
//	public function testNestedQueryCloning(): void {
//	  $sub_query = $this->connection->select('test', 't');
//	  $sub_query->addField('t', 'id', 'id');
//	  $sub_query->condition('age', 28, '<');
//
//	  $query = $this->connection->select($sub_query, 't');
//
//	  $clone = clone $query;
//
//	  // Cloned query should have a different unique identifier.
//	  $this->assertNotEquals($query->uniqueIdentifier(), $clone->uniqueIdentifier());
//
//	  // Cloned query should not be altered by the following modification
//	  // happening on original query.
//	  $sub_query->condition('age', 25, '>');
//
//	  $clone_result = $clone->countQuery()->execute()->fetchField();
//	  $query_result = $query->countQuery()->execute()->fetchField();
//
//	  // Make sure the cloned query has not been modified.
//	  $this->assertEquals(3, $clone_result, 'The cloned query returns the expected number of rows');
//	  $this->assertEquals(2, $query_result, 'The query returns the expected number of rows');
//	}
func SelectCloneTest_testNestedQueryCloning(t *testing.T) {
	subQuery := connection.Select("test", "t", nil)
	subQuery.AddField("t", "id", "id")
	must(subQuery.Condition("age", int64(28), "<"))
	query := connection.Select(subQuery, "t", nil)
	clone := query.Clone()
	// Cloned query should have a different unique identifier.
	assert.NotEqual(t, query.UniqueIdentifier(), clone.UniqueIdentifier())
	// Cloned query should not be altered by the following modification
	// happening on original query.
	must(subQuery.Condition("age", int64(25), ">"))
	cloneResult := fetchFieldOf(t, execute(t, clone.CountQuery()))
	queryResult := fetchFieldOf(t, execute(t, query.CountQuery()))
	// Make sure the cloned query has not been modified.
	assertEquals(t, 3, cloneResult, "The cloned query returns the expected number of rows")
	assertEquals(t, 2, queryResult, "The query returns the expected number of rows")
}
