// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Access/DependentAccessTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package access_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// DependentAccessTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->account = $this->prophesize(AccountInterface::class)->reveal();
//	  $this->forbidden = $this->createAccessibleDouble(AccessResult::forbidden('Because I said so'));
//	  $this->neutral = $this->createAccessibleDouble(AccessResult::neutral('I have no opinion'));
//	}
func DependentAccessTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	accessibleAccount = &testAccount{}
	dependentForbidden = createAccessibleDouble(t, accessibleAccount, access.Forbidden("Because I said so"))
	dependentNeutral = createAccessibleDouble(t, accessibleAccount, access.Neutral("I have no opinion"))
}

// DependentAccessTest_testSetAccessDependency ports:
//
//	#[DataProvider('providerTestSetFirst')]
//	public function testSetAccessDependency($use_set_first): void {
//	  $testRefinable = new RefinableDependentAccessTraitTestClass();
//
//	  if ($use_set_first) {
//	    $testRefinable->setAccessDependency($this->forbidden);
//	  }
//	  else {
//	    $testRefinable->addAccessDependency($this->forbidden);
//	  }
//	  $accessResult = $testRefinable->getAccessDependency()->access('view', $this->account, TRUE);
//	  $this->assertTrue($accessResult->isForbidden());
//	  $this->assertEquals('Because I said so', $accessResult->getReason());
//
//	  // Calling setAccessDependency() replaces the existing dependency.
//	  $testRefinable->setAccessDependency($this->neutral);
//	  $dependency = $testRefinable->getAccessDependency();
//	  $this->assertNotInstanceOf(AccessGroupAnd::class, $dependency);
//	  $accessResult = $dependency->access('view', $this->account, TRUE);
//	  $this->assertTrue($accessResult->isNeutral());
//	  $this->assertEquals('I have no opinion', $accessResult->getReason());
//	}
func DependentAccessTest_testSetAccessDependency(t *testing.T, a testkit.Args) {
	ctx := context.Background()
	useSetFirst := a.Bool(0)
	testRefinable := &refinableDependentAccessTraitTestClass{}
	if useSetFirst {
		testRefinable.SetAccessDependency(dependentForbidden)
	} else {
		testRefinable.AddAccessDependency(dependentForbidden)
	}
	accessResult := testRefinable.AccessDependency().Access(ctx, "view", accessibleAccount)
	assert.True(t, accessResult.IsForbidden())
	assert.Equal(t, "Because I said so", reasonOf(t, accessResult))

	// Calling setAccessDependency() replaces the existing dependency.
	testRefinable.SetAccessDependency(dependentNeutral)
	dependency := testRefinable.AccessDependency()
	_, isGroup := dependency.(*access.AccessGroupAnd)
	assert.False(t, isGroup, "not instanceof AccessGroupAnd")
	accessResult = dependency.Access(ctx, "view", accessibleAccount)
	assert.True(t, accessResult.IsNeutral())
	assert.Equal(t, "I have no opinion", reasonOf(t, accessResult))
}

// DependentAccessTest_testMergeNonGroup ports:
//
//	#[DataProvider('providerTestSetFirst')]
//	public function testMergeNonGroup($use_set_first): void {
//	  $testRefinable = new RefinableDependentAccessTraitTestClass();
//	  if ($use_set_first) {
//	    $testRefinable->setAccessDependency($this->forbidden);
//	  }
//	  else {
//	    $testRefinable->addAccessDependency($this->forbidden);
//	  }
//
//	  $accessResult = $testRefinable->getAccessDependency()->access('view', $this->account, TRUE);
//	  $this->assertTrue($accessResult->isForbidden());
//	  $this->assertEquals('Because I said so', $accessResult->getReason());
//
//	  $testRefinable->addAccessDependency($this->neutral);
//	  /** @var \Drupal\Core\Access\AccessGroupAnd $dependency */
//	  $dependency = $testRefinable->getAccessDependency();
//	  // Ensure the new dependency create a new AND group when merged.
//	  $this->assertInstanceOf(AccessGroupAnd::class, $dependency);
//	  $dependencies = $dependency->getDependencies();
//	  $accessResultForbidden = $dependencies[0]->access('view', $this->account, TRUE);
//	  $this->assertTrue($accessResultForbidden->isForbidden());
//	  $this->assertEquals('Because I said so', $accessResultForbidden->getReason());
//	  $accessResultNeutral = $dependencies[1]->access('view', $this->account, TRUE);
//	  $this->assertTrue($accessResultNeutral->isNeutral());
//	  $this->assertEquals('I have no opinion', $accessResultNeutral->getReason());
//	}
func DependentAccessTest_testMergeNonGroup(t *testing.T, a testkit.Args) {
	ctx := context.Background()
	useSetFirst := a.Bool(0)
	testRefinable := &refinableDependentAccessTraitTestClass{}
	if useSetFirst {
		testRefinable.SetAccessDependency(dependentForbidden)
	} else {
		testRefinable.AddAccessDependency(dependentForbidden)
	}
	accessResult := testRefinable.AccessDependency().Access(ctx, "view", accessibleAccount)
	assert.True(t, accessResult.IsForbidden())
	assert.Equal(t, "Because I said so", reasonOf(t, accessResult))

	testRefinable.AddAccessDependency(dependentNeutral)
	// Ensure the new dependency create a new AND group when merged.
	dependency, ok := testRefinable.AccessDependency().(*access.AccessGroupAnd)
	if !assert.True(t, ok, "instanceof AccessGroupAnd") {
		return
	}
	dependencies := dependency.Dependencies()
	accessResultForbidden := dependencies[0].Access(ctx, "view", accessibleAccount)
	assert.True(t, accessResultForbidden.IsForbidden())
	assert.Equal(t, "Because I said so", reasonOf(t, accessResultForbidden))
	accessResultNeutral := dependencies[1].Access(ctx, "view", accessibleAccount)
	assert.True(t, accessResultNeutral.IsNeutral())
	assert.Equal(t, "I have no opinion", reasonOf(t, accessResultNeutral))
}

// DependentAccessTest_testMergeGroup ports:
//
//	#[DataProvider('providerTestSetFirst')]
//	public function testMergeGroup($use_set_first): void {
//	  $andGroup = new AccessGroupAnd();
//	  $andGroup->addDependency($this->forbidden);
//	  $testRefinable = new RefinableDependentAccessTraitTestClass();
//	  if ($use_set_first) {
//	    $testRefinable->setAccessDependency($andGroup);
//	  }
//	  else {
//	    $testRefinable->addAccessDependency($andGroup);
//	  }
//
//	  $testRefinable->addAccessDependency($this->neutral);
//	  /** @var \Drupal\Core\Access\AccessGroupAnd $dependency */
//	  $dependency = $testRefinable->getAccessDependency();
//
//	  // Ensure the new dependency is merged with the existing group.
//	  $this->assertInstanceOf(AccessGroupAnd::class, $dependency);
//	  $dependencies = $dependency->getDependencies();
//	  $accessResultForbidden = $dependencies[0]->access('view', $this->account, TRUE);
//	  $this->assertTrue($accessResultForbidden->isForbidden());
//	  $this->assertEquals('Because I said so', $accessResultForbidden->getReason());
//	  $accessResultNeutral = $dependencies[1]->access('view', $this->account, TRUE);
//	  $this->assertTrue($accessResultNeutral->isNeutral());
//	  $this->assertEquals('I have no opinion', $accessResultNeutral->getReason());
//	}
func DependentAccessTest_testMergeGroup(t *testing.T, a testkit.Args) {
	ctx := context.Background()
	useSetFirst := a.Bool(0)
	andGroup := &access.AccessGroupAnd{}
	andGroup.AddDependency(dependentForbidden)
	testRefinable := &refinableDependentAccessTraitTestClass{}
	if useSetFirst {
		testRefinable.SetAccessDependency(andGroup)
	} else {
		testRefinable.AddAccessDependency(andGroup)
	}

	testRefinable.AddAccessDependency(dependentNeutral)
	// Ensure the new dependency is merged with the existing group.
	dependency, ok := testRefinable.AccessDependency().(*access.AccessGroupAnd)
	if !assert.True(t, ok, "instanceof AccessGroupAnd") {
		return
	}
	dependencies := dependency.Dependencies()
	accessResultForbidden := dependencies[0].Access(ctx, "view", accessibleAccount)
	assert.True(t, accessResultForbidden.IsForbidden())
	assert.Equal(t, "Because I said so", reasonOf(t, accessResultForbidden))
	accessResultNeutral := dependencies[1].Access(ctx, "view", accessibleAccount)
	assert.True(t, accessResultNeutral.IsNeutral())
	assert.Equal(t, "I have no opinion", reasonOf(t, accessResultNeutral))
}

// DependentAccessTest's $this->forbidden and $this->neutral, set by setUp().
var dependentForbidden, dependentNeutral access.Accessible

// RefinableDependentAccessTraitTestClass implements RefinableDependentAccessInterface.
type refinableDependentAccessTraitTestClass struct {
	access.RefinableDependentAccess
}

// reasonOf is $result->getReason().

func reasonOf(t *testing.T, r access.Result) string {
	t.Helper()
	rr, ok := r.(access.ReasonResult)
	if !ok {
		t.Fatalf("%T has no reason", r)
	}
	return rr.Reason()
}
