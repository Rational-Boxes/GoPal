// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Flood/MemoryBackendTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package flood_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/flood"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// floodBackend is MemoryBackendTest's $this->flood.
var floodBackend *flood.MemoryBackend

// fakeMicroClock stands in for microtime(): every reading moves forward a microsecond, as
// real time does between the PHP test's calls (and its usleep()).
type fakeMicroClock struct{ now float64 }

func (c *fakeMicroClock) Unix() int64    { c.now += 1e-6; return int64(c.now) }
func (c *fakeMicroClock) Micro() float64 { c.now += 1e-6; return c.now }

// MemoryBackendTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $request = new RequestStack();
//	  $request_mock = $this->getMockBuilder(Request::class)
//	    ->onlyMethods(['getClientIp'])
//	    ->getMock();
//	  $request_mock->method('getClientIp')->willReturn('127.0.0.1');
//	  $request->push($request_mock);
//	  $this->flood = new MemoryBackend($request);
//	}
func MemoryBackendTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: the mocked Request's getClientIp() is the ClientIP func; microtime() is a fake
	// clock.
	floodBackend = flood.NewMemoryBackend(func(context.Context) string { return "127.0.0.1" }, &fakeMicroClock{now: 1700000000})
}

// MemoryBackendTest_testAllowedProceeding ports:
//
//	public function testAllowedProceeding(): void {
//	  $threshold = 2;
//	  $window_expired = -1;
//
//	  $this->flood->register('test_event', $window_expired);
//	  $this->assertTrue($this->flood->isAllowed('test_event', $threshold));
//	}
func MemoryBackendTest_testAllowedProceeding(t *testing.T) {
	ctx := context.Background()
	threshold := 2
	windowExpired := -1
	assert.NoError(t, floodBackend.Register(ctx, "test_event", windowExpired, ""))
	allowed, err := floodBackend.IsAllowed(ctx, "test_event", threshold, flood.DefaultWindow, "")
	assert.NoError(t, err)
	assert.True(t, allowed)
}

// MemoryBackendTest_testNotAllowedProceeding ports:
//
//	public function testNotAllowedProceeding(): void {
//	  $threshold = 1;
//	  $window_expired = -1;
//
//	  // Register the event twice, so it is not allowed to proceed.
//	  $this->flood->register('test_event', $window_expired);
//	  $this->flood->register('test_event', $window_expired, 1);
//
//	  $this->assertFalse($this->flood->isAllowed('test_event', $threshold));
//	}
func MemoryBackendTest_testNotAllowedProceeding(t *testing.T) {
	// adapt: PHP's third register() argument, 1, is an identifier; Go identifiers are strings.
	ctx := context.Background()
	threshold := 1
	windowExpired := -1
	// Register the event twice, so it is not allowed to proceed.
	assert.NoError(t, floodBackend.Register(ctx, "test_event", windowExpired, ""))
	assert.NoError(t, floodBackend.Register(ctx, "test_event", windowExpired, "1"))
	allowed, err := floodBackend.IsAllowed(ctx, "test_event", threshold, flood.DefaultWindow, "")
	assert.NoError(t, err)
	assert.False(t, allowed)
}

// MemoryBackendTest_testExpiring ports:
//
//	public function testExpiring(): void {
//	  $threshold = 1;
//	  $window_expired = -1;
//
//	  $this->flood->register('test_event', $window_expired);
//	  usleep(2);
//	  $this->flood->register('test_event', $window_expired);
//
//	  $this->assertFalse($this->flood->isAllowed('test_event', $threshold));
//
//	  // "Run cron", which clears the flood data and verify event is now allowed.
//	  $this->flood->garbageCollection();
//	  $this->assertTrue($this->flood->isAllowed('test_event', $threshold));
//	}
func MemoryBackendTest_testExpiring(t *testing.T) {
	ctx := context.Background()
	threshold := 1
	windowExpired := -1
	assert.NoError(t, floodBackend.Register(ctx, "test_event", windowExpired, ""))
	assert.NoError(t, floodBackend.Register(ctx, "test_event", windowExpired, ""))
	allowed, err := floodBackend.IsAllowed(ctx, "test_event", threshold, flood.DefaultWindow, "")
	assert.NoError(t, err)
	assert.False(t, allowed)

	// "Run cron", which clears the flood data and verify event is now allowed.
	assert.NoError(t, floodBackend.GarbageCollection(ctx))
	allowed, err = floodBackend.IsAllowed(ctx, "test_event", threshold, flood.DefaultWindow, "")
	assert.NoError(t, err)
	assert.True(t, allowed)
}

// MemoryBackendTest_testNotExpiring ports:
//
//	public function testNotExpiring(): void {
//	  $threshold = 2;
//
//	  $this->flood->register('test_event', 1);
//	  usleep(3);
//	  $this->flood->register('test_event', 1);
//
//	  $this->assertFalse($this->flood->isAllowed('test_event', $threshold));
//
//	  // "Run cron", which clears the flood data and verify event is not allowed.
//	  $this->flood->garbageCollection();
//	  $this->assertFalse($this->flood->isAllowed('test_event', $threshold));
//	}
func MemoryBackendTest_testNotExpiring(t *testing.T) {
	ctx := context.Background()
	threshold := 2
	assert.NoError(t, floodBackend.Register(ctx, "test_event", 1, ""))
	assert.NoError(t, floodBackend.Register(ctx, "test_event", 1, ""))
	allowed, err := floodBackend.IsAllowed(ctx, "test_event", threshold, flood.DefaultWindow, "")
	assert.NoError(t, err)
	assert.False(t, allowed)

	// "Run cron", which clears the flood data and verify event is not allowed.
	assert.NoError(t, floodBackend.GarbageCollection(ctx))
	allowed, err = floodBackend.IsAllowed(ctx, "test_event", threshold, flood.DefaultWindow, "")
	assert.NoError(t, err)
	assert.False(t, allowed)
}

// MemoryBackendTest_testMemoryBackendThreshold ports:
//
//	public function testMemoryBackendThreshold(): void {
//	  $this->flood->register('new event');
//	  $this->assertTrue($this->flood->isAllowed('new event', '2'));
//	  $this->flood->register('new event');
//	  $this->assertFalse($this->flood->isAllowed('new event', '2'));
//	}
func MemoryBackendTest_testMemoryBackendThreshold(t *testing.T) {
	// adapt: PHP passes the threshold as the string '2'.
	ctx := context.Background()
	assert.NoError(t, floodBackend.Register(ctx, "new event", flood.DefaultWindow, ""))
	allowed, err := floodBackend.IsAllowed(ctx, "new event", 2, flood.DefaultWindow, "")
	assert.NoError(t, err)
	assert.True(t, allowed)
	assert.NoError(t, floodBackend.Register(ctx, "new event", flood.DefaultWindow, ""))
	allowed, err = floodBackend.IsAllowed(ctx, "new event", 2, flood.DefaultWindow, "")
	assert.NoError(t, err)
	assert.False(t, allowed)
}
