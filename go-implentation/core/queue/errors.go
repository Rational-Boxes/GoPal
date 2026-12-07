package queue

// DelayedRequeueError is DelayedRequeueException: a queue worker asks for the item to be
// retried after Delay seconds (0 leaves the queue's default lease).
type DelayedRequeueError struct {
	delay   int
	Message string
	Code    int
	Err     error // previous
}

// NewDelayedRequeueError is `new DelayedRequeueException($delay, $message, $code, $previous)`.
// A delay of 0 or less keeps the default (0).
func NewDelayedRequeueError(delay int, message string, code int, previous error) *DelayedRequeueError {
	e := &DelayedRequeueError{Message: message, Code: code, Err: previous}
	if delay > 0 {
		e.delay = delay
	}
	return e
}

// Delay is getDelay().
func (e *DelayedRequeueError) Delay() int { return e.delay }

// Error is getMessage().
func (e *DelayedRequeueError) Error() string { return e.Message }

// Unwrap is getPrevious().
func (e *DelayedRequeueError) Unwrap() error { return e.Err }

// SuspendQueueError is SuspendQueueException: a queue worker says the whole queue should
// be skipped for now. A delay (Delayable) asks cron to come back to the queue after that
// many seconds, if the delay is below its suspendMaximumWait.
type SuspendQueueError struct {
	Message string
	Code    int
	Err     error // previous
	delay   *float64
}

// NewSuspendQueueError is `new SuspendQueueException($message, $code, $previous, $delay)`;
// a nil delay is NULL.
func NewSuspendQueueError(message string, code int, previous error, delay *float64) *SuspendQueueError {
	return &SuspendQueueError{Message: message, Code: code, Err: previous, delay: delay}
}

// Delay is getDelay(): 0 and false when the exception has no delay (NULL).
func (e *SuspendQueueError) Delay() (float64, bool) {
	if e.delay == nil {
		return 0, false
	}
	return *e.delay, true
}

// IsDelayable is isDelayable().
func (e *SuspendQueueError) IsDelayable() bool { return e.delay != nil }

// Error is getMessage().
func (e *SuspendQueueError) Error() string { return e.Message }

// Unwrap is getPrevious().
func (e *SuspendQueueError) Unwrap() error { return e.Err }

// RequeueError is RequeueException: the worker asks for the item to be released at once,
// so the same cron run can claim it again.
type RequeueError struct {
	Message string
	Code    int
	Err     error // previous
}

// NewRequeueError is `new RequeueException($message, $code, $previous)`.
func NewRequeueError(message string, code int, previous error) *RequeueError {
	return &RequeueError{Message: message, Code: code, Err: previous}
}

// Error is getMessage().
func (e *RequeueError) Error() string { return e.Message }

// Unwrap is getPrevious().
func (e *RequeueError) Unwrap() error { return e.Err }
