// Package cron is Drupal\Core\Cron and CronInterface (Drupal 11.4.14): one cron run, as
// the cron service performs it for `gopal cron`, /cron/{key}, the "Run cron" button and
// automated_cron.
//
// Its tests are ported from core/tests/Drupal/Tests/Core/CronTest.php and
// core/tests/Drupal/Tests/Core/Cron.
package cron

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/queue"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

// Interface is CronInterface.
type Interface interface {
	// Run is run(): true when cron ran, false when it was already running. An error is
	// what PHP would throw out of run() (a queue backend failing).
	Run(ctx context.Context) (bool, error)
}

// Time is the part of TimeInterface cron uses; *datetime.Time implements it.
type Time interface {
	RequestTime() int64
	CurrentTime() int64
	CurrentMicroTime() float64
}

// QueueFactory is the queue service (QueueFactory::get()).
type QueueFactory interface {
	Get(name string, reliable bool) (queue.Queue, error)
}

// QueueWorkerManager is QueueWorkerManagerInterface; *queue.WorkerManager implements it.
type QueueWorkerManager interface {
	Definitions() *phparray.Array
	CreateInstance(pluginID string) (queue.Worker, error)
}

// State is the part of StateInterface cron uses; *state.State implements it.
type State interface {
	Set(ctx context.Context, key string, value any) error
}

// DefaultSuspendMaximumWait is the default of the queue_config parameter's
// suspendMaximumWait: the longest SuspendQueueException delay, in seconds, cron waits for
// before processing a queue again.
const DefaultSuspendMaximumWait = 30.0

// Cron is Drupal\Core\Cron (the cron service). Its fields are the constructor's arguments.
type Cron struct {
	// Hooks is moduleHandler->invokeAllWith('cron', …): the hook_cron() implementations in
	// module order.
	Hooks           func() []sdk.Implementation[sdk.CronHook]
	Lock            lock.Backend
	QueueFactory    QueueFactory
	State           State
	AccountSwitcher session.AccountSwitcherInterface
	Logger          logger.Logger
	QueueManager    QueueWorkerManager
	Time            Time
	// QueueConfig is the queue_config container parameter; suspendMaximumWait defaults to
	// DefaultSuspendMaximumWait.
	QueueConfig *phparray.Array

	// Logging is \Drupal::config('system.cron')->get('logging'): whether the hook
	// implementations' run times are logged. nil is FALSE.
	Logging func(ctx context.Context) (bool, error)
	// Usleep is the protected usleep(); nil sleeps (cut short when ctx is done).
	Usleep func(ctx context.Context, microseconds int)
	// Metrics records the runs and the queue items processed (doc 13 §7); nil is mw.Noop.
	Metrics mw.Metrics
}

var _ Interface = (*Cron)(nil)

// Run is run(): the current user is switched to anonymous; with the cron lock (900
// seconds), the hook_cron() implementations run, then the cron queues are processed,
// system.cron_last is set to the request time and "Cron run completed." logged. Without
// the lock, the warning "Attempting to re-run cron while it is already running." is logged
// and Run returns false.
//
// adapt: @ignore_user_abort(TRUE) is the caller's: an HTTP caller runs cron on a context
// that is not cancelled when the client goes away (context.WithoutCancel).
// Environment::setTimeLimit(240) has no Go counterpart: a Go request has no execution
// time limit. When Run returns an error (PHP: an exception out of run()), the account is
// still switched back; the cron lock stays held, as in PHP, until the lock backend's
// ReleaseAll at the end of the request.
func (c *Cron) Run(ctx context.Context) (bool, error) {
	start := time.Now()
	// Force the current user to anonymous to ensure consistent permissions on cron runs.
	c.AccountSwitcher.SwitchTo(session.NewAnonymousUserSession())
	switched := true
	defer func() {
		if switched {
			c.AccountSwitcher.SwitchBack()
		}
	}()

	ret := false
	// Try to acquire cron lock.
	acquired, err := c.Lock.Acquire(ctx, "cron", 900.0)
	if err != nil {
		return false, err
	}
	if !acquired {
		// Cron is still running normally.
		c.log(ctx, c.Logger, logger.Warning, "Attempting to re-run cron while it is already running.", nil)
		c.metrics().Counter("gopal_cron_runs_total", "Cron runs, by result (completed, locked).", "result").Add(1, "locked")
	} else {
		if err := c.invokeCronHandlers(ctx); err != nil {
			return false, err
		}
		// Process cron queues.
		if err := c.processQueues(ctx); err != nil {
			return false, err
		}
		if err := c.setCronLastTime(ctx); err != nil {
			return false, err
		}
		// Release cron lock.
		if err := c.Lock.Release(ctx, "cron"); err != nil {
			return false, err
		}
		// Add watchdog message.
		c.log(ctx, c.Logger, logger.Info, "Cron run completed.", nil)
		// Return TRUE so other functions can check if it did run successfully.
		ret = true
		m := c.metrics()
		m.Counter("gopal_cron_runs_total", "Cron runs, by result (completed, locked).", "result").Add(1, "completed")
		m.Histogram("gopal_cron_run_duration_seconds", "The duration of completed cron runs.", []float64{.1, .5, 1, 5, 10, 30, 60, 120, 240, 600}).Observe(time.Since(start).Seconds())
	}

	// Restore the user.
	switched = false
	c.AccountSwitcher.SwitchBack()
	return ret, nil
}

// setCronLastTime is setCronLastTime(): system.cron_last is the request time.
func (c *Cron) setCronLastTime(ctx context.Context) error {
	return c.State.Set(ctx, "system.cron_last", c.Time.RequestTime())
}

// queueStackItem is an entry of processQueues()'s stack.
type queueStackItem struct {
	processFrom float64
	queue       queue.Queue
	worker      queue.Worker
}

// processQueues is processQueues(): each queue whose worker has a cron definition is
// processed in turn; a queue suspended with a delay below suspendMaximumWait is put back
// on the stack and processed again once the delay has passed, the stack being ordered by
// that time.
func (c *Cron) processQueues(ctx context.Context) error {
	maxWait := DefaultSuspendMaximumWait
	if c.QueueConfig != nil && c.QueueConfig.Value("suspendMaximumWait") != nil {
		maxWait = floatOf(c.QueueConfig.Value("suspendMaximumWait"))
	}

	// Build a stack of queues to work on.
	var queues []*queueStackItem
	for k, info := range c.QueueManager.Definitions().All() {
		queueInfo, _ := info.(*phparray.Array)
		if queueInfo == nil || queueInfo.Value("cron") == nil {
			continue
		}
		queueName := phparray.ScalarString(k)
		q, err := c.QueueFactory.Get(queueName, false)
		if err != nil {
			return err
		}
		// Make sure every queue exists. There is no harm in trying to recreate an existing
		// queue.
		if err := q.CreateQueue(ctx); err != nil {
			return err
		}
		worker, err := c.QueueManager.CreateInstance(queueName)
		if err != nil {
			return err
		}
		// process_from is zero so each queue is always processed immediately for the first
		// time. It changes if a queue throws a delayable SuspendQueueException.
		queues = append(queues, &queueStackItem{processFrom: 0, queue: q, worker: worker})
	}

	// Work through stack of queues, re-adding to the stack when a delay is necessary.
	for len(queues) > 0 {
		item := queues[0]
		queues = queues[1:]

		// Each queue will be processed immediately when it is reached for the first time,
		// as zero > currentTime will never be true.
		if item.processFrom > c.Time.CurrentMicroTime() {
			// PHP: (int) round($process_from - $now, 3) * 1000000. The cast applies to the
			// rounded seconds before the multiplication (see the Drupal bug log).
			c.usleep(ctx, int(utility.RoundPHP(item.processFrom-c.Time.CurrentMicroTime(), 3))*1000000)
		}

		err := c.processQueue(ctx, item.queue, item.worker)
		var suspend *queue.SuspendQueueError
		switch {
		case errors.As(err, &suspend):
			// Return to this queue after processing other queues if the delay is within the
			// threshold.
			if delay, ok := suspend.Delay(); ok && delay < maxWait {
				item.processFrom = c.Time.CurrentMicroTime() + delay
				// Place this queue back in the stack for processing later.
				queues = append(queues, item)
			}
		case err != nil:
			return err
		}

		// Reorder the queue by next 'process_from' timestamp.
		slices.SortStableFunc(queues, func(a, b *queueStackItem) int {
			switch {
			case a.processFrom < b.processFrom:
				return -1
			case a.processFrom > b.processFrom:
				return 1
			}
			return 0
		})
	}
	return nil
}

// processQueue is processQueue(): items are claimed with the worker's cron time as the
// lease, until the queue is empty or that time has passed. A *queue.SuspendQueueError is
// returned (PHP rethrows the SuspendQueueException).
func (c *Cron) processQueue(ctx context.Context, q queue.Queue, worker queue.Worker) error {
	var leaseTime int64
	if cron, ok := worker.PluginDefinition().Value("cron").(*phparray.Array); ok {
		leaseTime = phparray.ToInt(cron.Value("time"))
	}
	end := c.Time.CurrentTime() + leaseTime
	items := c.metrics().Counter("gopal_queue_items_total", "Queue items processed by cron, by queue and result (processed, delayed, requeued, suspended, failed).", "queue", "result")
	for c.Time.CurrentTime() < end {
		item, err := q.ClaimItem(ctx, int(leaseTime))
		if err != nil {
			return err
		}
		if item == nil {
			break
		}
		err = processItem(ctx, worker, item.Data)
		var (
			delayed *queue.DelayedRequeueError
			requeue *queue.RequeueError
			suspend *queue.SuspendQueueError
		)
		switch {
		case err == nil:
			if err := q.DeleteItem(ctx, item); err != nil {
				return err
			}
			items.Add(1, worker.PluginID(), "processed")
		case errors.As(err, &delayed):
			// The worker requested the task not be immediately re-queued. A queue that
			// cannot delay items keeps the item's current expiry time; one that can updates
			// it with the requested delay.
			if dq, ok := q.(queue.DelayableQueue); ok {
				if _, err := dq.DelayItem(ctx, item, delayed.Delay()); err != nil {
					return err
				}
			}
			items.Add(1, worker.PluginID(), "delayed")
		case errors.As(err, &requeue):
			// The worker requested the task be immediately requeued.
			if _, err := q.ReleaseItem(ctx, item); err != nil {
				return err
			}
			items.Add(1, worker.PluginID(), "requeued")
		case errors.As(err, &suspend):
			// If the worker indicates the whole queue should be skipped, release the item
			// and go to the next queue.
			if _, err := q.ReleaseItem(ctx, item); err != nil {
				return err
			}
			c.log(ctx, c.Logger, logger.Debug, "A worker for @queue queue suspended further processing of the queue.", phparray.Of(
				"@queue", worker.PluginID(),
			))
			items.Add(1, worker.PluginID(), "suspended")
			// Skip to the next queue.
			return suspend
		default:
			// In case of any other kind of exception, log it and leave the item in the queue
			// to be processed again later.
			LogException(ctx, c.Logger, err)
			items.Add(1, worker.PluginID(), "failed")
		}
	}
	return nil
}

// processItem calls the worker; a panic in it is an error, as a \Exception would be.
func processItem(ctx context.Context, worker queue.Worker, data any) (err error) {
	module := ""
	if def := worker.PluginDefinition(); def != nil {
		module = phparray.ScalarString(def.Value("provider"))
	}
	defer sdk.Recover(module, &err)
	return worker.ProcessItem(ctx, data)
}

// invokeCronHandlers is invokeCronHandlers(): every hook_cron() implementation in module
// order, its start and run time logged when system.cron logging is on. An implementation's
// error (PHP: a \Exception) is logged and the next one runs.
func (c *Cron) invokeCronHandlers(ctx context.Context) error {
	modulePrevious := ""

	// If detailed logging isn't enabled, don't log individual execution times.
	timeLoggingEnabled := false
	if c.Logging != nil {
		var err error
		if timeLoggingEnabled, err = c.Logging(ctx); err != nil {
			return err
		}
	}
	var log logger.Logger = nullLogger{}
	if timeLoggingEnabled {
		log = c.Logger
	}
	timers := utility.NewTimers()
	var hooks []sdk.Implementation[sdk.CronHook]
	if c.Hooks != nil {
		hooks = c.Hooks()
	}

	// Iterate through the modules calling their cron handlers (if any).
	for _, hook := range hooks {
		module := hook.Module
		if modulePrevious == "" {
			c.log(ctx, log, logger.Info, "Starting execution of @module_cron().", phparray.Of(
				"@module", module,
			))
		} else {
			c.log(ctx, log, logger.Info, "Starting execution of @module_cron(), execution of @module_previous_cron() took @time.", phparray.Of(
				"@module", module,
				"@module_previous", modulePrevious,
				"@time", phparray.FloatString(timers.Read("cron_"+modulePrevious))+"ms",
			))
		}
		timers.Start("cron_" + module)

		// Do not let an exception thrown by one module disturb another.
		if err := callHook(ctx, module, hook.Fn); err != nil {
			LogException(ctx, c.Logger, err)
		}

		timers.Stop("cron_" + module)
		modulePrevious = module
	}
	if modulePrevious != "" {
		c.log(ctx, log, logger.Info, "Execution of @module_previous_cron() took @time.", phparray.Of(
			"@module_previous", modulePrevious,
			"@time", phparray.FloatString(timers.Read("cron_"+modulePrevious))+"ms",
		))
	}
	return nil
}

func callHook(ctx context.Context, module string, fn sdk.CronHook) (err error) {
	defer sdk.Recover(module, &err)
	return fn(ctx)
}

// usleep is usleep().
func (c *Cron) usleep(ctx context.Context, microseconds int) {
	if c.Usleep != nil {
		c.Usleep(ctx, microseconds)
		return
	}
	timer := time.NewTimer(time.Duration(microseconds) * time.Microsecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

func (c *Cron) metrics() mw.Metrics {
	if c.Metrics == nil {
		return mw.Noop
	}
	return c.Metrics
}

// log is $logger->LEVEL($message, $context).
func (c *Cron) log(ctx context.Context, l logger.Logger, level logger.Level, message string, logContext *phparray.Array) {
	if l == nil {
		return
	}
	if logContext == nil {
		logContext = phparray.New()
	}
	l.Log(ctx, level, message, logContext)
}

// nullLogger is Psr\Log\NullLogger.
type nullLogger struct{}

func (nullLogger) Log(context.Context, logger.Level, string, *phparray.Array) {}

// DefaultErrorMessage is Error::DEFAULT_ERROR_MESSAGE.
const DefaultErrorMessage = "%type: @message in %function (line %line of %file)."

// LogException is Error::logException($logger, $exception): the error logged at the error
// level with Error::decodeException()'s variables.
//
// adapt: %type is the Go type of the error (PHP: its class); a Go error carries no
// function, file or line, so %function and %file are empty and %line 0, and there is no
// backtrace.
func LogException(ctx context.Context, l logger.Logger, err error) {
	if l == nil {
		return
	}
	l.Log(ctx, logger.Error, DefaultErrorMessage, DecodeException(err))
}

// DecodeException is Error::decodeException() for a Go error (see LogException).
func DecodeException(err error) *phparray.Array {
	return phparray.Of(
		"%type", fmt.Sprintf("%T", err),
		"@message", err.Error(),
		"%function", "",
		"%file", "",
		"%line", int64(0),
		"severity_level", int64(logger.Error),
		"backtrace", phparray.New(),
		"@backtrace_string", "",
		"exception", err,
	)
}

func floatOf(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int64:
		return float64(x)
	case int:
		return float64(x)
	}
	return math.NaN()
}
