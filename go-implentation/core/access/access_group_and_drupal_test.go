// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Access/AccessGroupAndTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package access_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// AccessGroupAndTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->account = $this->prophesize(AccountInterface::class)->reveal();
//	}
func AccessGroupAndTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	accessibleAccount = &testAccount{}
}

// AccessGroupAndTest_testGroups ports:
//
//	public function testGroups(): void {
//	  $allowedAccessible = $this->createAccessibleDouble(AccessResult::allowed());
//	  $forbiddenAccessible = $this->createAccessibleDouble(AccessResult::forbidden());
//	  $neutralAccessible = $this->createAccessibleDouble(AccessResult::neutral());
//
//	  // Ensure that groups with no dependencies return a neutral access result.
//	  $this->assertTrue((new AccessGroupAnd())->access('view', $this->account, TRUE)->isNeutral());
//
//	  $andNeutral = new AccessGroupAnd();
//	  $andNeutral->addDependency($allowedAccessible)->addDependency($neutralAccessible);
//	  $this->assertTrue($andNeutral->access('view', $this->account, TRUE)->isNeutral());
//
//	  $andForbidden = $andNeutral;
//	  $andForbidden->addDependency($forbiddenAccessible);
//	  $this->assertTrue($andForbidden->access('view', $this->account, TRUE)->isForbidden());
//
//	  // Ensure that groups added to other groups works.
//	  $andGroupsForbidden = new AccessGroupAnd();
//	  $andGroupsForbidden->addDependency($andNeutral)->addDependency($andForbidden);
//	  $this->assertTrue($andGroupsForbidden->access('view', $this->account, TRUE)->isForbidden());
//	  // Ensure you can add a non-group accessible object.
//	  $andGroupsForbidden->addDependency($allowedAccessible);
//	  $this->assertTrue($andGroupsForbidden->access('view', $this->account, TRUE)->isForbidden());
//	}
func AccessGroupAndTest_testGroups(t *testing.T) {
	ctx := context.Background()
	allowedAccessible := createAccessibleDouble(t, accessibleAccount, access.Allowed())
	forbiddenAccessible := createAccessibleDouble(t, accessibleAccount, access.Forbidden())
	neutralAccessible := createAccessibleDouble(t, accessibleAccount, access.Neutral())

	// Ensure that groups with no dependencies return a neutral access result.
	assert.True(t, (&access.AccessGroupAnd{}).Access(ctx, "view", accessibleAccount).IsNeutral())

	andNeutral := &access.AccessGroupAnd{}
	andNeutral.AddDependency(allowedAccessible).AddDependency(neutralAccessible)
	assert.True(t, andNeutral.Access(ctx, "view", accessibleAccount).IsNeutral())

	andForbidden := andNeutral
	andForbidden.AddDependency(forbiddenAccessible)
	assert.True(t, andForbidden.Access(ctx, "view", accessibleAccount).IsForbidden())

	// Ensure that groups added to other groups works.
	andGroupsForbidden := &access.AccessGroupAnd{}
	andGroupsForbidden.AddDependency(andNeutral).AddDependency(andForbidden)
	assert.True(t, andGroupsForbidden.Access(ctx, "view", accessibleAccount).IsForbidden())
	// Ensure you can add a non-group accessible object.
	andGroupsForbidden.AddDependency(allowedAccessible)
	assert.True(t, andGroupsForbidden.Access(ctx, "view", accessibleAccount).IsForbidden())
}

// account is AccessibleTestingTrait's $this->account, set by setUp().
var accessibleAccount sdk.Account
