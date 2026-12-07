// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/SerializeQueryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// SerializeQueryTest_testSerializeQuery ports:
//
//	public function testSerializeQuery(): void {
//	  $query = $this->connection->select('test');
//	  $query->addField('test', 'age');
//	  $query->condition('name', 'Ringo');
//	  // If this doesn't work, it will throw an exception, so no need for an
//	  // assertion.
//	  $query = unserialize(serialize($query));
//	  $results = $query->execute()->fetchCol();
//	  $this->assertEquals(28, $results[0], 'Query properly executed after unserialization.');
//	}
func SerializeQueryTest_testSerializeQuery(t *testing.T) {
	testkit.Skip(t, "No Go counterpart: PHP's serialize() and unserialize() of a query object (Query::__sleep() drops the connection, __wakeup() reopens it through Database) have no Go equivalent; Gopal does not serialize queries, as TransactionTest's unserialize() test has none either.")
}
