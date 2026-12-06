// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Database/OrderByTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package db_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
}

// OrderByTest_testInvalidDirection ports:
//
//	public function testInvalidDirection(): void {
//	  $this->query->orderBy('test', 'invalid direction');
//	  $order_bys = $this->query->getOrderBy();
//	  $this->assertEquals('ASC', $order_bys['test'], 'Invalid order by direction is converted to ASC.');
//	}
func OrderByTest_testInvalidDirection(t *testing.T) {
	testkit.TODO(t)
}

// OrderByTest_testFieldEscaping ports:
//
//	public function testFieldEscaping(): void {
//	  $this->query->orderBy('x; DROP table node; --');
//	  $sql = $this->query->__toString();
//	  $this->assertStringEndsWith('ORDER BY xDROPtablenode ASC', $sql, 'Order by field is escaped correctly.');
//	}
func OrderByTest_testFieldEscaping(t *testing.T) {
	testkit.TODO(t)
}
