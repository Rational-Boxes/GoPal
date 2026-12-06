// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/TimerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TimerTest_testTimer ports:
//
//	public function testTimer(): void {
//	  Timer::start('test');
//	  usleep(5000);
//	  $value = Timer::read('test');
//	  usleep(5000);
//	  $value2 = Timer::read('test');
//	  usleep(5000);
//	  $value3 = Timer::read('test');
//	  usleep(5000);
//	  $value4 = Timer::read('test');
//
//	  // Although we sleep for 5 milliseconds, we should test that at least 4 ms
//	  // have past because usleep() is not reliable on Windows. See
//	  // http://php.net/manual/function.usleep.php for more information. The
//	  // purpose of the test to validate that the Timer class can measure elapsed
//	  // time not the granularity of usleep() on a particular OS.
//	  $this->assertGreaterThanOrEqual(4, $value, 'Timer failed to measure at least 4 milliseconds of sleeping while running.');
//
//	  $this->assertGreaterThanOrEqual($value + 4, $value2, 'Timer failed to measure at least 8 milliseconds of sleeping while running.');
//
//	  $this->assertGreaterThanOrEqual($value2 + 4, $value3, 'Timer failed to measure at least 12 milliseconds of sleeping while running.');
//
//	  $this->assertGreaterThanOrEqual($value3 + 4, $value4, 'Timer failed to measure at least 16 milliseconds of sleeping while running.');
//
//	  // Stop the timer.
//	  $value5 = Timer::stop('test');
//	  $this->assertGreaterThanOrEqual($value4, $value5['time'], 'Timer measured after stopping was not greater than last measurement.');
//
//	  // Read again.
//	  $value6 = Timer::read('test');
//	  $this->assertEquals($value5['time'], $value6, 'Timer measured after stopping was not equal to the stopped time.');
//
//	  // Restart.
//	  Timer::start('test');
//	  usleep(5000);
//	  $value7 = Timer::read('test');
//	  $this->assertGreaterThanOrEqual($value6 + 4, $value7, 'Timer failed to measure at least 16 milliseconds of sleeping while running.');
//
//	  // Stop again.
//	  $value8 = Timer::stop('test');
//	  $value9 = Timer::read('test');
//	  $this->assertEquals($value8['time'], $value9, 'Timer measured after stopping not equal to stop time.');
//	}
func TimerTest_testTimer(t *testing.T) {
	timers := utility.NewTimers() // PHP: the static Timer::$timers
	ms5 := 5 * time.Millisecond
	timers.Start("test")
	time.Sleep(ms5)
	value := timers.Read("test")
	time.Sleep(ms5)
	value2 := timers.Read("test")
	time.Sleep(ms5)
	value3 := timers.Read("test")
	time.Sleep(ms5)
	value4 := timers.Read("test")
	// Although we sleep for 5 milliseconds, we should test that at least 4 ms
	// have past because usleep() is not reliable on Windows.
	assert.True(t, value >= 4, "Timer failed to measure at least 4 milliseconds of sleeping while running.")
	assert.True(t, value2 >= value+4, "Timer failed to measure at least 8 milliseconds of sleeping while running.")
	assert.True(t, value3 >= value2+4, "Timer failed to measure at least 12 milliseconds of sleeping while running.")
	assert.True(t, value4 >= value3+4, "Timer failed to measure at least 16 milliseconds of sleeping while running.")
	// Stop the timer.
	value5 := timers.Stop("test")
	assert.True(t, value5.Time >= value4, "Timer measured after stopping was not greater than last measurement.")
	// Read again.
	value6 := timers.Read("test")
	assert.Equal(t, value5.Time, value6, "Timer measured after stopping was not equal to the stopped time.")
	// Restart.
	timers.Start("test")
	time.Sleep(ms5)
	value7 := timers.Read("test")
	assert.True(t, value7 >= value6+4, "Timer failed to measure at least 16 milliseconds of sleeping while running.")
	// Stop again.
	value8 := timers.Stop("test")
	value9 := timers.Read("test")
	assert.Equal(t, value8.Time, value9, "Timer measured after stopping not equal to stop time.")
}
