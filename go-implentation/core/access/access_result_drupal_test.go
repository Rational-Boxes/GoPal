// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Access/AccessResultTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package access_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// AccessResultTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->cacheContextsManager = $this->getMockBuilder('Drupal\Core\Cache\Context\CacheContextsManager')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  $this->cacheContextsManager->method('assertValidTokens')->willReturn(TRUE);
//	  $container = new ContainerBuilder();
//	  $container->set('cache_contexts_manager', $this->cacheContextsManager);
//	  \Drupal::setContainer($container);
//	}
func AccessResultTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: no global container; Gopal's Cache::mergeContexts() does not assert through a
	// cache_contexts_manager, so the mock that accepts every token is not needed.
}

// AccessResultTest_testConstruction ports:
//
//	public function testConstruction(): void {
//	  $verify = function (AccessResult $access): void {
//	    $this->assertFalse($access->isAllowed());
//	    $this->assertFalse($access->isForbidden());
//	    $this->assertTrue($access->isNeutral());
//	    $this->assertDefaultCacheability($access);
//	  };
//
//	  // Verify the object when using the constructor.
//	  $a = new AccessResultNeutral();
//	  $verify($a);
//
//	  // Verify the object when using the ::create() convenience method.
//	  $b = AccessResult::neutral();
//	  $verify($b);
//
//	  $this->assertEquals($a, $b);
//	}
func AccessResultTest_testConstruction(t *testing.T) {
	verify := func(a *access.AccessResult) {
		t.Helper()
		assert.False(t, a.IsAllowed())
		assert.False(t, a.IsForbidden())
		assert.True(t, a.IsNeutral())
		assertDefaultCacheability(t, a)
	}
	// Verify the object when using the constructor.
	a := access.NewNeutral("")
	verify(a)
	// Verify the object when using the ::create() convenience method.
	b := access.Neutral()
	verify(b)
	assertResultEquals(t, a, b)
}

// AccessResultTest_testAccessAllowed ports:
//
//	public function testAccessAllowed(): void {
//	  $verify = function (AccessResult $access): void {
//	    $this->assertTrue($access->isAllowed());
//	    $this->assertFalse($access->isForbidden());
//	    $this->assertFalse($access->isNeutral());
//	    $this->assertDefaultCacheability($access);
//	  };
//
//	  // Verify the object when using the ::allowed() convenience static method.
//	  $b = AccessResult::allowed();
//	  $verify($b);
//	}
func AccessResultTest_testAccessAllowed(t *testing.T) {
	verify := func(a *access.AccessResult) {
		t.Helper()
		assert.True(t, a.IsAllowed())
		assert.False(t, a.IsForbidden())
		assert.False(t, a.IsNeutral())
		assertDefaultCacheability(t, a)
	}
	b := access.Allowed()
	verify(b)
}

// AccessResultTest_testAccessForbidden ports:
//
//	public function testAccessForbidden(): void {
//	  $verify = function (AccessResult $access): void {
//	    $this->assertFalse($access->isAllowed());
//	    $this->assertTrue($access->isForbidden());
//	    $this->assertFalse($access->isNeutral());
//	    $this->assertDefaultCacheability($access);
//	  };
//
//	  // Verify the object when using the ::forbidden() convenience static method.
//	  $b = AccessResult::forbidden();
//	  $verify($b);
//	}
func AccessResultTest_testAccessForbidden(t *testing.T) {
	verify := func(a *access.AccessResult) {
		t.Helper()
		assert.False(t, a.IsAllowed())
		assert.True(t, a.IsForbidden())
		assert.False(t, a.IsNeutral())
		assertDefaultCacheability(t, a)
	}
	b := access.Forbidden()
	verify(b)
}

// AccessResultTest_testAccessForbiddenReason ports:
//
//	public function testAccessForbiddenReason(): void {
//	  $verify = function (AccessResult $access, $reason): void {
//	    $this->assertInstanceOf(AccessResultReasonInterface::class, $access);
//	    $this->assertSame($reason, $access->getReason());
//	  };
//
//	  $b = AccessResult::forbidden();
//	  $verify($b, '');
//
//	  $reason = $this->getRandomGenerator()->string();
//	  $b = AccessResult::forbidden($reason);
//	  $verify($b, $reason);
//
//	  $b = AccessResult::forbiddenIf(TRUE, $reason);
//	  $verify($b, $reason);
//	}
func AccessResultTest_testAccessForbiddenReason(t *testing.T) {
	verify := func(a *access.AccessResult, reason string) {
		t.Helper()
		assert.True(t, a.HasReason(), "instanceof AccessResultReasonInterface")
		assert.Same(t, reason, a.Reason())
	}
	b := access.Forbidden()
	verify(b, "")
	reason := testkit.RandomString(t, 8)
	b = access.Forbidden(reason)
	verify(b, reason)
	b = access.ForbiddenIf(true, reason)
	verify(b, reason)
}

// AccessResultTest_testAccessNeutralReason ports:
//
//	public function testAccessNeutralReason(): void {
//	  $verify = function (AccessResult $access, $reason): void {
//	    $this->assertInstanceOf(AccessResultReasonInterface::class, $access);
//	    $this->assertSame($reason, $access->getReason());
//	  };
//
//	  $b = AccessResult::neutral();
//	  $verify($b, '');
//
//	  $reason = $this->getRandomGenerator()->string();
//	  $b = AccessResult::neutral($reason);
//	  $verify($b, $reason);
//
//	  $b = AccessResult::forbiddenIf(FALSE, '', $reason);
//	  $verify($b, $reason);
//
//	  $b = AccessResult::allowedIf(FALSE, $reason);
//	  $verify($b, $reason);
//	}
func AccessResultTest_testAccessNeutralReason(t *testing.T) {
	verify := func(a *access.AccessResult, reason string) {
		t.Helper()
		assert.True(t, a.HasReason(), "instanceof AccessResultReasonInterface")
		assert.Same(t, reason, a.Reason())
	}
	b := access.Neutral()
	verify(b, "")
	reason := testkit.RandomString(t, 8)
	b = access.Neutral(reason)
	verify(b, reason)
	b = access.ForbiddenIf(false, "", reason)
	verify(b, reason)
	b = access.AllowedIf(false, reason)
	verify(b, reason)
}

// AccessResultTest_testAccessConditionallyAllowed ports:
//
//	public function testAccessConditionallyAllowed(): void {
//	  $verify = function (AccessResult $access, $allowed): void {
//	    $this->assertSame($allowed, $access->isAllowed());
//	    $this->assertFalse($access->isForbidden());
//	    $this->assertSame(!$allowed, $access->isNeutral());
//	    $this->assertDefaultCacheability($access);
//	  };
//
//	  $b1 = AccessResult::allowedIf(TRUE);
//	  $verify($b1, TRUE);
//	  $b2 = AccessResult::allowedIf(FALSE);
//	  $verify($b2, FALSE);
//	}
func AccessResultTest_testAccessConditionallyAllowed(t *testing.T) {
	verify := func(a *access.AccessResult, allowed bool) {
		t.Helper()
		assert.Same(t, allowed, a.IsAllowed())
		assert.False(t, a.IsForbidden())
		assert.Same(t, !allowed, a.IsNeutral())
		assertDefaultCacheability(t, a)
	}
	b1 := access.AllowedIf(true)
	verify(b1, true)
	b2 := access.AllowedIf(false)
	verify(b2, false)
}

// AccessResultTest_testAccessConditionallyForbidden ports:
//
//	public function testAccessConditionallyForbidden(): void {
//	  $verify = function (AccessResult $access, $forbidden): void {
//	    $this->assertFalse($access->isAllowed());
//	    $this->assertSame($forbidden, $access->isForbidden());
//	    $this->assertSame(!$forbidden, $access->isNeutral());
//	    $this->assertDefaultCacheability($access);
//	  };
//
//	  $b1 = AccessResult::forbiddenIf(TRUE);
//	  $verify($b1, TRUE);
//	  $b2 = AccessResult::forbiddenIf(FALSE);
//	  $verify($b2, FALSE);
//	}
func AccessResultTest_testAccessConditionallyForbidden(t *testing.T) {
	verify := func(a *access.AccessResult, forbidden bool) {
		t.Helper()
		assert.False(t, a.IsAllowed())
		assert.Same(t, forbidden, a.IsForbidden())
		assert.Same(t, !forbidden, a.IsNeutral())
		assertDefaultCacheability(t, a)
	}
	b1 := access.ForbiddenIf(true)
	verify(b1, true)
	b2 := access.ForbiddenIf(false)
	verify(b2, false)
}

// AccessResultTest_testAndIf ports:
//
//	public function testAndIf(): void {
//	  $neutral = AccessResult::neutral('neutral message');
//	  $allowed = AccessResult::allowed();
//	  $forbidden = AccessResult::forbidden('forbidden message');
//	  $unused_access_result_due_to_lazy_evaluation = $this->createMock('\Drupal\Core\Access\AccessResultInterface');
//	  $unused_access_result_due_to_lazy_evaluation->expects($this->never())
//	    ->method($this->anything());
//
//	  // ALLOWED && ALLOWED === ALLOWED.
//	  $access = $allowed->andIf($allowed);
//	  $this->assertTrue($access->isAllowed());
//	  $this->assertFalse($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertDefaultCacheability($access);
//
//	  // ALLOWED && NEUTRAL === NEUTRAL.
//	  $access = $allowed->andIf($neutral);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertFalse($access->isForbidden());
//	  $this->assertTrue($access->isNeutral());
//	  $this->assertEquals('neutral message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//
//	  // ALLOWED && FORBIDDEN === FORBIDDEN.
//	  $access = $allowed->andIf($forbidden);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertTrue($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertEquals('forbidden message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//
//	  // NEUTRAL && ALLOW == NEUTRAL.
//	  $access = $neutral->andIf($allowed);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertFalse($access->isForbidden());
//	  $this->assertTrue($access->isNeutral());
//	  $this->assertEquals('neutral message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//
//	  // NEUTRAL && NEUTRAL === NEUTRAL.
//	  $access = $neutral->andIf($neutral);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertFalse($access->isForbidden());
//	  $this->assertTrue($access->isNeutral());
//	  $this->assertEquals('neutral message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//
//	  // NEUTRAL && FORBIDDEN === FORBIDDEN.
//	  $access = $neutral->andIf($forbidden);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertTrue($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertEquals('forbidden message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//
//	  // FORBIDDEN && ALLOWED = FORBIDDEN.
//	  $access = $forbidden->andIf($allowed);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertTrue($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertEquals('forbidden message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//
//	  // FORBIDDEN && NEUTRAL = FORBIDDEN.
//	  $access = $forbidden->andIf($neutral);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertTrue($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertEquals('forbidden message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//
//	  // FORBIDDEN && FORBIDDEN = FORBIDDEN.
//	  $access = $forbidden->andIf($forbidden);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertTrue($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertEquals('forbidden message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//
//	  // FORBIDDEN && * === FORBIDDEN: lazy evaluation verification.
//	  $access = $forbidden->andIf($unused_access_result_due_to_lazy_evaluation);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertTrue($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertEquals('forbidden message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//	}
func AccessResultTest_testAndIf(t *testing.T) {
	neutral := access.Neutral("neutral message")
	allowed := access.Allowed()
	forbidden := access.Forbidden("forbidden message")
	unused := unusedResult{t}

	// ALLOWED && ALLOWED === ALLOWED.
	a := allowed.And(allowed)
	checkResult(t, a, true, false, false)
	assertDefaultCacheability(t, a)
	// ALLOWED && NEUTRAL === NEUTRAL.
	a = allowed.And(neutral)
	checkResult(t, a, false, false, true)
	assert.Equal(t, "neutral message", a.Reason())
	assertDefaultCacheability(t, a)
	// ALLOWED && FORBIDDEN === FORBIDDEN.
	a = allowed.And(forbidden)
	checkResult(t, a, false, true, false)
	assert.Equal(t, "forbidden message", a.Reason())
	assertDefaultCacheability(t, a)
	// NEUTRAL && ALLOW == NEUTRAL.
	a = neutral.And(allowed)
	checkResult(t, a, false, false, true)
	assert.Equal(t, "neutral message", a.Reason())
	assertDefaultCacheability(t, a)
	// NEUTRAL && NEUTRAL === NEUTRAL.
	a = neutral.And(neutral)
	checkResult(t, a, false, false, true)
	assert.Equal(t, "neutral message", a.Reason())
	assertDefaultCacheability(t, a)
	// NEUTRAL && FORBIDDEN === FORBIDDEN.
	a = neutral.And(forbidden)
	checkResult(t, a, false, true, false)
	assert.Equal(t, "forbidden message", a.Reason())
	assertDefaultCacheability(t, a)
	// FORBIDDEN && ALLOWED = FORBIDDEN.
	a = forbidden.And(allowed)
	checkResult(t, a, false, true, false)
	assert.Equal(t, "forbidden message", a.Reason())
	assertDefaultCacheability(t, a)
	// FORBIDDEN && NEUTRAL = FORBIDDEN.
	a = forbidden.And(neutral)
	checkResult(t, a, false, true, false)
	assert.Equal(t, "forbidden message", a.Reason())
	assertDefaultCacheability(t, a)
	// FORBIDDEN && FORBIDDEN = FORBIDDEN.
	a = forbidden.And(forbidden)
	checkResult(t, a, false, true, false)
	assert.Equal(t, "forbidden message", a.Reason())
	assertDefaultCacheability(t, a)
	// FORBIDDEN && * === FORBIDDEN: lazy evaluation verification.
	a = forbidden.And(unused)
	checkResult(t, a, false, true, false)
	assert.Equal(t, "forbidden message", a.Reason())
	assertDefaultCacheability(t, a)
}

// AccessResultTest_testOrIf ports:
//
//	public function testOrIf(): void {
//	  $neutral = AccessResult::neutral('neutral message');
//	  $neutral_other = AccessResult::neutral('other neutral message');
//	  $neutral_reasonless = AccessResult::neutral();
//	  $allowed = AccessResult::allowed();
//	  $forbidden = AccessResult::forbidden('forbidden message');
//	  $forbidden_other = AccessResult::forbidden('other forbidden message');
//	  $forbidden_reasonless = AccessResult::forbidden();
//	  $unused_access_result_due_to_lazy_evaluation = $this->createMock('\Drupal\Core\Access\AccessResultInterface');
//	  $unused_access_result_due_to_lazy_evaluation->expects($this->never())
//	    ->method($this->anything());
//
//	  // ALLOWED || ALLOWED === ALLOWED.
//	  $access = $allowed->orIf($allowed);
//	  $this->assertTrue($access->isAllowed());
//	  $this->assertFalse($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertDefaultCacheability($access);
//
//	  // ALLOWED || NEUTRAL === ALLOWED.
//	  $access = $allowed->orIf($neutral);
//	  $this->assertTrue($access->isAllowed());
//	  $this->assertFalse($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertDefaultCacheability($access);
//
//	  // ALLOWED || FORBIDDEN === FORBIDDEN.
//	  $access = $allowed->orIf($forbidden);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertTrue($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertEquals('forbidden message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//
//	  // NEUTRAL || NEUTRAL === NEUTRAL.
//	  $access = $neutral->orIf($neutral);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertFalse($access->isForbidden());
//	  $this->assertTrue($access->isNeutral());
//	  $this->assertEquals('neutral message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//	  // Reason inheritance edge case: first reason is kept.
//	  $access = $neutral->orIf($neutral_other);
//	  $this->assertEquals('neutral message', $access->getReason());
//	  $access = $neutral_other->orIf($neutral);
//	  $this->assertEquals('other neutral message', $access->getReason());
//	  // Reason inheritance edge case: one of the operands is reasonless.
//	  $access = $neutral->orIf($neutral_reasonless);
//	  $this->assertEquals('neutral message', $access->getReason());
//	  $access = $neutral_reasonless->orIf($neutral);
//	  $this->assertEquals('neutral message', $access->getReason());
//	  $access = $neutral_reasonless->orIf($neutral_reasonless);
//	  $this->assertEquals('', $access->getReason());
//
//	  // NEUTRAL || ALLOWED === ALLOWED.
//	  $access = $neutral->orIf($allowed);
//	  $this->assertTrue($access->isAllowed());
//	  $this->assertFalse($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertDefaultCacheability($access);
//
//	  // NEUTRAL || FORBIDDEN === FORBIDDEN.
//	  $access = $neutral->orIf($forbidden);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertTrue($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertEquals('forbidden message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//
//	  // FORBIDDEN || ALLOWED === FORBIDDEN.
//	  $access = $forbidden->orIf($allowed);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertTrue($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertEquals('forbidden message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//
//	  // FORBIDDEN || NEUTRAL === FORBIDDEN.
//	  $access = $forbidden->orIf($neutral);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertTrue($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertEquals('forbidden message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//
//	  // FORBIDDEN || FORBIDDEN === FORBIDDEN.
//	  $access = $forbidden->orIf($forbidden);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertTrue($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertEquals('forbidden message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//	  // Reason inheritance edge case: first reason is kept.
//	  $access = $forbidden->orIf($forbidden_other);
//	  $this->assertEquals('forbidden message', $access->getReason());
//	  $access = $forbidden_other->orIf($forbidden);
//	  $this->assertEquals('other forbidden message', $access->getReason());
//	  // Reason inheritance edge case: one of the operands is reasonless.
//	  $access = $forbidden->orIf($forbidden_reasonless);
//	  $this->assertEquals('forbidden message', $access->getReason());
//	  $access = $forbidden_reasonless->orIf($forbidden);
//	  $this->assertEquals('forbidden message', $access->getReason());
//	  $access = $forbidden_reasonless->orIf($forbidden_reasonless);
//	  $this->assertEquals('', $access->getReason());
//
//	  // FORBIDDEN || * === FORBIDDEN.
//	  $access = $forbidden->orIf($unused_access_result_due_to_lazy_evaluation);
//	  $this->assertFalse($access->isAllowed());
//	  $this->assertTrue($access->isForbidden());
//	  $this->assertFalse($access->isNeutral());
//	  $this->assertEquals('forbidden message', $access->getReason());
//	  $this->assertDefaultCacheability($access);
//	}
func AccessResultTest_testOrIf(t *testing.T) {
	neutral := access.Neutral("neutral message")
	neutralOther := access.Neutral("other neutral message")
	neutralReasonless := access.Neutral()
	allowed := access.Allowed()
	forbidden := access.Forbidden("forbidden message")
	forbiddenOther := access.Forbidden("other forbidden message")
	forbiddenReasonless := access.Forbidden()
	unused := unusedResult{t}

	// ALLOWED || ALLOWED === ALLOWED.
	a := allowed.Or(allowed)
	checkResult(t, a, true, false, false)
	assertDefaultCacheability(t, a)
	// ALLOWED || NEUTRAL === ALLOWED.
	a = allowed.Or(neutral)
	checkResult(t, a, true, false, false)
	assertDefaultCacheability(t, a)
	// ALLOWED || FORBIDDEN === FORBIDDEN.
	a = allowed.Or(forbidden)
	checkResult(t, a, false, true, false)
	assert.Equal(t, "forbidden message", a.Reason())
	assertDefaultCacheability(t, a)
	// NEUTRAL || NEUTRAL === NEUTRAL.
	a = neutral.Or(neutral)
	checkResult(t, a, false, false, true)
	assert.Equal(t, "neutral message", a.Reason())
	assertDefaultCacheability(t, a)
	// Reason inheritance edge case: first reason is kept.
	a = neutral.Or(neutralOther)
	assert.Equal(t, "neutral message", a.Reason())
	a = neutralOther.Or(neutral)
	assert.Equal(t, "other neutral message", a.Reason())
	// Reason inheritance edge case: one of the operands is reasonless.
	a = neutral.Or(neutralReasonless)
	assert.Equal(t, "neutral message", a.Reason())
	a = neutralReasonless.Or(neutral)
	assert.Equal(t, "neutral message", a.Reason())
	a = neutralReasonless.Or(neutralReasonless)
	assert.Equal(t, "", a.Reason())
	// NEUTRAL || ALLOWED === ALLOWED.
	a = neutral.Or(allowed)
	checkResult(t, a, true, false, false)
	assertDefaultCacheability(t, a)
	// NEUTRAL || FORBIDDEN === FORBIDDEN.
	a = neutral.Or(forbidden)
	checkResult(t, a, false, true, false)
	assert.Equal(t, "forbidden message", a.Reason())
	assertDefaultCacheability(t, a)
	// FORBIDDEN || ALLOWED === FORBIDDEN.
	a = forbidden.Or(allowed)
	checkResult(t, a, false, true, false)
	assert.Equal(t, "forbidden message", a.Reason())
	assertDefaultCacheability(t, a)
	// FORBIDDEN || NEUTRAL === FORBIDDEN.
	a = forbidden.Or(neutral)
	checkResult(t, a, false, true, false)
	assert.Equal(t, "forbidden message", a.Reason())
	assertDefaultCacheability(t, a)
	// FORBIDDEN || FORBIDDEN === FORBIDDEN.
	a = forbidden.Or(forbidden)
	checkResult(t, a, false, true, false)
	assert.Equal(t, "forbidden message", a.Reason())
	assertDefaultCacheability(t, a)
	// Reason inheritance edge case: first reason is kept.
	a = forbidden.Or(forbiddenOther)
	assert.Equal(t, "forbidden message", a.Reason())
	a = forbiddenOther.Or(forbidden)
	assert.Equal(t, "other forbidden message", a.Reason())
	// Reason inheritance edge case: one of the operands is reasonless.
	a = forbidden.Or(forbiddenReasonless)
	assert.Equal(t, "forbidden message", a.Reason())
	a = forbiddenReasonless.Or(forbidden)
	assert.Equal(t, "forbidden message", a.Reason())
	a = forbiddenReasonless.Or(forbiddenReasonless)
	assert.Equal(t, "", a.Reason())
	// FORBIDDEN || * === FORBIDDEN.
	a = forbidden.Or(unused)
	checkResult(t, a, false, true, false)
	assert.Equal(t, "forbidden message", a.Reason())
	assertDefaultCacheability(t, a)
}

// AccessResultTest_testCacheMaxAge ports:
//
//	public function testCacheMaxAge(): void {
//	  $this->assertSame(Cache::PERMANENT, AccessResult::neutral()->getCacheMaxAge());
//	  $this->assertSame(1337, AccessResult::neutral()->setCacheMaxAge(1337)->getCacheMaxAge());
//	}
func AccessResultTest_testCacheMaxAge(t *testing.T) {
	assert.Same(t, cache.Permanent, access.Neutral().CacheMaxAge())
	assert.Same(t, 1337, access.Neutral().SetCacheMaxAge(1337).CacheMaxAge())
}

// AccessResultTest_testCacheContexts ports:
//
//	public function testCacheContexts(): void {
//	  $verify = function (AccessResult $access, array $contexts): void {
//	    $this->assertFalse($access->isAllowed());
//	    $this->assertFalse($access->isForbidden());
//	    $this->assertTrue($access->isNeutral());
//	    $this->assertSame(Cache::PERMANENT, $access->getCacheMaxAge());
//	    $this->assertEqualsCanonicalizing($contexts, $access->getCacheContexts());
//	    $this->assertEqualsCanonicalizing([], $access->getCacheTags());
//	  };
//
//	  $access = AccessResult::neutral()->addCacheContexts(['foo']);
//	  $verify($access, ['foo']);
//	  // Verify resetting works.
//	  $access->resetCacheContexts();
//	  $verify($access, []);
//	  // Verify idempotency.
//	  $access->addCacheContexts(['foo'])
//	    ->addCacheContexts(['foo']);
//	  $verify($access, ['foo']);
//	  // Verify same values in different call order yields the same result.
//	  $access->resetCacheContexts()
//	    ->addCacheContexts(['foo'])
//	    ->addCacheContexts(['bar']);
//	  $verify($access, ['bar', 'foo']);
//	  $access->resetCacheContexts()
//	    ->addCacheContexts(['bar'])
//	    ->addCacheContexts(['foo']);
//	  $verify($access, ['bar', 'foo']);
//
//	  // ::cachePerPermissions() convenience method.
//	  $contexts = ['user.permissions'];
//	  $a = AccessResult::neutral()->addCacheContexts($contexts);
//	  $verify($a, $contexts);
//	  $b = AccessResult::neutral()->cachePerPermissions();
//	  $verify($b, $contexts);
//	  $this->assertEquals($a, $b);
//
//	  // ::cachePerUser() convenience method.
//	  $contexts = ['user'];
//	  $a = AccessResult::neutral()->addCacheContexts($contexts);
//	  $verify($a, $contexts);
//	  $b = AccessResult::neutral()->cachePerUser();
//	  $verify($b, $contexts);
//	  $this->assertEquals($a, $b);
//
//	  // Both.
//	  $contexts = ['user', 'user.permissions'];
//	  $a = AccessResult::neutral()->addCacheContexts($contexts);
//	  $verify($a, $contexts);
//	  $b = AccessResult::neutral()->cachePerPermissions()->cachePerUser();
//	  $verify($b, $contexts);
//	  $c = AccessResult::neutral()->cachePerUser()->cachePerPermissions();
//	  $verify($c, $contexts);
//	  $this->assertEqualsCanonicalizing($a, $b);
//	  $this->assertEquals($a, $c);
//
//	  // ::allowIfHasPermission and ::allowedIfHasPermission convenience methods.
//	  $account = $this->createMock('\Drupal\Core\Session\AccountInterface');
//	  $account->expects($this->any())
//	    ->method('hasPermission')
//	    ->with('may herd llamas')
//	    ->willReturn(FALSE);
//	  $contexts = ['user.permissions'];
//
//	  // Verify the object when using the ::allowedIfHasPermission() convenience
//	  // static method.
//	  $b = AccessResult::allowedIfHasPermission($account, 'may herd llamas');
//	  $verify($b, $contexts);
//	}
func AccessResultTest_testCacheContexts(t *testing.T) {
	verify := func(a *access.AccessResult, contexts []string) {
		t.Helper()
		checkResult(t, a, false, false, true)
		assert.Same(t, cache.Permanent, a.CacheMaxAge())
		assert.Equal(t, canonical(contexts), canonical(a.CacheContexts()))
		assert.Equal(t, []string{}, canonical(a.CacheTags()))
	}

	a := access.Neutral().AddCacheContexts([]string{"foo"})
	verify(a, []string{"foo"})
	// Verify resetting works.
	a.ResetCacheContexts()
	verify(a, []string{})
	// Verify idempotency.
	a.AddCacheContexts([]string{"foo"}).
		AddCacheContexts([]string{"foo"})
	verify(a, []string{"foo"})
	// Verify same values in different call order yields the same result.
	a.ResetCacheContexts().
		AddCacheContexts([]string{"foo"}).
		AddCacheContexts([]string{"bar"})
	verify(a, []string{"bar", "foo"})
	a.ResetCacheContexts().
		AddCacheContexts([]string{"bar"}).
		AddCacheContexts([]string{"foo"})
	verify(a, []string{"bar", "foo"})

	// ::cachePerPermissions() convenience method.
	contexts := []string{"user.permissions"}
	x := access.Neutral().AddCacheContexts(contexts)
	verify(x, contexts)
	y := access.Neutral().CachePerPermissions()
	verify(y, contexts)
	assertResultEquals(t, x, y)

	// ::cachePerUser() convenience method.
	contexts = []string{"user"}
	x = access.Neutral().AddCacheContexts(contexts)
	verify(x, contexts)
	y = access.Neutral().CachePerUser()
	verify(y, contexts)
	assertResultEquals(t, x, y)

	// Both.
	contexts = []string{"user", "user.permissions"}
	x = access.Neutral().AddCacheContexts(contexts)
	verify(x, contexts)
	y = access.Neutral().CachePerPermissions().CachePerUser()
	verify(y, contexts)
	c := access.Neutral().CachePerUser().CachePerPermissions()
	verify(c, contexts)
	// assertEqualsCanonicalizing($a, $b).
	assert.Equal(t, canonical(x.CacheContexts()), canonical(y.CacheContexts()))
	assert.Equal(t, x.Kind(), y.Kind())
	assertResultEquals(t, x, c)

	// ::allowIfHasPermission and ::allowedIfHasPermission convenience methods.
	account := &testAccount{permissions: map[string]bool{"may herd llamas": false}}
	contexts = []string{"user.permissions"}
	// Verify the object when using the ::allowedIfHasPermission() convenience static method.
	y = access.AllowedIfHasPermission(account, "may herd llamas")
	verify(y, contexts)
	for _, p := range account.asked {
		assert.Equal(t, "may herd llamas", p, "hasPermission() argument")
	}
}

// AccessResultTest_testCacheTags ports:
//
//	public function testCacheTags(): void {
//	  $verify = function (AccessResult $access, array $tags, array $contexts = [], $max_age = Cache::PERMANENT): void {
//	    $this->assertFalse($access->isAllowed());
//	    $this->assertFalse($access->isForbidden());
//	    $this->assertTrue($access->isNeutral());
//	    $this->assertSame($max_age, $access->getCacheMaxAge());
//	    $this->assertEqualsCanonicalizing($contexts, $access->getCacheContexts());
//	    $this->assertEqualsCanonicalizing($tags, $access->getCacheTags());
//	  };
//
//	  $access = AccessResult::neutral()->addCacheTags(['foo:bar']);
//	  $verify($access, ['foo:bar']);
//	  // Verify resetting works.
//	  $access->resetCacheTags();
//	  $verify($access, []);
//	  // Verify idempotency.
//	  $access->addCacheTags(['foo:bar'])
//	    ->addCacheTags(['foo:bar']);
//	  $verify($access, ['foo:bar']);
//	  // Verify same values in different call order yields the same result.
//	  $access->resetCacheTags()
//	    ->addCacheTags(['bar:baz'])
//	    ->addCacheTags(['bar:qux'])
//	    ->addCacheTags(['foo:bar'])
//	    ->addCacheTags(['foo:baz']);
//	  $verify($access, ['bar:baz', 'bar:qux', 'foo:bar', 'foo:baz']);
//	  $access->resetCacheTags()
//	    ->addCacheTags(['foo:bar'])
//	    ->addCacheTags(['bar:qux'])
//	    ->addCacheTags(['foo:baz'])
//	    ->addCacheTags(['bar:baz']);
//	  $verify($access, ['bar:baz', 'bar:qux', 'foo:bar', 'foo:baz']);
//
//	  // ::addCacheableDependency() convenience method.
//	  $node = $this->createMock('\Drupal\node\NodeInterface');
//	  $node->expects($this->any())
//	    ->method('getCacheTags')
//	    ->willReturn(['node:20011988']);
//	  $node->expects($this->any())
//	    ->method('getCacheMaxAge')
//	    ->willReturn(600);
//	  $node->expects($this->any())
//	    ->method('getCacheContexts')
//	    ->willReturn(['user']);
//	  $tags = ['node:20011988'];
//	  $a = AccessResult::neutral()->addCacheTags($tags);
//	  $verify($a, $tags);
//	  $b = AccessResult::neutral()->addCacheableDependency($node);
//	  $verify($b, $tags, ['user'], 600);
//	}
func AccessResultTest_testCacheTags(t *testing.T) {
	verify := func(a *access.AccessResult, tags, contexts []string, maxAge int) {
		t.Helper()
		checkResult(t, a, false, false, true)
		assert.Same(t, maxAge, a.CacheMaxAge())
		assert.Equal(t, canonical(contexts), canonical(a.CacheContexts()))
		assert.Equal(t, canonical(tags), canonical(a.CacheTags()))
	}

	a := access.Neutral().AddCacheTags([]string{"foo:bar"})
	verify(a, []string{"foo:bar"}, nil, cache.Permanent)
	// Verify resetting works.
	a.ResetCacheTags()
	verify(a, []string{}, nil, cache.Permanent)
	// Verify idempotency.
	a.AddCacheTags([]string{"foo:bar"}).
		AddCacheTags([]string{"foo:bar"})
	verify(a, []string{"foo:bar"}, nil, cache.Permanent)
	// Verify same values in different call order yields the same result.
	a.ResetCacheTags().
		AddCacheTags([]string{"bar:baz"}).
		AddCacheTags([]string{"bar:qux"}).
		AddCacheTags([]string{"foo:bar"}).
		AddCacheTags([]string{"foo:baz"})
	verify(a, []string{"bar:baz", "bar:qux", "foo:bar", "foo:baz"}, nil, cache.Permanent)
	a.ResetCacheTags().
		AddCacheTags([]string{"foo:bar"}).
		AddCacheTags([]string{"bar:qux"}).
		AddCacheTags([]string{"foo:baz"}).
		AddCacheTags([]string{"bar:baz"})
	verify(a, []string{"bar:baz", "bar:qux", "foo:bar", "foo:baz"}, nil, cache.Permanent)

	// ::addCacheableDependency() convenience method.
	node := testNode{}
	tags := []string{"node:20011988"}
	x := access.Neutral().AddCacheTags(tags)
	verify(x, tags, nil, cache.Permanent)
	y := access.Neutral().AddCacheableDependency(node)
	verify(y, tags, []string{"user"}, 600)
}

// AccessResultTest_testInheritCacheability ports:
//
//	public function testInheritCacheability(): void {
//	  // andIf(); 1st has defaults, 2nd has custom tags, contexts and max-age.
//	  $access = AccessResult::allowed();
//	  $other = AccessResult::allowed()->setCacheMaxAge(1500)->cachePerPermissions()->addCacheTags(['node:20011988']);
//	  $this->assertInstanceOf(AccessResult::class, $access->inheritCacheability($other));
//	  $this->assertSame(['user.permissions'], $access->getCacheContexts());
//	  $this->assertSame(['node:20011988'], $access->getCacheTags());
//	  $this->assertSame(1500, $access->getCacheMaxAge());
//
//	  // andIf(); 1st has custom tags, max-age, 2nd has custom contexts and
//	  // max-age.
//	  $access = AccessResult::allowed()->cachePerUser()->setCacheMaxAge(43200);
//	  $other = AccessResult::forbidden()->addCacheTags(['node:14031991'])->setCacheMaxAge(86400);
//	  $this->assertInstanceOf(AccessResult::class, $access->inheritCacheability($other));
//	  $this->assertSame(['user'], $access->getCacheContexts());
//	  $this->assertSame(['node:14031991'], $access->getCacheTags());
//	  $this->assertSame(43200, $access->getCacheMaxAge());
//	}
func AccessResultTest_testInheritCacheability(t *testing.T) {
	// andIf(); 1st has defaults, 2nd has custom tags, contexts and max-age.
	a := access.Allowed()
	other := access.Allowed().SetCacheMaxAge(1500).CachePerPermissions().AddCacheTags([]string{"node:20011988"})
	assert.True(t, a.InheritCacheability(other) == a, "inheritCacheability() returns the AccessResult")
	assert.Equal(t, []string{"user.permissions"}, a.CacheContexts())
	assert.Equal(t, []string{"node:20011988"}, a.CacheTags())
	assert.Same(t, 1500, a.CacheMaxAge())

	// andIf(); 1st has custom tags, max-age, 2nd has custom contexts and max-age.
	a = access.Allowed().CachePerUser().SetCacheMaxAge(43200)
	other = access.Forbidden().AddCacheTags([]string{"node:14031991"}).SetCacheMaxAge(86400)
	assert.True(t, a.InheritCacheability(other) == a, "inheritCacheability() returns the AccessResult")
	assert.Equal(t, []string{"user"}, a.CacheContexts())
	assert.Equal(t, []string{"node:14031991"}, a.CacheTags())
	assert.Same(t, 43200, a.CacheMaxAge())
}

// AccessResultTest_testAndOrCacheabilityPropagation ports:
//
//	#[DataProvider('andOrCacheabilityPropagationProvider')]
//	public function testAndOrCacheabilityPropagation(AccessResultInterface $first, $op, AccessResultInterface $second, $implements_cacheable_dependency_interface, $is_cacheable): void {
//	  if ($op === 'OR') {
//	    $result = $first->orIf($second);
//	  }
//	  elseif ($op === 'AND') {
//	    $result = $first->andIf($second);
//	  }
//	  else {
//	    throw new \LogicException('Invalid operator specified');
//	  }
//	  if ($implements_cacheable_dependency_interface) {
//	    $this->assertInstanceOf(CacheableDependencyInterface::class, $result);
//	    if ($result instanceof CacheableDependencyInterface) {
//	      $this->assertSame($is_cacheable, $result->getCacheMaxAge() !== 0, 'getCacheMaxAge() matches expectations.');
//	    }
//	  }
//	  else {
//	    $this->assertNotInstanceOf(CacheableDependencyInterface::class, $result);
//	  }
//	}
func AccessResultTest_testAndOrCacheabilityPropagation(t *testing.T, a testkit.Args) {
	first, op, second := providerResult(t, a.Get(0, nil)), a.Str(1), providerResult(t, a.Get(2, nil))
	implementsCacheableDependencyInterface := a.Bool(3)
	var result access.Result
	switch op {
	case "OR":
		result = first.OrIf(second)
	case "AND":
		result = first.AndIf(second)
	default:
		t.Fatal("Invalid operator specified")
	}
	d, ok := result.(cache.Dependency)
	if implementsCacheableDependencyInterface {
		assert.True(t, ok, "instanceof CacheableDependencyInterface")
		if ok {
			assert.Same(t, a.Bool(4), d.CacheMaxAge() != 0, "getCacheMaxAge() matches expectations.")
		}
	} else {
		assert.False(t, ok, "not instanceof CacheableDependencyInterface")
	}
}

// AccessResultTest_testOrIfCacheabilityMerging ports:
//
//	public function testOrIfCacheabilityMerging(): void {
//	  $merge_both_directions = function (AccessResult $a, AccessResult $b): void {
//	    // A globally cacheable access result.
//	    $a->setCacheMaxAge(3600);
//	    // Another access result that is cacheable per permissions.
//	    $b->setCacheMaxAge(86400)->cachePerPermissions();
//
//	    $r1 = $a->orIf($b);
//	    $this->assertSame(3600, $r1->getCacheMaxAge());
//	    $this->assertSame(['user.permissions'], $r1->getCacheContexts());
//	    $r2 = $b->orIf($a);
//	    $this->assertSame(3600, $r2->getCacheMaxAge());
//	    $this->assertSame(['user.permissions'], $r2->getCacheContexts());
//	  };
//
//	  // Merge either direction, get the same result.
//	  $merge_both_directions(AccessResult::allowed(), AccessResult::allowed());
//	  $merge_both_directions(AccessResult::allowed(), AccessResult::neutral());
//	  $merge_both_directions(AccessResult::neutral(), AccessResult::neutral());
//	  $merge_both_directions(AccessResult::neutral(), AccessResult::allowed());
//	}
func AccessResultTest_testOrIfCacheabilityMerging(t *testing.T) {
	mergeBothDirections := func(a, b *access.AccessResult) {
		t.Helper()
		// A globally cacheable access result.
		a.SetCacheMaxAge(3600)
		// Another access result that is cacheable per permissions.
		b.SetCacheMaxAge(86400).CachePerPermissions()

		r1 := a.Or(b)
		assert.Same(t, 3600, r1.CacheMaxAge())
		assert.Equal(t, []string{"user.permissions"}, r1.CacheContexts())
		r2 := b.Or(a)
		assert.Same(t, 3600, r2.CacheMaxAge())
		assert.Equal(t, []string{"user.permissions"}, r2.CacheContexts())
	}
	// Merge either direction, get the same result.
	mergeBothDirections(access.Allowed(), access.Allowed())
	mergeBothDirections(access.Allowed(), access.Neutral())
	mergeBothDirections(access.Neutral(), access.Neutral())
	mergeBothDirections(access.Neutral(), access.Allowed())
}

// AccessResultTest_testAllowedIfHasPermissions ports:
//
//	#[DataProvider('providerTestAllowedIfHasPermissions')]
//	public function testAllowedIfHasPermissions($permissions, $conjunction, AccessResult $expected_access): void {
//	  $account = $this->createMock('\Drupal\Core\Session\AccountInterface');
//	  $account->expects($this->any())
//	    ->method('hasPermission')
//	    ->willReturnMap([
//	      ['allowed', TRUE],
//	      ['denied', FALSE],
//	    ]);
//
//	  if ($permissions) {
//	    $expected_access->cachePerPermissions();
//	  }
//
//	  $access_result = AccessResult::allowedIfHasPermissions($account, $permissions, $conjunction);
//	  $this->assertEquals($expected_access, $access_result);
//	}
func AccessResultTest_testAllowedIfHasPermissions(t *testing.T, a testkit.Args) {
	permissions, conjunction := a.Strings(0), a.Str(1)
	expectedAccess := a.Get(2, nil).(*access.AccessResult)
	account := &testAccount{permissions: map[string]bool{"allowed": true, "denied": false}}
	if len(permissions) > 0 {
		expectedAccess.CachePerPermissions()
	}
	accessResult := access.AllowedIfHasPermissions(account, permissions, conjunction)
	assertResultEquals(t, expectedAccess, accessResult)
}

// AccessResultTest_providerTestAllowedIfHasPermissions_manual ports the data provider:
//
//	public static function providerTestAllowedIfHasPermissions() {
//	  $access_result = AccessResult::allowedIf(FALSE);
//	  $data[] = [[], 'AND', $access_result];
//	  $data[] = [[], 'OR', $access_result];
//
//	  $access_result = AccessResult::allowedIf(TRUE);
//	  $data[] = [['allowed'], 'OR', $access_result];
//	  $data[] = [['allowed'], 'AND', $access_result];
//
//	  $access_result = AccessResult::allowedIf(FALSE);
//	  $access_result->setReason("The 'denied' permission is required.");
//	  $data[] = [['denied'], 'OR', $access_result];
//	  $data[] = [['denied'], 'AND', $access_result];
//
//	  $access_result = AccessResult::allowedIf(TRUE);
//	  $data[] = [['allowed', 'denied'], 'OR', $access_result];
//	  $data[] = [['denied', 'allowed'], 'OR', $access_result];
//
//	  $access_result = AccessResult::allowedIf(TRUE);
//	  $data[] = [['allowed', 'denied', 'other'], 'OR', $access_result];
//
//	  $access_result = AccessResult::allowedIf(FALSE);
//	  $access_result->setReason("The following permissions are required: 'allowed' AND 'denied'.");
//	  $data[] = [['allowed', 'denied'], 'AND', $access_result];
//
//	  return $data;
//	}
func AccessResultTest_providerTestAllowedIfHasPermissions_manual() []testkit.Case {
	var data []testkit.Case
	add := func(permissions []string, conjunction string, expected *access.AccessResult) {
		perms := testkit.List{}
		for _, p := range permissions {
			perms = append(perms, p)
		}
		data = append(data, testkit.Case{Args: testkit.Args{perms, conjunction, expected}})
	}
	// PHP shares one expected object between consecutive data sets; the test adds the
	// user.permissions context to it, which is idempotent, so fresh objects are equivalent.
	add([]string{}, "AND", access.AllowedIf(false))
	add([]string{}, "OR", access.AllowedIf(false))
	add([]string{"allowed"}, "OR", access.AllowedIf(true))
	add([]string{"allowed"}, "AND", access.AllowedIf(true))
	add([]string{"denied"}, "OR", access.AllowedIf(false).SetReason("The 'denied' permission is required."))
	add([]string{"denied"}, "AND", access.AllowedIf(false).SetReason("The 'denied' permission is required."))
	add([]string{"allowed", "denied"}, "OR", access.AllowedIf(true))
	add([]string{"denied", "allowed"}, "OR", access.AllowedIf(true))
	add([]string{"allowed", "denied", "other"}, "OR", access.AllowedIf(true))
	add([]string{"allowed", "denied"}, "AND", access.AllowedIf(false).SetReason("The following permissions are required: 'allowed' AND 'denied'."))
	for i := range data {
		data[i].Name = "#" + strconv.Itoa(i)
	}
	return data
}

// assertDefaultCacheability is AccessResultTest::assertDefaultCacheability().

// unusedResult is the AccessResultInterface mock that expects never() any method.
type unusedResult struct{ t *testing.T }

func (u unusedResult) fail(m string) {
	u.t.Errorf("%s() called on the access result that lazy evaluation must not use", m)
}
func (u unusedResult) IsAllowed() bool {
	u.fail("isAllowed")
	return false
}
func (u unusedResult) IsForbidden() bool {
	u.fail("isForbidden")
	return false
}
func (u unusedResult) IsNeutral() bool {
	u.fail("isNeutral")
	return false
}
func (u unusedResult) OrIf(access.Result) access.Result {
	u.fail("orIf")
	return nil
}
func (u unusedResult) AndIf(access.Result) access.Result {
	u.fail("andIf")
	return nil
}

// checkResult asserts isAllowed(), isForbidden() and isNeutral().

// canonical is assertEqualsCanonicalizing()'s sorting.

// testNode is the NodeInterface mock: only its cacheability is used.
type testNode struct{}

func (testNode) CacheContexts() []string { return []string{"user"} }
func (testNode) CacheTags() []string     { return []string{"node:20011988"} }
func (testNode) CacheMaxAge() int        { return 600 }

// uncacheableTestAccessResult is UncacheableTestAccessResult: an AccessResultInterface that
// is not a CacheableDependencyInterface.
type uncacheableTestAccessResult string

func (u uncacheableTestAccessResult) IsAllowed() bool   { return u == "ALLOWED" }
func (u uncacheableTestAccessResult) IsForbidden() bool { return u == "FORBIDDEN" }
func (u uncacheableTestAccessResult) IsNeutral() bool   { return u == "NEUTRAL" }
func (u uncacheableTestAccessResult) OrIf(other access.Result) access.Result {
	if u.IsForbidden() || other.IsForbidden() {
		return uncacheableTestAccessResult("FORBIDDEN")
	} else if u.IsAllowed() || other.IsAllowed() {
		return uncacheableTestAccessResult("ALLOWED")
	}
	return uncacheableTestAccessResult("NEUTRAL")
}
func (u uncacheableTestAccessResult) AndIf(other access.Result) access.Result {
	if u.IsForbidden() || other.IsForbidden() {
		return uncacheableTestAccessResult("FORBIDDEN")
	} else if u.IsAllowed() && other.IsAllowed() {
		return uncacheableTestAccessResult("ALLOWED")
	}
	return uncacheableTestAccessResult("NEUTRAL")
}

// providerResult builds a provider's access result: AccessResult::allowed(), ::forbidden()
// or ::neutral(), optionally ->setCacheMaxAge(0), or a new UncacheableTestAccessResult.

func assertDefaultCacheability(t *testing.T, a *access.AccessResult) {
	t.Helper()
	assert.Equal(t, []string{}, a.CacheContexts())
	assert.Equal(t, []string{}, a.CacheTags())
	assert.Same(t, cache.Permanent, a.CacheMaxAge())
}

func checkResult(t *testing.T, a *access.AccessResult, allowed, forbidden, neutral bool) {
	t.Helper()
	assert.Same(t, allowed, a.IsAllowed(), "isAllowed")
	assert.Same(t, forbidden, a.IsForbidden(), "isForbidden")
	assert.Same(t, neutral, a.IsNeutral(), "isNeutral")
}

func canonical(s []string) []string {
	s = slices.Clone(s)
	if s == nil {
		s = []string{}
	}
	slices.Sort(s)
	return s
}

func providerResult(t *testing.T, v any) access.Result {
	t.Helper()
	switch x := v.(type) {
	case testkit.New:
		if x.Class == `Drupal\Tests\Core\Access\UncacheableTestAccessResult` {
			return uncacheableTestAccessResult(x.Args.Str(0))
		}
	case testkit.PHP:
		switch x.Source {
		case "AccessResult::allowed()":
			return access.Allowed()
		case "AccessResult::allowed()->setCacheMaxAge(0)":
			return access.Allowed().SetCacheMaxAge(0)
		case "AccessResult::forbidden()":
			return access.Forbidden()
		case "AccessResult::forbidden()->setCacheMaxAge(0)":
			return access.Forbidden().SetCacheMaxAge(0)
		case "AccessResult::neutral()":
			return access.Neutral()
		case "AccessResult::neutral()->setCacheMaxAge(0)":
			return access.Neutral().SetCacheMaxAge(0)
		}
	}
	t.Fatalf("provider value %#v not handled", v)
	return nil
}
