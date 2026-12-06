// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/InsertDefaultsTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"errors"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// InsertDefaultsTest_testDefaultInsert ports:
//
//	public function testDefaultInsert(): void {
//	  $query = $this->connection->insert('test')->useDefaults(['job']);
//	  $id = $query->execute();
//	  $job = $this->connection->query('SELECT [job] FROM {test} WHERE [id] = :id', [':id' => $id])->fetchField();
//	  $this->assertSame('Undefined', $job, 'Default field value is set.');
//	}
func InsertDefaultsTest_testDefaultInsert(t *testing.T) {
	id := must(connection.Insert("test", nil).UseDefaults("job").Execute(ctx))
	job := fetchField(t, "SELECT [job] FROM {test} WHERE [id] = :id", arr(":id", id))
	assert.Same(t, "Undefined", job, "Default field value is set.")
}

// InsertDefaultsTest_testDefaultEmptyInsert ports:
//
//	public function testDefaultEmptyInsert(): void {
//	  $num_records_before = (int) $this->connection->query('SELECT COUNT(*) FROM {test}')->fetchField();
//
//	  try {
//	    $this->connection->insert('test')->execute();
//	    // This is only executed if no exception has been thrown.
//	    $this->fail('Expected exception NoFieldsException has not been thrown.');
//	  }
//	  catch (NoFieldsException) {
//	    // Expected exception; just continue testing.
//	  }
//
//	  $num_records_after = (int) $this->connection->query('SELECT COUNT(*) FROM {test}')->fetchField();
//	  $this->assertSame($num_records_before, $num_records_after, 'Do nothing as no fields are specified.');
//	}
func InsertDefaultsTest_testDefaultEmptyInsert(t *testing.T) {
	before := phparray.ToInt(fetchField(t, "SELECT COUNT(*) FROM {test}", nil))
	_, err := connection.Insert("test", nil).Execute(ctx)
	if !errors.Is(err, db.ErrNoFields) {
		t.Errorf("Expected exception NoFieldsException has not been thrown: %v", err)
	}
	after := phparray.ToInt(fetchField(t, "SELECT COUNT(*) FROM {test}", nil))
	assert.Same(t, before, after, "Do nothing as no fields are specified.")
}

// InsertDefaultsTest_testDefaultInsertWithFields ports:
//
//	public function testDefaultInsertWithFields(): void {
//	  $query = $this->connection->insert('test')
//	    ->fields(['name' => 'Bob'])
//	    ->useDefaults(['job']);
//	  $id = $query->execute();
//	  $job = $this->connection->query('SELECT [job] FROM {test} WHERE [id] = :id', [':id' => $id])->fetchField();
//	  $this->assertSame('Undefined', $job, 'Default field value is set.');
//	}
func InsertDefaultsTest_testDefaultInsertWithFields(t *testing.T) {
	id := must(connection.Insert("test", nil).Fields(arr("name", "Bob"), nil).UseDefaults("job").Execute(ctx))
	job := fetchField(t, "SELECT [job] FROM {test} WHERE [id] = :id", arr(":id", id))
	assert.Same(t, "Undefined", job, "Default field value is set.")
}
