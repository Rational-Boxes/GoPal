// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/SelectComplexTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// SelectComplexTest_testDefaultJoin ports:
//
//	public function testDefaultJoin(): void {
//	  $query = $this->connection->select('test_task', 't');
//	  $people_alias = $query->join('test', 'p', '[t].[pid] = [p].[id]');
//	  $name_field = $query->addField($people_alias, 'name', 'name');
//	  $query->addField('t', 'task', 'task');
//	  $priority_field = $query->addField('t', 'priority', 'priority');
//
//	  $query->orderBy($priority_field);
//	  $result = $query->execute();
//
//	  $num_records = 0;
//	  $last_priority = 0;
//	  // Verify that the results are returned in the correct order.
//	  foreach ($result as $record) {
//	    $num_records++;
//	    $this->assertGreaterThanOrEqual($last_priority, $record->$priority_field);
//	    $this->assertNotSame('Ringo', $record->$name_field, 'Person without a task not selected.');
//	    $last_priority = $record->$priority_field;
//	  }
//
//	  $this->assertEquals(7, $num_records, 'Returned the correct number of rows.');
//	}
func SelectComplexTest_testDefaultJoin(t *testing.T) {
	query := connection.Select("test_task", "t", nil)
	peopleAlias := query.Join("test", "p", "[t].[pid] = [p].[id]", nil)
	nameField := query.AddField(peopleAlias, "name", "name")
	query.AddField("t", "task", "task")
	priorityField := query.AddField("t", "priority", "priority")
	query.OrderBy(priorityField, "")
	result := execute(t, query)
	numRecords := 0
	var lastPriority any = int64(0)
	// Verify that the results are returned in the correct order.
	for _, record := range rows(t, result) {
		numRecords++
		assert.True(t, phparray.Compare(prop(record, priorityField), lastPriority) >= 0)
		assert.True(t, prop(record, nameField) != "Ringo", "Person without a task not selected.")
		lastPriority = prop(record, priorityField)
	}
	assertEquals(t, 7, numRecords, "Returned the correct number of rows.")
}

// SelectComplexTest_testLeftOuterJoin ports:
//
//	public function testLeftOuterJoin(): void {
//	  $query = $this->connection->select('test', 'p');
//	  $people_alias = $query->leftJoin('test_task', 't', '[t].[pid] = [p].[id]');
//	  $name_field = $query->addField('p', 'name', 'name');
//	  $query->addField($people_alias, 'task', 'task');
//	  $query->addField($people_alias, 'priority', 'priority');
//
//	  $query->orderBy($name_field);
//	  $result = $query->execute();
//
//	  $num_records = 0;
//	  $last_name = '0';
//
//	  // Verify that the results are returned in the correct order.
//	  foreach ($result as $record) {
//	    $num_records++;
//	    $this->assertGreaterThanOrEqual(0, strcmp($record->$name_field, $last_name));
//	  }
//
//	  $this->assertEquals(8, $num_records, 'Returned the correct number of rows.');
//	}
func SelectComplexTest_testLeftOuterJoin(t *testing.T) {
	query := connection.Select("test", "p", nil)
	peopleAlias := query.LeftJoin("test_task", "t", "[t].[pid] = [p].[id]", nil)
	nameField := query.AddField("p", "name", "name")
	query.AddField(peopleAlias, "task", "task")
	query.AddField(peopleAlias, "priority", "priority")
	query.OrderBy(nameField, "")
	result := execute(t, query)
	numRecords := 0
	lastName := "0"
	// Verify that the results are returned in the correct order.
	for _, record := range rows(t, result) {
		numRecords++
		assert.True(t, strings.Compare(prop(record, nameField).(string), lastName) >= 0)
	}
	assertEquals(t, 8, numRecords, "Returned the correct number of rows.")
}

// SelectComplexTest_testGroupBy ports:
//
//	public function testGroupBy(): void {
//	  $query = $this->connection->select('test_task', 't');
//	  $count_field = $query->addExpression('COUNT([task])', 'num');
//	  $task_field = $query->addField('t', 'task');
//	  $query->orderBy($count_field);
//	  $query->groupBy($task_field);
//
//	  $this->assertMatchesRegularExpression("/ORDER BY .*[^\w\s]num[^\w\s]/", (string) $query);
//	  $this->assertMatchesRegularExpression("/GROUP BY .*[^\w\s]task[^\w\s]/", (string) $query);
//
//	  $result = $query->execute();
//
//	  $num_records = 0;
//	  $last_count = 0;
//	  $records = [];
//	  // Verify that the results are returned in the correct order.
//	  foreach ($result as $record) {
//	    $num_records++;
//	    $this->assertGreaterThanOrEqual($last_count, $record->$count_field);
//	    $last_count = $record->$count_field;
//	    $records[$record->$task_field] = $record->$count_field;
//	  }
//
//	  $correct_results = [
//	    'eat' => 1,
//	    'sleep' => 2,
//	    'code' => 1,
//	    'found new band' => 1,
//	    'perform at superbowl' => 1,
//	  ];
//
//	  foreach ($correct_results as $task => $count) {
//	    $this->assertEquals($count, $records[$task], "Correct number of '$task' records found.");
//	  }
//
//	  $this->assertEquals(6, $num_records, 'Returned the correct number of total rows.');
//	}
func SelectComplexTest_testGroupBy(t *testing.T) {
	query := connection.Select("test_task", "t", nil)
	countField := query.AddExpression("COUNT([task])", "num", nil)
	taskField := query.AddField("t", "task", "")
	query.OrderBy(countField, "")
	query.GroupBy(taskField)
	assert.Match(t, regexp.MustCompile(`ORDER BY .*[^\w\s]num[^\w\s]`).MatchString(query.String()), `/ORDER BY .*[^\w\s]num[^\w\s]/`, query.String())
	assert.Match(t, regexp.MustCompile(`GROUP BY .*[^\w\s]task[^\w\s]`).MatchString(query.String()), `/GROUP BY .*[^\w\s]task[^\w\s]/`, query.String())
	result := execute(t, query)
	numRecords := 0
	var lastCount any = int64(0)
	records := phparray.New()
	// Verify that the results are returned in the correct order.
	for _, record := range rows(t, result) {
		numRecords++
		assert.True(t, phparray.Compare(prop(record, countField), lastCount) >= 0)
		lastCount = prop(record, countField)
		records.Set(prop(record, taskField), prop(record, countField))
	}
	correctResults := arr(
		"eat", int64(1),
		"sleep", int64(2),
		"code", int64(1),
		"found new band", int64(1),
		"perform at superbowl", int64(1),
	)
	for task, count := range correctResults.All() {
		assertEquals(t, count, records.Value(task), fmt.Sprintf("Correct number of '%v' records found.", task))
	}
	assertEquals(t, 6, numRecords, "Returned the correct number of total rows.")
}

// SelectComplexTest_testGroupByAndHaving ports:
//
//	public function testGroupByAndHaving(): void {
//	  $query = $this->connection->select('test_task', 't');
//	  $count_field = $query->addExpression('COUNT([task])', 'num');
//	  $task_field = $query->addField('t', 'task');
//	  $query->orderBy($count_field);
//	  $query->groupBy($task_field);
//	  $query->having('COUNT([task]) >= 2');
//	  $result = $query->execute();
//
//	  $num_records = 0;
//	  $last_count = 0;
//	  $records = [];
//	  // Verify that the results are returned in the correct order.
//	  foreach ($result as $record) {
//	    $num_records++;
//	    $this->assertGreaterThanOrEqual(2, $record->$count_field);
//	    $this->assertGreaterThanOrEqual($last_count, $record->$count_field);
//	    $last_count = $record->$count_field;
//	    $records[$record->$task_field] = $record->$count_field;
//	  }
//
//	  $correct_results = [
//	    'sleep' => 2,
//	  ];
//
//	  foreach ($correct_results as $task => $count) {
//	    $this->assertEquals($count, $records[$task], "Correct number of '$task' records found.");
//	  }
//
//	  $this->assertEquals(1, $num_records, 'Returned the correct number of total rows.');
//	}
func SelectComplexTest_testGroupByAndHaving(t *testing.T) {
	query := connection.Select("test_task", "t", nil)
	countField := query.AddExpression("COUNT([task])", "num", nil)
	taskField := query.AddField("t", "task", "")
	query.OrderBy(countField, "")
	query.GroupBy(taskField)
	query.Having("COUNT([task]) >= 2", nil)
	result := execute(t, query)
	numRecords := 0
	var lastCount any = int64(0)
	records := phparray.New()
	// Verify that the results are returned in the correct order.
	for _, record := range rows(t, result) {
		numRecords++
		assert.True(t, phparray.Compare(prop(record, countField), int64(2)) >= 0)
		assert.True(t, phparray.Compare(prop(record, countField), lastCount) >= 0)
		lastCount = prop(record, countField)
		records.Set(prop(record, taskField), prop(record, countField))
	}
	correctResults := arr(
		"sleep", int64(2),
	)
	for task, count := range correctResults.All() {
		assertEquals(t, count, records.Value(task), fmt.Sprintf("Correct number of '%v' records found.", task))
	}
	assertEquals(t, 1, numRecords, "Returned the correct number of total rows.")
}

// SelectComplexTest_testRange ports:
//
//	public function testRange(): void {
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'name');
//	  $query->addField('test', 'age', 'age');
//	  $query->range(0, 2);
//	  $query_result = $query->countQuery()->execute()->fetchField();
//
//	  $this->assertEquals(2, $query_result, 'Returned the correct number of rows.');
//	}
func SelectComplexTest_testRange(t *testing.T) {
	query := connection.Select("test", "", nil)
	query.AddField("test", "name", "")
	query.AddField("test", "age", "age")
	query.SetRange(0, 2)
	queryResult := fetchFieldOf(t, execute(t, query.CountQuery()))
	assertEquals(t, 2, queryResult, "Returned the correct number of rows.")
}

// SelectComplexTest_testRangeUndo ports:
//
//	public function testRangeUndo(): void {
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'name');
//	  $query->addField('test', 'age', 'age');
//	  $query->range(0, 2);
//	  $query->range(NULL, NULL);
//	  $query_result = $query->countQuery()->execute()->fetchField();
//
//	  $this->assertEquals(4, $query_result, 'Returned the correct number of rows.');
//	}
func SelectComplexTest_testRangeUndo(t *testing.T) {
	query := connection.Select("test", "", nil)
	query.AddField("test", "name", "")
	query.AddField("test", "age", "age")
	query.SetRange(0, 2)
	query.ClearRange()
	queryResult := fetchFieldOf(t, execute(t, query.CountQuery()))
	assertEquals(t, 4, queryResult, "Returned the correct number of rows.")
}

// SelectComplexTest_testDistinct ports:
//
//	public function testDistinct(): void {
//	  $query = $this->connection->select('test_task');
//	  $query->addField('test_task', 'task');
//	  $query->orderBy('task');
//	  $query->distinct();
//	  $query_result = $query->execute()->fetchAll(FetchAs::Column);
//
//	  $expected_result = ['code', 'eat', 'found new band', 'perform at superbowl', 'sing', 'sleep'];
//	  $this->assertEquals($query_result, $expected_result, 'Returned the correct result.');
//	}
func SelectComplexTest_testDistinct(t *testing.T) {
	query := connection.Select("test_task", "", nil)
	query.AddField("test_task", "task", "")
	query.OrderBy("task", "")
	query.Distinct(true)
	fetchMode := db.FetchColumn
	queryResult := must(execute(t, query).FetchAll(&fetchMode, -1, nil))
	expectedResult := []any{"code", "eat", "found new band", "perform at superbowl", "sing", "sleep"}
	assert.Equal(t, queryResult, expectedResult, "Returned the correct result.")
}

// SelectComplexTest_testCountQuery ports:
//
//	public function testCountQuery(): void {
//	  $query = $this->connection->select('test');
//	  $name_field = $query->addField('test', 'name');
//	  $age_field = $query->addField('test', 'age', 'age');
//	  $query->orderBy('name');
//
//	  $count = $query->countQuery()->execute()->fetchField();
//
//	  $this->assertEquals(4, $count, 'Counted the correct number of records.');
//
//	  // Now make sure we didn't break the original query!  We should still have
//	  // all of the fields we asked for.
//	  $record = $query->execute()->fetch();
//	  $this->assertEquals('George', $record->{$name_field}, 'Correct data retrieved.');
//	  $this->assertEquals(27, $record->{$age_field}, 'Correct data retrieved.');
//	}
func SelectComplexTest_testCountQuery(t *testing.T) {
	query := connection.Select("test", "", nil)
	nameField := query.AddField("test", "name", "")
	ageField := query.AddField("test", "age", "age")
	query.OrderBy("name", "")
	count := fetchFieldOf(t, execute(t, query.CountQuery()))
	assertEquals(t, 4, count, "Counted the correct number of records.")
	// Now make sure we didn't break the original query!  We should still have
	// all of the fields we asked for.
	record := fetch(t, execute(t, query))
	assertEquals(t, "George", prop(record, nameField), "Correct data retrieved.")
	assertEquals(t, 27, prop(record, ageField), "Correct data retrieved.")
}

// SelectComplexTest_testHavingCountQuery ports:
//
//	public function testHavingCountQuery(): void {
//	  $query = $this->connection->select('test')
//	    ->extend(PagerSelectExtender::class)
//	    ->groupBy('age')
//	    ->having('[age] + 1 > 0');
//	  $query->addField('test', 'age');
//	  $query->addExpression('[age] + 1');
//	  $count = count($query->execute()->fetchCol());
//	  $this->assertEquals(4, $count, 'Counted the correct number of records.');
//	}
func SelectComplexTest_testHavingCountQuery(t *testing.T) {
	query := must(connection.Select("test", "", nil).Extend(db.PagerSelectExtenderClass))
	query.GroupBy("age").Having("[age] + 1 > 0", nil)
	query.AddField("test", "age", "")
	query.AddExpression("[age] + 1", "", nil)
	count := len(fetchCol(t, execute(t, query)))
	assertEquals(t, 4, count, "Counted the correct number of records.")
}

// SelectComplexTest_testCountQueryRemovals ports:
//
//	public function testCountQueryRemovals(): void {
//	  $query = $this->connection->select('test');
//	  $query->fields('test');
//	  $query->orderBy('name');
//	  $count = $query->countQuery();
//
//	  // Check that the 'all_fields' statement is handled properly.
//	  $tables = $query->getTables();
//	  $this->assertEquals(1, $tables['test']['all_fields'], 'Query correctly sets \'all_fields\' statement.');
//	  $tables = $count->getTables();
//	  $this->assertFalse(isset($tables['test']['all_fields']), 'Count query correctly unsets \'all_fields\' statement.');
//
//	  // Check that the ordering clause is handled properly.
//	  $orderby = $query->getOrderBy();
//	  // The orderby string is different for PostgreSQL.
//	  // @see Drupal\pgsql\Driver\Database\pgsql\Select::orderBy()
//	  $db_type = Database::getConnection()->databaseType();
//	  $this->assertEquals($db_type == 'pgsql' ? 'ASC NULLS FIRST' : 'ASC', $orderby['name'], 'Query correctly sets ordering clause.');
//	  $orderby = $count->getOrderBy();
//	  $this->assertFalse(isset($orderby['name']), 'Count query correctly unsets ordering clause.');
//
//	  // Make sure that the count query works.
//	  $count = $count->execute()->fetchField();
//
//	  $this->assertEquals(4, $count, 'Counted the correct number of records.');
//	}
func SelectComplexTest_testCountQueryRemovals(t *testing.T) {
	query := connection.Select("test", "", nil)
	query.AddFields("test")
	query.OrderBy("name", "")
	count := query.CountQuery()
	// Check that the 'all_fields' statement is handled properly.
	table, _ := query.Table("test")
	assertEquals(t, 1, table.AllFields, "Query correctly sets 'all_fields' statement.")
	_, isSet := count.Table("test")
	assert.False(t, isSet, "Count query correctly unsets 'all_fields' statement.")
	// Check that the ordering clause is handled properly.
	orderBy := orderByOf(query)
	// The orderby string is different for PostgreSQL.
	// @see Drupal\pgsql\Driver\Database\pgsql\Select::orderBy()
	dbType := must(database.GetConnection(ctx, "default", "")).Driver().DatabaseType()
	want := "ASC"
	if dbType == "pgsql" {
		want = "ASC NULLS FIRST"
	}
	assertEquals(t, want, orderBy.Value("name"), "Query correctly sets ordering clause.")
	orderBy = orderByOf(count)
	assert.False(t, orderBy.Has("name"), "Count query correctly unsets ordering clause.")
	// Make sure that the count query works.
	countResult := fetchFieldOf(t, execute(t, count))
	assertEquals(t, 4, countResult, "Counted the correct number of records.")
}

// SelectComplexTest_testCountQueryFieldRemovals ports:
//
//	public function testCountQueryFieldRemovals(): void {
//	  // countQuery should remove all fields and expressions, so this can be
//	  // tested by adding a non-existent field and expression: if it ends
//	  // up in the query, an error will be thrown. If not, it will return the
//	  // number of records, which in this case happens to be 4 (there are four
//	  // records in the {test} table).
//	  $query = $this->connection->select('test');
//	  $query->fields('test', ['fail']);
//	  $this->assertEquals(4, $query->countQuery()->execute()->fetchField(), 'Count Query removed fields');
//
//	  $query = $this->connection->select('test');
//	  $query->addExpression('[fail]');
//	  $this->assertEquals(4, $query->countQuery()->execute()->fetchField(), 'Count Query removed expressions');
//	}
func SelectComplexTest_testCountQueryFieldRemovals(t *testing.T) {
	// countQuery should remove all fields and expressions, so this can be
	// tested by adding a non-existent field and expression: if it ends
	// up in the query, an error will be thrown. If not, it will return the
	// number of records, which in this case happens to be 4 (there are four
	// records in the {test} table).
	query := connection.Select("test", "", nil)
	query.AddFields("test", "fail")
	assertEquals(t, 4, fetchFieldOf(t, execute(t, query.CountQuery())), "Count Query removed fields")
	query = connection.Select("test", "", nil)
	query.AddExpression("[fail]", "", nil)
	assertEquals(t, 4, fetchFieldOf(t, execute(t, query.CountQuery())), "Count Query removed expressions")
}

// SelectComplexTest_testCountQueryDistinct ports:
//
//	public function testCountQueryDistinct(): void {
//	  $query = $this->connection->select('test_task');
//	  $query->addField('test_task', 'task');
//	  $query->distinct();
//
//	  $count = $query->countQuery()->execute()->fetchField();
//
//	  $this->assertEquals(6, $count, 'Counted the correct number of records.');
//	}
func SelectComplexTest_testCountQueryDistinct(t *testing.T) {
	query := connection.Select("test_task", "", nil)
	query.AddField("test_task", "task", "")
	query.Distinct(true)
	count := fetchFieldOf(t, execute(t, query.CountQuery()))
	assertEquals(t, 6, count, "Counted the correct number of records.")
}

// SelectComplexTest_testCountQueryGroupBy ports:
//
//	public function testCountQueryGroupBy(): void {
//	  $query = $this->connection->select('test_task');
//	  $query->addField('test_task', 'pid');
//	  $query->groupBy('pid');
//
//	  $count = $query->countQuery()->execute()->fetchField();
//
//	  $this->assertEquals(3, $count, 'Counted the correct number of records.');
//
//	  // Use a column alias as, without one, the query can succeed for the wrong
//	  // reason.
//	  $query = $this->connection->select('test_task');
//	  $query->addField('test_task', 'pid', 'pid_alias');
//	  $query->addExpression('COUNT([test_task].[task])', 'count');
//	  $query->groupBy('pid_alias');
//	  $query->orderBy('pid_alias', 'asc');
//
//	  $count = $query->countQuery()->execute()->fetchField();
//
//	  $this->assertEquals(3, $count, 'Counted the correct number of records.');
//	}
func SelectComplexTest_testCountQueryGroupBy(t *testing.T) {
	query := connection.Select("test_task", "", nil)
	query.AddField("test_task", "pid", "")
	query.GroupBy("pid")
	count := fetchFieldOf(t, execute(t, query.CountQuery()))
	assertEquals(t, 3, count, "Counted the correct number of records.")
	// Use a column alias as, without one, the query can succeed for the wrong
	// reason.
	query = connection.Select("test_task", "", nil)
	query.AddField("test_task", "pid", "pid_alias")
	query.AddExpression("COUNT([test_task].[task])", "count", nil)
	query.GroupBy("pid_alias")
	query.OrderBy("pid_alias", "asc")
	count = fetchFieldOf(t, execute(t, query.CountQuery()))
	assertEquals(t, 3, count, "Counted the correct number of records.")
}

// SelectComplexTest_testNestedConditions ports:
//
//	public function testNestedConditions(): void {
//	  // This query should translate to:
//	  // "SELECT job FROM {test} WHERE name = 'Paul' AND (age = 26 OR age = 27)"
//	  // That should find only one record. Yes it's a non-optimal way of writing
//	  // that query but that's not the point!
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'job');
//	  $query->condition('name', 'Paul');
//	  $query->condition(($this->connection->condition('OR'))->condition('age', 26)->condition('age', 27));
//
//	  $job = $query->execute()->fetchField();
//	  $this->assertEquals('Songwriter', $job, 'Correct data retrieved.');
//	}
func SelectComplexTest_testNestedConditions(t *testing.T) {
	// This query should translate to:
	// "SELECT job FROM {test} WHERE name = 'Paul' AND (age = 26 OR age = 27)"
	// That should find only one record. Yes it's a non-optimal way of writing
	// that query but that's not the point!
	query := connection.Select("test", "", nil)
	query.AddField("test", "job", "")
	must(query.Condition("name", "Paul", ""))
	or := must(connection.Condition("OR").Condition("age", int64(26), ""))
	or = must(or.Condition("age", int64(27), ""))
	must(query.Condition(or, nil, ""))
	job := fetchFieldOf(t, execute(t, query))
	assertEquals(t, "Songwriter", job, "Correct data retrieved.")
}

// SelectComplexTest_testJoinTwice ports:
//
//	public function testJoinTwice(): void {
//	  $query = $this->connection->select('test')->fields('test');
//	  $alias = $query->join('test', 'test', '[test].[job] = [%alias].[job]');
//	  $query->addField($alias, 'name', 'other_name');
//	  $query->addField($alias, 'job', 'other_job');
//	  $query->where("[$alias].[name] <> [test].[name]");
//	  $crowded_job = $query->execute()->fetch();
//	  $this->assertEquals($crowded_job->other_job, $crowded_job->job, 'Correctly joined same table twice.');
//	  $this->assertNotEquals($crowded_job->other_name, $crowded_job->name, 'Correctly joined same table twice.');
//	}
func SelectComplexTest_testJoinTwice(t *testing.T) {
	query := connection.Select("test", "", nil).AddFields("test")
	alias := query.Join("test", "test", "[test].[job] = [%alias].[job]", nil)
	query.AddField(alias, "name", "other_name")
	query.AddField(alias, "job", "other_job")
	query.Where("["+alias+"].[name] <> [test].[name]", nil)
	crowdedJob := fetch(t, execute(t, query))
	assertEquals(t, prop(crowdedJob, "other_job"), prop(crowdedJob, "job"), "Correctly joined same table twice.")
	assert.False(t, phparray.LooseEqual(prop(crowdedJob, "other_name"), prop(crowdedJob, "name")), "Correctly joined same table twice.")
}

// SelectComplexTest_testJoinSubquery ports:
//
//	public function testJoinSubquery(): void {
//	  $account = User::create([
//	    'name' => $this->randomMachineName(),
//	    'mail' => $this->randomMachineName() . '@example.com',
//	  ]);
//
//	  $query = Database::getConnection('replica')->select('test_task', 'tt');
//	  $query->addExpression('[tt].[pid] + 1', 'abc');
//	  $query->condition('priority', 1, '>');
//	  $query->condition('priority', 100, '<');
//
//	  $subquery = $this->connection->select('test', 'tp');
//	  $subquery->join('test_one_blob', 'tpb', '[tp].[id] = [tpb].[id]');
//	  $subquery->join('node', 'n', '[tp].[id] = [n].[nid]');
//	  $subquery->addTag('node_access');
//	  $subquery->addMetaData('account', $account);
//	  $subquery->addField('tp', 'id');
//	  $subquery->condition('age', 5, '>');
//	  $subquery->condition('age', 500, '<');
//
//	  $query->leftJoin($subquery, 'sq', '[tt].[pid] = [sq].[id]');
//	  $query->join('test_one_blob', 'tb3', '[tt].[pid] = [tb3].[id]');
//
//	  // Construct the query string.
//	  // This is the same sequence that SelectQuery::execute() goes through.
//	  $query->preExecute();
//	  $query->getArguments();
//	  $str = (string) $query;
//
//	  // Verify that the string only has one copy of condition placeholder 0.
//	  $pos = strpos($str, 'db_condition_placeholder_0', 0);
//	  $pos2 = strpos($str, 'db_condition_placeholder_0', $pos + 1);
//	  $this->assertFalse($pos2, 'Condition placeholder is not repeated.');
//	}
func SelectComplexTest_testJoinSubquery(t *testing.T) {
	// adapt: the user module is not ported; the account is only the subquery's metadata,
	// which nothing reads (no node_access alter is enabled), so a stand-in holds its values.
	account := arr(
		"name", testkit.RandomMachineName(t, 8),
		"mail", testkit.RandomMachineName(t, 8)+"@example.com",
	)
	query := must(database.GetConnection(ctx, "replica", "")).Select("test_task", "tt", nil)
	query.AddExpression("[tt].[pid] + 1", "abc", nil)
	must(query.Condition("priority", int64(1), ">"))
	must(query.Condition("priority", int64(100), "<"))
	subquery := connection.Select("test", "tp", nil)
	subquery.Join("test_one_blob", "tpb", "[tp].[id] = [tpb].[id]", nil)
	subquery.Join("node", "n", "[tp].[id] = [n].[nid]", nil)
	subquery.AddTag("node_access")
	subquery.AddMetaData("account", account)
	subquery.AddField("tp", "id", "")
	must(subquery.Condition("age", int64(5), ">"))
	must(subquery.Condition("age", int64(500), "<"))
	query.LeftJoin(subquery, "sq", "[tt].[pid] = [sq].[id]", nil)
	query.Join("test_one_blob", "tb3", "[tt].[pid] = [tb3].[id]", nil)
	// Construct the query string.
	// This is the same sequence that SelectQuery::execute() goes through.
	query.PreExecute(nil)
	must(query.GetArguments(nil))
	str := query.String()
	// Verify that the string only has one copy of condition placeholder 0.
	pos := strings.Index(str, "db_condition_placeholder_0")
	pos2 := strings.Index(str[pos+1:], "db_condition_placeholder_0")
	assert.True(t, pos >= 0)
	assert.True(t, pos2 < 0, "Condition placeholder is not repeated.")
}

// SelectComplexTest_testSelectWithRowCount ports:
//
//	public function testSelectWithRowCount(): void {
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'name');
//	  $result = $query->execute();
//	  try {
//	    $result->rowCount();
//	    $exception = FALSE;
//	  }
//	  catch (RowCountException) {
//	    $exception = TRUE;
//	  }
//	  $this->assertTrue($exception, 'Exception was thrown');
//	}
func SelectComplexTest_testSelectWithRowCount(t *testing.T) {
	query := connection.Select("test", "", nil)
	query.AddField("test", "name", "")
	result := execute(t, query)
	_, err := result.RowCount()
	exception := errors.Is(err, db.ErrRowCount)
	assert.True(t, exception, "Exception was thrown")
}

// SelectComplexTest_testJoinConditionObject ports:
//
//	public function testJoinConditionObject(): void {
//	  // Same test as testDefaultJoin, but with a Condition object.
//	  $query = $this->connection->select('test_task', 't');
//	  $join_cond = ($this->connection->condition('AND'))->where('[t].[pid] = [p].[id]');
//	  $people_alias = $query->join('test', 'p', $join_cond);
//	  $name_field = $query->addField($people_alias, 'name', 'name');
//	  $query->addField('t', 'task', 'task');
//	  $priority_field = $query->addField('t', 'priority', 'priority');
//
//	  $query->orderBy($priority_field);
//	  $result = $query->execute();
//
//	  $num_records = 0;
//	  $last_priority = 0;
//	  foreach ($result as $record) {
//	    $num_records++;
//	    // Verify that the results are returned in the correct order.
//	    $this->assertGreaterThanOrEqual($last_priority, $record->$priority_field);
//	    $this->assertNotSame('Ringo', $record->$name_field, 'Person without a task not selected.');
//	    $last_priority = $record->$priority_field;
//	  }
//
//	  $this->assertEquals(7, $num_records, 'Returned the correct number of rows.');
//
//	  // Test a condition object that creates placeholders.
//	  $t1_name = 'John';
//	  $t2_name = 'George';
//	  $join_cond = ($this->connection->condition('AND'))
//	    ->condition('t1.name', $t1_name)
//	    ->condition('t2.name', $t2_name);
//	  $query = $this->connection->select('test', 't1');
//	  $query->innerJoin('test', 't2', $join_cond);
//	  $query->addField('t1', 'name', 't1_name');
//	  $query->addField('t2', 'name', 't2_name');
//
//	  $num_records = $query->countQuery()->execute()->fetchField();
//	  $this->assertEquals(1, $num_records, 'Query expected to return 1 row. Actual: ' . $num_records);
//	  if ($num_records == 1) {
//	    $record = $query->execute()->fetchObject();
//	    $this->assertEquals($t1_name, $record->t1_name, 'Query expected to retrieve name ' . $t1_name . ' from table t1. Actual: ' . $record->t1_name);
//	    $this->assertEquals($t2_name, $record->t2_name, 'Query expected to retrieve name ' . $t2_name . ' from table t2. Actual: ' . $record->t2_name);
//	  }
//	}
func SelectComplexTest_testJoinConditionObject(t *testing.T) {
	// Same test as testDefaultJoin, but with a Condition object.
	query := connection.Select("test_task", "t", nil)
	joinCond := connection.Condition("AND").Where("[t].[pid] = [p].[id]", nil)
	peopleAlias := query.Join("test", "p", joinCond, nil)
	nameField := query.AddField(peopleAlias, "name", "name")
	query.AddField("t", "task", "task")
	priorityField := query.AddField("t", "priority", "priority")
	query.OrderBy(priorityField, "")
	result := execute(t, query)
	numRecords := 0
	var lastPriority any = int64(0)
	for _, record := range rows(t, result) {
		numRecords++
		// Verify that the results are returned in the correct order.
		assert.True(t, phparray.Compare(prop(record, priorityField), lastPriority) >= 0)
		assert.True(t, prop(record, nameField) != "Ringo", "Person without a task not selected.")
		lastPriority = prop(record, priorityField)
	}
	assertEquals(t, 7, numRecords, "Returned the correct number of rows.")
	// Test a condition object that creates placeholders.
	t1Name := "John"
	t2Name := "George"
	joinCond = must(connection.Condition("AND").Condition("t1.name", t1Name, ""))
	joinCond = must(joinCond.Condition("t2.name", t2Name, ""))
	query = connection.Select("test", "t1", nil)
	query.InnerJoin("test", "t2", joinCond, nil)
	query.AddField("t1", "name", "t1_name")
	query.AddField("t2", "name", "t2_name")
	numRecords2 := fetchFieldOf(t, execute(t, query.CountQuery()))
	assertEquals(t, 1, numRecords2, fmt.Sprintf("Query expected to return 1 row. Actual: %v", numRecords2))
	if phparray.LooseEqual(numRecords2, 1) {
		record := fetchObject(t, execute(t, query))
		assertEquals(t, t1Name, prop(record, "t1_name"), fmt.Sprintf("Query expected to retrieve name %s from table t1. Actual: %v", t1Name, prop(record, "t1_name")))
		assertEquals(t, t2Name, prop(record, "t2_name"), fmt.Sprintf("Query expected to retrieve name %s from table t2. Actual: %v", t2Name, prop(record, "t2_name")))
	}
}

// orderByOf is getOrderBy(): field => direction.
func orderByOf(q *db.Select) *phparray.Array {
	out := phparray.New()
	for _, o := range q.Order {
		out.Set(o.Field, o.Direction)
	}
	return out
}
