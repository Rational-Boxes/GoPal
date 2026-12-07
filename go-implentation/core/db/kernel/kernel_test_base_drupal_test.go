// Ported from Drupal 11.4.14 the base class KernelTestBase (inherited by core/tests/Drupal/KernelTests/Core/Database/DatabaseExceptionWrapperTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"context"
	"math"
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
	// database is Drupal\Core\Database\Database for the test site.
	database *db.Database
	// dispatcher is the event_dispatcher service.
	dispatcher *eventDispatcher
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
// becomes the default connection of the site's Database, whose connections dispatch their
// events to an event dispatcher holding core's StatementExecutionSubscriber. The kernel
// itself (modules, container) is not booted.
func KernelTestBase_setUp(t *testing.T) {
	t.Helper()
	currentT = t
	opts := pgtest.Options(t)
	opts.Set("prefix", kernelTestPrefix)
	connectionInfo = opts
	database = db.NewDatabase(pgsql.Open)
	dispatcher = &eventDispatcher{}
	database.Dispatcher = dispatcher
	database.PagerManager = &pagerManager{}
	core := db.StatementExecutionSubscriber{Database: database}
	dispatcher.listen(db.ExecutionEnd, func(ctx context.Context, e any) error {
		return core.OnStatementExecutionEnd(ctx, e.(*db.StatementExecutionEndEvent))
	})
	t.Cleanup(database.Close)
	database.AddConnectionInfo("default", "default", opts)
	conn, err := database.GetConnection(context.Background(), "default", "default")
	if err != nil {
		t.Fatal(err)
	}
	connection = conn
	ctx = conn.WithTransactionManager(context.Background())
}

// eventDispatcher is the event_dispatcher service of the test kernel: listeners by event
// name, called in the order added.
type eventDispatcher struct {
	listeners map[string][]func(context.Context, any) error
}

func (d *eventDispatcher) listen(name db.StatementEvent, fn func(context.Context, any) error) {
	if d.listeners == nil {
		d.listeners = map[string][]func(context.Context, any) error{}
	}
	d.listeners[string(name)] = append(d.listeners[string(name)], fn)
}

// Dispatch is dispatch($event, $name).
func (d *eventDispatcher) Dispatch(ctx context.Context, event any, name string) (any, error) {
	for _, fn := range d.listeners[name] {
		if err := fn(ctx, event); err != nil {
			return nil, err
		}
	}
	return event, nil
}

// pagerManager is the pager.manager service of the test kernel (PagerManager) for a
// request without a page parameter: every pager is on its first page.
type pagerManager struct {
	maxPagerElementID int
}

// pager is Pager: the current page clamped to the pages there are.
type pager struct{ currentPage int64 }

func (p pager) CurrentPage() int64 { return p.currentPage }

// CreatePager is createPager(): PagerParameters::findPage() is 0 without a request.
func (m *pagerManager) CreatePager(total, limit int64, element int) db.Pager {
	totalPages := int64(math.Ceil(float64(total) / float64(limit)))
	return pager{currentPage: max(0, min(0, totalPages-1))}
}

func (m *pagerManager) MaxPagerElementID() int { return m.maxPagerElementID }

func (m *pagerManager) ReservePagerElementID(element int) {
	m.maxPagerElementID = max(element, m.maxPagerElementID)
}
