package system_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/queue"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/state"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// TestMain stops the throwaway PostgreSQL cluster of the kernel tests.
func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

// This file is the cron_queue_test module (core/modules/system/tests/modules/
// cron_queue_test): its queue workers, registered with a queue worker manager as the
// module's #[QueueWorker] plugins.

// The plugin IDs and constants of the workers.
const (
	cronQueueTestDatabaseDelayException = "cron_queue_test_database_delay_exception"
	cronQueueTestMemoryDelayException   = "cron_queue_test_memory_delay_exception"
	cronQueueTestLeaseTime              = "cron_queue_test_lease_time"
	cronQueueTestException              = "cron_queue_test_exception"
	cronQueueTestRequeueException       = "cron_queue_test_requeue_exception"
	cronQueueTestSuspend                = "cron_queue_test_suspend"
	cronQueueTestDeriver                = "cron_queue_test_deriver"
	// CronQueueTestDatabaseDelayException::DELAY_INTERVAL.
	databaseDelayInterval = 100
)

// cronQueueTestWorker is one of the module's workers: process is its processItem().
type cronQueueTestWorker struct {
	queue.WorkerBase
	process func(ctx context.Context, w *cronQueueTestWorker, data any) error
}

func (w *cronQueueTestWorker) ProcessItem(ctx context.Context, data any) error {
	return w.process(ctx, w, data)
}

// registerCronQueueTestWorkers registers the module's workers with m; st is \Drupal::state().
func registerCronQueueTestWorkers(m *queue.WorkerManager, st *state.State) {
	register := func(id string, cronTime int64, process func(ctx context.Context, w *cronQueueTestWorker, data any) error, deriver queue.Deriver) {
		def := phparray.Of("id", id, "cron", phparray.Of("time", cronTime), "provider", "cron_queue_test")
		m.Register(def, func(pluginID string, definition *phparray.Array) (queue.Worker, error) {
			return &cronQueueTestWorker{WorkerBase: queue.WorkerBase{ID: pluginID, Definition: definition}, process: process}, nil
		}, deriver)
	}
	// CronQueueTestDatabaseDelayException.
	register(cronQueueTestDatabaseDelayException, 1, func(ctx context.Context, w *cronQueueTestWorker, data any) error {
		return queue.NewDelayedRequeueError(databaseDelayInterval, "", 0, nil)
	}, nil)
	// CronQueueTestMemoryDelayException: a delay larger than the original lease.
	register(cronQueueTestMemoryDelayException, 1, func(ctx context.Context, w *cronQueueTestWorker, data any) error {
		cronTime := phparray.ToInt(w.Definition.Value("cron").(*phparray.Array).Value("time"))
		return queue.NewDelayedRequeueError(int(cronTime+100), "", 0, nil)
	}, nil)
	// CronQueueTestLeaseTime.
	register(cronQueueTestLeaseTime, 100, func(ctx context.Context, w *cronQueueTestWorker, data any) error {
		count, err := st.Get(ctx, "cron_queue_test_lease_time", int64(0))
		if err != nil {
			return err
		}
		if err := st.Set(ctx, "cron_queue_test_lease_time", phparray.ToInt(count)+1); err != nil {
			return err
		}
		return errors.New("Leave me queued and leased!")
	}, nil)
	// CronQueueTestException.
	register(cronQueueTestException, 1, func(ctx context.Context, w *cronQueueTestWorker, data any) error {
		v, err := st.Get(ctx, "cron_queue_test_exception", nil)
		if err != nil {
			return err
		}
		if !phparray.ToBool(v) {
			if err := st.Set(ctx, "cron_queue_test_exception", int64(1)); err != nil {
				return err
			}
			return errors.New("That is not supposed to happen.")
		}
		return st.Set(ctx, "cron_queue_test_exception", int64(2))
	}, nil)
	// CronQueueTestRequeueException.
	register(cronQueueTestRequeueException, 60, func(ctx context.Context, w *cronQueueTestWorker, data any) error {
		v, err := st.Get(ctx, "cron_queue_test_requeue_exception", nil)
		if err != nil {
			return err
		}
		if !phparray.ToBool(v) {
			if err := st.Set(ctx, "cron_queue_test_requeue_exception", int64(1)); err != nil {
				return err
			}
			return queue.NewRequeueError("I am not done yet!", 0, nil)
		}
		return st.Set(ctx, "cron_queue_test_requeue_exception", int64(2))
	}, nil)
	// CronQueueTestSuspendQueue.
	register(cronQueueTestSuspend, 60, func(ctx context.Context, w *cronQueueTestWorker, data any) error {
		if data == "suspend" {
			return queue.NewSuspendQueueError("The queue is broken.", 0, nil, nil)
		}
		// Do nothing otherwise.
		return nil
	}, nil)
	// CronQueueTestDeriverQueue with CronQueueTestDeriver.
	register(cronQueueTestDeriver, 1, func(ctx context.Context, w *cronQueueTestWorker, data any) error {
		processed, err := st.Get(ctx, cronQueueTestDeriver, int64(0))
		if err != nil {
			return err
		}
		return st.Set(ctx, cronQueueTestDeriver, phparray.ToInt(processed)+1)
	}, func(base *phparray.Array) *phparray.Array {
		derivatives := phparray.New()
		for _, d := range []struct{ key, label string }{{"foo", "Foo"}, {"bar", "Bar"}} {
			def := phparray.Of("title", "Cron queue test: "+d.label)
			for k, v := range base.All() {
				if !def.Has(k) {
					def.Set(k, v)
				}
			}
			derivatives.Set(d.key, def)
		}
		return derivatives
	})
}

// logCall is one call of the test logger.
type logCall struct {
	level   logger.Level
	message string
	context *phparray.Array
}

// testLogger is the prophesized LoggerInterface tagged as a logger: it records the calls.
type testLogger struct {
	mu    sync.Mutex
	calls []logCall
}

func (l *testLogger) Log(_ context.Context, level logger.Level, message string, logContext *phparray.Array) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls = append(l.calls, logCall{level, message, logContext})
}

// expect is ->shouldBeCalled() on the prophecies: at the end of the test, every
// expectation was met, and (Prophecy's strictness once a method has prophecies) no call
// matched none of them.
func (l *testLogger) expect(t *testing.T, expectations ...func(logCall) bool) {
	t.Cleanup(func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		for i, e := range expectations {
			found := false
			for _, c := range l.calls {
				if e(c) {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected log call %d was not made; calls: %+v", i, l.calls)
			}
		}
		for _, c := range l.calls {
			matched := false
			for _, e := range expectations {
				if e(c) {
					matched = true
					break
				}
			}
			if !matched {
				t.Errorf("unexpected log call: %d %q %v", c.level, c.message, c.context)
			}
		}
	})
}
