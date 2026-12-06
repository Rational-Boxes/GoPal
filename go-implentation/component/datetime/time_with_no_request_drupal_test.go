// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Datetime/TimeWithNoRequestTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package datetime_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// advancingClock moves forward on every reading, standing in for sleep(2) and usleep(20000)
// between the two calls without slowing the test down.
type advancingClock struct{ now float64 }

func (c *advancingClock) Unix() int64    { c.now += 2; return int64(c.now) }
func (c *advancingClock) Micro() float64 { c.now += 2; return c.now }

// noRequestTime is TimeWithNoRequestTest's $this->time.
var noRequestTime *datetime.Time

// TimeWithNoRequestTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // We need to explicitly unset the $_SERVER variables, so that Time is
//	  // forced to look for current time.
//	  unset($_SERVER['REQUEST_TIME']);
//	  unset($_SERVER['REQUEST_TIME_FLOAT']);
//
//	  $this->time = new Time();
//	}
func TimeWithNoRequestTest_setUp(t *testing.T) {
	// adapt: no RequestStack and no $_SERVER; a clock that advances replaces sleeping.
	noRequestTime = &datetime.Time{Clock: &advancingClock{now: 1700000000}}
}

// TimeWithNoRequestTest_testGetRequestTimeImmutable ports:
//
//	public function testGetRequestTimeImmutable(): void {
//	  $requestTime = $this->time->getRequestTime();
//	  sleep(2);
//	  $this->assertSame($requestTime, $this->time->getRequestTime());
//	}
func TimeWithNoRequestTest_testGetRequestTimeImmutable(t *testing.T) {
	requestTime := noRequestTime.RequestTime()
	assert.Same(t, requestTime, noRequestTime.RequestTime())
}

// TimeWithNoRequestTest_testGetRequestMicroTimeImmutable ports:
//
//	public function testGetRequestMicroTimeImmutable(): void {
//	  $requestTime = $this->time->getRequestMicroTime();
//	  usleep(20000);
//	  $this->assertSame($requestTime, $this->time->getRequestMicroTime());
//	}
func TimeWithNoRequestTest_testGetRequestMicroTimeImmutable(t *testing.T) {
	requestTime := noRequestTime.RequestMicroTime()
	assert.Same(t, requestTime, noRequestTime.RequestMicroTime())
}
