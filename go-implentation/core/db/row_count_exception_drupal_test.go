// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Database/RowCountExceptionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package db_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RowCountExceptionTest_testExceptionMessage ports:
//
//	#[DataProvider('providerTestExceptionMessage')]
//	public function testExceptionMessage($expected, $message): void {
//	  $e = new RowCountException($message);
//	  $this->assertSame($expected, $e->getMessage());
//	}
func RowCountExceptionTest_testExceptionMessage(t *testing.T, a testkit.Args) {
	err := db.RowCountError(a.Str(1))
	assert.ErrorIs(t, err, db.ErrRowCount)
	assert.Same(t, a.Str(0), err.Error())
}

// RowCountExceptionTest_testExceptionMessageNull ports:
//
//	#[IgnoreDeprecations]
//	public function testExceptionMessageNull(): void {
//	  $e = new RowCountException(NULL);
//	  $this->assertSame(self::DEFAULT_EXCEPTION_MESSAGE, $e->getMessage());
//	}
func RowCountExceptionTest_testExceptionMessageNull(t *testing.T) {
	// adapt: Go's message is a string, so NULL is "".
	assert.Same(t, "rowCount() is supported for DELETE, INSERT, or UPDATE statements performed with structured query builders only, since they would not be portable across database engines otherwise. If the query builders are not sufficient, use a prepareStatement() with an $allow_row_count argument set to TRUE, execute() the Statement and get the number of matched rows via rowCount().", db.RowCountError("").Error())
}
