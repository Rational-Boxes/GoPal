// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/PageCache/CommandLineOrUnsafeMethodTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package pagecache_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/pagecache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

var (
	commandLinePolicy *pagecache.CommandLineOrUnsafeMethod
	// isCliCalls counts the calls of the mocked isCli(); isCli is what it returns.
	isCliCalls int
	isCli      bool
)

// CommandLineOrUnsafeMethodTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // Note that it is necessary to partially mock the class under test in
//	  // order to disable the isCli-check.
//	  $this->policy = $this->getMockBuilder('Drupal\Core\PageCache\RequestPolicy\CommandLineOrUnsafeMethod')
//	    ->onlyMethods(['isCli'])
//	    ->getMock();
//	}
func CommandLineOrUnsafeMethodTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: the partial mock of isCli() is the IsCLI function.
	isCliCalls, isCli = 0, false
	commandLinePolicy = &pagecache.CommandLineOrUnsafeMethod{IsCLI: func() bool {
		isCliCalls++
		return isCli
	}}
}

// CommandLineOrUnsafeMethodTest_testHttpMethod ports:
//
//	#[DataProvider('providerTestHttpMethod')]
//	public function testHttpMethod($expected_result, $method): void {
//	  $this->policy->expects($this->once())
//	    ->method('isCli')
//	    ->willReturn(FALSE);
//
//	  $request = Request::create('/', $method);
//	  $actual_result = $this->policy->check($request);
//	  $this->assertSame($expected_result, $actual_result);
//	}
func CommandLineOrUnsafeMethodTest_testHttpMethod(t *testing.T, a testkit.Args) {
	isCli = false

	request, err := routing.CreateRequest("/", a[1].(string), nil)
	if err != nil {
		t.Fatal(err)
	}
	actualResult, err := commandLinePolicy.Check(request)
	assert.NoError(t, err)
	assert.Same(t, phpResult(a[0]), actualResult)
	assert.Same(t, 1, isCliCalls)
}

// CommandLineOrUnsafeMethodTest_testIsCli ports:
//
//	public function testIsCli(): void {
//	  $this->policy->expects($this->once())
//	    ->method('isCli')
//	    ->willReturn(TRUE);
//
//	  $request = Request::create('/', 'GET');
//	  $actual_result = $this->policy->check($request);
//	  $this->assertSame(RequestPolicyInterface::DENY, $actual_result);
//	}
func CommandLineOrUnsafeMethodTest_testIsCli(t *testing.T) {
	isCli = true

	request, err := routing.CreateRequest("/", "GET", nil)
	if err != nil {
		t.Fatal(err)
	}
	actualResult, err := commandLinePolicy.Check(request)
	assert.NoError(t, err)
	assert.Same(t, pagecache.Deny, actualResult)
	assert.Same(t, 1, isCliCalls)
}
