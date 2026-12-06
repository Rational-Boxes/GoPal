package datetime

import (
	"sync"
	"time"
)

// Clock is the system clock: PHP's time() and microtime(TRUE).
type Clock interface {
	Unix() int64
	Micro() float64
}

// systemClock reads the real clock.
type systemClock struct{}

func (systemClock) Unix() int64 { return time.Now().Unix() }

func (systemClock) Micro() float64 {
	now := time.Now()
	return float64(now.UnixMicro()) / 1e6
}

// RequestTimes are a request's REQUEST_TIME and REQUEST_TIME_FLOAT.
type RequestTimes struct {
	Time      int64
	MicroTime float64
}

// Time is Drupal\Component\Datetime\Time (TimeInterface). Request returns the current
// request's times, or nil outside a request (PHP's RequestStack); Clock nil means the system
// clock. PHP falls back to $_SERVER['REQUEST_TIME'] next; Gopal has no superglobals, so it
// goes straight to the proxy request time: the clock's first reading, kept so that
// "request time" stays fixed for the life of this Time.
type Time struct {
	Request func() *RequestTimes
	Clock   Clock

	once  sync.Once
	proxy float64
}

func (t *Time) clock() Clock {
	if t.Clock == nil {
		return systemClock{}
	}
	return t.Clock
}

func (t *Time) request() *RequestTimes {
	if t.Request == nil {
		return nil
	}
	return t.Request()
}

// proxyMicroTime is getProxyRequestMicroTime(): microtime() at the first call.
func (t *Time) proxyMicroTime() float64 {
	t.once.Do(func() { t.proxy = t.clock().Micro() })
	return t.proxy
}

// RequestTime is getRequestTime().
func (t *Time) RequestTime() int64 {
	if r := t.request(); r != nil {
		return r.Time
	}
	return int64(t.proxyMicroTime()) // PHP: (int) of the proxy microtime
}

// RequestMicroTime is getRequestMicroTime().
func (t *Time) RequestMicroTime() float64 {
	if r := t.request(); r != nil {
		return r.MicroTime
	}
	return t.proxyMicroTime()
}

// CurrentTime is getCurrentTime().
func (t *Time) CurrentTime() int64 { return t.clock().Unix() }

// CurrentMicroTime is getCurrentMicroTime().
func (t *Time) CurrentMicroTime() float64 { return t.clock().Micro() }
