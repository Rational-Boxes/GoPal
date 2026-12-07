// Ported from Drupal 11.4.14 the base class KernelTestBase (inherited by core/modules/automated_cron/tests/src/Kernel/AutomatedCronTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package automated_cron_test

import (
	"context"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cron"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/queue"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/state"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/automated_cron"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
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
	// adapt: the kernel of $modules = ['automated_cron'] is the module's sdk registrations
	// over a container with the services its subscriber takes: config.factory (over a
	// memory storage), state (a memory key/value store) and cron (Drupal\Core\Cron with
	// no hooks or queues, which sets system.cron_last when it runs).
	kernel = &kernelServices{}
	kernel.config = config.NewFactory(config.Deps{Storage: config.NewMemoryStorage(config.DefaultCollection)})
	kernel.state = state.New(kv.NewMemoryFactory(), cache.NewNullBackend("bootstrap"), &lock.Null{})
	current := session.NewAccountProxy(nil)
	current.SetAccount(session.NewAnonymousUserSession())
	kernel.cron = &cron.Cron{
		Hooks:           func() []sdk.Implementation[sdk.CronHook] { return nil },
		Lock:            &lock.Null{},
		QueueFactory:    &queue.Factory{},
		State:           kernel.state,
		AccountSwitcher: session.NewAccountSwitcher(current, &session.WritableFlag{}),
		Logger:          logger.LoggerFunc(func(context.Context, logger.Level, string, *phparray.Array) {}),
		QueueManager:    queue.NewWorkerManager(),
		Time:            requestTime{},
		Logging:         func(context.Context) (bool, error) { return false, nil },
	}
	c := sdk.NewContainer()
	c.Set("config.factory", kernel.config)
	c.Set("state", kernel.state)
	c.Set("cron", cron.Interface(kernel.cron))
	kernel.regs = sdk.NewRegistrations(c)
	if err := automated_cron.New().Register(sdk.NewRegistrar("automated_cron", kernel.regs)); err != nil {
		t.Fatal(err)
	}
}

// kernelServices are the kernel's services the tests use.
type kernelServices struct {
	config *config.Factory
	state  *state.State
	cron   *cron.Cron
	regs   *sdk.Registrations
}

var kernel *kernelServices

// requestTime is datetime.time: $_SERVER['REQUEST_TIME'] is when the test started.
type requestTime struct{}

func (requestTime) RequestTime() int64        { return testStart }
func (requestTime) CurrentTime() int64        { return time.Now().Unix() }
func (requestTime) CurrentMicroTime() float64 { return float64(time.Now().UnixMicro()) / 1e6 }

var testStart = time.Now().Unix()
