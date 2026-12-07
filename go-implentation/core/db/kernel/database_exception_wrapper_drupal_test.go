// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/DatabaseExceptionWrapperTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// DatabaseExceptionWrapperTest_testQueryThrowsDatabaseExceptionWrapperException ports:
//
//	public function testQueryThrowsDatabaseExceptionWrapperException(): void {
//	  $this->expectException(DatabaseExceptionWrapper::class);
//	  Database::getConnection()->query('SELECT * FROM {does_not_exist}');
//	}
func DatabaseExceptionWrapperTest_testQueryThrowsDatabaseExceptionWrapperException(t *testing.T) {
	_, err := must(database.GetConnection(ctx, "default", "")).Query(ctx, "SELECT * FROM {does_not_exist}", nil, nil)
	assert.ErrorIs(t, err, db.ErrDatabase)
}
