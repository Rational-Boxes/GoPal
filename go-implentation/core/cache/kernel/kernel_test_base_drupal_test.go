// Ported from Drupal 11.4.14 the base class KernelTestBase (inherited by core/tests/Drupal/KernelTests/Core/Cache/DatabaseBackendTagTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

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
func KernelTestBase_setUp(t *testing.T) {
	t.Helper()
	// adapt: the kernel is not booted (testkit.Kernel does not exist yet). The services the
	// cache kernel tests take from the container are made here: a fresh test database
	// (database), the time service's request time, cache_tags.invalidator.checksum
	// (DatabaseCacheTagsChecksum), cache_tags.invalidator with it as invalidator, and
	// cache_factory over cache.backend.database.
	conn := pgtest.Open(t)
	k := &kernelServices{db: conn, requestTime: time.Now().Unix()}
	k.checksum = cache.NewDatabaseCacheTagsChecksum(conn)
	k.invalidator = &cache.TagsInvalidatorService{}
	k.invalidator.AddInvalidator(k.checksum)
	databaseFactory := &cache.DatabaseBackendFactory{Connection: conn, Checksum: k.checksum, Time: k}
	k.cacheFactory = &cache.CacheFactory{Lookup: func(service string) (cache.Factory, error) {
		if service == cache.DefaultBackendService {
			return databaseFactory.Factory(), nil
		}
		return nil, errors.New("unknown cache backend service " + service)
	}}
	kernel = k
}
