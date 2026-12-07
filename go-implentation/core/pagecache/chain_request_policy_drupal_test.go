// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/PageCache/ChainRequestPolicyTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package pagecache_test

import (
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/pagecache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

var (
	chainRequestPolicy  *pagecache.ChainRequestPolicy
	chainRequestRequest *routing.Request
)

// requestRule is a mocked RequestPolicyInterface: check() returns result and counts its
// calls, failing when it gets another request than want.
type requestRule struct {
	t      *testing.T
	want   *routing.Request
	result string
	calls  int
}

func (r *requestRule) Check(request *routing.Request) (string, error) {
	r.calls++
	if r.want != nil && request != r.want {
		r.t.Errorf("check() called with another request")
	}
	return r.result, nil
}

// phpResult is a PHP return value as a Go policy result: NULL is "", a string is itself.
//
// adapt: a Go policy can only return a string, so a PHP value of another type (FALSE, 0, 1,
// TRUE, an array, an object) becomes its Go syntax, which is neither ALLOW nor DENY.
func phpResult(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case string:
		return v
	}
	return fmt.Sprintf("%#v", v)
}

// ChainRequestPolicyTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->policy = new ChainRequestPolicy();
//	  $this->request = new Request();
//	}
func ChainRequestPolicyTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	chainRequestPolicy = &pagecache.ChainRequestPolicy{}
	chainRequestRequest = routing.NewRequest()
}

// ChainRequestPolicyTest_testEmptyChain ports:
//
//	public function testEmptyChain(): void {
//	  $result = $this->policy->check($this->request);
//	  $this->assertNull($result);
//	}
func ChainRequestPolicyTest_testEmptyChain(t *testing.T) {
	result, err := chainRequestPolicy.Check(chainRequestRequest)
	assert.NoError(t, err)
	assert.Same(t, "", result)
}

// ChainRequestPolicyTest_testNullRuleChain ports:
//
//	public function testNullRuleChain(): void {
//	  $rule = $this->createMock('Drupal\Core\PageCache\RequestPolicyInterface');
//	  $rule->expects($this->once())
//	    ->method('check')
//	    ->with($this->request)
//	    ->willReturn(NULL);
//
//	  $this->policy->addPolicy($rule);
//
//	  $result = $this->policy->check($this->request);
//	  $this->assertNull($result);
//	}
func ChainRequestPolicyTest_testNullRuleChain(t *testing.T) {
	rule := &requestRule{t: t, want: chainRequestRequest, result: ""}

	chainRequestPolicy.AddPolicy(rule)

	result, err := chainRequestPolicy.Check(chainRequestRequest)
	assert.NoError(t, err)
	assert.Same(t, "", result)
	assert.Same(t, 1, rule.calls)
}

// ChainRequestPolicyTest_testChainExceptionOnInvalidReturnValue ports:
//
//	#[DataProvider('providerChainExceptionOnInvalidReturnValue')]
//	public function testChainExceptionOnInvalidReturnValue($return_value): void {
//	  $rule = $this->createMock('Drupal\Core\PageCache\RequestPolicyInterface');
//	  $rule->expects($this->once())
//	    ->method('check')
//	    ->with($this->request)
//	    ->willReturn($return_value);
//
//	  $this->policy->addPolicy($rule);
//
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->policy->check($this->request);
//	}
func ChainRequestPolicyTest_testChainExceptionOnInvalidReturnValue(t *testing.T, a testkit.Args) {
	rule := &requestRule{t: t, want: chainRequestRequest, result: phpResult(a[0])}

	chainRequestPolicy.AddPolicy(rule)

	_, err := chainRequestPolicy.Check(chainRequestRequest)
	assert.ErrorIs(t, err, pagecache.ErrUnexpectedValue)
	assert.Same(t, 1, rule.calls)
}

// ChainRequestPolicyTest_testAllowIfAnyRuleReturnedAllow ports:
//
//	#[DataProvider('providerAllowIfAnyRuleReturnedAllow')]
//	public function testAllowIfAnyRuleReturnedAllow($return_values): void {
//	  foreach ($return_values as $return_value) {
//	    $rule = $this->createMock('Drupal\Core\PageCache\RequestPolicyInterface');
//	    $rule->expects($this->once())
//	      ->method('check')
//	      ->with($this->request)
//	      ->willReturn($return_value);
//
//	    $this->policy->addPolicy($rule);
//	  }
//
//	  $actual_result = $this->policy->check($this->request);
//	  $this->assertSame(RequestPolicyInterface::ALLOW, $actual_result);
//	}
func ChainRequestPolicyTest_testAllowIfAnyRuleReturnedAllow(t *testing.T, a testkit.Args) {
	var rules []*requestRule
	for _, returnValue := range a[0].(testkit.List) {
		rule := &requestRule{t: t, want: chainRequestRequest, result: phpResult(returnValue)}
		rules = append(rules, rule)
		chainRequestPolicy.AddPolicy(rule)
	}

	actualResult, err := chainRequestPolicy.Check(chainRequestRequest)
	assert.NoError(t, err)
	assert.Same(t, pagecache.Allow, actualResult)
	for _, rule := range rules {
		assert.Same(t, 1, rule.calls)
	}
}

// ChainRequestPolicyTest_testStopChainOnFirstDeny ports:
//
//	public function testStopChainOnFirstDeny(): void {
//	  $rule1 = $this->createMock('Drupal\Core\PageCache\RequestPolicyInterface');
//	  $rule1->expects($this->once())
//	    ->method('check')
//	    ->with($this->request)
//	    ->willReturn(RequestPolicyInterface::ALLOW);
//	  $this->policy->addPolicy($rule1);
//
//	  $deny_rule = $this->createMock('Drupal\Core\PageCache\RequestPolicyInterface');
//	  $deny_rule->expects($this->once())
//	    ->method('check')
//	    ->with($this->request)
//	    ->willReturn(RequestPolicyInterface::DENY);
//	  $this->policy->addPolicy($deny_rule);
//
//	  $ignored_rule = $this->createMock('Drupal\Core\PageCache\RequestPolicyInterface');
//	  $ignored_rule->expects($this->never())
//	    ->method('check');
//	  $this->policy->addPolicy($ignored_rule);
//
//	  $actual_result = $this->policy->check($this->request);
//	  $this->assertSame(RequestPolicyInterface::DENY, $actual_result);
//	}
func ChainRequestPolicyTest_testStopChainOnFirstDeny(t *testing.T) {
	rule1 := &requestRule{t: t, want: chainRequestRequest, result: pagecache.Allow}
	chainRequestPolicy.AddPolicy(rule1)

	denyRule := &requestRule{t: t, want: chainRequestRequest, result: pagecache.Deny}
	chainRequestPolicy.AddPolicy(denyRule)

	ignoredRule := &requestRule{t: t}
	chainRequestPolicy.AddPolicy(ignoredRule)

	actualResult, err := chainRequestPolicy.Check(chainRequestRequest)
	assert.NoError(t, err)
	assert.Same(t, pagecache.Deny, actualResult)
	assert.Same(t, 1, rule1.calls)
	assert.Same(t, 1, denyRule.calls)
	assert.Same(t, 0, ignoredRule.calls)
}
