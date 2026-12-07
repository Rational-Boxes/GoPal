// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Session/SuperUserAccessPolicyTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package session_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// SuperUserAccessPolicyTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->accessPolicy = new SuperUserAccessPolicy();
//
//	  $cache_context_manager = $this->prophesize(CacheContextsManager::class);
//	  $cache_context_manager->assertValidTokens(Argument::any())->willReturn(TRUE);
//
//	  $container = $this->prophesize(ContainerInterface::class);
//	  $container->get('cache_contexts_manager')->willReturn($cache_context_manager->reveal());
//	  \Drupal::setContainer($container->reveal());
//	}
func SuperUserAccessPolicyTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	superUserAccessPolicy = session.SuperUserAccessPolicy{}
	// adapt: the container with a mocked cache_contexts_manager is not needed; Go's
	// cache.MergeContexts does not validate the contexts.
}

// SuperUserAccessPolicyTest_testApplies ports:
//
//	public function testApplies(): void {
//	  $this->assertTrue($this->accessPolicy->applies(AccessPolicyInterface::SCOPE_DRUPAL));
//	  $this->assertFalse($this->accessPolicy->applies('another scope'));
//	  $this->assertFalse($this->accessPolicy->applies($this->randomString()));
//	}
func SuperUserAccessPolicyTest_testApplies(t *testing.T) {
	assert.True(t, superUserAccessPolicy.Applies(session.ScopeDrupal))
	assert.False(t, superUserAccessPolicy.Applies("another scope"))
	assert.False(t, superUserAccessPolicy.Applies(testkit.RandomString(t, 8)))
}

// SuperUserAccessPolicyTest_testCalculatePermissions ports:
//
//	#[DataProvider('calculatePermissionsProvider')]
//	public function testCalculatePermissions(int $uid, bool $expect_admin_rights): void {
//	  $account = $this->prophesize(AccountInterface::class);
//	  $account->id()->willReturn($uid);
//	  $calculated_permissions = $this->accessPolicy->calculatePermissions($account->reveal(), AccessPolicyInterface::SCOPE_DRUPAL);
//
//	  if ($expect_admin_rights) {
//	    $this->assertCount(1, $calculated_permissions->getItems(), 'Only one calculated permissions item was added.');
//	    $item = $calculated_permissions->getItem();
//	    $this->assertSame([], $item->getPermissions());
//	    $this->assertTrue($item->isAdmin());
//	  }
//
//	  $this->assertSame([], $calculated_permissions->getCacheTags());
//	  $this->assertSame(['user.is_super_user'], $calculated_permissions->getCacheContexts());
//	  $this->assertSame(Cache::PERMANENT, $calculated_permissions->getCacheMaxAge());
//	}
func SuperUserAccessPolicyTest_testCalculatePermissions(t *testing.T, a testkit.Args) {
	uid, expectAdminRights := a.Int(0), a.Bool(1)
	account := &permAccount{id: uid}
	calculatedPermissions, err := superUserAccessPolicy.CalculatePermissions(context.Background(), account, session.ScopeDrupal)
	if !assert.NoError(t, err) {
		return
	}

	if expectAdminRights {
		assert.Len(t, 1, calculatedPermissions.Items(), "Only one calculated permissions item was added.")
		item := calculatedPermissions.Item(session.ScopeDrupal, session.ScopeDrupal)
		if assert.True(t, item != nil) {
			assert.Same(t, []string{}, item.Permissions())
			assert.True(t, item.IsAdmin())
		}
	}

	assert.Same(t, []string{}, calculatedPermissions.CacheTags())
	assert.Same(t, []string{"user.is_super_user"}, calculatedPermissions.CacheContexts())
	assert.Same(t, cache.Permanent, calculatedPermissions.CacheMaxAge())
}

// SuperUserAccessPolicyTest_testAlterPermissions ports:
//
//	#[DataProvider('alterPermissionsProvider')]
//	public function testAlterPermissions(int $uid): void {
//	  $account = $this->prophesize(AccountInterface::class);
//	  $account->id()->willReturn($uid);
//
//	  $calculated_permissions = new RefinableCalculatedPermissions();
//	  $calculated_permissions->addItem(new CalculatedPermissionsItem(['foo']));
//	  $calculated_permissions->addCacheTags(['bar']);
//	  $calculated_permissions->addCacheContexts(['baz']);
//
//	  $this->accessPolicy->alterPermissions($account->reveal(), AccessPolicyInterface::SCOPE_DRUPAL, $calculated_permissions);
//	  $this->assertSame(['foo'], $calculated_permissions->getItem()->getPermissions());
//	  $this->assertSame(['bar'], $calculated_permissions->getCacheTags());
//	  $this->assertSame(['baz'], $calculated_permissions->getCacheContexts());
//	}
func SuperUserAccessPolicyTest_testAlterPermissions(t *testing.T, a testkit.Args) {
	uid := a.Int(0)
	account := &permAccount{id: uid}

	calculatedPermissions := session.NewRefinableCalculatedPermissions()
	calculatedPermissions.AddItem(session.NewDrupalPermissionsItem([]string{"foo"}, false), false)
	calculatedPermissions.AddCacheTags([]string{"bar"})
	calculatedPermissions.AddCacheContexts([]string{"baz"})

	assert.NoError(t, superUserAccessPolicy.AlterPermissions(context.Background(), account, session.ScopeDrupal, calculatedPermissions))
	assert.Same(t, []string{"foo"}, calculatedPermissions.Item(session.ScopeDrupal, session.ScopeDrupal).Permissions())
	assert.Same(t, []string{"bar"}, calculatedPermissions.CacheTags())
	assert.Same(t, []string{"baz"}, calculatedPermissions.CacheContexts())
}

// SuperUserAccessPolicyTest_testGetPersistentCacheContexts ports:
//
//	public function testGetPersistentCacheContexts(): void {
//	  $this->assertSame(['user.is_super_user'], $this->accessPolicy->getPersistentCacheContexts(AccessPolicyInterface::SCOPE_DRUPAL));
//	}
func SuperUserAccessPolicyTest_testGetPersistentCacheContexts(t *testing.T) {
	// adapt: PHP passes a scope that getPersistentCacheContexts() does not take.
	assert.Same(t, []string{"user.is_super_user"}, superUserAccessPolicy.PersistentCacheContexts())
}

// superUserAccessPolicy is SuperUserAccessPolicyTest's $this->accessPolicy.
var superUserAccessPolicy session.SuperUserAccessPolicy
