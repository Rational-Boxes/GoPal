// Ported from Drupal 11.4.14 the base class DatabaseTestBase (inherited by core/tests/Drupal/KernelTests/Core/Database/AlterTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"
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
