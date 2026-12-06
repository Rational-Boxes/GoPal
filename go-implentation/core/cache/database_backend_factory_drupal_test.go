// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/DatabaseBackendFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// DatabaseBackendFactoryTest_testGet ports:
//
//	#[DataProvider('getProvider')]
//	public function testGet(array $settings, $expected_max_rows_foo, $expected_max_rows_bar): void {
//	  $database_backend_factory = new DatabaseBackendFactory(
//	    $this->prophesize(Connection::class)->reveal(),
//	    $this->prophesize(CacheTagsChecksumInterface::class)->reveal(),
//	    new Settings($settings),
//	    new PhpSerialize(),
//	    $this->prophesize(TimeInterface::class)->reveal(),
//	  );
//
//	  $this->assertSame($expected_max_rows_foo, $database_backend_factory->get('foo')->getMaxRows());
//	  $this->assertSame($expected_max_rows_bar, $database_backend_factory->get('bar')->getMaxRows());
//	}
func DatabaseBackendFactoryTest_testGet(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}
