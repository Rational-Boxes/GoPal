// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/PageCache/NoSessionOpenTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package pagecache_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/pagecache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

var (
	noSessionConfiguration *sessionConfigurationStub
	noSessionPolicy        *pagecache.NoSessionOpen
)

// sessionConfigurationStub is a mocked SessionConfigurationInterface: hasSession() answers
// from sessions (willReturnMap) and counts its calls.
type sessionConfigurationStub struct {
	sessions map[*http.Request]bool
	calls    int
}

func (s *sessionConfigurationStub) HasSession(r *http.Request) bool {
	s.calls++
	return s.sessions[r]
}

// NoSessionOpenTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->sessionConfiguration = $this->createMock('Drupal\Core\Session\SessionConfigurationInterface');
//	  $this->policy = new NoSessionOpen($this->sessionConfiguration);
//	}
func NoSessionOpenTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	noSessionConfiguration = &sessionConfigurationStub{}
	noSessionPolicy = &pagecache.NoSessionOpen{SessionConfiguration: noSessionConfiguration}
}

// NoSessionOpenTest_testNoAllowUnlessSessionCookiePresent ports:
//
//	public function testNoAllowUnlessSessionCookiePresent(): void {
//	  $request_without_session = new Request();
//	  $request_with_session = Request::create('/', 'GET', [], ['some-session-name' => 'some-session-id']);
//
//	  $this->sessionConfiguration->expects($this->exactly(2))
//	    ->method('hasSession')
//	    ->willReturnMap([
//	      [$request_without_session, FALSE],
//	      [$request_with_session, TRUE],
//	    ]);
//
//	  $result = $this->policy->check($request_without_session);
//	  $this->assertSame(RequestPolicyInterface::ALLOW, $result);
//
//	  $result = $this->policy->check($request_with_session);
//	  $this->assertNull($result);
//	}
func NoSessionOpenTest_testNoAllowUnlessSessionCookiePresent(t *testing.T) {
	// adapt: Gopal's session configuration reads the net/http request, so each
	// routing.Request carries one (the second with the session cookie).
	requestWithoutSession := routing.NewRequest()
	requestWithoutSession.HTTP = httptest.NewRequest(http.MethodGet, "/", nil)
	requestWithSession, err := routing.CreateRequest("/", "GET", nil)
	if err != nil {
		t.Fatal(err)
	}
	requestWithSession.HTTP = httptest.NewRequest(http.MethodGet, "/", nil)
	requestWithSession.HTTP.AddCookie(&http.Cookie{Name: "some-session-name", Value: "some-session-id"})

	noSessionConfiguration.sessions = map[*http.Request]bool{
		requestWithoutSession.HTTP: false,
		requestWithSession.HTTP:    true,
	}

	result, err := noSessionPolicy.Check(requestWithoutSession)
	assert.NoError(t, err)
	assert.Same(t, pagecache.Allow, result)

	result, err = noSessionPolicy.Check(requestWithSession)
	assert.NoError(t, err)
	assert.Same(t, "", result)
	assert.Same(t, 2, noSessionConfiguration.calls)
}
