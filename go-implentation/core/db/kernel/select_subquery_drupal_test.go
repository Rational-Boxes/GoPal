// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/SelectSubqueryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// SelectSubqueryTest_testFromSubquerySelect ports:
//
//	public function testFromSubquerySelect(): void {
//	  // Create a subquery, which is just a normal query object.
//	  $subquery = $this->connection->select('test_task', 'tt');
//	  $subquery->addField('tt', 'pid', 'pid');
//	  $subquery->addField('tt', 'task', 'task');
//	  $subquery->condition('priority', 1);
//
//	  for ($i = 0; $i < 2; $i++) {
//	    // Create another query that joins against the virtual table resulting
//	    // from the subquery.
//	    $select = $this->connection->select($subquery, 'tt2');
//	    $select->join('test', 't', '[t].[id] = [tt2].[pid]');
//	    $select->addField('t', 'name');
//	    if ($i) {
//	      // Use a different number of conditions here to confuse the subquery
//	      // placeholder counter, testing https://www.drupal.org/node/1112854.
//	      $select->condition('name', 'John');
//	    }
//	    $select->condition('task', 'code');
//
//	    // The resulting query should be equivalent to:
//	    // @code
//	    // SELECT t.name
//	    // FROM (SELECT tt.pid AS pid, tt.task AS task FROM test_task tt WHERE priority=1) tt
//	    //   INNER JOIN test t ON t.id=tt.pid
//	    // WHERE tt.task = 'code'
//	    // @endcode
//	    $people = $select->execute()->fetchCol();
//
//	    $this->assertCount(1, $people, 'Returned the correct number of rows.');
//	  }
//	}
func SelectSubqueryTest_testFromSubquerySelect(t *testing.T) {
	// Create a subquery, which is just a normal query object.
	subquery := connection.Select("test_task", "tt", nil)
	subquery.AddField("tt", "pid", "pid")
	subquery.AddField("tt", "task", "task")
	must(subquery.Condition("priority", int64(1), ""))
	for i := 0; i < 2; i++ {
		// Create another query that joins against the virtual table resulting
		// from the subquery.
		sel := connection.Select(subquery, "tt2", nil)
		sel.Join("test", "t", "[t].[id] = [tt2].[pid]", nil)
		sel.AddField("t", "name", "")
		if i != 0 {
			// Use a different number of conditions here to confuse the subquery
			// placeholder counter, testing https://www.drupal.org/node/1112854.
			must(sel.Condition("name", "John", ""))
		}
		must(sel.Condition("task", "code", ""))
		// The resulting query should be equivalent to:
		// @code
		// SELECT t.name
		// FROM (SELECT tt.pid AS pid, tt.task AS task FROM test_task tt WHERE priority=1) tt
		//   INNER JOIN test t ON t.id=tt.pid
		// WHERE tt.task = 'code'
		// @endcode
		people := fetchCol(t, execute(t, sel))
		assert.Len(t, 1, people, "Returned the correct number of rows.")
	}
}

// SelectSubqueryTest_testFromSubquerySelectWithLimit ports:
//
//	public function testFromSubquerySelectWithLimit(): void {
//	  // Create a subquery, which is just a normal query object.
//	  $subquery = $this->connection->select('test_task', 'tt');
//	  $subquery->addField('tt', 'pid', 'pid');
//	  $subquery->addField('tt', 'task', 'task');
//	  $subquery->orderBy('priority', 'DESC');
//	  $subquery->range(0, 1);
//
//	  // Create another query that joins against the virtual table resulting
//	  // from the subquery.
//	  $select = $this->connection->select($subquery, 'tt2');
//	  $select->join('test', 't', '[t].[id] = [tt2].[pid]');
//	  $select->addField('t', 'name');
//
//	  // The resulting query should be equivalent to:
//	  // @code
//	  // SELECT t.name
//	  // FROM (SELECT tt.pid AS pid, tt.task AS task FROM test_task tt ORDER BY priority DESC LIMIT 1 OFFSET 0) tt
//	  //   INNER JOIN test t ON t.id=tt.pid
//	  // @endcode
//	  $people = $select->execute()->fetchCol();
//
//	  $this->assertCount(1, $people, 'Returned the correct number of rows.');
//	}
func SelectSubqueryTest_testFromSubquerySelectWithLimit(t *testing.T) {
	// Create a subquery, which is just a normal query object.
	subquery := connection.Select("test_task", "tt", nil)
	subquery.AddField("tt", "pid", "pid")
	subquery.AddField("tt", "task", "task")
	subquery.OrderBy("priority", "DESC")
	subquery.SetRange(0, 1)
	// Create another query that joins against the virtual table resulting
	// from the subquery.
	sel := connection.Select(subquery, "tt2", nil)
	sel.Join("test", "t", "[t].[id] = [tt2].[pid]", nil)
	sel.AddField("t", "name", "")
	// The resulting query should be equivalent to:
	// @code
	// SELECT t.name
	// FROM (SELECT tt.pid AS pid, tt.task AS task FROM test_task tt ORDER BY priority DESC LIMIT 1 OFFSET 0) tt
	//   INNER JOIN test t ON t.id=tt.pid
	// @endcode
	people := fetchCol(t, execute(t, sel))
	assert.Len(t, 1, people, "Returned the correct number of rows.")
}

// SelectSubqueryTest_testConditionSubquerySelect ports:
//
//	public function testConditionSubquerySelect(): void {
//	  // Create a subquery, which is just a normal query object.
//	  $subquery = $this->connection->select('test_task', 'tt');
//	  $subquery->addField('tt', 'pid', 'pid');
//	  $subquery->condition('tt.priority', 1);
//
//	  // Create another query that joins against the virtual table resulting
//	  // from the subquery.
//	  $select = $this->connection->select('test_task', 'tt2');
//	  $select->addField('tt2', 'task');
//	  $select->condition('tt2.pid', $subquery, 'IN');
//
//	  // The resulting query should be equivalent to:
//	  // SELECT tt2.name
//	  // FROM test tt2
//	  // WHERE tt2.pid IN (SELECT tt.pid AS pid FROM test_task tt WHERE tt.priority=1)
//	  $people = $select->execute()->fetchCol();
//	  $this->assertCount(5, $people, 'Returned the correct number of rows.');
//	}
func SelectSubqueryTest_testConditionSubquerySelect(t *testing.T) {
	// Create a subquery, which is just a normal query object.
	subquery := connection.Select("test_task", "tt", nil)
	subquery.AddField("tt", "pid", "pid")
	must(subquery.Condition("tt.priority", int64(1), ""))
	// Create another query that joins against the virtual table resulting
	// from the subquery.
	sel := connection.Select("test_task", "tt2", nil)
	sel.AddField("tt2", "task", "")
	must(sel.Condition("tt2.pid", subquery, "IN"))
	// The resulting query should be equivalent to:
	// SELECT tt2.name
	// FROM test tt2
	// WHERE tt2.pid IN (SELECT tt.pid AS pid FROM test_task tt WHERE tt.priority=1)
	people := fetchCol(t, execute(t, sel))
	assert.Len(t, 5, people, "Returned the correct number of rows.")
}

// SelectSubqueryTest_testConditionSubquerySelect2 ports:
//
//	public function testConditionSubquerySelect2(): void {
//	  // Create a subquery, which is just a normal query object.
//	  $subquery = $this->connection->select('test', 't2');
//	  $subquery->addExpression('AVG([t2].[age])');
//
//	  // Create another query that adds a clause using the subquery.
//	  $select = $this->connection->select('test', 't');
//	  $select->addField('t', 'name');
//	  $select->condition('t.age', $subquery, '<');
//
//	  // The resulting query should be equivalent to:
//	  // SELECT t.name
//	  // FROM test t
//	  // WHERE t.age < (SELECT AVG(t2.age) FROM test t2)
//	  $people = $select->execute()->fetchCol();
//	  $this->assertEqualsCanonicalizing(['John', 'Paul'], $people, 'Returned Paul and John.');
//	}
func SelectSubqueryTest_testConditionSubquerySelect2(t *testing.T) {
	// Create a subquery, which is just a normal query object.
	subquery := connection.Select("test", "t2", nil)
	subquery.AddExpression("AVG([t2].[age])", "", nil)
	// Create another query that adds a clause using the subquery.
	sel := connection.Select("test", "t", nil)
	sel.AddField("t", "name", "")
	must(sel.Condition("t.age", subquery, "<"))
	// The resulting query should be equivalent to:
	// SELECT t.name
	// FROM test t
	// WHERE t.age < (SELECT AVG(t2.age) FROM test t2)
	people := fetchCol(t, execute(t, sel))
	assertEqualsCanonicalizing(t, []any{"John", "Paul"}, people, "Returned Paul and John.")
}

// SelectSubqueryTest_testConditionSubquerySelect3 ports:
//
//	public function testConditionSubquerySelect3(): void {
//	  // Create subquery 1, which is just a normal query object.
//	  $subquery1 = $this->connection->select('test_task', 'tt');
//	  $subquery1->addExpression('AVG([tt].[priority])');
//	  $subquery1->where('[tt].[pid] = [t].[id]');
//
//	  // Create subquery 2, which is just a normal query object.
//	  $subquery2 = $this->connection->select('test_task', 'tt2');
//	  $subquery2->addExpression('AVG([tt2].[priority])');
//
//	  // Create another query that adds a clause using the subqueries.
//	  $select = $this->connection->select('test', 't');
//	  $select->addField('t', 'name');
//	  $select->condition($subquery1, $subquery2, '>');
//
//	  // The resulting query should be equivalent to:
//	  // SELECT t.name
//	  // FROM test t
//	  // WHERE (SELECT AVG(tt.priority) FROM test_task tt WHERE tt.pid = t.id) > (SELECT AVG(tt2.priority) FROM test_task tt2)
//	  $people = $select->execute()->fetchCol();
//	  $this->assertEqualsCanonicalizing(['John'], $people, 'Returned John.');
//	}
func SelectSubqueryTest_testConditionSubquerySelect3(t *testing.T) {
	// Create subquery 1, which is just a normal query object.
	subquery1 := connection.Select("test_task", "tt", nil)
	subquery1.AddExpression("AVG([tt].[priority])", "", nil)
	subquery1.Where("[tt].[pid] = [t].[id]", nil)
	// Create subquery 2, which is just a normal query object.
	subquery2 := connection.Select("test_task", "tt2", nil)
	subquery2.AddExpression("AVG([tt2].[priority])", "", nil)
	// Create another query that adds a clause using the subqueries.
	sel := connection.Select("test", "t", nil)
	sel.AddField("t", "name", "")
	must(sel.Condition(subquery1, subquery2, ">"))
	// The resulting query should be equivalent to:
	// SELECT t.name
	// FROM test t
	// WHERE (SELECT AVG(tt.priority) FROM test_task tt WHERE tt.pid = t.id) > (SELECT AVG(tt2.priority) FROM test_task tt2)
	people := fetchCol(t, execute(t, sel))
	assertEqualsCanonicalizing(t, []any{"John"}, people, "Returned John.")
}

// SelectSubqueryTest_testConditionSubquerySelect4 ports:
//
//	public function testConditionSubquerySelect4(): void {
//	  // Create subquery 1, which is just a normal query object.
//	  $subquery1 = $this->connection->select('test_task', 'tt');
//	  $subquery1->addExpression('AVG([tt].[priority])');
//	  $subquery1->where('[tt].[pid] = [t].[id]');
//
//	  // Create subquery 2, which is just a normal query object.
//	  $subquery2 = $this->connection->select('test_task', 'tt2');
//	  $subquery2->addExpression('MIN([tt2].[priority])');
//	  $subquery2->where('[tt2].[pid] <> [t].[id]');
//
//	  // Create subquery 3, which is just a normal query object.
//	  $subquery3 = $this->connection->select('test_task', 'tt3');
//	  $subquery3->addExpression('AVG([tt3].[priority])');
//	  $subquery3->where('[tt3].[pid] <> [t].[id]');
//
//	  // Create another query that adds a clause using the subqueries.
//	  $select = $this->connection->select('test', 't');
//	  $select->addField('t', 'name');
//	  $select->condition($subquery1, [$subquery2, $subquery3], 'BETWEEN');
//
//	  // The resulting query should be equivalent to:
//	  // @code
//	  // SELECT t.name AS name
//	  // FROM {test} t
//	  // WHERE (SELECT AVG(tt.priority) AS expression FROM {test_task} tt WHERE (tt.pid = t.id))
//	  //   BETWEEN (SELECT MIN(tt2.priority) AS expression FROM {test_task} tt2 WHERE (tt2.pid <> t.id))
//	  //       AND (SELECT AVG(tt3.priority) AS expression FROM {test_task} tt3 WHERE (tt3.pid <> t.id));
//	  // @endcode
//	  $people = $select->execute()->fetchCol();
//	  $this->assertEqualsCanonicalizing(['George', 'Paul'], $people, 'Returned George and Paul.');
//	}
func SelectSubqueryTest_testConditionSubquerySelect4(t *testing.T) {
	// Create subquery 1, which is just a normal query object.
	subquery1 := connection.Select("test_task", "tt", nil)
	subquery1.AddExpression("AVG([tt].[priority])", "", nil)
	subquery1.Where("[tt].[pid] = [t].[id]", nil)
	// Create subquery 2, which is just a normal query object.
	subquery2 := connection.Select("test_task", "tt2", nil)
	subquery2.AddExpression("MIN([tt2].[priority])", "", nil)
	subquery2.Where("[tt2].[pid] <> [t].[id]", nil)
	// Create subquery 3, which is just a normal query object.
	subquery3 := connection.Select("test_task", "tt3", nil)
	subquery3.AddExpression("AVG([tt3].[priority])", "", nil)
	subquery3.Where("[tt3].[pid] <> [t].[id]", nil)
	// Create another query that adds a clause using the subqueries.
	sel := connection.Select("test", "t", nil)
	sel.AddField("t", "name", "")
	must(sel.Condition(subquery1, list(subquery2, subquery3), "BETWEEN"))
	// The resulting query should be equivalent to:
	// @code
	// SELECT t.name AS name
	// FROM {test} t
	// WHERE (SELECT AVG(tt.priority) AS expression FROM {test_task} tt WHERE (tt.pid = t.id))
	//   BETWEEN (SELECT MIN(tt2.priority) AS expression FROM {test_task} tt2 WHERE (tt2.pid <> t.id))
	//       AND (SELECT AVG(tt3.priority) AS expression FROM {test_task} tt3 WHERE (tt3.pid <> t.id));
	// @endcode
	people := fetchCol(t, execute(t, sel))
	assertEqualsCanonicalizing(t, []any{"George", "Paul"}, people, "Returned George and Paul.")
}

// SelectSubqueryTest_testJoinSubquerySelect ports:
//
//	public function testJoinSubquerySelect(): void {
//	  // Create a subquery, which is just a normal query object.
//	  $subquery = $this->connection->select('test_task', 'tt');
//	  $subquery->addField('tt', 'pid', 'pid');
//	  $subquery->condition('priority', 1);
//
//	  // Create another query that joins against the virtual table resulting
//	  // from the subquery.
//	  $select = $this->connection->select('test', 't');
//	  $select->join($subquery, 'tt', '[t].[id] = [tt].[pid]');
//	  $select->addField('t', 'name');
//
//	  // The resulting query should be equivalent to:
//	  // @code
//	  // SELECT t.name
//	  // FROM test t
//	  //   INNER JOIN (SELECT tt.pid AS pid FROM test_task tt WHERE priority=1) tt ON t.id=tt.pid
//	  // @endcode
//	  $people = $select->execute()->fetchCol();
//
//	  $this->assertCount(2, $people, 'Returned the correct number of rows.');
//	}
func SelectSubqueryTest_testJoinSubquerySelect(t *testing.T) {
	// Create a subquery, which is just a normal query object.
	subquery := connection.Select("test_task", "tt", nil)
	subquery.AddField("tt", "pid", "pid")
	must(subquery.Condition("priority", int64(1), ""))
	// Create another query that joins against the virtual table resulting
	// from the subquery.
	sel := connection.Select("test", "t", nil)
	sel.Join(subquery, "tt", "[t].[id] = [tt].[pid]", nil)
	sel.AddField("t", "name", "")
	// The resulting query should be equivalent to:
	// @code
	// SELECT t.name
	// FROM test t
	//   INNER JOIN (SELECT tt.pid AS pid FROM test_task tt WHERE priority=1) tt ON t.id=tt.pid
	// @endcode
	people := fetchCol(t, execute(t, sel))
	assert.Len(t, 2, people, "Returned the correct number of rows.")
}

// SelectSubqueryTest_testExistsSubquerySelect ports:
//
//	public function testExistsSubquerySelect(): void {
//	  // Put George into {test_people}.
//	  $this->connection->insert('test_people')
//	    ->fields([
//	      'name' => 'George',
//	      'age' => 27,
//	      'job' => 'Singer',
//	    ])
//	    ->execute();
//	  // Base query to {test}.
//	  $query = $this->connection->select('test', 't')
//	    ->fields('t', ['name']);
//	  // Subquery to {test_people}.
//	  $subquery = $this->connection->select('test_people', 'tp')
//	    ->fields('tp', ['name'])
//	    ->where('[tp].[age] = [t].[age]');
//	  $query->exists($subquery);
//	  $result = $query->execute();
//
//	  // Ensure that we got the right record.
//	  $record = $result->fetch();
//	  $this->assertEquals('George', $record->name, 'Fetched name is correct using EXISTS query.');
//	}
func SelectSubqueryTest_testExistsSubquerySelect(t *testing.T) {
	// Put George into {test_people}.
	must(connection.Insert("test_people", nil).Fields(arr(
		"name", "George",
		"age", int64(27),
		"job", "Singer",
	), nil).Execute(ctx))
	// Base query to {test}.
	query := connection.Select("test", "t", nil).AddFields("t", "name")
	// Subquery to {test_people}.
	subquery := connection.Select("test_people", "tp", nil).AddFields("tp", "name").Where("[tp].[age] = [t].[age]", nil)
	query.Exists(subquery)
	result := execute(t, query)
	// Ensure that we got the right record.
	record := fetch(t, result)
	assertEquals(t, "George", prop(record, "name"), "Fetched name is correct using EXISTS query.")
}

// SelectSubqueryTest_testNotExistsSubquerySelect ports:
//
//	public function testNotExistsSubquerySelect(): void {
//	  // Put George into {test_people}.
//	  $this->connection->insert('test_people')
//	    ->fields([
//	      'name' => 'George',
//	      'age' => 27,
//	      'job' => 'Singer',
//	    ])
//	    ->execute();
//
//	  // Base query to {test}.
//	  $query = $this->connection->select('test', 't')
//	    ->fields('t', ['name']);
//	  // Subquery to {test_people}.
//	  $subquery = $this->connection->select('test_people', 'tp')
//	    ->fields('tp', ['name'])
//	    ->where('[tp].[age] = [t].[age]');
//	  $query->notExists($subquery);
//
//	  // Ensure that we got the right number of records.
//	  $people = $query->execute()->fetchCol();
//	  $this->assertCount(3, $people, 'NOT EXISTS query returned the correct results.');
//	}
func SelectSubqueryTest_testNotExistsSubquerySelect(t *testing.T) {
	// Put George into {test_people}.
	must(connection.Insert("test_people", nil).Fields(arr(
		"name", "George",
		"age", int64(27),
		"job", "Singer",
	), nil).Execute(ctx))
	// Base query to {test}.
	query := connection.Select("test", "t", nil).AddFields("t", "name")
	// Subquery to {test_people}.
	subquery := connection.Select("test_people", "tp", nil).AddFields("tp", "name").Where("[tp].[age] = [t].[age]", nil)
	query.NotExists(subquery)
	// Ensure that we got the right number of records.
	people := fetchCol(t, execute(t, query))
	assert.Len(t, 3, people, "NOT EXISTS query returned the correct results.")
}
