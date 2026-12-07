// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Session/UserRolesAccessPolicyTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package session_test

import (
	"context"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UserRolesAccessPolicyTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->entityTypeManager = $this->prophesize(EntityTypeManagerInterface::class);
//	  $this->accessPolicy = new UserRolesAccessPolicy($this->entityTypeManager->reveal());
//
//	  $cache_context_manager = $this->prophesize(CacheContextsManager::class);
//	  $cache_context_manager->assertValidTokens(Argument::any())->willReturn(TRUE);
//
//	  $container = $this->prophesize(ContainerInterface::class);
//	  $container->get('cache_contexts_manager')->willReturn($cache_context_manager->reveal());
//	  \Drupal::setContainer($container->reveal());
//	}
func UserRolesAccessPolicyTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: the entity type manager's user_role storage is a session.RoleLoader.
	userRolesStorage = &fakeRoleStorage{}
	userRolesAccessPolicy = session.NewUserRolesAccessPolicy(userRolesStorage)
	// adapt: the container with a mocked cache_contexts_manager is not needed; Go's
	// cache.MergeContexts does not validate the contexts.
}

// UserRolesAccessPolicyTest_testApplies ports:
//
//	public function testApplies(): void {
//	  $this->assertTrue($this->accessPolicy->applies(AccessPolicyInterface::SCOPE_DRUPAL));
//	  $this->assertFalse($this->accessPolicy->applies('another scope'));
//	  $this->assertFalse($this->accessPolicy->applies($this->randomString()));
//	}
func UserRolesAccessPolicyTest_testApplies(t *testing.T) {
	assert.True(t, userRolesAccessPolicy.Applies(session.ScopeDrupal))
	assert.False(t, userRolesAccessPolicy.Applies("another scope"))
	assert.False(t, userRolesAccessPolicy.Applies(testkit.RandomString(t, 8)))
}

// UserRolesAccessPolicyTest_testCalculatePermissions ports:
//
//	#[DataProvider('calculatePermissionsProvider')]
//	public function testCalculatePermissions(array $roles, bool $expect_admin_rights): void {
//	  $account = $this->prophesize(AccountInterface::class);
//	  $account->getRoles()->willReturn(array_keys($roles));
//
//	  $total_permissions = $cache_tags = $mocked_roles = [];
//	  foreach ($roles as $role_id => $role) {
//	    $total_permissions = array_merge($total_permissions, $role['permissions']);
//	    $cache_tags[] = "config:user.role.$role_id";
//
//	    $mocked_role = $this->prophesize(RoleInterface::class);
//	    $mocked_role->getPermissions()->willReturn($role['permissions']);
//	    $mocked_role->isAdmin()->willReturn($role['is_admin']);
//	    $mocked_role->getCacheTags()->willReturn(["config:user.role.$role_id"]);
//	    $mocked_role->getCacheContexts()->willReturn([]);
//	    $mocked_role->getCacheMaxAge()->willReturn(Cache::PERMANENT);
//	    $mocked_roles[$role_id] = $mocked_role->reveal();
//	  }
//
//	  $role_storage = $this->prophesize(RoleStorageInterface::class);
//	  $role_storage->loadMultiple(array_keys($roles))->willReturn($mocked_roles);
//	  $this->entityTypeManager->getStorage('user_role')->willReturn($role_storage->reveal());
//
//	  $calculated_permissions = $this->accessPolicy->calculatePermissions($account->reveal(), AccessPolicyInterface::SCOPE_DRUPAL);
//
//	  if (!empty($roles)) {
//	    $this->assertCount(1, $calculated_permissions->getItems(), 'Only one calculated permissions item was added.');
//	    $item = $calculated_permissions->getItem();
//
//	    if ($expect_admin_rights) {
//	      $this->assertSame([], $item->getPermissions());
//	      $this->assertTrue($item->isAdmin());
//	    }
//	    else {
//	      $this->assertSame($total_permissions, $item->getPermissions());
//	      $this->assertFalse($item->isAdmin());
//	    }
//	  }
//
//	  $this->assertSame($cache_tags, $calculated_permissions->getCacheTags());
//	  $this->assertSame(['user.roles'], $calculated_permissions->getCacheContexts());
//	  $this->assertSame(Cache::PERMANENT, $calculated_permissions->getCacheMaxAge());
//	}
func UserRolesAccessPolicyTest_testCalculatePermissions(t *testing.T, a testkit.Args) {
	roles, expectAdminRights := testkit.ToMap(a.Get(0, nil)), a.Bool(1)
	roleIDs := []string{}
	for _, p := range roles {
		roleIDs = append(roleIDs, testkit.ToStr(p.Key))
	}
	account := &permAccount{roles: roleIDs}

	totalPermissions, cacheTags := []string{}, []string{}
	mockedRoles := []session.Role{}
	for _, p := range roles {
		roleID, role := testkit.ToStr(p.Key), testkit.ToMap(p.Value)
		totalPermissions = append(totalPermissions, testkit.ToStrings(role.Get("permissions"))...)
		cacheTags = append(cacheTags, "config:user.role."+roleID)

		mockedRoles = append(mockedRoles, &fakeRole{
			permissions: testkit.ToStrings(role.Get("permissions")),
			isAdmin:     testkit.ToBool(role.Get("is_admin")),
			tags:        []string{"config:user.role." + roleID},
		})
	}
	userRolesStorage.ids = roleIDs
	userRolesStorage.roles = mockedRoles

	calculatedPermissions, err := userRolesAccessPolicy.CalculatePermissions(context.Background(), account, session.ScopeDrupal)
	if !assert.NoError(t, err) {
		return
	}

	if len(roles) > 0 {
		assert.Len(t, 1, calculatedPermissions.Items(), "Only one calculated permissions item was added.")
		item := calculatedPermissions.Item(session.ScopeDrupal, session.ScopeDrupal)
		if assert.True(t, item != nil) {
			if expectAdminRights {
				assert.Same(t, []string{}, item.Permissions())
				assert.True(t, item.IsAdmin())
			} else {
				assert.Same(t, totalPermissions, item.Permissions())
				assert.False(t, item.IsAdmin())
			}
		}
	}

	assert.Same(t, cacheTags, calculatedPermissions.CacheTags())
	assert.Same(t, []string{"user.roles"}, calculatedPermissions.CacheContexts())
	assert.Same(t, cache.Permanent, calculatedPermissions.CacheMaxAge())
}

// UserRolesAccessPolicyTest_testAlterPermissions ports:
//
//	public function testAlterPermissions(): void {
//	  $account = $this->prophesize(AccountInterface::class);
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
func UserRolesAccessPolicyTest_testAlterPermissions(t *testing.T) {
	account := &permAccount{}

	calculatedPermissions := session.NewRefinableCalculatedPermissions()
	calculatedPermissions.AddItem(session.NewDrupalPermissionsItem([]string{"foo"}, false), false)
	calculatedPermissions.AddCacheTags([]string{"bar"})
	calculatedPermissions.AddCacheContexts([]string{"baz"})

	assert.NoError(t, userRolesAccessPolicy.AlterPermissions(context.Background(), account, session.ScopeDrupal, calculatedPermissions))
	assert.Same(t, []string{"foo"}, calculatedPermissions.Item(session.ScopeDrupal, session.ScopeDrupal).Permissions())
	assert.Same(t, []string{"bar"}, calculatedPermissions.CacheTags())
	assert.Same(t, []string{"baz"}, calculatedPermissions.CacheContexts())
}

// UserRolesAccessPolicyTest_testGetPersistentCacheContexts ports:
//
//	public function testGetPersistentCacheContexts(): void {
//	  $this->assertSame(['user.roles'], $this->accessPolicy->getPersistentCacheContexts(AccessPolicyInterface::SCOPE_DRUPAL));
//	}
func UserRolesAccessPolicyTest_testGetPersistentCacheContexts(t *testing.T) {
	// adapt: PHP passes a scope that getPersistentCacheContexts() does not take.
	assert.Same(t, []string{"user.roles"}, userRolesAccessPolicy.PersistentCacheContexts())
}

// userRolesAccessPolicy and userRolesStorage are UserRolesAccessPolicyTest's
// $this->accessPolicy and the role storage its entity type manager returns.
var (
	userRolesAccessPolicy *session.UserRolesAccessPolicy
	userRolesStorage      *fakeRoleStorage
)

// fakeRoleStorage is the prophecy of RoleStorageInterface: loadMultiple() of exactly ids
// returns roles (any other argument returns NULL, here nothing).
type fakeRoleStorage struct {
	ids   []string
	roles []session.Role
}

func (s *fakeRoleStorage) LoadRoles(_ context.Context, ids []string) ([]session.Role, error) {
	if slices.Equal(ids, s.ids) {
		return s.roles, nil
	}
	return nil, nil
}

// fakeRole is the prophecy of RoleInterface.
type fakeRole struct {
	permissions []string
	isAdmin     bool
	tags        []string
}

func (r *fakeRole) Permissions() []string   { return r.permissions }
func (r *fakeRole) IsAdmin() bool           { return r.isAdmin }
func (r *fakeRole) CacheTags() []string     { return r.tags }
func (r *fakeRole) CacheContexts() []string { return []string{} }
func (r *fakeRole) CacheMaxAge() int        { return cache.Permanent }
