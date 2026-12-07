// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/ReservedWordTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ReservedWordTest_testSelectReservedWordTableCount ports:
//
//	public function testSelectReservedWordTableCount(): void {
//	  $query = $this->connection->select('virtual');
//	  $num_records = $query->countQuery()->execute()->fetchField();
//
//	  $this->assertSame('1', $num_records);
//	}
func ReservedWordTest_testSelectReservedWordTableCount(t *testing.T) {
	query := connection.Select("virtual", "", nil)
	numRecords := fetchFieldOf(t, execute(t, query.CountQuery()))
	assert.Same(t, "1", numRecords)
}

// ReservedWordTest_testSelectReservedWordTableSpecificField ports:
//
//	public function testSelectReservedWordTableSpecificField(): void {
//	  $query = $this->connection->select('virtual');
//	  $query->addField('virtual', 'function');
//	  $rows = $query->execute()->fetchCol();
//
//	  $this->assertSame('Function value 1', $rows[0]);
//	}
func ReservedWordTest_testSelectReservedWordTableSpecificField(t *testing.T) {
	query := connection.Select("virtual", "", nil)
	query.AddField("virtual", "function", "")
	rows := fetchCol(t, execute(t, query))
	assert.Same(t, "Function value 1", rows[0])
}

// ReservedWordTest_testSelectReservedWordTableAllFields ports:
//
//	public function testSelectReservedWordTableAllFields(): void {
//	  $query = $this->connection->select('virtual');
//	  $query->fields('virtual');
//	  $result = $query->execute()->fetchObject();
//
//	  $this->assertSame('Function value 1', $result->function);
//	}
func ReservedWordTest_testSelectReservedWordTableAllFields(t *testing.T) {
	query := connection.Select("virtual", "", nil)
	query.AddFields("virtual")
	result := fetchObject(t, execute(t, query))
	assert.Same(t, "Function value 1", prop(result, "function"))
}

// ReservedWordTest_testSelectReservedWordAliasCount ports:
//
//	public function testSelectReservedWordAliasCount(): void {
//	  $query = $this->connection->select('test', 'character');
//	  $num_records = $query->countQuery()->execute()->fetchField();
//
//	  $this->assertSame('4', $num_records);
//	}
func ReservedWordTest_testSelectReservedWordAliasCount(t *testing.T) {
	query := connection.Select("test", "character", nil)
	numRecords := fetchFieldOf(t, execute(t, query.CountQuery()))
	assert.Same(t, "4", numRecords)
}

// ReservedWordTest_testSelectReservedWordAliasSpecificFields ports:
//
//	public function testSelectReservedWordAliasSpecificFields(): void {
//	  $query = $this->connection->select('test', 'high_priority');
//	  $query->addField('high_priority', 'name');
//	  $query->addField('high_priority', 'age', 'age');
//	  $query->condition('age', 27);
//	  $record = $query->execute()->fetchObject();
//
//	  // Ensure that we got the right record.
//	  $this->assertSame('George', $record->name);
//	  $this->assertSame('27', $record->age);
//	}
func ReservedWordTest_testSelectReservedWordAliasSpecificFields(t *testing.T) {
	query := connection.Select("test", "high_priority", nil)
	query.AddField("high_priority", "name", "")
	query.AddField("high_priority", "age", "age")
	must(query.Condition("age", int64(27), ""))
	record := fetchObject(t, execute(t, query))
	// Ensure that we got the right record.
	assert.Same(t, "George", prop(record, "name"))
	assert.Same(t, "27", prop(record, "age"))
}

// ReservedWordTest_testSelectReservedWordAliasAllFields ports:
//
//	public function testSelectReservedWordAliasAllFields(): void {
//	  $record = $this->connection->select('test', 'signal')
//	    ->fields('signal')
//	    ->condition('age', 27)
//	    ->execute()->fetchObject();
//
//	  // Ensure that we got the right record.
//	  $this->assertSame('George', $record->name);
//	  $this->assertSame('27', $record->age);
//	}
func ReservedWordTest_testSelectReservedWordAliasAllFields(t *testing.T) {
	q := connection.Select("test", "signal", nil).AddFields("signal")
	must(q.Condition("age", int64(27), ""))
	record := fetchObject(t, execute(t, q))
	// Ensure that we got the right record.
	assert.Same(t, "George", prop(record, "name"))
	assert.Same(t, "27", prop(record, "age"))
}

// ReservedWordTest_testGroupBy ports:
//
//	public function testGroupBy(): void {
//	  $this->connection->insert('select')
//	    ->fields([
//	      'id' => 2,
//	      'update' => 'Update value 1',
//	    ])
//	    ->execute();
//
//	  // Using aliases.
//	  $query = $this->connection->select('select', 's');
//	  $query->addExpression('COUNT([id])', 'num');
//	  $query->addField('s', 'update');
//	  $query->groupBy('s.update');
//	  $this->assertSame('2', $query->execute()->fetchAssoc()['num']);
//
//	  // Not using aliases.
//	  $query = $this->connection->select('select');
//	  $query->addExpression('COUNT([id])', 'num');
//	  $query->addField('select', 'update');
//	  $query->groupBy('update');
//	  $this->assertSame('2', $query->execute()->fetchAssoc()['num']);
//	}
func ReservedWordTest_testGroupBy(t *testing.T) {
	must(connection.Insert("select", nil).Fields(arr(
		"id", int64(2),
		"update", "Update value 1",
	), nil).Execute(ctx))
	// Using aliases.
	query := connection.Select("select", "s", nil)
	query.AddExpression("COUNT([id])", "num", nil)
	query.AddField("s", "update", "")
	query.GroupBy("s.update")
	row, _, err := execute(t, query).FetchAssoc()
	assert.NoError(t, err)
	assert.Same(t, "2", row.Value("num"))
	// Not using aliases.
	query = connection.Select("select", "", nil)
	query.AddExpression("COUNT([id])", "num", nil)
	query.AddField("select", "update", "")
	query.GroupBy("update")
	row, _, err = execute(t, query).FetchAssoc()
	assert.NoError(t, err)
	assert.Same(t, "2", row.Value("num"))
}
