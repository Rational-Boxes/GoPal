// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/DatabaseBackendFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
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
	// adapt: the prophesized connection, checksum provider and time are nil (get() only
	// passes them on), and there is no serializer: cache data are Go values.
	databaseBackendFactory := &cache.DatabaseBackendFactory{
		Settings: site.New(testkit.ToArray(a.Get(0, nil)), site.Options{}),
	}

	assert.Same(t, a.Int(1), databaseBackendFactory.Get("foo").MaxRows())
	assert.Same(t, a.Int(2), databaseBackendFactory.Get("bar").MaxRows())
}
