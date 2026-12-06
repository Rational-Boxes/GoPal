// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/Context/SessionCacheContextTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cachecontext_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}
