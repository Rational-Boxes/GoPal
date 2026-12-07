// Ported from Drupal 11.4.14 the base class DatabaseTestBase (inherited by core/tests/Drupal/KernelTests/Core/Database/AlterTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// DatabaseTestBase_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->connection = Database::getConnection();
//	  $this->installSampleSchema();
//	  $this->addSampleData();
//	}
func DatabaseTestBase_setUp(t *testing.T) {
	t.Helper()
	KernelTestBase_setUp(t)
	enableDatabaseTestModule(t)
	installSampleSchema(t)
	addSampleData(t)
}

// ensureSampleDataNull ports DatabaseTestBase::ensureSampleDataNull():
//
//	$this->connection->insert('test_null')
//	  ->fields(['name', 'age'])
//	  ->values(['name' => 'Kermit', 'age' => 25])
//	  ->values(['name' => 'Ernie', 'age' => NULL])
//	  ->values(['name' => 'Gonzo', 'age' => 27])
//	  ->execute();
func ensureSampleDataNull(t *testing.T) {
	t.Helper()
	must(connection.Insert("test_null", nil).
		Fields(list("name", "age"), nil).
		Values(arr("name", "Kermit", "age", int64(25))).
		Values(arr("name", "Ernie", "age", nil)).
		Values(arr("name", "Gonzo", "age", int64(27))).
		Execute(ctx))
}

// installSampleSchema ports DatabaseTestSchemaInstallTrait::installSampleSchema().
func installSampleSchema(t *testing.T) {
	t.Helper()
	installSchema(t, "database_test", "test", "test_classtype", "test_people", "test_people_copy",
		"test_one_blob", "test_two_blobs", "test_task", "test_null", "test_serialized",
		"TEST_UPPERCASE", "select", "virtual")
}

// addSampleData ports DatabaseTestSchemaDataTrait::addSampleData(): John, George, Ringo
// and Paul in test, Kay in test_classtype, Meredith in test_people, seven tasks, and a
// row each in select and virtual.
func addSampleData(t *testing.T) {
	t.Helper()
	insert := func(table string, fields ...any) any {
		return must(connection.Insert(table, nil).Fields(arr(fields...), nil).Execute(ctx))
	}
	john := insert("test", "name", "John", "age", int64(25), "job", "Singer")
	george := insert("test", "name", "George", "age", int64(27), "job", "Singer")
	insert("test", "name", "Ringo", "age", int64(28), "job", "Drummer")
	paul := insert("test", "name", "Paul", "age", int64(26), "job", "Songwriter")
	insert("test_classtype", "classname", `Drupal\Tests\system\Functional\Database\FakeRecord`, "name", "Kay", "age", int64(26), "job", "Web Developer")
	insert("test_people", "name", "Meredith", "age", int64(30), "job", "Speaker")
	tasks := connection.Insert("test_task", nil).Fields(list("pid", "task", "priority"), nil)
	for _, task := range []struct {
		pid      any
		task     string
		priority int64
	}{
		{john, "eat", 3}, {john, "sleep", 4}, {john, "code", 1},
		{george, "sing", 2}, {george, "sleep", 2},
		{paul, "found new band", 1}, {paul, "perform at superbowl", 3},
	} {
		tasks.Values(arr("pid", task.pid, "task", task.task, "priority", task.priority))
	}
	must(tasks.Execute(ctx))
	insert("select", "id", int64(1), "update", "Update value 1")
	insert("virtual", "id", int64(1), "function", "Function value 1")
}

// enableDatabaseTestModule is DatabaseTestBase's $modules = ['system', 'database_test'] for
// what the database_test module adds to the kernel: its query alter hooks
// (DatabaseTestHooks) and its event subscriber (DatabaseEventSubscriber).
func enableDatabaseTestModule(t *testing.T) {
	t.Helper()
	database.QueryAlterer = databaseTestAlter
	connection.QueryAlterer = databaseTestAlter
	databaseEventSubscriber = &DatabaseEventSubscriber{StatementIDsInExecution: map[int64]bool{}}
	s := databaseEventSubscriber
	dispatcher.listen(db.ExecutionStart, func(_ context.Context, e any) error {
		s.onStatementExecutionStart(e.(*db.StatementExecutionStartEvent))
		return nil
	})
	dispatcher.listen(db.ExecutionEnd, func(_ context.Context, e any) error {
		s.onStatementExecutionEnd(e.(*db.StatementExecutionEndEvent))
		return nil
	})
	dispatcher.listen(db.ExecutionFailure, func(_ context.Context, e any) error {
		s.onStatementExecutionFailure(e.(*db.StatementExecutionFailureEvent))
		return nil
	})
}

// databaseTestAlter is the module handler's alter() for the database_test module's
// hooks: DatabaseTestHooks::queryAlter() for hook_query_alter() and
// queryDatabaseTestAlterRemoveRangeAlter() for its tag.
func databaseTestAlter(hooks []string, q *db.Select) {
	for _, hook := range hooks {
		switch hook {
		case "query":
			databaseTestQueryAlter(q)
		case "query_database_test_alter_remove_range":
			// $query->range();
			q.ClearRange()
		}
	}
}

// databaseTestQueryAlter ports DatabaseTestHooks::queryAlter():
//
//	if ($query->hasTag('database_test_alter_add_range')) {
//	  $query->range(0, 2);
//	}
//	if ($query->hasTag('database_test_alter_add_join')) {
//	  $people_alias = $query->join('test', 'people', "[test_task].[pid] = [%alias].[id]");
//	  $query->addField($people_alias, 'name', 'name');
//	  $query->condition($people_alias . '.id', 2);
//	}
//	if ($query->hasTag('database_test_alter_change_conditional')) {
//	  $conditions =& $query->conditions();
//	  $conditions[0]['value'] = 2;
//	}
//	if ($query->hasTag('database_test_alter_change_fields')) {
//	  $fields =& $query->getFields();
//	  unset($fields['age']);
//	}
//	if ($query->hasTag('database_test_alter_change_expressions')) {
//	  $expressions =& $query->getExpressions();
//	  $expressions['double_age']['expression'] = '[age]*3';
//	}
func databaseTestQueryAlter(q *db.Select) {
	if q.HasTag("database_test_alter_add_range") {
		q.SetRange(0, 2)
	}
	if q.HasTag("database_test_alter_add_join") {
		peopleAlias := q.Join("test", "people", "[test_task].[pid] = [%alias].[id]", nil)
		q.AddField(peopleAlias, "name", "name")
		_, _ = q.Condition(peopleAlias+".id", int64(2), "")
	}
	if q.HasTag("database_test_alter_change_conditional") {
		q.WhereGroup.Items[0].Value = int64(2)
	}
	if q.HasTag("database_test_alter_change_fields") {
		for i, f := range q.Fields {
			if f.Alias == "age" {
				q.Fields = append(q.Fields[:i], q.Fields[i+1:]...)
				break
			}
		}
	}
	if q.HasTag("database_test_alter_change_expressions") {
		for i, e := range q.Expressions {
			if e.Key == "double_age" {
				q.Expressions[i].Expression = "[age]*3"
			}
		}
	}
}

// databaseEventSubscriber is the database_test module's DatabaseEventSubscriber service.
var databaseEventSubscriber *DatabaseEventSubscriber

// DatabaseEventSubscriber ports Drupal\database_test\EventSubscriber\DatabaseEventSubscriber:
// it counts the statement events.
type DatabaseEventSubscriber struct {
	CountStatementStarts, CountStatementEnds, CountStatementFailures int64
	StatementIDsInExecution                                          map[int64]bool
}

func (s *DatabaseEventSubscriber) onStatementExecutionStart(e *db.StatementExecutionStartEvent) {
	s.StatementIDsInExecution[e.StatementObjectID] = true
	s.CountStatementStarts++
}

func (s *DatabaseEventSubscriber) onStatementExecutionEnd(e *db.StatementExecutionEndEvent) {
	delete(s.StatementIDsInExecution, e.StatementObjectID)
	s.CountStatementEnds++
}

func (s *DatabaseEventSubscriber) onStatementExecutionFailure(e *db.StatementExecutionFailureEvent) {
	delete(s.StatementIDsInExecution, e.StatementObjectID)
	s.CountStatementFailures++
}
