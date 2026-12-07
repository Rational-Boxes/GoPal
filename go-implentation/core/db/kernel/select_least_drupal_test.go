// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/SelectLeastTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// SelectLeastTest_testSelectLeast ports:
//
//	#[DataProvider('selectLeastProvider')]
//	public function testSelectLeast($values, $expected): void {
//	  $least = $this->connection->query("SELECT LEAST(:values[])", [':values[]' => $values])->fetchField();
//	  $this->assertEquals($expected, $least);
//	}
func SelectLeastTest_testSelectLeast(t *testing.T, a testkit.Args) {
	values, expected := testkit.ToArray(a.Get(0, nil)), a.Get(1, nil)
	least := fetchField(t, "SELECT LEAST(:values[])", arr(":values[]", values))
	assertEquals(t, expected, least)
}
