package utility

// Timer is Drupal\Component\Utility\Timer. PHP keeps named timers in a static array; Gopal
// keeps them per request in a Timers value.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.
type Timers struct {
	timers map[string]*timer
}

type timer struct {
	start   float64 // ms; 0 when stopped
	time    float64 // accumulated ms
	count   int
	running bool
}

// TimerState is what Timer::stop() returns: accumulated time in milliseconds and the number
// of starts.
type TimerState struct {
	Time  float64
	Count int
}

// NewTimers returns an empty set of named timers.
func NewTimers() *Timers { return &Timers{} }

// Start is Timer::start().
func (t *Timers) Start(name string) {}

// Read is Timer::read(): elapsed milliseconds, rounded to 2 decimals, including earlier runs.
func (t *Timers) Read(name string) float64 { return 0 }

// Stop is Timer::stop().
func (t *Timers) Stop(name string) TimerState { return TimerState{} }
