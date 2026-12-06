// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/Context/SessionCacheContextTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cachecontext_test

import (
	"testing"

	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache/cachecontext"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// mockSession is the mocked SessionInterface: ID() returns ids in turn and counts calls.
type mockSession struct {
	ids   []string
	calls int
}

func (s *mockSession) ID() string {
	id := s.ids[min(s.calls, len(s.ids)-1)]
	s.calls++
	return id
}

// SessionCacheContextTest's fields, set by setUp().
var sessionTest struct {
	request *sdk.Request
	session *mockSession
}

// SessionCacheContextTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->request = new Request();
//
//	  $this->requestStack = new RequestStack();
//	  $this->requestStack->push($this->request);
//
//	  $this->session = $this->getMockBuilder('\Symfony\Component\HttpFoundation\Session\SessionInterface')
//	    ->getMock();
//	}
func SessionCacheContextTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	sessionTest.request = &sdk.Request{HTTP: newRequest(t, "GET", "/")}
	sessionTest.session = &mockSession{}
}

// SessionCacheContextTest_testSameContextForSameSession ports:
//
//	public function testSameContextForSameSession(): void {
//	  $this->request->setSession($this->session);
//	  $cache_context = new SessionCacheContext($this->requestStack);
//
//	  // cspell:disable-next-line
//	  $session_id = 'aSebeZ52bbM6SvADurQP89SFnEpxY6j8';
//	  $this->session->expects($this->exactly(2))
//	    ->method('getId')
//	    ->willReturn($session_id);
//
//	  $context1 = $cache_context->getContext();
//	  $context2 = $cache_context->getContext();
//	  $this->assertSame($context1, $context2);
//	  $this->assertStringNotContainsString($session_id, $context1, 'Session ID not contained in cache context');
//	}
func SessionCacheContextTest_testSameContextForSameSession(t *testing.T) {
	sessionTest.request.Session = sessionTest.session
	cacheContext := cachecontext.Session{}
	ctx := withRequest(sessionTest.request)

	sessionID := "aSebeZ52bbM6SvADurQP89SFnEpxY6j8"
	sessionTest.session.ids = []string{sessionID}

	context1, err := cacheContext.Context(ctx)
	assert.NoError(t, err)
	context2, err := cacheContext.Context(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 2, sessionTest.session.calls, "getId() exactly twice")
	assert.Equal(t, context1, context2)
	assert.False(t, strings.Contains(context1, sessionID), "Session ID not contained in cache context")
}

// SessionCacheContextTest_testDifferentContextForDifferentSession ports:
//
//	public function testDifferentContextForDifferentSession(): void {
//	  $this->request->setSession($this->session);
//	  $cache_context = new SessionCacheContext($this->requestStack);
//
//	  // cspell:disable-next-line
//	  $session1_id = 'pjH_8aSoofyCDQiuVYXJcbfyr-CPtkUY';
//	  // cspell:disable-next-line
//	  $session2_id = 'aSebeZ52bbM6SvADurQP89SFnEpxY6j8';
//	  $this->session->expects($this->exactly(2))
//	    ->method('getId')
//	    ->willReturnOnConsecutiveCalls($session1_id, $session2_id);
//
//	  $context1 = $cache_context->getContext();
//	  $context2 = $cache_context->getContext();
//	  $this->assertNotEquals($context1, $context2);
//
//	  $this->assertStringNotContainsString($session1_id, $context1, 'Session ID not contained in cache context');
//	  $this->assertStringNotContainsString($session2_id, $context2, 'Session ID not contained in cache context');
//	}
func SessionCacheContextTest_testDifferentContextForDifferentSession(t *testing.T) {
	sessionTest.request.Session = sessionTest.session
	cacheContext := cachecontext.Session{}
	ctx := withRequest(sessionTest.request)

	session1ID := "pjH_8aSoofyCDQiuVYXJcbfyr-CPtkUY"
	session2ID := "aSebeZ52bbM6SvADurQP89SFnEpxY6j8"
	sessionTest.session.ids = []string{session1ID, session2ID}

	context1, err := cacheContext.Context(ctx)
	assert.NoError(t, err)
	context2, err := cacheContext.Context(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 2, sessionTest.session.calls, "getId() exactly twice")
	assert.NotEqual(t, context1, context2)
	assert.False(t, strings.Contains(context1, session1ID), "Session ID not contained in cache context")
	assert.False(t, strings.Contains(context2, session2ID), "Session ID not contained in cache context")
}
