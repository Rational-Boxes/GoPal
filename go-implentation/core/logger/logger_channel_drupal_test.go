// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Logger/LoggerChannelTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package logger_test

import (
	"context"
	"math/rand"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// fakeAccount is a mocked AccountInterface.
type fakeAccount struct{ id int64 }

func (a fakeAccount) ID() int64                 { return a.id }
func (a fakeAccount) Roles() []string           { return nil }
func (a fakeAccount) IsAuthenticated() bool     { return a.id > 0 }
func (a fakeAccount) HasPermission(string) bool { return false }
func (a fakeAccount) DisplayName() string       { return "" }

// recordingLogger is a mocked LoggerInterface: it counts log() calls and checks them.
type recordingLogger struct {
	calls int
	check func(level logger.Level, message string, logContext *phparray.Array)
}

func (l *recordingLogger) Log(_ context.Context, level logger.Level, message string, logContext *phparray.Array) {
	l.calls++
	if l.check != nil {
		l.check(level, message, logContext)
	}
}

// expectCalls is expects($this->exactly(n)), checked when the test ends.
func expectCalls(t *testing.T, l *recordingLogger, n int) {
	t.Cleanup(func() {
		if l.calls != n {
			t.Errorf("log() called %d times, want %d", l.calls, n)
		}
	})
}

// naughtyRecursiveLogger is NaughtyRecursiveLogger: it logs to the channel again.
type naughtyRecursiveLogger struct{ channel *logger.Channel }

func (l naughtyRecursiveLogger) Log(ctx context.Context, _ logger.Level, message string, logContext *phparray.Array) {
	l.channel.Log(ctx, logger.Level(rand.Intn(8)), message, logContext)
}

// LoggerChannelTest_testLog ports:
//
//	#[DataProvider('providerTestLog')]
//	public function testLog(callable $expected, bool $request = FALSE, bool $account = FALSE): void {
//	  $channel = new LoggerChannel('test');
//	  $message = $this->randomMachineName();
//	  $logger = $this->createMock('Psr\Log\LoggerInterface');
//	  $logger->expects($this->once())
//	    ->method('log')
//	    ->with($this->anything(), $message, $this->callback($expected));
//	  $channel->addLogger($logger);
//	  if ($request) {
//	    $request_mock = $this->getMockBuilder(Request::class)
//	      ->onlyMethods(['getClientIp'])
//	      ->getMock();
//	    $request_mock->expects($this->any())
//	      ->method('getClientIp')
//	      ->willReturn('127.0.0.1');
//	    $request_mock->headers = $this->createMock(HeaderBag::class);
//
//	    $requestStack = new RequestStack();
//	    $requestStack->push($request_mock);
//	    $channel->setRequestStack($requestStack);
//	  }
//	  if ($account) {
//	    $account_mock = $this->createMock(AccountInterface::class);
//	    $account_mock->expects($this->any())
//	      ->method('id')
//	      ->willReturn(1);
//
//	    $channel->setCurrentUser($account_mock);
//	  }
//	  $channel->log(rand(0, 7), $message);
//	}
func LoggerChannelTest_testLog(t *testing.T, a testkit.Args) {
	request, account := a.Bool(1), a.Bool(2)
	// adapt: the provider's closures are PHP source; each data set's closure is written out
	// here, chosen by its request and account flags. empty($context['uid']) is uid == 0.
	var expected func(c *phparray.Array) bool
	switch {
	case !request && !account:
		expected = func(c *phparray.Array) bool {
			return c.Value("channel") == "test" && phparray.ToInt(c.Value("uid")) == 0 && c.Value("ip") == ""
		}
	case !request && account:
		expected = func(c *phparray.Array) bool { return c.Value("uid") == int64(0) && c.Value("ip") == "" }
	case request && !account:
		expected = func(c *phparray.Array) bool {
			return c.Value("ip") == "127.0.0.1" && phparray.ToInt(c.Value("uid")) == 0
		}
	default:
		expected = func(c *phparray.Array) bool { return c.Value("ip") == "127.0.0.1" && c.Value("uid") == int64(1) }
	}
	channel := logger.NewChannel("test")
	message := testkit.RandomMachineName(t, 8)
	l := &recordingLogger{check: func(_ logger.Level, m string, c *phparray.Array) {
		assert.Same(t, message, m)
		assert.True(t, expected(c))
	}}
	expectCalls(t, l, 1)
	channel.AddLogger(l, 0)
	ctx := context.Background()
	if request {
		// adapt: the request stack is the request scope in ctx; getClientIp() is the
		// request's remote address.
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "127.0.0.1:1234"
		ctx = sdk.NewContext(ctx, &sdk.Request{HTTP: r})
	}
	if account {
		channel.SetCurrentUser(fakeAccount{id: 1})
	}
	channel.Log(ctx, logger.Level(rand.Intn(8)), message, nil)
}

// LoggerChannelTest_testLogRecursionProtection ports:
//
//	public function testLogRecursionProtection(): void {
//	  $channel = new LoggerChannel('test');
//	  $logger = $this->createMock('Psr\Log\LoggerInterface');
//	  $logger->expects($this->exactly(LoggerChannel::MAX_CALL_DEPTH))
//	    ->method('log');
//	  $channel->addLogger($logger);
//	  $channel->addLogger(new NaughtyRecursiveLogger($channel));
//	  $channel->log(rand(0, 7), $this->randomMachineName());
//	}
func LoggerChannelTest_testLogRecursionProtection(t *testing.T) {
	channel := logger.NewChannel("test")
	l := &recordingLogger{}
	expectCalls(t, l, logger.MaxCallDepth)
	channel.AddLogger(l, 0)
	channel.AddLogger(naughtyRecursiveLogger{channel}, 0)
	channel.Log(context.Background(), logger.Level(rand.Intn(8)), testkit.RandomMachineName(t, 8), nil)
}

// LoggerChannelTest_testSortLoggers ports:
//
//	public function testSortLoggers(): void {
//	  $channel = new LoggerChannel($this->randomMachineName());
//	  $index_order = '';
//	  for ($i = 0; $i < 4; $i++) {
//	    $logger = $this->createMock('Psr\Log\LoggerInterface');
//	    $logger->expects($this->once())
//	      ->method('log')
//	      ->willReturnCallback(function () use ($i, &$index_order): void {
//	        // Append the $i to the index order, so that we know the order that
//	        // loggers got called with.
//	        $index_order .= $i;
//	      });
//	    $channel->addLogger($logger, $i);
//	  }
//
//	  $channel->log(rand(0, 7), $this->randomMachineName());
//	  // Ensure that the logger added in the end fired first.
//	  $this->assertEquals('3210', $index_order);
//	}
func LoggerChannelTest_testSortLoggers(t *testing.T) {
	channel := logger.NewChannel(testkit.RandomMachineName(t, 8))
	indexOrder := ""
	for i := 0; i < 4; i++ {
		l := &recordingLogger{check: func(logger.Level, string, *phparray.Array) {
			indexOrder += strconv.Itoa(i)
		}}
		expectCalls(t, l, 1)
		channel.AddLogger(l, i)
	}
	channel.Log(context.Background(), logger.Level(rand.Intn(8)), testkit.RandomMachineName(t, 8), nil)
	// Ensure that the logger added in the end fired first.
	assert.Equal(t, "3210", indexOrder)
}

// LoggerChannelTest_testNullIp ports:
//
//	public function testNullIp(): void {
//	  // Create a logger that will fail if $context['ip'] is not an empty string.
//	  $logger = $this->createMock(LoggerInterface::class);
//	  $expected = function ($context) {
//	    return $context['channel'] == 'test' && $context['ip'] === '';
//	  };
//	  $logger->expects($this->once())
//	    ->method('log')
//	    ->with($this->anything(), 'Test message', $this->callback($expected));
//
//	  // Set up a request stack that has a request that will return NULL when
//	  // ::getClientIp() is called.
//	  $requestStack = new RequestStack();
//	  $request_mock = $this->getMockBuilder(Request::class)
//	    ->onlyMethods(['getClientIp'])
//	    ->getMock();
//	  $request_mock->expects($this->any())
//	    ->method('getClientIp')
//	    ->willReturn(NULL);
//	  $requestStack->push($request_mock);
//
//	  // Set up the logger channel for testing.
//	  $channel = new LoggerChannel('test');
//	  $channel->addLogger($logger);
//	  $channel->setRequestStack($requestStack);
//
//	  // Perform the test.
//	  $channel->log(rand(0, 7), 'Test message');
//	}
func LoggerChannelTest_testNullIp(t *testing.T) {
	// Create a logger that will fail if $context['ip'] is not an empty string.
	l := &recordingLogger{check: func(_ logger.Level, m string, c *phparray.Array) {
		assert.Same(t, "Test message", m)
		assert.True(t, c.Value("channel") == "test" && c.Value("ip") == "")
	}}
	expectCalls(t, l, 1)
	// adapt: a request whose getClientIp() is NULL is one without a remote address.
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = ""
	ctx := sdk.NewContext(context.Background(), &sdk.Request{HTTP: r})
	channel := logger.NewChannel("test")
	channel.AddLogger(l, 0)
	channel.Log(ctx, logger.Level(rand.Intn(8)), "Test message", nil)
}
