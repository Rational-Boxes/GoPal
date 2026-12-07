// Ported from Drupal 11.4.14 core/modules/system/tests/src/Kernel/System/CronQueueTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package system_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cron"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/queue"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/state"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/system"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// CronQueueTest's properties and the services of its kernel.
var (
	cqConnection *db.Connection
	cqCron       *cron.Cron
	cqLogger     *testLogger
	cqQueue      *cronQueueTestQueues
	cqManager    *queue.WorkerManager
	cqState      *state.State
)

// cqCurrentTime is $this->currentTime.
const cqCurrentTime = 1000

// cqTime is the prophesized TimeInterface.
type cqTime struct{}

func (cqTime) RequestTime() int64        { return cqCurrentTime }
func (cqTime) CurrentTime() int64        { return cqCurrentTime }
func (cqTime) CurrentMicroTime() float64 { return 100.0 }

// cronQueueTestQueues is the prophesized queue factory: two queues of its own, the real
// factory's for the others.
type cronQueueTestQueues struct {
	real     *queue.Factory
	database *queue.DatabaseQueue
	memory   *queue.Memory
}

func (f *cronQueueTestQueues) Get(name string, reliable bool) (queue.Queue, error) {
	switch name {
	case cronQueueTestDatabaseDelayException:
		return f.database, nil
	case cronQueueTestMemoryDelayException:
		return f.memory, nil
	}
	return f.real.Get(name, reliable)
}

// cqQueueGet is $this->container->get('queue')->get($name).
func cqQueueGet(t *testing.T, name string) queue.Queue {
	t.Helper()
	q, err := cqQueue.Get(name, false)
	assert.NoError(t, err)
	return q
}

// cqRun is $this->cron->run().
func cqRun(t *testing.T) {
	t.Helper()
	_, err := cqCron.Run(context.Background())
	assert.NoError(t, err)
}

// cqStateGet is \Drupal::state()->get($key, $default).
func cqStateGet(t *testing.T, key string, def any) any {
	t.Helper()
	v, err := cqState.Get(context.Background(), key, def)
	assert.NoError(t, err)
	return v
}

// CronQueueTest_setUp ports:
//
//	protected function setUp(): void {
//	  // Setup logger before register() is called.
//	  $this->logger = $this->prophesize(LoggerInterface::class);
//	  parent::setUp();
//
//	  $this->connection = Database::getConnection();
//
//	  $time = $this->prophesize('Drupal\Component\Datetime\TimeInterface');
//	  $time->getCurrentTime()->willReturn($this->currentTime);
//	  $time->getCurrentMicroTime()->willReturn(100.0);
//	  $time->getRequestTime()->willReturn($this->currentTime);
//	  \Drupal::getContainer()->set('datetime.time', $time->reveal());
//	  $this->assertEquals($this->currentTime, \Drupal::time()->getCurrentTime());
//	  $this->assertEquals($this->currentTime, \Drupal::time()->getRequestTime());
//
//	  $realQueueFactory = $this->container->get('queue');
//	  $queue_factory = $this->prophesize(get_class($realQueueFactory));
//	  $database = new DatabaseQueue('cron_queue_test_database_delay_exception', $this->connection);
//	  $memory = new Memory('cron_queue_test_memory_delay_exception');
//	  $queue_factory->get('cron_queue_test_database_delay_exception', Argument::cetera())->willReturn($database);
//	  $queue_factory->get('cron_queue_test_memory_delay_exception', Argument::cetera())->willReturn($memory);
//	  $queue_factory->get(Argument::any(), Argument::cetera())->will(function ($args) use ($realQueueFactory) {
//	    return $realQueueFactory->get($args[0], $args[1] ?? FALSE);
//	  });
//
//	  $this->container->set('queue', $queue_factory->reveal());
//	  // Instantiate the `cron` service after the mock queue factory is set.
//	  $this->cron = \Drupal::service('cron');
//	}
func CronQueueTest_setUp(t *testing.T) {
	// adapt: no kernel is booted. KernelTestBase gives a fresh database, the null lock
	// backend and no installed configuration (system.cron logging is off); state is a
	// memory key/value store. The test logger is the only logger of the cron channel.
	cqLogger = &testLogger{}
	cqConnection = pgtest.Open(t)
	time := cqTime{}
	assert.Equal(t, int64(cqCurrentTime), time.CurrentTime())
	assert.Equal(t, int64(cqCurrentTime), time.RequestTime())

	cqState = state.New(kv.NewMemoryFactory(), cache.NewNullBackend("bootstrap"), &lock.Null{})
	realQueueFactory := &queue.Factory{Services: map[string]queue.FactoryInterface{
		"queue.database": &queue.DatabaseFactory{Conn: cqConnection, Time: time},
	}}
	memory := queue.NewMemory(cronQueueTestMemoryDelayException)
	memory.Time = time
	cqQueue = &cronQueueTestQueues{
		real:     realQueueFactory,
		database: queue.NewDatabaseQueue(cronQueueTestDatabaseDelayException, cqConnection, time),
		memory:   memory,
	}
	cqManager = queue.NewWorkerManager()
	registerCronQueueTestWorkers(cqManager, cqState)

	// The modules are system and cron_queue_test: system_cron() is the only hook_cron().
	systemCron := &system.CronHook{QueueWorkers: cqManager, Queues: cqQueue}
	current := session.NewAccountProxy(nil)
	current.SetAccount(session.NewAnonymousUserSession())
	cqCron = &cron.Cron{
		Hooks: func() []sdk.Implementation[sdk.CronHook] {
			return []sdk.Implementation[sdk.CronHook]{{Module: "system", Fn: systemCron.Cron}}
		},
		Lock:            &lock.Null{},
		QueueFactory:    cqQueue,
		State:           cqState,
		AccountSwitcher: session.NewAccountSwitcher(current, &session.WritableFlag{}),
		Logger:          cqLogger,
		QueueManager:    cqManager,
		Time:            time,
		Logging:         func(context.Context) (bool, error) { return false, nil },
	}
}

// CronQueueTest_testDelayException ports:
//
//	public function testDelayException(): void {
//	  $database = $this->container->get('queue')->get('cron_queue_test_database_delay_exception');
//	  $memory = $this->container->get('queue')->get('cron_queue_test_memory_delay_exception');
//
//	  // Ensure that the queues are of the correct type for this test.
//	  $this->assertInstanceOf('Drupal\Core\Queue\DelayableQueueInterface', $database);
//	  $this->assertNotInstanceOf('Drupal\Core\Queue\DelayableQueueInterface', $memory);
//
//	  // Get the queue worker plugin manager.
//	  $manager = $this->container->get('plugin.manager.queue_worker');
//	  $definitions = $manager->getDefinitions();
//	  $this->assertNotEmpty($database_lease_time = $definitions['cron_queue_test_database_delay_exception']['cron']['time']);
//	  $this->assertNotEmpty($memory_lease_time = $definitions['cron_queue_test_memory_delay_exception']['cron']['time']);
//
//	  // Create the necessary test data and run cron.
//	  $database->createItem('test');
//	  $memory->createItem('test');
//	  $this->cron->run();
//
//	  // Fetch the expiry time for the database queue.
//	  $query = $this->connection->select('queue');
//	  $query->condition('name', 'cron_queue_test_database_delay_exception');
//	  $query->addField('queue', 'expire');
//	  $query->range(0, 1);
//	  $expire = $query->execute()->fetchField();
//
//	  // Assert that the delay interval is greater than the lease interval. This
//	  // allows us to assume that (if updated) the new expiry time will be greater
//	  // than the initial expiry time. We can then also assume that the new expiry
//	  // time offset will be identical to the delay interval.
//	  $this->assertGreaterThan($database_lease_time, CronQueueTestDatabaseDelayException::DELAY_INTERVAL);
//	  $this->assertGreaterThan($this->currentTime + $database_lease_time, $expire);
//	  $this->assertEquals(CronQueueTestDatabaseDelayException::DELAY_INTERVAL, $expire - $this->currentTime);
//
//	  // Ensure that the memory queue expiry time is unchanged after the
//	  // DelayedRequeueException has been thrown.
//	  $property = (new \ReflectionClass($memory))->getProperty('queue');
//	  $memory_queue_internal = $property->getValue($memory);
//	  $this->assertEquals($this->currentTime + $memory_lease_time, reset($memory_queue_internal)->expire);
//	}
func CronQueueTest_testDelayException(t *testing.T) {
	ctx := context.Background()
	database := cqQueueGet(t, cronQueueTestDatabaseDelayException)
	memory := cqQueueGet(t, cronQueueTestMemoryDelayException)

	// Ensure that the queues are of the correct type for this test.
	_, ok := database.(queue.DelayableQueue)
	assert.True(t, ok)
	_, ok = memory.(queue.DelayableQueue)
	assert.False(t, ok)

	// Get the queue worker plugin manager.
	definitions := cqManager.Definitions()
	cronTime := func(id string) int64 {
		return phparray.ToInt(definitions.Value(id).(*phparray.Array).Value("cron").(*phparray.Array).Value("time"))
	}
	databaseLeaseTime := cronTime(cronQueueTestDatabaseDelayException)
	memoryLeaseTime := cronTime(cronQueueTestMemoryDelayException)
	assert.True(t, databaseLeaseTime != 0)
	assert.True(t, memoryLeaseTime != 0)

	// Create the necessary test data and run cron.
	_, err := database.CreateItem(ctx, "test")
	assert.NoError(t, err)
	_, err = memory.CreateItem(ctx, "test")
	assert.NoError(t, err)
	cqRun(t)

	// Fetch the expiry time for the database queue.
	st, err := cqConnection.Query(ctx, "SELECT [expire] FROM {queue} WHERE [name] = :name LIMIT 1", phparray.Of(":name", cronQueueTestDatabaseDelayException), nil)
	assert.NoError(t, err)
	v, _, err := st.FetchField(0)
	assert.NoError(t, err)
	expire := phparray.ToInt(v)

	// The delay interval is greater than the lease interval, so the new expiry time is
	// greater than the initial one, and its offset is the delay interval.
	assert.True(t, databaseDelayInterval > databaseLeaseTime)
	assert.True(t, expire > cqCurrentTime+databaseLeaseTime)
	assert.Equal(t, int64(databaseDelayInterval), expire-cqCurrentTime)

	// Ensure that the memory queue expiry time is unchanged after the
	// DelayedRequeueException has been thrown.
	// adapt: the Memory queue's items are read with Items(), not reflection.
	items := cqQueue.memory.Items()
	assert.Equal(t, cqCurrentTime+memoryLeaseTime, items[0].Expire)
}

// CronQueueTest_testLeaseTime ports:
//
//	public function testLeaseTime(): void {
//	  $queue = $this->container->get('queue')->get('cron_queue_test_lease_time');
//	  $queue->createItem([$this->randomMachineName() => $this->randomMachineName()]);
//	  // Run initial queue job and ensure lease time variable is initialized.
//	  $this->cron->run();
//	  static::assertEquals(1, \Drupal::state()->get('cron_queue_test_lease_time'));
//	  // Ensure the same queue job is not picked up due to the extended lease.
//	  $this->cron->run();
//	  static::assertEquals(1, \Drupal::state()->get('cron_queue_test_lease_time'));
//
//	  // Set the expiration time to 3 seconds ago, so the lease should
//	  // automatically expire.
//	  \Drupal::database()
//	    ->update(DatabaseQueue::TABLE_NAME)
//	    ->fields(['expire' => $this->currentTime - 3])
//	    ->execute();
//
//	  // The queue job should now be picked back up since it's lease has expired,
//	  // and the state variable should be consequently incremented.
//	  $this->cron->run();
//	  static::assertEquals(2, \Drupal::state()->get('cron_queue_test_lease_time'));
//	  // Ensure the same queue job is not picked up again due to the extended
//	  // lease.
//	  $this->cron->run();
//	  static::assertEquals(2, \Drupal::state()->get('cron_queue_test_lease_time'));
//	}
func CronQueueTest_testLeaseTime(t *testing.T) {
	ctx := context.Background()
	q := cqQueueGet(t, cronQueueTestLeaseTime)
	_, err := q.CreateItem(ctx, phparray.Of(testkit.RandomMachineName(t, 8), testkit.RandomMachineName(t, 8)))
	assert.NoError(t, err)
	// Run initial queue job and ensure lease time variable is initialized.
	cqRun(t)
	assert.Equal[any](t, int64(1), cqStateGet(t, "cron_queue_test_lease_time", nil))
	// Ensure the same queue job is not picked up due to the extended lease.
	cqRun(t)
	assert.Equal[any](t, int64(1), cqStateGet(t, "cron_queue_test_lease_time", nil))

	// Set the expiration time to 3 seconds ago, so the lease should automatically expire.
	_, err = cqConnection.Update(queue.DatabaseTable, nil).Fields(phparray.Of("expire", int64(cqCurrentTime-3))).Execute(ctx)
	assert.NoError(t, err)

	// The queue job should now be picked back up since it's lease has expired, and the
	// state variable should be consequently incremented.
	cqRun(t)
	assert.Equal[any](t, int64(2), cqStateGet(t, "cron_queue_test_lease_time", nil))
	// Ensure the same queue job is not picked up again due to the extended lease.
	cqRun(t)
	assert.Equal[any](t, int64(2), cqStateGet(t, "cron_queue_test_lease_time", nil))
}

// CronQueueTest_testUncaughtExceptions ports:
//
//	public function testUncaughtExceptions(): void {
//	  $this->logger->log(
//	    RfcLogLevel::ERROR,
//	    '%type: @message in %function (line %line of %file).',
//	    Argument::that(function ($args) {
//	      return $args['@message'] === 'That is not supposed to happen.'
//	        && $args['exception'] instanceof \Exception;
//	    })
//	  )->shouldBeCalled();
//
//	  $this->logger->log(
//	    RfcLogLevel::INFO,
//	    'Cron run completed.',
//	    Argument::cetera()
//	  )->shouldBeCalled();
//
//	  // Get the queue to test the normal Exception.
//	  $queue = $this->container->get('queue')->get(CronQueueTestException::PLUGIN_ID);
//
//	  // Enqueue an item for processing.
//	  $queue->createItem([$this->randomMachineName() => $this->randomMachineName()]);
//
//	  // Run cron; the worker for this queue should throw an exception and handle
//	  // it.
//	  $this->cron->run();
//	  $this->assertEquals(1, \Drupal::state()->get('cron_queue_test_exception'));
//
//	  // The item should be left in the queue.
//	  $this->assertEquals(1, $queue->numberOfItems(), 'Failing item still in the queue after throwing an exception.');
//
//	  // Expire the queue item manually. system_cron() relies in
//	  // \Drupal::time()->getRequestTime() to find queue items whose expire field
//	  // needs to be reset to 0. This is a Kernel test, so
//	  // \Drupal::time()->getRequestTime() won't change when cron runs.
//	  // @see system_cron()
//	  // @see \Drupal\Core\Cron::processQueues()
//	  $this->connection->update('queue')
//	    ->condition('name', 'cron_queue_test_exception')
//	    ->fields(['expire' => \Drupal::time()->getRequestTime() - 1])
//	    ->execute();
//	  $this->cron->run();
//	  $this->assertEquals(2, \Drupal::state()->get('cron_queue_test_exception'));
//	  $this->assertEquals(0, $queue->numberOfItems(), 'Item was processed and removed from the queue.');
//	}
func CronQueueTest_testUncaughtExceptions(t *testing.T) {
	ctx := context.Background()
	cqLogger.expect(t,
		func(c logCall) bool {
			if c.level != logger.Error || c.message != cron.DefaultErrorMessage {
				return false
			}
			_, isErr := c.context.Value("exception").(error)
			return c.context.Value("@message") == "That is not supposed to happen." && isErr
		},
		func(c logCall) bool { return c.level == logger.Info && c.message == "Cron run completed." },
	)

	// Get the queue to test the normal Exception.
	q := cqQueueGet(t, cronQueueTestException)

	// Enqueue an item for processing.
	_, err := q.CreateItem(ctx, phparray.Of(testkit.RandomMachineName(t, 8), testkit.RandomMachineName(t, 8)))
	assert.NoError(t, err)

	// Run cron; the worker for this queue should throw an exception and handle it.
	cqRun(t)
	assert.Equal[any](t, int64(1), cqStateGet(t, "cron_queue_test_exception", nil))

	// The item should be left in the queue.
	n, err := q.NumberOfItems(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 1, n, "Failing item still in the queue after throwing an exception.")

	// Expire the queue item manually. system_cron() relies on the request time to find
	// queue items whose expire field needs to be reset to 0.
	u, err := cqConnection.Update("queue", nil).AddCondition("name", cronQueueTestException, "=")
	assert.NoError(t, err)
	_, err = u.Fields(phparray.Of("expire", int64(cqCurrentTime-1))).Execute(ctx)
	assert.NoError(t, err)
	cqRun(t)
	assert.Equal[any](t, int64(2), cqStateGet(t, "cron_queue_test_exception", nil))
	n, err = q.NumberOfItems(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 0, n, "Item was processed and removed from the queue.")
}

// CronQueueTest_testSuspendQueueException ports:
//
//	public function testSuspendQueueException(): void {
//	  $this->logger->log(
//	    RfcLogLevel::DEBUG,
//	    'A worker for @queue queue suspended further processing of the queue.',
//	    Argument::that(function ($args) {
//	      return $args['@queue'] === CronQueueTestSuspendQueue::PLUGIN_ID;
//	    })
//	  )->shouldBeCalled();
//
//	  $this->logger->log(
//	    RfcLogLevel::INFO,
//	    'Cron run completed.',
//	    Argument::cetera()
//	  )->shouldBeCalled();
//
//	  // Get the queue to test the specific SuspendQueueException.
//	  $queue = \Drupal::queue(CronQueueTestSuspendQueue::PLUGIN_ID);
//
//	  // Enqueue several item for processing.
//	  $queue->createItem('process');
//	  $queue->createItem('suspend');
//	  $queue->createItem('ignored');
//
//	  // Run cron; the worker for this queue should process as far as the
//	  // suspending item.
//	  $this->cron->run();
//
//	  // Only one item should have been processed.
//	  $this->assertEquals(2, $queue->numberOfItems(), 'Suspended queue stopped processing at the suspending item.');
//
//	  // Check the items remaining in the queue. The item that throws the
//	  // exception gets released by cron, so we can claim it again to check it.
//	  $item = $queue->claimItem();
//	  $this->assertEquals('suspend', $item->data, 'Suspending item remains in the queue.');
//	  $item = $queue->claimItem();
//	  $this->assertEquals('ignored', $item->data, 'Item beyond the suspending item remains in the queue.');
//	}
func CronQueueTest_testSuspendQueueException(t *testing.T) {
	ctx := context.Background()
	cqLogger.expect(t,
		func(c logCall) bool {
			return c.level == logger.Debug && c.message == "A worker for @queue queue suspended further processing of the queue." &&
				c.context.Value("@queue") == cronQueueTestSuspend
		},
		func(c logCall) bool { return c.level == logger.Info && c.message == "Cron run completed." },
	)

	// Get the queue to test the specific SuspendQueueException.
	q := cqQueueGet(t, cronQueueTestSuspend)

	// Enqueue several item for processing.
	for _, d := range []string{"process", "suspend", "ignored"} {
		_, err := q.CreateItem(ctx, d)
		assert.NoError(t, err)
	}

	// Run cron; the worker for this queue should process as far as the suspending item.
	cqRun(t)

	// Only one item should have been processed.
	n, err := q.NumberOfItems(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 2, n, "Suspended queue stopped processing at the suspending item.")

	// Check the items remaining in the queue. The item that throws the exception gets
	// released by cron, so we can claim it again to check it.
	item, err := q.ClaimItem(ctx, 30)
	assert.NoError(t, err)
	assert.Equal[any](t, "suspend", item.Data, "Suspending item remains in the queue.")
	item, err = q.ClaimItem(ctx, 30)
	assert.NoError(t, err)
	assert.Equal[any](t, "ignored", item.Data, "Item beyond the suspending item remains in the queue.")
}

// CronQueueTest_testRequeueException ports:
//
//	public function testRequeueException(): void {
//	  // Test the requeueing functionality.
//	  $queue = $this->container->get('queue')->get(CronQueueTestRequeueException::PLUGIN_ID);
//	  $queue->createItem([]);
//	  $this->cron->run();
//
//	  $this->assertEquals(2, \Drupal::state()->get('cron_queue_test_requeue_exception'));
//	  $this->assertEquals(0, $queue->numberOfItems());
//	}
func CronQueueTest_testRequeueException(t *testing.T) {
	ctx := context.Background()
	// Test the requeueing functionality.
	q := cqQueueGet(t, cronQueueTestRequeueException)
	_, err := q.CreateItem(ctx, phparray.New())
	assert.NoError(t, err)
	cqRun(t)

	assert.Equal[any](t, int64(2), cqStateGet(t, "cron_queue_test_requeue_exception", nil))
	n, err := q.NumberOfItems(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 0, n)
}

// CronQueueTest_testDatabaseQueueReturnTypes ports:
//
//	public function testDatabaseQueueReturnTypes(): void {
//	  /** @var \Drupal\Core\Queue\DatabaseQueue $queue */
//	  $queue = $this->container
//	    ->get('queue')
//	    ->get('cron_queue_test_database_delay_exception');
//	  static::assertInstanceOf(DatabaseQueue::class, $queue);
//
//	  $queue->createItem(12);
//	  $item = $queue->claimItem();
//	  static::assertTrue($queue->delayItem($item, 1));
//	  static::assertTrue($queue->releaseItem($item));
//	  $queue->deleteItem($item);
//	  static::assertFalse($queue->delayItem($item, 1));
//	  static::assertFalse($queue->releaseItem($item));
//	}
func CronQueueTest_testDatabaseQueueReturnTypes(t *testing.T) {
	ctx := context.Background()
	q, ok := cqQueueGet(t, cronQueueTestDatabaseDelayException).(*queue.DatabaseQueue)
	assert.True(t, ok)

	_, err := q.CreateItem(ctx, int64(12))
	assert.NoError(t, err)
	item, err := q.ClaimItem(ctx, 30)
	assert.NoError(t, err)
	delayed, err := q.DelayItem(ctx, item, 1)
	assert.NoError(t, err)
	assert.True(t, delayed)
	released, err := q.ReleaseItem(ctx, item)
	assert.NoError(t, err)
	assert.True(t, released)
	assert.NoError(t, q.DeleteItem(ctx, item))
	delayed, err = q.DelayItem(ctx, item, 1)
	assert.NoError(t, err)
	assert.False(t, delayed)
	released, err = q.ReleaseItem(ctx, item)
	assert.NoError(t, err)
	assert.False(t, released)
}

// CronQueueTest_testQueueWorkerManagerSafeguard ports:
//
//	public function testQueueWorkerManagerSafeguard(): void {
//	  $queue_worker_manager = $this->container->get('plugin.manager.queue_worker');
//	  $plugin_id = 'test_plugin_id';
//
//	  // Ensure if no cron annotation is provided, none is added.
//	  $definition = [];
//	  $queue_worker_manager->processDefinition($definition, $plugin_id);
//	  $this->assertArrayNotHasKey('cron', $definition);
//
//	  // Ensure if an empty cron annotation is provided, the default lease time is
//	  // added.
//	  $definition = ['cron' => []];
//	  $queue_worker_manager->processDefinition($definition, $plugin_id);
//	  $this->assertArrayHasKey('time', $definition['cron']);
//	  $this->assertEquals(QueueWorkerManagerInterface::DEFAULT_QUEUE_CRON_TIME, $definition['cron']['time']);
//
//	  // Ensure if an invalid lease time (less-than 1 second) is provided, it is
//	  // overridden with the default lease time.
//	  $definition = ['cron' => ['time' => 0]];
//	  $queue_worker_manager->processDefinition($definition, $plugin_id);
//	  $this->assertEquals(QueueWorkerManagerInterface::DEFAULT_QUEUE_CRON_TIME, $definition['cron']['time']);
//	  $definition = ['cron' => ['time' => -1]];
//	  $queue_worker_manager->processDefinition($definition, $plugin_id);
//	  $this->assertEquals(QueueWorkerManagerInterface::DEFAULT_QUEUE_CRON_TIME, $definition['cron']['time']);
//	}
func CronQueueTest_testQueueWorkerManagerSafeguard(t *testing.T) {
	pluginID := "test_plugin_id"

	// Ensure if no cron annotation is provided, none is added.
	definition := phparray.New()
	cqManager.ProcessDefinition(definition, pluginID)
	assert.False(t, definition.Has("cron"))

	// Ensure if an empty cron annotation is provided, the default lease time is added.
	definition = phparray.Of("cron", phparray.New())
	cqManager.ProcessDefinition(definition, pluginID)
	assert.True(t, definition.Value("cron").(*phparray.Array).Has("time"))
	assert.Equal[any](t, int64(queue.DefaultQueueCronTime), definition.Value("cron").(*phparray.Array).Value("time"))

	// Ensure if an invalid lease time (less-than 1 second) is provided, it is overridden
	// with the default lease time.
	definition = phparray.Of("cron", phparray.Of("time", int64(0)))
	cqManager.ProcessDefinition(definition, pluginID)
	assert.Equal[any](t, int64(queue.DefaultQueueCronTime), definition.Value("cron").(*phparray.Array).Value("time"))
	definition = phparray.Of("cron", phparray.Of("time", int64(-1)))
	cqManager.ProcessDefinition(definition, pluginID)
	assert.Equal[any](t, int64(queue.DefaultQueueCronTime), definition.Value("cron").(*phparray.Array).Value("time"))
}

// CronQueueTest_testQueueWorkerDeriver ports:
//
//	public function testQueueWorkerDeriver(): void {
//	  $this->assertEquals(0, \Drupal::state()->get(CronQueueTestDeriverQueue::PLUGIN_ID, 0));
//	  $queue = \Drupal::queue(sprintf('%s:foo', CronQueueTestDeriverQueue::PLUGIN_ID));
//	  $queue->createItem('foo');
//
//	  $this->cron->run();
//
//	  $this->assertEquals(1, \Drupal::state()->get(CronQueueTestDeriverQueue::PLUGIN_ID));
//	}
func CronQueueTest_testQueueWorkerDeriver(t *testing.T) {
	ctx := context.Background()
	assert.Equal[any](t, int64(0), cqStateGet(t, cronQueueTestDeriver, int64(0)))
	q := cqQueueGet(t, cronQueueTestDeriver+":foo")
	_, err := q.CreateItem(ctx, "foo")
	assert.NoError(t, err)

	cqRun(t)

	assert.Equal[any](t, int64(1), cqStateGet(t, cronQueueTestDeriver, nil))
}
