package utility

import (
	"time"
)

// Timer is Drupal\Component\Utility\Timer. PHP keeps named timers in a static array; Gopal
// keeps them per request in a Timers value.
type Timers struct {
	timers map[string]*timer
	now    func() float64 // microtime(TRUE): seconds as a float
}

type timer struct {
	start   float64 // microtime(TRUE) at start; meaningful while running
	running bool    // isset($timers[$name]['start'])
	time    float64 // accumulated ms
	hasTime bool    // isset($timers[$name]['time'])
	count   int
}

// TimerState is what Timer::stop() returns: accumulated time in milliseconds and the number
// of starts.
type TimerState struct {
	Time  float64
	Count int
}

// NewTimers returns an empty set of named timers.
func NewTimers() *Timers {
	return &Timers{timers: map[string]*timer{}, now: func() float64 {
		return float64(time.Now().UnixMicro()) / 1e6
	}}
}

func (t *Timers) get(name string) *timer {
	if t.timers == nil {
		t.timers = map[string]*timer{}
	}
	tm, ok := t.timers[name]
	if !ok {
		tm = &timer{}
		t.timers[name] = tm
	}
	return tm
}

func (t *Timers) microtime() float64 {
	if t.now == nil {
		return float64(time.Now().UnixMicro()) / 1e6
	}
	return t.now()
}

// Start is Timer::start().
func (t *Timers) Start(name string) {
	tm := t.get(name)
	tm.start = t.microtime()
	tm.running = true
	tm.count++
}

// Read is Timer::read(): elapsed milliseconds, rounded to 2 decimals, including earlier runs.
// A timer that never ran reads 0 (PHP warns about the undefined index and returns NULL).
func (t *Timers) Read(name string) float64 {
	tm, ok := t.timers[name]
	if !ok {
		return 0
	}
	if tm.running {
		diff := RoundPHP((t.microtime()-tm.start)*1000, 2)
		if tm.hasTime {
			diff += tm.time
		}
		return diff
	}
	return tm.time
}

// Stop is Timer::stop().
func (t *Timers) Stop(name string) TimerState {
	tm, ok := t.timers[name]
	if !ok {
		return TimerState{} // PHP warns about the undefined index and returns NULL
	}
	if tm.running {
		diff := RoundPHP((t.microtime()-tm.start)*1000, 2)
		if tm.hasTime {
			tm.time += diff
		} else {
			tm.time = diff
			tm.hasTime = true
		}
		tm.running = false
	}
	return TimerState{Time: tm.time, Count: tm.count}
}
