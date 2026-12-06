// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/DatabaseExceptionWrapperTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// DatabaseExceptionWrapperTest_testQueryThrowsDatabaseExceptionWrapperException ports:
//
//	public function testQueryThrowsDatabaseExceptionWrapperException(): void {
//	  $this->expectException(DatabaseExceptionWrapper::class);
//	  Database::getConnection()->query('SELECT * FROM {does_not_exist}');
//	}
func DatabaseExceptionWrapperTest_testQueryThrowsDatabaseExceptionWrapperException(t *testing.T) {
	testkit.TODO(t)
}
