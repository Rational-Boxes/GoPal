// Ported from Drupal 11.4.14 the base class KernelTestBase (inherited by core/tests/Drupal/KernelTests/Core/Database/DatabaseExceptionWrapperTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db/dialect/pgsql"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// The kernel's state, as $this->container and Database hold it in PHP: the "default"
// connection of the test site, and the request context its transactions live in.
var (
	connection *db.Connection
	ctx        context.Context
	// connectionInfo is the test site's connection info (Database::getConnectionInfo()).
	connectionInfo *phparray.Array
)

// kernelTestPrefix is the table prefix of the test site (Drupal's is "test" and eight
// random digits; one test database per test makes a fixed one enough).
const kernelTestPrefix = "test12345678"

// KernelTestBase_setUp ports:
//
//	protected function setUp(): void {
//	  if ($this->valueObjectForEvents()->metadata()->isRunTestsInSeparateProcesses()->isEmpty()) {
//	    @trigger_error('Kernel test classes must specify the #[RunTestsInSeparateProcesses] attribute, not doing so is deprecated in drupal:11.3.0 and will throw an exception in drupal:12.0.0. See https://www.drupal.org/node/3548485', E_USER_DEPRECATED);
//	  }
//
//	  parent::setUp();
//
//	  // Allow tests to compare MarkupInterface objects via assertEquals().
//	  $this->registerComparator(new MarkupInterfaceComparator());
//
//	  chdir($this->root);
//	  $this->initFileCache();
//	  $this->bootEnvironment();
//	  $this->bootKernel();
//	}
//
// Only the database part is ported: a fresh test database with the test site's prefix
// becomes the default connection. The kernel itself (modules, container) is not booted.
func KernelTestBase_setUp(t *testing.T) {
	t.Helper()
	opts := pgtest.Options(t)
	opts.Set("prefix", kernelTestPrefix)
	connectionInfo = opts
	conn, err := pgsql.Open(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(conn.Close)
	connection = conn
	ctx = conn.WithTransactionManager(context.Background())
}
