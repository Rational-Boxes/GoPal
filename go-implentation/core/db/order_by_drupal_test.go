// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Database/OrderByTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package db_test

import (
	"testing"

	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// orderByQuery is OrderByTest's $query: a Select on StubConnection (no identifier quotes,
// no operator map).
var orderByQuery *db.Select

// OrderByTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $mockPdo = $this->createMock(StubPDO::class);
//	  $connection = new StubConnection($mockPdo, []);
//	  $this->query = new Select($connection, 'test', NULL);
//	}
func OrderByTest_setUp(t *testing.T) {
	orderByQuery = db.NewSelect(db.GenericDialect{}, "test", "", nil)
}

// OrderByTest_testInvalidDirection ports:
//
//	public function testInvalidDirection(): void {
//	  $this->query->orderBy('test', 'invalid direction');
//	  $order_bys = $this->query->getOrderBy();
//	  $this->assertEquals('ASC', $order_bys['test'], 'Invalid order by direction is converted to ASC.');
//	}
func OrderByTest_testInvalidDirection(t *testing.T) {
	orderByQuery.OrderBy("test", "invalid direction")
	order := orderByQuery.Order
	if assert.Equal(t, 1, len(order)) {
		assert.Equal(t, "test", order[0].Field)
		assert.Equal(t, "ASC", order[0].Direction, "Invalid order by direction is converted to ASC.")
	}
}

// OrderByTest_testFieldEscaping ports:
//
//	public function testFieldEscaping(): void {
//	  $this->query->orderBy('x; DROP table node; --');
//	  $sql = $this->query->__toString();
//	  $this->assertStringEndsWith('ORDER BY xDROPtablenode ASC', $sql, 'Order by field is escaped correctly.');
//	}
func OrderByTest_testFieldEscaping(t *testing.T) {
	orderByQuery.OrderBy("x; DROP table node; --", "ASC")
	sql := orderByQuery.String()
	assert.True(t, strings.HasSuffix(sql, "ORDER BY xDROPtablenode ASC"), "Order by field is escaped correctly.", sql)
}
