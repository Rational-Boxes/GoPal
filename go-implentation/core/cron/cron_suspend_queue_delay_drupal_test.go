// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cron/CronSuspendQueueDelayTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cron_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cron"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/queue"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// CronSuspendQueueDelayTest's properties: the constructor arguments of Cron, and the two
// workers.
var (
	suspendArgs                    *suspendConstructorArguments
	suspendWorkerA, suspendWorkerB *mockWorker
)

// suspendConstructorArguments is $this->cronConstructorArguments: the mocks given to the
// Cron constructor.
type suspendConstructorArguments struct {
	queueFactory *mockQueueFactory
	queueManager *mockQueueManager
	time         *mockTime
	queueConfig  *phparray.Array
}

// newCron is getMockBuilder(Cron::class)->onlyMethods(['usleep'])->setConstructorArgs(…):
// a Cron with the mocks, whose usleep() is the given function.
func (a *suspendConstructorArguments) newCron(usleep func(int)) *cron.Cron {
	return &cron.Cron{
		Hooks:           func() []sdk.Implementation[sdk.CronHook] { return nil },
		Lock:            &lock.Null{},
		QueueFactory:    a.queueFactory,
		State:           fakeState{},
		AccountSwitcher: noSwitcher{},
		Logger:          logger.LoggerFunc(func(context.Context, logger.Level, string, *phparray.Array) {}),
		QueueManager:    a.queueManager,
		Time:            a.time,
		QueueConfig:     a.queueConfig,
		Logging:         func(context.Context) (bool, error) { return false, nil },
		Usleep:          func(_ context.Context, us int) { usleep(us) },
	}
}

// mockTime is the mocked TimeInterface: a mock returns 0 and 0.0 unless told otherwise.
type mockTime struct {
	current      func() int64
	currentMicro func() float64
}

func (m *mockTime) RequestTime() int64 { return 0 }
func (m *mockTime) CurrentTime() int64 {
	if m.current == nil {
		return 0
	}
	return m.current()
}
func (m *mockTime) CurrentMicroTime() float64 {
	if m.currentMicro == nil {
		return 0
	}
	return m.currentMicro()
}

// mockQueue is a mocked QueueInterface: claimItem() returns its items in turn, then FALSE
// (willReturnOnConsecutiveCalls).
type mockQueue struct {
	items  []any
	claims int
}

func (q *mockQueue) CreateItem(context.Context, any) (int64, error) { return 0, nil }
func (q *mockQueue) NumberOfItems(context.Context) (int, error)     { return 0, nil }
func (q *mockQueue) DeleteItem(context.Context, *queue.Item) error  { return nil }
func (q *mockQueue) CreateQueue(context.Context) error              { return nil }
func (q *mockQueue) DeleteQueue(context.Context) error              { return nil }
func (q *mockQueue) ReleaseItem(context.Context, *queue.Item) (bool, error) {
	return false, nil
}
func (q *mockQueue) ClaimItem(context.Context, int) (*queue.Item, error) {
	q.claims++
	if q.claims > len(q.items) {
		return nil, nil
	}
	data := q.items[q.claims-1]
	if data == nil {
		return nil, nil // FALSE
	}
	return &queue.Item{Data: data}, nil
}

// expectClaims is ->expects($this->exactly(n))->method('claimItem').
func (q *mockQueue) expectClaims(t *testing.T, n int) {
	t.Cleanup(func() {
		if q.claims != n {
			t.Errorf("claimItem() was called %d times, want %d", q.claims, n)
		}
	})
}

// mockQueueFactory is the mocked QueueFactory (willReturnMap on get()).
type mockQueueFactory struct {
	queues map[string]queue.Queue
	gets   int
}

func (f *mockQueueFactory) Get(name string, _ bool) (queue.Queue, error) {
	f.gets++
	return f.queues[name], nil
}

// mockQueueManager is the mocked QueueWorkerManagerInterface.
type mockQueueManager struct {
	definitions    *phparray.Array
	workers        map[string]queue.Worker
	getDefinitions int
	creates        int
}

func (m *mockQueueManager) Definitions() *phparray.Array {
	m.getDefinitions++
	return m.definitions
}

func (m *mockQueueManager) CreateInstance(id string) (queue.Worker, error) {
	m.creates++
	return m.workers[id], nil
}

// mockWorker is a mocked QueueWorkerInterface: processItem() checks its argument with
// with() and answers with the consecutive results (an error is a thrown exception).
type mockWorker struct {
	definition *phparray.Array
	with       func(data any) bool
	results    []error
	calls      int
}

func (w *mockWorker) PluginID() string                  { return "" }
func (w *mockWorker) PluginDefinition() *phparray.Array { return w.definition }
func (w *mockWorker) ProcessItem(_ context.Context, data any) error {
	w.calls++
	if w.with != nil && !w.with(data) {
		return errPlain("processItem() called with an unexpected argument")
	}
	if w.calls <= len(w.results) {
		return w.results[w.calls-1]
	}
	return nil
}

func (w *mockWorker) expectCalls(t *testing.T, n int) {
	t.Cleanup(func() {
		if w.calls != n {
			t.Errorf("processItem() was called %d times, want %d", w.calls, n)
		}
	})
}

func delay(f float64) *float64 { return &f }

// CronSuspendQueueDelayTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $lock = $this->createMock(LockBackendInterface::class);
//	  $lock->expects($this->any())
//	    ->method('acquire')
//	    ->willReturn(TRUE);
//	  $this->cronConstructorArguments = [
//	    'moduleHandler' => $this->createMock(ModuleHandlerInterface::class),
//	    'lock' => $lock,
//	    'queueFactory' => $this->createMock(QueueFactory::class),
//	    'state' => $this->createMock(StateInterface::class),
//	    'accountSwitcher' => $this->createMock(AccountSwitcherInterface::class),
//	    'logger' => $this->createMock(LoggerInterface::class),
//	    'queueManager' => $this->createMock(QueueWorkerManagerInterface::class),
//	    'time' => $this->createMock(TimeInterface::class),
//	    'queue_config' => [],
//	  ];
//
//	  // Capture error logs.
//	  $config = $this->createMock(ImmutableConfig::class);
//	  $config->expects($this->any())
//	    ->method('get')
//	    ->with('logging')
//	    ->willReturn(0);
//	  $configFactory = $this->createMock(ConfigFactoryInterface::class);
//	  $configFactory->expects($this->any())
//	    ->method('get')
//	    ->with('system.cron')
//	    ->willReturn($config);
//	  $container = new ContainerBuilder();
//	  $container->set('config.factory', $configFactory);
//	  \Drupal::setContainer($container);
//
//	  $this->workerA = $this->createMock(QueueWorkerInterface::class);
//	  $this->workerA->expects($this->any())
//	    ->method('getPluginDefinition')
//	    ->willReturn([
//	      'cron' => [
//	        'time' => 300,
//	      ],
//	    ]);
//
//	  $this->workerB = $this->createMock(QueueWorkerInterface::class);
//	  $this->workerB->expects($this->any())
//	    ->method('getPluginDefinition')
//	    ->willReturn([
//	      'cron' => [
//	        'time' => 300,
//	      ],
//	    ]);
//	}
func CronSuspendQueueDelayTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: the lock (acquire() returns TRUE) is lock.Null; the config factory giving
	// system.cron logging 0 is Cron's Logging field.
	suspendArgs = &suspendConstructorArguments{
		queueFactory: &mockQueueFactory{},
		queueManager: &mockQueueManager{},
		time:         &mockTime{},
		queueConfig:  phparray.New(),
	}
	suspendWorkerA = &mockWorker{definition: phparray.Of("cron", phparray.Of("time", int64(300)))}
	suspendWorkerB = &mockWorker{definition: phparray.Of("cron", phparray.Of("time", int64(300)))}
}

// CronSuspendQueueDelayTest_testSuspendQueue ports:
//
//	public function testSuspendQueue(): void {
//	  [
//	    'queueFactory' => $queueFactory,
//	    'queueManager' => $queueManager,
//	    'time' => $time,
//	  ] = $this->cronConstructorArguments;
//
//	  $cron = $this->getMockBuilder(Cron::class)
//	    ->onlyMethods(['usleep'])
//	    ->setConstructorArgs($this->cronConstructorArguments)
//	    ->getMock();
//
//	  $delays = [2000000, 3000000];
//	  $cron->expects($this->exactly(count($delays)))
//	    ->method('usleep')
//	    ->with($this->callback(function (int $delay) use (&$delays): bool {
//	      return array_shift($delays) === $delay;
//	    }));
//
//	  $queueManager->expects($this->once())
//	    ->method('getDefinitions')
//	    ->willReturn([
//	      'test_worker_a' => [
//	        'id' => 'test_worker_a',
//	        'cron' => ['time' => 300],
//	      ],
//	      'test_worker_b' => [
//	        'id' => 'test_worker_b',
//	        'cron' => ['time' => 300],
//	      ],
//	    ]);
//
//	  $queueA = $this->createMock(QueueInterface::class);
//	  $queueB = $this->createMock(QueueInterface::class);
//	  $queueFactory->expects($this->exactly(2))
//	    ->method('get')
//	    ->willReturnMap([
//	      ['test_worker_a', FALSE, $queueA],
//	      ['test_worker_b', FALSE, $queueB],
//	    ]);
//
//	  // Expect this queue to be processed twice.
//	  $queueA->expects($this->exactly(3))
//	    ->method('claimItem')
//	    ->willReturnOnConsecutiveCalls(
//	    // First run will suspend for 2 seconds.
//	      (object) ['data' => 'test_data_a1'],
//	      // Second run will suspend for 3 seconds.
//	      (object) ['data' => 'test_data_a2'],
//	      // This will terminate the queue normally.
//	      FALSE,
//	    );
//	  // Expect this queue to be processed once.
//	  $queueB->expects($this->exactly(2))
//	    ->method('claimItem')
//	    ->willReturnOnConsecutiveCalls(
//	      (object) ['data' => 'test_data_b1'],
//	      // This will terminate the queue normally.
//	      FALSE,
//	    );
//
//	  $queueManager->expects($this->any())
//	    ->method('createInstance')
//	    ->willReturnMap([
//	      ['test_worker_a', [], $this->workerA],
//	      ['test_worker_b', [], $this->workerB],
//	    ]);
//
//	  $this->workerA->expects($this->exactly(2))
//	    ->method('processItem')
//	    ->with($this->anything())
//	    ->willReturnOnConsecutiveCalls(
//	      $this->throwException(new SuspendQueueException('', 0, NULL, 2.0)),
//	      $this->throwException(new SuspendQueueException('', 0, NULL, 3.0))
//	    );
//	  $this->workerB->expects($this->once())
//	    ->method('processItem')
//	    ->with('test_data_b1');
//
//	  $time->expects($this->any())
//	    ->method('getCurrentTime')
//	    ->willReturn(60);
//
//	  $cron->run();
//	}
func CronSuspendQueueDelayTest_testSuspendQueue(t *testing.T) {
	queueFactory, queueManager, time := suspendArgs.queueFactory, suspendArgs.queueManager, suspendArgs.time

	delays := []int{2000000, 3000000}
	usleeps := 0
	c := suspendArgs.newCron(func(d int) {
		usleeps++
		if len(delays) == 0 || delays[0] != d {
			t.Errorf("usleep(%d), want %v", d, delays)
		}
		if len(delays) > 0 {
			delays = delays[1:]
		}
	})
	t.Cleanup(func() {
		if usleeps != 2 {
			t.Errorf("usleep() was called %d times, want 2", usleeps)
		}
	})

	queueManager.definitions = phparray.Of(
		"test_worker_a", phparray.Of("id", "test_worker_a", "cron", phparray.Of("time", int64(300))),
		"test_worker_b", phparray.Of("id", "test_worker_b", "cron", phparray.Of("time", int64(300))),
	)

	// Expect this queue to be processed twice: the first run suspends for 2 seconds, the
	// second for 3 seconds, and FALSE terminates the queue normally.
	queueA := &mockQueue{items: []any{"test_data_a1", "test_data_a2", nil}}
	queueA.expectClaims(t, 3)
	// Expect this queue to be processed once.
	queueB := &mockQueue{items: []any{"test_data_b1", nil}}
	queueB.expectClaims(t, 2)
	queueFactory.queues = map[string]queue.Queue{"test_worker_a": queueA, "test_worker_b": queueB}

	queueManager.workers = map[string]queue.Worker{"test_worker_a": suspendWorkerA, "test_worker_b": suspendWorkerB}

	suspendWorkerA.results = []error{
		queue.NewSuspendQueueError("", 0, nil, delay(2.0)),
		queue.NewSuspendQueueError("", 0, nil, delay(3.0)),
	}
	suspendWorkerA.expectCalls(t, 2)
	suspendWorkerB.with = func(data any) bool { return data == "test_data_b1" }
	suspendWorkerB.expectCalls(t, 1)

	time.current = func() int64 { return 60 }

	_, err := c.Run(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 1, queueManager.getDefinitions)
	assert.Equal(t, 2, queueFactory.gets)
}

// CronSuspendQueueDelayTest_testSuspendQueueThreshold ports:
//
//	#[DataProvider('providerSuspendQueueThreshold')]
//	public function testSuspendQueueThreshold(float $threshold, float $suspendQueueDelay, bool $expectQueueDelay): void {
//	  $this->cronConstructorArguments['queue_config'] = [
//	    'suspendMaximumWait' => $threshold,
//	  ];
//	  [
//	    'queueFactory' => $queueFactory,
//	    'queueManager' => $queueManager,
//	  ] = $this->cronConstructorArguments;
//
//	  $cron = $this->getMockBuilder(Cron::class)
//	    ->onlyMethods(['usleep'])
//	    ->setConstructorArgs($this->cronConstructorArguments)
//	    ->getMock();
//
//	  $cron->expects($expectQueueDelay ? $this->once() : $this->never())
//	    ->method('usleep');
//
//	  $queueManager->expects($this->once())
//	    ->method('getDefinitions')
//	    ->willReturn([
//	      'test_worker' => [
//	        'id' => 'test_worker',
//	        'cron' => 300,
//	      ],
//	    ]);
//
//	  $queue = $this->createMock(QueueInterface::class);
//	  $queueFactory->expects($this->once())
//	    ->method('get')
//	    ->willReturnMap([
//	      ['test_worker', FALSE, $queue],
//	    ]);
//	  $queue->expects($this->exactly($expectQueueDelay ? 2 : 1))
//	    ->method('claimItem')
//	    ->willReturnOnConsecutiveCalls(
//	      (object) ['data' => 'test_data'],
//	      FALSE,
//	    );
//
//	  $queueManager->expects($this->exactly(1))
//	    ->method('createInstance')
//	    ->with('test_worker')
//	    ->willReturn($this->workerA);
//
//	  $this->workerA->expects($this->once())
//	    ->method('processItem')
//	    ->with($this->anything())
//	    ->willReturnOnConsecutiveCalls(
//	      $this->throwException(new SuspendQueueException('', 0, NULL, $suspendQueueDelay)),
//	    );
//
//	  $cron->run();
//	}
func CronSuspendQueueDelayTest_testSuspendQueueThreshold(t *testing.T, a testkit.Args) {
	threshold, suspendQueueDelay, expectQueueDelay := a.Float(0), a.Float(1), a.Bool(2)
	suspendArgs.queueConfig = phparray.Of("suspendMaximumWait", threshold)
	queueFactory, queueManager := suspendArgs.queueFactory, suspendArgs.queueManager

	usleeps := 0
	c := suspendArgs.newCron(func(int) { usleeps++ })
	t.Cleanup(func() {
		want := 0
		if expectQueueDelay {
			want = 1
		}
		if usleeps != want {
			t.Errorf("usleep() was called %d times, want %d", usleeps, want)
		}
	})

	queueManager.definitions = phparray.Of(
		"test_worker", phparray.Of("id", "test_worker", "cron", int64(300)),
	)

	q := &mockQueue{items: []any{"test_data", nil}}
	claims := 1
	if expectQueueDelay {
		claims = 2
	}
	q.expectClaims(t, claims)
	queueFactory.queues = map[string]queue.Queue{"test_worker": q}

	queueManager.workers = map[string]queue.Worker{"test_worker": suspendWorkerA}

	suspendWorkerA.results = []error{queue.NewSuspendQueueError("", 0, nil, delay(suspendQueueDelay))}
	suspendWorkerA.expectCalls(t, 1)

	_, err := c.Run(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 1, queueManager.getDefinitions)
	assert.Equal(t, 1, queueFactory.gets)
	assert.Equal(t, 1, queueManager.creates)
}

// CronSuspendQueueDelayTest_testSuspendQueueOrder ports:
//
//	public function testSuspendQueueOrder(): void {
//	  [
//	    'queueFactory' => $queueFactory,
//	    'queueManager' => $queueManager,
//	    'time' => $time,
//	  ] = $this->cronConstructorArguments;
//
//	  $cron = $this->getMockBuilder(Cron::class)
//	    ->onlyMethods(['usleep'])
//	    ->setConstructorArgs($this->cronConstructorArguments)
//	    ->getMock();
//
//	  $cron->expects($this->any())
//	    ->method('usleep');
//
//	  $queueManager->expects($this->once())
//	    ->method('getDefinitions')
//	    ->willReturn([
//	      'test_worker_a' => [
//	        'id' => 'test_worker_a',
//	        'cron' => ['time' => 300],
//	      ],
//	      'test_worker_b' => [
//	        'id' => 'test_worker_b',
//	        'cron' => ['time' => 300],
//	      ],
//	      'test_worker_c' => [
//	        'id' => 'test_worker_c',
//	        'cron' => ['time' => 300],
//	      ],
//	      'test_worker_d' => [
//	        'id' => 'test_worker_d',
//	        'cron' => ['time' => 300],
//	      ],
//	    ]);
//
//	  $queueA = $this->createMock(QueueInterface::class);
//	  $queueB = $this->createMock(QueueInterface::class);
//	  $queueC = $this->createMock(QueueInterface::class);
//	  $queueD = $this->createMock(QueueInterface::class);
//	  $queueFactory->expects($this->exactly(4))
//	    ->method('get')
//	    ->willReturnMap([
//	      ['test_worker_a', FALSE, $queueA],
//	      ['test_worker_b', FALSE, $queueB],
//	      ['test_worker_c', FALSE, $queueC],
//	      ['test_worker_d', FALSE, $queueD],
//	    ]);
//
//	  $queueA->expects($this->any())
//	    ->method('claimItem')
//	    ->willReturnOnConsecutiveCalls(
//	      (object) ['data' => 'test_data_from_queue_a'],
//	      FALSE,
//	    );
//	  $queueB->expects($this->any())
//	    ->method('claimItem')
//	    ->willReturnOnConsecutiveCalls(
//	      (object) ['data' => 'test_data_from_queue_b'],
//	      (object) ['data' => 'test_data_from_queue_b'],
//	      FALSE,
//	    );
//	  $queueC->expects($this->any())
//	    ->method('claimItem')
//	    ->willReturnOnConsecutiveCalls(
//	      (object) ['data' => 'test_data_from_queue_c'],
//	      (object) ['data' => 'test_data_from_queue_c'],
//	      FALSE,
//	    );
//	  $queueD->expects($this->any())
//	    ->method('claimItem')
//	    ->willReturnOnConsecutiveCalls(
//	      (object) ['data' => 'test_data_from_queue_d'],
//	      FALSE,
//	    );
//
//	  // Recycle the same worker for all queues to test order sanely:
//	  $queueManager->expects($this->any())
//	    ->method('createInstance')
//	    ->willReturnMap([
//	      ['test_worker_a', [], $this->workerA],
//	      ['test_worker_b', [], $this->workerA],
//	      ['test_worker_c', [], $this->workerA],
//	      ['test_worker_d', [], $this->workerA],
//	    ]);
//
//	  $queues = [
//	    // All queues are executed in sequence of definition:
//	    'test_data_from_queue_a',
//	    'test_data_from_queue_b',
//	    'test_data_from_queue_c',
//	    'test_data_from_queue_d',
//	    // Queue C is executed again, and before queue B.
//	    'test_data_from_queue_c',
//	    // Queue B is executed again, after queue C since its delay was longer.
//	    'test_data_from_queue_b',
//	  ];
//	  $this->workerA->expects($this->exactly(count($queues)))
//	    ->method('processItem')
//	    ->with($this->callback(function ($queue) use (&$queues): bool {
//	      return array_shift($queues) === $queue;
//	    }))
//	    ->willReturnOnConsecutiveCalls(
//	      NULL,
//	      $this->throwException(new SuspendQueueException('', 0, NULL, 16.0)),
//	      $this->throwException(new SuspendQueueException('', 0, NULL, 8.0)),
//	      NULL,
//	      NULL,
//	      NULL,
//	    );
//
//	  $currentTime = 60;
//	  $time->expects($this->any())
//	    ->method('getCurrentTime')
//	    ->willReturnCallback(function () use (&$currentTime): int {
//	      return (int) $currentTime;
//	    });
//	  $time->expects($this->any())
//	    ->method('getCurrentMicroTime')
//	    ->willReturnCallback(function () use (&$currentTime): float {
//	      return (float) $currentTime;
//	    });
//
//	  $delays = [
//	    // Expect to wait for 8 seconds, then accelerate time by 4 seconds.
//	    4, 8000000,
//	    // SuspendQueueException requests to delay by 16 seconds, but 4 seconds
//	    // have passed above, so there are just 12 seconds remaining:
//	    0, 12000000,
//	  ];
//	  $cron->expects($this->exactly(count($delays) / 2))
//	    ->method('usleep')
//	    ->with($this->callback(function (int $delay) use (&$currentTime, &$delays): bool {
//	      $currentTime += array_shift($delays);
//	      return array_shift($delays) === $delay;
//	    }));
//
//	  $cron->run();
//	}
func CronSuspendQueueDelayTest_testSuspendQueueOrder(t *testing.T) {
	queueFactory, queueManager, time := suspendArgs.queueFactory, suspendArgs.queueManager, suspendArgs.time

	currentTime := 60.0
	delays := []int{
		// Expect to wait for 8 seconds, then accelerate time by 4 seconds.
		4, 8000000,
		// SuspendQueueException requests to delay by 16 seconds, but 4 seconds have
		// passed above, so there are just 12 seconds remaining:
		0, 12000000,
	}
	usleeps := 0
	c := suspendArgs.newCron(func(d int) {
		usleeps++
		if len(delays) < 2 {
			t.Errorf("unexpected usleep(%d)", d)
			return
		}
		currentTime += float64(delays[0])
		if delays[1] != d {
			t.Errorf("usleep(%d), want %d", d, delays[1])
		}
		delays = delays[2:]
	})
	t.Cleanup(func() {
		if usleeps != 2 {
			t.Errorf("usleep() was called %d times, want 2", usleeps)
		}
	})

	queueManager.definitions = phparray.Of(
		"test_worker_a", phparray.Of("id", "test_worker_a", "cron", phparray.Of("time", int64(300))),
		"test_worker_b", phparray.Of("id", "test_worker_b", "cron", phparray.Of("time", int64(300))),
		"test_worker_c", phparray.Of("id", "test_worker_c", "cron", phparray.Of("time", int64(300))),
		"test_worker_d", phparray.Of("id", "test_worker_d", "cron", phparray.Of("time", int64(300))),
	)

	queueA := &mockQueue{items: []any{"test_data_from_queue_a", nil}}
	queueB := &mockQueue{items: []any{"test_data_from_queue_b", "test_data_from_queue_b", nil}}
	queueC := &mockQueue{items: []any{"test_data_from_queue_c", "test_data_from_queue_c", nil}}
	queueD := &mockQueue{items: []any{"test_data_from_queue_d", nil}}
	queueFactory.queues = map[string]queue.Queue{"test_worker_a": queueA, "test_worker_b": queueB, "test_worker_c": queueC, "test_worker_d": queueD}

	// Recycle the same worker for all queues to test order sanely.
	queueManager.workers = map[string]queue.Worker{"test_worker_a": suspendWorkerA, "test_worker_b": suspendWorkerA, "test_worker_c": suspendWorkerA, "test_worker_d": suspendWorkerA}

	queues := []any{
		// All queues are executed in sequence of definition:
		"test_data_from_queue_a",
		"test_data_from_queue_b",
		"test_data_from_queue_c",
		"test_data_from_queue_d",
		// Queue C is executed again, and before queue B.
		"test_data_from_queue_c",
		// Queue B is executed again, after queue C since its delay was longer.
		"test_data_from_queue_b",
	}
	suspendWorkerA.expectCalls(t, len(queues))
	suspendWorkerA.with = func(data any) bool {
		if len(queues) == 0 {
			return false
		}
		next := queues[0]
		queues = queues[1:]
		return next == data
	}
	suspendWorkerA.results = []error{
		nil,
		queue.NewSuspendQueueError("", 0, nil, delay(16.0)),
		queue.NewSuspendQueueError("", 0, nil, delay(8.0)),
		nil,
		nil,
		nil,
	}

	time.current = func() int64 { return int64(currentTime) }
	time.currentMicro = func() float64 { return currentTime }

	_, err := c.Run(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 4, queueFactory.gets)
}
