// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/PageCache/ChainResponsePolicyTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package pagecache_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/httpfoundation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/pagecache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

var (
	chainResponsePolicy   *pagecache.ChainResponsePolicy
	chainResponseRequest  *routing.Request
	chainResponseResponse *httpfoundation.Response
)

// responseRule is a mocked ResponsePolicyInterface: check() returns result and counts its
// calls, failing when it gets another response or request than the test's.
type responseRule struct {
	t      *testing.T
	check  bool
	result string
	calls  int
}

func (r *responseRule) Check(response *httpfoundation.Response, request *routing.Request) (string, error) {
	r.calls++
	if r.check && (response != chainResponseResponse || request != chainResponseRequest) {
		r.t.Errorf("check() called with another response or request")
	}
	return r.result, nil
}

// ChainResponsePolicyTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->policy = new ChainResponsePolicy();
//	  $this->response = new Response();
//	  $this->request = new Request();
//	}
func ChainResponsePolicyTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	chainResponsePolicy = &pagecache.ChainResponsePolicy{}
	chainResponseResponse = httpfoundation.NewResponse("", 200)
	chainResponseRequest = routing.NewRequest()
}

// ChainResponsePolicyTest_testEmptyChain ports:
//
//	public function testEmptyChain(): void {
//	  $result = $this->policy->check($this->response, $this->request);
//	  $this->assertNull($result);
//	}
func ChainResponsePolicyTest_testEmptyChain(t *testing.T) {
	result, err := chainResponsePolicy.Check(chainResponseResponse, chainResponseRequest)
	assert.NoError(t, err)
	assert.Same(t, "", result)
}

// ChainResponsePolicyTest_testNullRuleChain ports:
//
//	public function testNullRuleChain(): void {
//	  $rule = $this->createMock('Drupal\Core\PageCache\ResponsePolicyInterface');
//	  $rule->expects($this->once())
//	    ->method('check')
//	    ->with($this->response, $this->request)
//	    ->willReturn(NULL);
//
//	  $this->policy->addPolicy($rule);
//
//	  $result = $this->policy->check($this->response, $this->request);
//	  $this->assertNull($result);
//	}
func ChainResponsePolicyTest_testNullRuleChain(t *testing.T) {
	rule := &responseRule{t: t, check: true, result: ""}

	chainResponsePolicy.AddPolicy(rule)

	result, err := chainResponsePolicy.Check(chainResponseResponse, chainResponseRequest)
	assert.NoError(t, err)
	assert.Same(t, "", result)
	assert.Same(t, 1, rule.calls)
}

// ChainResponsePolicyTest_testChainExceptionOnInvalidReturnValue ports:
//
//	#[DataProvider('providerChainExceptionOnInvalidReturnValue')]
//	public function testChainExceptionOnInvalidReturnValue($return_value): void {
//	  $rule = $this->createMock('Drupal\Core\PageCache\ResponsePolicyInterface');
//	  $rule->expects($this->once())
//	    ->method('check')
//	    ->with($this->response, $this->request)
//	    ->willReturn($return_value);
//
//	  $this->policy->addPolicy($rule);
//
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->policy->check($this->response, $this->request);
//	}
func ChainResponsePolicyTest_testChainExceptionOnInvalidReturnValue(t *testing.T, a testkit.Args) {
	// adapt: see phpResult (chain_request_policy_drupal_test.go).
	rule := &responseRule{t: t, check: true, result: phpResult(a[0])}

	chainResponsePolicy.AddPolicy(rule)

	_, err := chainResponsePolicy.Check(chainResponseResponse, chainResponseRequest)
	assert.ErrorIs(t, err, pagecache.ErrUnexpectedValue)
	assert.Same(t, 1, rule.calls)
}

// ChainResponsePolicyTest_testStopChainOnFirstDeny ports:
//
//	public function testStopChainOnFirstDeny(): void {
//	  $rule1 = $this->createMock('Drupal\Core\PageCache\ResponsePolicyInterface');
//	  $rule1->expects($this->once())
//	    ->method('check')
//	    ->with($this->response, $this->request);
//	  $this->policy->addPolicy($rule1);
//
//	  $deny_rule = $this->createMock('Drupal\Core\PageCache\ResponsePolicyInterface');
//	  $deny_rule->expects($this->once())
//	    ->method('check')
//	    ->with($this->response, $this->request)
//	    ->willReturn(ResponsePolicyInterface::DENY);
//	  $this->policy->addPolicy($deny_rule);
//
//	  $ignored_rule = $this->createMock('Drupal\Core\PageCache\ResponsePolicyInterface');
//	  $ignored_rule->expects($this->never())
//	    ->method('check');
//	  $this->policy->addPolicy($ignored_rule);
//
//	  $actual_result = $this->policy->check($this->response, $this->request);
//	  $this->assertSame(ResponsePolicyInterface::DENY, $actual_result);
//	}
func ChainResponsePolicyTest_testStopChainOnFirstDeny(t *testing.T) {
	rule1 := &responseRule{t: t, check: true}
	chainResponsePolicy.AddPolicy(rule1)

	denyRule := &responseRule{t: t, check: true, result: pagecache.Deny}
	chainResponsePolicy.AddPolicy(denyRule)

	ignoredRule := &responseRule{t: t}
	chainResponsePolicy.AddPolicy(ignoredRule)

	actualResult, err := chainResponsePolicy.Check(chainResponseResponse, chainResponseRequest)
	assert.NoError(t, err)
	assert.Same(t, pagecache.Deny, actualResult)
	assert.Same(t, 1, rule1.calls)
	assert.Same(t, 1, denyRule.calls)
	assert.Same(t, 0, ignoredRule.calls)
}
