// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/RangeQueryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// RangeQueryTest_testRangeQuery ports:
//
//	public function testRangeQuery(): void {
//	  // Test if return correct number of rows.
//	  $range_rows = $this->connection->queryRange("SELECT [name] FROM {test} ORDER BY [name]", 1, 3)->fetchAll();
//	  $this->assertCount(3, $range_rows, 'Range query work and return correct number of rows.');
//
//	  // Test if return target data.
//	  $raw_rows = $this->connection->query('SELECT [name] FROM {test} ORDER BY [name]')->fetchAll();
//	  $raw_rows = array_slice($raw_rows, 1, 3);
//	  $this->assertEquals($range_rows, $raw_rows);
//	}
func RangeQueryTest_testRangeQuery(t *testing.T) {
	testkit.TODO(t)
}
