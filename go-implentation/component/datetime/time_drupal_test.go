// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Datetime/TimeTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package datetime_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// fixedClock is the test file's override of time() and microtime() in the
// Drupal\Component\Datetime namespace.
type fixedClock struct{}

func (fixedClock) Unix() int64    { return 12345678 }
func (fixedClock) Micro() float64 { return 1234567.89 }

// TimeTest's fields, set by setUp().
var (
	timeUnderTest  *datetime.Time
	currentRequest *datetime.RequestTimes // what the stubbed RequestStack returns
)

// TimeTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->requestStack = $this->createStub(RequestStack::class);
//	  $this->time = new Time($this->requestStack);
//	}
func TimeTest_setUp(t *testing.T) {
	// adapt: the stubbed RequestStack is the Request func; the overridden time()/microtime()
	// are the Clock.
	currentRequest = nil
	timeUnderTest = &datetime.Time{
		Request: func() *datetime.RequestTimes { return currentRequest },
		Clock:   fixedClock{},
	}
}

// TimeTest_testGetRequestTime ports:
//
//	public function testGetRequestTime(): void {
//	  $expected = 12345678;
//
//	  $request = Request::createFromGlobals();
//	  $request->server->set('REQUEST_TIME', $expected);
//
//	  // Mocks a the request stack getting the current request.
//	  $this->requestStack
//	    ->method('getCurrentRequest')
//	    ->willReturn($request);
//
//	  $this->assertEquals($expected, $this->time->getRequestTime());
//	}
func TimeTest_testGetRequestTime(t *testing.T) {
	expected := int64(12345678)
	currentRequest = &datetime.RequestTimes{Time: expected}
	assert.Equal(t, expected, timeUnderTest.RequestTime())
}

// TimeTest_testGetRequestMicroTime ports:
//
//	public function testGetRequestMicroTime(): void {
//	  $expected = 1234567.89;
//
//	  $request = Request::createFromGlobals();
//	  $request->server->set('REQUEST_TIME_FLOAT', $expected);
//
//	  // Mocks a the request stack getting the current request.
//	  $this->requestStack
//	    ->method('getCurrentRequest')
//	    ->willReturn($request);
//
//	  $this->assertEquals($expected, $this->time->getRequestMicroTime());
//	}
func TimeTest_testGetRequestMicroTime(t *testing.T) {
	expected := 1234567.89
	currentRequest = &datetime.RequestTimes{MicroTime: expected}
	assert.Equal(t, expected, timeUnderTest.RequestMicroTime())
}

// TimeTest_testGetRequestTimeNoRequest ports:
//
//	public function testGetRequestTimeNoRequest(): void {
//	  // With no request, and no global variable, we expect to get the int part
//	  // of the microtime.
//	  $expected = 1234567;
//	  unset($_SERVER['REQUEST_TIME']);
//	  $this->assertEquals($expected, $this->time->getRequestTime());
//	  $_SERVER['REQUEST_TIME'] = 23456789;
//	  $this->assertEquals(23456789, $this->time->getRequestTime());
//	}
func TimeTest_testGetRequestTimeNoRequest(t *testing.T) {
	// With no request, and no global variable, we expect to get the int part
	// of the microtime.
	expected := int64(1234567)
	assert.Equal(t, expected, timeUnderTest.RequestTime())
	// adapt: the second half sets $_SERVER['REQUEST_TIME']; Gopal has no superglobals.
}

// TimeTest_testGetRequestMicroTimeNoRequest ports:
//
//	public function testGetRequestMicroTimeNoRequest(): void {
//	  $expected = 1234567.89;
//	  unset($_SERVER['REQUEST_TIME_FLOAT']);
//	  $this->assertEquals($expected, $this->time->getRequestMicroTime());
//	  $_SERVER['REQUEST_TIME_FLOAT'] = 2345678.90;
//	  $this->assertEquals(2345678.90, $this->time->getRequestMicroTime());
//	}
func TimeTest_testGetRequestMicroTimeNoRequest(t *testing.T) {
	expected := 1234567.89
	assert.Equal(t, expected, timeUnderTest.RequestMicroTime())
	// adapt: the second half sets $_SERVER['REQUEST_TIME_FLOAT']; Gopal has no superglobals.
}

// TimeTest_testGetCurrentTime ports:
//
//	public function testGetCurrentTime(): void {
//	  $expected = 12345678;
//	  $this->assertEquals($expected, $this->time->getCurrentTime());
//	}
func TimeTest_testGetCurrentTime(t *testing.T) {
	expected := int64(12345678)
	assert.Equal(t, expected, timeUnderTest.CurrentTime())
}

// TimeTest_testGetCurrentMicroTime ports:
//
//	public function testGetCurrentMicroTime(): void {
//	  $expected = 1234567.89;
//	  $this->assertEquals($expected, $this->time->getCurrentMicroTime());
//	}
func TimeTest_testGetCurrentMicroTime(t *testing.T) {
	expected := 1234567.89
	assert.Equal(t, expected, timeUnderTest.CurrentMicroTime())
}
