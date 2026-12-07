// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/CronTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cron_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cron"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/queue"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/state"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// CronTest::REQUEUE_COUNT.
const cronTestRequeueCount = 3

// CronTest's properties: $claimTime, $cron, $queue and $state.
var (
	cronTestClaimTime int64 = 300
	cronTestCron      *cron.Cron
	cronTestQueue     *queue.Memory
	cronTestState     *state.State
)

// zeroTime is a prophesized TimeInterface: every method returns NULL, which PHP's
// arithmetic and comparisons read as 0.
type zeroTime struct{}

func (zeroTime) RequestTime() int64        { return 0 }
func (zeroTime) CurrentTime() int64        { return 0 }
func (zeroTime) CurrentMicroTime() float64 { return 0 }

// cronTestLogger is the prophesized LoggerChannelInterface: info('Cron run completed.') is
// expected; any other call sets cron_test.message_logged in the state.
type cronTestLogger struct{ completed int }

func (l *cronTestLogger) Log(ctx context.Context, level logger.Level, message string, _ *phparray.Array) {
	if level == logger.Info && message == "Cron run completed." {
		l.completed++
		return
	}
	_ = cronTestState.Set(ctx, "cron_test.message_logged", true)
}

// cronTestLock is the prophesized LockBackendInterface: acquire('cron') returns TRUE and
// release('cron') is expected.
type cronTestLock struct {
	lock.Null
	released int
}

func (l *cronTestLock) Release(_ context.Context, name string) error {
	if name == "cron" {
		l.released++
	}
	return nil
}

// fakeState is the prophesized StateInterface given to Cron (not $this->state).
type fakeState struct{}

func (fakeState) Set(context.Context, string, any) error { return nil }

// noSwitcher is the prophesized AccountSwitcherInterface.
type noSwitcher struct{}

func (noSwitcher) SwitchTo(sdk.Account) {}
func (noSwitcher) SwitchBack()          {}

// cronTestWorker is the prophesized queue worker plugin.
type cronTestWorker struct {
	queue.WorkerBase
	requeueCalls int
}

func (w *cronTestWorker) ProcessItem(ctx context.Context, data any) error {
	switch data {
	case "Complete":
		return nil
	case "Exception":
		return errPlain("")
	case "DelayedRequeueException":
		return queue.NewDelayedRequeueError(0, "", 0, nil)
	case "SuspendQueueException":
		return queue.NewSuspendQueueError("", 0, nil, nil)
	case "RequeueException":
		// Fetch the number of calls to this prophesied method. This value will start at
		// zero during the first call.
		methodCalls := w.requeueCalls
		w.requeueCalls++
		// Throw the expected exception on the first few calls.
		if methodCalls < cronTestRequeueCount {
			_ = cronTestState.Set(ctx, "cron_test.requeue_count", int64(methodCalls+1))
			return queue.NewRequeueError("", 0, nil)
		}
	}
	return nil
}

type errPlain string

func (e errPlain) Error() string { return string(e) }

// cronTestWorkers is the prophesized QueueWorkerManagerInterface.
type cronTestWorkers struct {
	definitions *phparray.Array
	worker      queue.Worker
}

func (m cronTestWorkers) Definitions() *phparray.Array { return m.definitions }
func (m cronTestWorkers) CreateInstance(string) (queue.Worker, error) {
	return m.worker, nil
}

// cronTestQueues is the prophesized QueueFactory.
type cronTestQueues struct {
	name  string
	queue queue.Queue
}

func (f cronTestQueues) Get(name string, _ bool) (queue.Queue, error) {
	if name == f.name {
		return f.queue, nil
	}
	return nil, nil
}

// CronTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // Construct a state object used for testing logger assertions.
//	  $time = $this->prophesize(TimeInterface::class)->reveal();
//	  $this->state = new State(new KeyValueMemoryFactory(), new MemoryBackend($time), new NullLockBackend());
//
//	  // Create a mock logger to set a flag in the resulting state.
//	  $logger = $this->prophesize('Drupal\Core\Logger\LoggerChannelInterface');
//	  // Safely ignore the cron success message.
//	  $logger->info('Cron run completed.')->shouldBeCalled();
//	  // Set a flag to track when a message is logged by adding a callback
//	  // function for each logging method.
//	  foreach (get_class_methods(LoggerInterface::class) as $logger_method) {
//	    $logger->{$logger_method}(Argument::cetera())->will(function (): void {
//	      \Drupal::state()->set('cron_test.message_logged', TRUE);
//	    });
//	  }
//
//	  // Create a logger factory to produce the resulting logger.
//	  $logger_factory = $this->prophesize('Drupal\Core\Logger\LoggerChannelFactoryInterface');
//	  $logger_factory->get(Argument::exact('cron'))->willReturn($logger->reveal());
//
//	  // Create a mock time service.
//	  $time = $this->prophesize('Drupal\Component\Datetime\TimeInterface');
//
//	  // Create a mock config factory and config object.
//	  $config_factory = $this->prophesize(ConfigFactoryInterface::class);
//	  $config = $this->prophesize(ImmutableConfig::class);
//	  $config->get('logging')->willReturn(FALSE);
//	  $config_factory->get('system.cron')->willReturn($config->reveal());
//
//	  // Build the container using the resulting mock objects.
//	  \Drupal::setContainer(new ContainerBuilder());
//	  \Drupal::getContainer()->set('logger.factory', $logger_factory->reveal());
//	  \Drupal::getContainer()->set('datetime.time', $time->reveal());
//	  \Drupal::getContainer()->set('state', $this->state);
//	  \Drupal::getContainer()->set('config.factory', $config_factory->reveal());
//
//	  // Create mock objects for constructing the Cron class.
//	  $module_handler = $this->prophesize('Drupal\Core\Extension\ModuleHandlerInterface');
//	  $queue_factory = $this->prophesize('Drupal\Core\Queue\QueueFactory');
//	  $queue_worker_manager = $this->prophesize('Drupal\Core\Queue\QueueWorkerManagerInterface');
//	  $state = $this->prophesize('Drupal\Core\State\StateInterface');
//	  $account_switcher = $this->prophesize('Drupal\Core\Session\AccountSwitcherInterface');
//	  $queueConfig = [
//	    'suspendMaximumWait' => 30.0,
//	  ];
//
//	  // Create a lock that will always fail when attempting to acquire; we're
//	  // only interested in testing ::processQueues(), not the other stuff.
//	  $lock_backend = $this->prophesize('Drupal\Core\Lock\LockBackendInterface');
//	  $lock_backend->acquire('cron', Argument::cetera())->willReturn(TRUE);
//	  $lock_backend->release('cron')->shouldBeCalled();
//
//	  // Create a queue worker definition for testing purposes.
//	  $queue_worker = $this->randomMachineName();
//	  $queue_worker_definition = [
//	    'id' => $queue_worker,
//	    'cron' => [
//	      'time' => &$this->claimTime,
//	    ],
//	  ];
//
//	  // Create a queue instance for this queue worker.
//	  $this->queue = new Memory($queue_worker);
//	  $queue_factory->get($queue_worker)->willReturn($this->queue);
//
//	  // Create a mock queue worker plugin instance based on above definition.
//	  $queue_worker_plugin = $this->prophesize('Drupal\Core\Queue\QueueWorkerInterface');
//	  $queue_worker_plugin->getPluginId()->willReturn($queue_worker);
//	  $queue_worker_plugin->getPluginDefinition()->willReturn($queue_worker_definition);
//	  $queue_worker_plugin->processItem('Complete')->willReturn();
//	  $queue_worker_plugin->processItem('Exception')->willThrow(\Exception::class);
//	  $queue_worker_plugin->processItem('DelayedRequeueException')->willThrow(DelayedRequeueException::class);
//	  $queue_worker_plugin->processItem('SuspendQueueException')->willThrow(SuspendQueueException::class);
//	  // 'RequeueException' would normally result in an infinite loop.
//	  //
//	  // This is avoided by throwing RequeueException for the first few calls to
//	  // ::processItem() and then returning void. ::testRequeueException()
//	  // establishes sanity assertions for this case.
//	  $queue_worker_plugin->processItem('RequeueException')->will(function ($args, $mock, $method): void {
//	    // Fetch the number of calls to this prophesied method. This value will
//	    // start at zero during the first call.
//	    $method_calls = count($mock->findProphecyMethodCalls($method->getMethodName(), new ArgumentsWildcard($args)));
//
//	    // Throw the expected exception on the first few calls.
//	    if ($method_calls < self::REQUEUE_COUNT) {
//	      \Drupal::state()->set('cron_test.requeue_count', $method_calls + 1);
//	      throw new RequeueException();
//	    }
//	  });
//
//	  // Set the mock queue worker manager to return the definition/plugin.
//	  $queue_worker_manager->getDefinitions()->willReturn([$queue_worker => $queue_worker_definition]);
//	  $queue_worker_manager->createInstance($queue_worker)->willReturn($queue_worker_plugin->reveal());
//
//	  // Construct the Cron class to test.
//	  $this->cron = new Cron($module_handler->reveal(), $lock_backend->reveal(), $queue_factory->reveal(), $state->reveal(), $account_switcher->reveal(), $logger->reveal(), $queue_worker_manager->reveal(), $time->reveal(), $queueConfig);
//	}
func CronTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// Construct a state object used for testing logger assertions.
	cronTestState = state.New(kv.NewMemoryFactory(), cache.NewMemoryBackend(zeroTime{}), &lock.Null{})

	// Create a mock logger to set a flag in the resulting state.
	log := &cronTestLogger{}
	// adapt: the logger factory, the config factory (system.cron logging FALSE) and the
	// container of the PHP test are what Cron's Logger and Logging fields are given; the
	// time service is zeroTime.

	// Create a lock that always acquires; release('cron') is expected.
	lockBackend := &cronTestLock{}
	t.Cleanup(func() {
		if lockBackend.released == 0 {
			t.Error("release('cron') was not called")
		}
		if log.completed == 0 {
			t.Error("info('Cron run completed.') was not called")
		}
	})

	// Create a queue worker definition for testing purposes.
	queueWorker := testkit.RandomMachineName(t, 8)
	queueWorkerDefinition := phparray.Of(
		"id", queueWorker,
		"cron", phparray.Of("time", cronTestClaimTime),
	)

	// Create a queue instance for this queue worker.
	cronTestQueue = queue.NewMemory(queueWorker)
	cronTestQueue.Time = zeroTime{}

	// Create a mock queue worker plugin instance based on above definition.
	plugin := &cronTestWorker{WorkerBase: queue.WorkerBase{ID: queueWorker, Definition: queueWorkerDefinition}}

	cronTestCron = &cron.Cron{
		Hooks:           func() []sdk.Implementation[sdk.CronHook] { return nil },
		Lock:            lockBackend,
		QueueFactory:    cronTestQueues{name: queueWorker, queue: cronTestQueue},
		State:           fakeState{},
		AccountSwitcher: noSwitcher{},
		Logger:          log,
		QueueManager:    cronTestWorkers{definitions: phparray.Of(queueWorker, queueWorkerDefinition), worker: plugin},
		Time:            zeroTime{},
		QueueConfig:     phparray.Of("suspendMaximumWait", 30.0),
		Logging:         func(context.Context) (bool, error) { return false, nil },
	}
}

// resetTestingState is resetTestingState().
func resetTestingState(t *testing.T) {
	ctx := context.Background()
	assert.NoError(t, cronTestQueue.DeleteQueue(ctx))
	assert.NoError(t, cronTestState.Set(ctx, "cron_test.message_logged", false))
	assert.NoError(t, cronTestState.Set(ctx, "cron_test.requeue_count", nil))
}

// CronTest_testProcessQueues ports:
//
//	#[DataProvider('processQueuesTestData')]
//	public function testProcessQueues($item, $message_logged_assertion, $count_post_run): void {
//	  $this->resetTestingState();
//	  $this->queue->createItem($item);
//	  $this->assertFalse($this->state->get('cron_test.message_logged'));
//	  $this->assertEquals(1, $this->queue->numberOfItems());
//	  $this->cron->run();
//	  $this->{$message_logged_assertion}($this->state->get('cron_test.message_logged'));
//	  $this->assertEquals($count_post_run, $this->queue->numberOfItems());
//	}
func CronTest_testProcessQueues(t *testing.T, a testkit.Args) {
	ctx := context.Background()
	item, messageLoggedAssertion, countPostRun := a.Str(0), a.Str(1), a.Int(2)
	resetTestingState(t)
	_, err := cronTestQueue.CreateItem(ctx, item)
	assert.NoError(t, err)
	logged, err := cronTestState.Get(ctx, "cron_test.message_logged", nil)
	assert.NoError(t, err)
	assert.False(t, phparray.ToBool(logged))
	n, _ := cronTestQueue.NumberOfItems(ctx)
	assert.Equal(t, 1, n)
	_, err = cronTestCron.Run(ctx)
	assert.NoError(t, err)
	logged, _ = cronTestState.Get(ctx, "cron_test.message_logged", nil)
	if messageLoggedAssertion == "assertTrue" {
		assert.True(t, phparray.ToBool(logged))
	} else {
		assert.False(t, phparray.ToBool(logged))
	}
	n, _ = cronTestQueue.NumberOfItems(ctx)
	assert.Equal(t, int(countPostRun), n)
}

// CronTest_testRequeueException ports:
//
//	public function testRequeueException(): void {
//	  $this->resetTestingState();
//	  $this->queue->createItem('RequeueException');
//	  $this->cron->run();
//
//	  // Fetch the number of times this item was requeued.
//	  $actual_requeue_count = $this->state->get('cron_test.requeue_count');
//	  // Make sure the item was requeued at least once.
//	  $this->assertIsInt($actual_requeue_count);
//	  // Ensure that the actual requeue count matches the expected value.
//	  $this->assertEquals(self::REQUEUE_COUNT, $actual_requeue_count);
//	}
func CronTest_testRequeueException(t *testing.T) {
	ctx := context.Background()
	resetTestingState(t)
	_, err := cronTestQueue.CreateItem(ctx, "RequeueException")
	assert.NoError(t, err)
	_, err = cronTestCron.Run(ctx)
	assert.NoError(t, err)

	// Fetch the number of times this item was requeued.
	actualRequeueCount, err := cronTestState.Get(ctx, "cron_test.requeue_count", nil)
	assert.NoError(t, err)
	// Make sure the item was requeued at least once.
	_, isInt := actualRequeueCount.(int64)
	assert.True(t, isInt)
	// Ensure that the actual requeue count matches the expected value.
	assert.Equal[any](t, int64(cronTestRequeueCount), actualRequeueCount)
}
