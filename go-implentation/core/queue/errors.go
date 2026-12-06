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
