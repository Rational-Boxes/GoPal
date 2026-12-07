// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Session/WriteSafeSessionHandlerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package session_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// wsMockHandler is the mocked \SessionHandlerInterface: one expectation (method, exact
// arguments, consecutive return values, call count) checked in t.Cleanup; other calls
// return zero values, as an unconfigured PHPUnit mock does.
type wsMockHandler struct {
	t        *testing.T
	method   string
	args     []any
	returns  []any
	expected int
	calls    int
}

// expects is $this->wrappedSessionHandler->expects($this->exactly(n))->method(m)->with(args)
// ->willReturnOnConsecutiveCalls(returns...) (one return value repeats, as willReturn()).
func (m *wsMockHandler) expects(n int, method string, args []any, returns ...any) {
	m.method, m.args, m.returns, m.expected, m.calls = method, args, returns, n, 0
	m.t.Cleanup(func() {
		if m.calls != m.expected {
			m.t.Errorf("%s() was called %d times, expected %d", m.method, m.calls, m.expected)
		}
	})
}

func (m *wsMockHandler) call(method string, args ...any) any {
	if method != m.method || m.method == "" {
		return nil
	}
	if !reflect.DeepEqual(args, m.args) && !(len(args) == 0 && len(m.args) == 0) {
		m.t.Errorf("%s() called with %#v, expected %#v", method, args, m.args)
	}
	m.calls++
	if m.calls > m.expected {
		m.t.Errorf("%s() was called more than %d times", method, m.expected)
	}
	i := m.calls - 1
	if i >= len(m.returns) {
		i = len(m.returns) - 1
	}
	if i < 0 {
		return nil
	}
	return m.returns[i]
}

func (m *wsMockHandler) Open(_ context.Context, savePath, sessionName string) (bool, error) {
	v, _ := m.call("open", savePath, sessionName).(bool)
	return v, nil
}

func (m *wsMockHandler) Close(context.Context) (bool, error) {
	v, _ := m.call("close").(bool)
	return v, nil
}

func (m *wsMockHandler) Read(_ context.Context, sessionID string) (string, error) {
	v, _ := m.call("read", sessionID).(string)
	return v, nil
}

func (m *wsMockHandler) Write(_ context.Context, sessionID, data string) (bool, error) {
	v, _ := m.call("write", sessionID, data).(bool)
	return v, nil
}

func (m *wsMockHandler) Destroy(_ context.Context, sessionID string) (bool, error) {
	v, _ := m.call("destroy", sessionID).(bool)
	return v, nil
}

func (m *wsMockHandler) Gc(_ context.Context, maxLifetime int64) (int64, error) {
	v, _ := m.call("gc", maxLifetime).(int64)
	return v, nil
}

var (
	wrappedSessionHandler *wsMockHandler
	writeSafeHandler      *session.WriteSafeSessionHandler
)

// WriteSafeSessionHandlerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->wrappedSessionHandler = $this->createMock('SessionHandlerInterface');
//	  $this->sessionHandler = new WriteSafeSessionHandler($this->wrappedSessionHandler);
//	}
func WriteSafeSessionHandlerTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)

	wrappedSessionHandler = &wsMockHandler{t: t}
	writeSafeHandler = session.NewWriteSafeSessionHandler(wrappedSessionHandler, true)
}

// WriteSafeSessionHandlerTest_testConstructWriteSafeSessionHandlerDefaultArgs ports:
//
//	public function testConstructWriteSafeSessionHandlerDefaultArgs(): void {
//	  $session_id = 'some-id';
//	  $session_data = 'serialized-session-data';
//
//	  $this->assertTrue($this->sessionHandler->isSessionWritable());
//
//	  // Writing should be enabled, return value passed to the caller by default.
//	  $this->wrappedSessionHandler->expects($this->exactly(2))
//	    ->method('write')
//	    ->with($session_id, $session_data)
//	    ->willReturnOnConsecutiveCalls(TRUE, FALSE);
//
//	  $result = $this->sessionHandler->write($session_id, $session_data);
//	  $this->assertTrue($result);
//
//	  $result = $this->sessionHandler->write($session_id, $session_data);
//	  $this->assertFalse($result);
//	}
func WriteSafeSessionHandlerTest_testConstructWriteSafeSessionHandlerDefaultArgs(t *testing.T) {
	ctx := context.Background()
	sessionID := "some-id"
	sessionData := "serialized-session-data"

	assert.True(t, writeSafeHandler.IsSessionWritable())

	// Writing should be enabled, return value passed to the caller by default.
	wrappedSessionHandler.expects(2, "write", []any{sessionID, sessionData}, true, false)

	result, _ := writeSafeHandler.Write(ctx, sessionID, sessionData)
	assert.True(t, result)

	result, _ = writeSafeHandler.Write(ctx, sessionID, sessionData)
	assert.False(t, result)
}

// WriteSafeSessionHandlerTest_testConstructWriteSafeSessionHandlerDisableWriting ports:
//
//	public function testConstructWriteSafeSessionHandlerDisableWriting(): void {
//	  $session_id = 'some-id';
//	  $session_data = 'serialized-session-data';
//
//	  // Disable writing upon construction.
//	  $this->sessionHandler = new WriteSafeSessionHandler($this->wrappedSessionHandler, FALSE);
//
//	  $this->assertFalse($this->sessionHandler->isSessionWritable());
//
//	  $result = $this->sessionHandler->write($session_id, $session_data);
//	  $this->assertTrue($result);
//	}
func WriteSafeSessionHandlerTest_testConstructWriteSafeSessionHandlerDisableWriting(t *testing.T) {
	ctx := context.Background()
	sessionID := "some-id"
	sessionData := "serialized-session-data"

	// Disable writing upon construction.
	writeSafeHandler = session.NewWriteSafeSessionHandler(wrappedSessionHandler, false)

	assert.False(t, writeSafeHandler.IsSessionWritable())

	result, _ := writeSafeHandler.Write(ctx, sessionID, sessionData)
	assert.True(t, result)
}

// WriteSafeSessionHandlerTest_testSetSessionWritable ports:
//
//	public function testSetSessionWritable(): void {
//	  $session_id = 'some-id';
//	  $session_data = 'serialized-session-data';
//
//	  $this->assertTrue($this->sessionHandler->isSessionWritable());
//
//	  // Disable writing after construction.
//	  $this->sessionHandler->setSessionWritable(FALSE);
//	  $this->assertFalse($this->sessionHandler->isSessionWritable());
//
//	  $this->sessionHandler = new WriteSafeSessionHandler($this->wrappedSessionHandler, FALSE);
//
//	  $this->assertFalse($this->sessionHandler->isSessionWritable());
//
//	  $result = $this->sessionHandler->write($session_id, $session_data);
//	  $this->assertTrue($result);
//
//	  // Enable writing again.
//	  $this->sessionHandler->setSessionWritable(TRUE);
//	  $this->assertTrue($this->sessionHandler->isSessionWritable());
//
//	  // Writing should be enabled, return value passed to the caller by default.
//	  $this->wrappedSessionHandler->expects($this->exactly(2))
//	    ->method('write')
//	    ->with($session_id, $session_data)
//	    ->willReturnOnConsecutiveCalls(TRUE, FALSE);
//
//	  $result = $this->sessionHandler->write($session_id, $session_data);
//	  $this->assertTrue($result);
//
//	  $result = $this->sessionHandler->write($session_id, $session_data);
//	  $this->assertFalse($result);
//	}
func WriteSafeSessionHandlerTest_testSetSessionWritable(t *testing.T) {
	ctx := context.Background()
	sessionID := "some-id"
	sessionData := "serialized-session-data"

	assert.True(t, writeSafeHandler.IsSessionWritable())

	// Disable writing after construction.
	writeSafeHandler.SetSessionWritable(false)
	assert.False(t, writeSafeHandler.IsSessionWritable())

	writeSafeHandler = session.NewWriteSafeSessionHandler(wrappedSessionHandler, false)

	assert.False(t, writeSafeHandler.IsSessionWritable())

	result, _ := writeSafeHandler.Write(ctx, sessionID, sessionData)
	assert.True(t, result)

	// Enable writing again.
	writeSafeHandler.SetSessionWritable(true)
	assert.True(t, writeSafeHandler.IsSessionWritable())

	// Writing should be enabled, return value passed to the caller by default.
	wrappedSessionHandler.expects(2, "write", []any{sessionID, sessionData}, true, false)

	result, _ = writeSafeHandler.Write(ctx, sessionID, sessionData)
	assert.True(t, result)

	result, _ = writeSafeHandler.Write(ctx, sessionID, sessionData)
	assert.False(t, result)
}

// WriteSafeSessionHandlerTest_testOtherMethods ports:
//
//	#[DataProvider('providerTestOtherMethods')]
//	public function testOtherMethods($method, $expected_result, $args): void {
//	  $invocation = $this->wrappedSessionHandler->expects($this->exactly(2))
//	    ->method($method)
//	    ->willReturn($expected_result);
//
//	  // Set the parameter matcher.
//	  call_user_func_array([$invocation, 'with'], $args);
//
//	  // Test with writable session.
//	  $this->assertTrue($this->sessionHandler->isSessionWritable());
//	  $actual_result = call_user_func_array([$this->sessionHandler, $method], $args);
//	  $this->assertSame($expected_result, $actual_result);
//
//	  // Test with non-writable session.
//	  $this->sessionHandler->setSessionWritable(FALSE);
//	  $this->assertFalse($this->sessionHandler->isSessionWritable());
//	  $actual_result = call_user_func_array([$this->sessionHandler, $method], $args);
//	  $this->assertSame($expected_result, $actual_result);
//	}
func WriteSafeSessionHandlerTest_testOtherMethods(t *testing.T, a testkit.Args) {
	ctx := context.Background()
	method, expectedResult := a.Str(0), a.Get(1, nil)
	var args []any
	for _, v := range a.List(2) {
		args = append(args, v)
	}
	wrappedSessionHandler.expects(2, method, args, expectedResult)

	// adapt: call_user_func_array() on the handler is a switch over the method name.
	invoke := func() any {
		switch method {
		case "open":
			v, _ := writeSafeHandler.Open(ctx, args[0].(string), args[1].(string))
			return v
		case "read":
			v, _ := writeSafeHandler.Read(ctx, args[0].(string))
			return v
		case "close":
			v, _ := writeSafeHandler.Close(ctx)
			return v
		case "destroy":
			v, _ := writeSafeHandler.Destroy(ctx, args[0].(string))
			return v
		case "gc":
			v, _ := writeSafeHandler.Gc(ctx, args[0].(int64))
			return v
		}
		t.Fatalf("method %s not handled", method)
		return nil
	}

	// Test with writable session.
	assert.True(t, writeSafeHandler.IsSessionWritable())
	actualResult := invoke()
	assert.Same(t, expectedResult, actualResult)

	// Test with non-writable session.
	writeSafeHandler.SetSessionWritable(false)
	assert.False(t, writeSafeHandler.IsSessionWritable())
	actualResult = invoke()
	assert.Same(t, expectedResult, actualResult)
}
