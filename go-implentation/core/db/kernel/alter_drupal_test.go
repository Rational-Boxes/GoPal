// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/AlterTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// AlterTest_testSimpleAlter ports:
//
//	public function testSimpleAlter(): void {
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'name');
//	  $query->addField('test', 'age', 'age');
//	  $query->addTag('database_test_alter_add_range');
//
//	  $result = $query->execute()->fetchAll();
//
//	  $this->assertCount(2, $result, 'Returned the correct number of rows.');
//	}
func AlterTest_testSimpleAlter(t *testing.T) {
	query := connection.Select("test", "", nil)
	query.AddField("test", "name", "")
	query.AddField("test", "age", "age")
	query.AddTag("database_test_alter_add_range")
	result := fetchAll(t, execute(t, query))
	assert.Len(t, 2, result, "Returned the correct number of rows.")
}

// AlterTest_testAlterWithJoin ports:
//
//	public function testAlterWithJoin(): void {
//	  $query = $this->connection->select('test_task');
//	  $tid_field = $query->addField('test_task', 'tid');
//	  $task_field = $query->addField('test_task', 'task');
//	  $query->orderBy($task_field);
//	  $query->addTag('database_test_alter_add_join');
//
//	  $result = $query->execute();
//
//	  $records = $result->fetchAll();
//
//	  $this->assertCount(2, $records, 'Returned the correct number of rows.');
//
//	  $this->assertEquals('George', $records[0]->name, 'Correct data retrieved.');
//	  $this->assertEquals(4, $records[0]->{$tid_field}, 'Correct data retrieved.');
//	  $this->assertEquals('sing', $records[0]->{$task_field}, 'Correct data retrieved.');
//	  $this->assertEquals('George', $records[1]->name, 'Correct data retrieved.');
//	  $this->assertEquals(5, $records[1]->{$tid_field}, 'Correct data retrieved.');
//	  $this->assertEquals('sleep', $records[1]->{$task_field}, 'Correct data retrieved.');
//	}
func AlterTest_testAlterWithJoin(t *testing.T) {
	query := connection.Select("test_task", "", nil)
	tidField := query.AddField("test_task", "tid", "")
	taskField := query.AddField("test_task", "task", "")
	query.OrderBy(taskField, "")
	query.AddTag("database_test_alter_add_join")
	records := fetchAll(t, execute(t, query))
	if !assert.Len(t, 2, records, "Returned the correct number of rows.") {
		return
	}
	assertEquals(t, "George", prop(records[0], "name"), "Correct data retrieved.")
	assertEquals(t, 4, prop(records[0], tidField), "Correct data retrieved.")
	assertEquals(t, "sing", prop(records[0], taskField), "Correct data retrieved.")
	assertEquals(t, "George", prop(records[1], "name"), "Correct data retrieved.")
	assertEquals(t, 5, prop(records[1], tidField), "Correct data retrieved.")
	assertEquals(t, "sleep", prop(records[1], taskField), "Correct data retrieved.")
}

// AlterTest_testAlterChangeConditional ports:
//
//	public function testAlterChangeConditional(): void {
//	  $query = $this->connection->select('test_task');
//	  $tid_field = $query->addField('test_task', 'tid');
//	  $pid_field = $query->addField('test_task', 'pid');
//	  $task_field = $query->addField('test_task', 'task');
//	  $people_alias = $query->join('test', 'people', "[test_task].[pid] = [people].[id]");
//	  $name_field = $query->addField($people_alias, 'name', 'name');
//	  $query->condition('test_task.tid', '1');
//	  $query->orderBy($tid_field);
//	  $query->addTag('database_test_alter_change_conditional');
//
//	  $result = $query->execute();
//
//	  $records = $result->fetchAll();
//
//	  $this->assertCount(1, $records, 'Returned the correct number of rows.');
//	  $this->assertEquals('John', $records[0]->{$name_field}, 'Correct data retrieved.');
//	  $this->assertEquals(2, $records[0]->{$tid_field}, 'Correct data retrieved.');
//	  $this->assertEquals(1, $records[0]->{$pid_field}, 'Correct data retrieved.');
//	  $this->assertEquals('sleep', $records[0]->{$task_field}, 'Correct data retrieved.');
//	}
func AlterTest_testAlterChangeConditional(t *testing.T) {
	query := connection.Select("test_task", "", nil)
	tidField := query.AddField("test_task", "tid", "")
	pidField := query.AddField("test_task", "pid", "")
	taskField := query.AddField("test_task", "task", "")
	peopleAlias := query.Join("test", "people", "[test_task].[pid] = [people].[id]", nil)
	nameField := query.AddField(peopleAlias, "name", "name")
	must(query.Condition("test_task.tid", "1", ""))
	query.OrderBy(tidField, "")
	query.AddTag("database_test_alter_change_conditional")
	records := fetchAll(t, execute(t, query))
	if !assert.Len(t, 1, records, "Returned the correct number of rows.") {
		return
	}
	assertEquals(t, "John", prop(records[0], nameField), "Correct data retrieved.")
	assertEquals(t, 2, prop(records[0], tidField), "Correct data retrieved.")
	assertEquals(t, 1, prop(records[0], pidField), "Correct data retrieved.")
	assertEquals(t, "sleep", prop(records[0], taskField), "Correct data retrieved.")
}

// AlterTest_testAlterChangeFields ports:
//
//	public function testAlterChangeFields(): void {
//	  $query = $this->connection->select('test');
//	  $name_field = $query->addField('test', 'name');
//	  $age_field = $query->addField('test', 'age', 'age');
//	  $query->orderBy('name');
//	  $query->addTag('database_test_alter_change_fields');
//
//	  $record = $query->execute()->fetch();
//	  $this->assertEquals('George', $record->{$name_field}, 'Correct data retrieved.');
//	  $this->assertFalse(isset($record->$age_field), 'Age field not found, as intended.');
//	}
func AlterTest_testAlterChangeFields(t *testing.T) {
	query := connection.Select("test", "", nil)
	nameField := query.AddField("test", "name", "")
	ageField := query.AddField("test", "age", "age")
	query.OrderBy("name", "")
	query.AddTag("database_test_alter_change_fields")
	record := fetch(t, execute(t, query))
	assertEquals(t, "George", prop(record, nameField), "Correct data retrieved.")
	assert.False(t, record.(*phparray.Array).Has(ageField), "Age field not found, as intended.")
}

// AlterTest_testAlterExpression ports:
//
//	public function testAlterExpression(): void {
//	  $query = $this->connection->select('test');
//	  $name_field = $query->addField('test', 'name');
//	  $age_field = $query->addExpression("[age]*2", 'double_age');
//	  $query->condition('age', 27);
//	  $query->addTag('database_test_alter_change_expressions');
//	  $result = $query->execute();
//
//	  // Ensure that we got the right record.
//	  $record = $result->fetch();
//
//	  $this->assertEquals('George', $record->{$name_field}, 'Fetched name is correct.');
//	  $this->assertEquals(27 * 3, $record->{$age_field}, 'Fetched age expression is correct.');
//	}
func AlterTest_testAlterExpression(t *testing.T) {
	query := connection.Select("test", "", nil)
	nameField := query.AddField("test", "name", "")
	ageField := query.AddExpression("[age]*2", "double_age", nil)
	must(query.Condition("age", int64(27), ""))
	query.AddTag("database_test_alter_change_expressions")
	result := execute(t, query)
	// Ensure that we got the right record.
	record := fetch(t, result)
	assertEquals(t, "George", prop(record, nameField), "Fetched name is correct.")
	assertEquals(t, 27*3, prop(record, ageField), "Fetched age expression is correct.")
}

// AlterTest_testAlterRemoveRange ports:
//
//	public function testAlterRemoveRange(): void {
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'name');
//	  $query->addField('test', 'age', 'age');
//	  $query->range(0, 2);
//	  $query->addTag('database_test_alter_remove_range');
//
//	  $num_records = count($query->execute()->fetchAll());
//
//	  $this->assertEquals(4, $num_records, 'Returned the correct number of rows.');
//	}
func AlterTest_testAlterRemoveRange(t *testing.T) {
	query := connection.Select("test", "", nil)
	query.AddField("test", "name", "")
	query.AddField("test", "age", "age")
	query.SetRange(0, 2)
	query.AddTag("database_test_alter_remove_range")
	numRecords := len(fetchAll(t, execute(t, query)))
	assertEquals(t, 4, numRecords, "Returned the correct number of rows.")
}

// AlterTest_testSimpleAlterSubquery ports:
//
//	public function testSimpleAlterSubquery(): void {
//	  // Create a sub-query with an alter tag.
//	  $subquery = $this->connection->select('test', 'p');
//	  $subquery->addField('p', 'name');
//	  $subquery->addField('p', 'id');
//	  // Pick out George.
//	  $subquery->condition('age', 27);
//	  $subquery->addExpression("[age]*2", 'double_age');
//	  // This query alter should change it to age * 3.
//	  $subquery->addTag('database_test_alter_change_expressions');
//
//	  // Create a main query and join to sub-query.
//	  $query = $this->connection->select('test_task', 'tt');
//	  $query->join($subquery, 'pq', '[pq].[id] = [tt].[pid]');
//	  $age_field = $query->addField('pq', 'double_age');
//	  $name_field = $query->addField('pq', 'name');
//
//	  $record = $query->execute()->fetch();
//	  $this->assertEquals('George', $record->{$name_field}, 'Fetched name is correct.');
//	  $this->assertEquals(27 * 3, $record->{$age_field}, 'Fetched age expression is correct.');
//	}
func AlterTest_testSimpleAlterSubquery(t *testing.T) {
	// Create a sub-query with an alter tag.
	subquery := connection.Select("test", "p", nil)
	subquery.AddField("p", "name", "")
	subquery.AddField("p", "id", "")
	// Pick out George.
	must(subquery.Condition("age", int64(27), ""))
	subquery.AddExpression("[age]*2", "double_age", nil)
	// This query alter should change it to age * 3.
	subquery.AddTag("database_test_alter_change_expressions")
	// Create a main query and join to sub-query.
	query := connection.Select("test_task", "tt", nil)
	query.Join(subquery, "pq", "[pq].[id] = [tt].[pid]", nil)
	ageField := query.AddField("pq", "double_age", "")
	nameField := query.AddField("pq", "name", "")
	record := fetch(t, execute(t, query))
	assertEquals(t, "George", prop(record, nameField), "Fetched name is correct.")
	assertEquals(t, 27*3, prop(record, ageField), "Fetched age expression is correct.")
}
