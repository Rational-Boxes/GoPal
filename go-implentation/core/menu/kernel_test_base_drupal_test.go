// Ported from Drupal 11.4.14 the base class KernelTestBase (inherited by core/tests/Drupal/KernelTests/Core/Menu/MenuLinkDefaultIntegrationTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package menu_test

import (
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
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
	// menu kernel tests take from the container are made here: a fresh test database
	// (database), and a memory cache.menu bin that is also cache_tags.invalidator.
	kernel = &kernelServices{
		db:    pgtest.Open(t),
		cache: cache.NewMemoryBackend(kernelClock{}),
	}
}

// kernelServices are the container services of the current kernel test.
type kernelServices struct {
	db    *db.Connection
	cache *cache.MemoryBackend
}

var kernel *kernelServices

type kernelClock struct{}

func (kernelClock) RequestTime() int64 { return time.Now().Unix() }
