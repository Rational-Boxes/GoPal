// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/CaseSensitivityTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// CaseSensitivityTest_testCaseSensitiveInsert ports:
//
//	public function testCaseSensitiveInsert(): void {
//	  $num_records_before = $this->connection->query('SELECT COUNT(*) FROM {test}')->fetchField();
//
//	  $this->connection->insert('test')
//	    ->fields([
//	      // A record already exists with name 'John'.
//	      'name' => 'john',
//	      'age' => 2,
//	      'job' => 'Baby',
//	    ])
//	    ->execute();
//
//	  $num_records_after = $this->connection->query('SELECT COUNT(*) FROM {test}')->fetchField();
//	  $this->assertSame($num_records_before + 1, (int) $num_records_after, 'Record inserts correctly.');
//	  $saved_age = $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'john'])->fetchField();
//	  $this->assertSame('2', $saved_age, 'Can retrieve after inserting.');
//	}
func CaseSensitivityTest_testCaseSensitiveInsert(t *testing.T) {
	testkit.TODO(t)
}
