// Ported from Drupal 11.4.14 core/modules/user/tests/src/Unit/PermissionAccessCheckTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package user_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PermissionAccessCheckTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->container = new ContainerBuilder();
//	  $cache_contexts_manager = $this->prophesize(CacheContextsManager::class);
//	  $cache_contexts_manager->assertValidTokens()->willReturn(TRUE);
//	  $cache_contexts_manager->reveal();
//	  $this->container->set('cache_contexts_manager', $cache_contexts_manager);
//	  \Drupal::setContainer($this->container);
//
//	  $this->accessCheck = new PermissionAccessCheck();
//	}
func PermissionAccessCheckTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: no container; the cache contexts manager that validates the contexts has
	// nothing to do in Go.
	permissionAccessCheck = user.PermissionAccessCheck{}
}

var permissionAccessCheck user.PermissionAccessCheck

// PermissionAccessCheckTest_testAccess ports:
//
//	#[DataProvider('providerTestAccess')]
//	public function testAccess($requirements, $access, array $contexts = [], $message = ''): void {
//	  $access_result = AccessResult::allowedIf($access)->addCacheContexts($contexts);
//	  if (!empty($message)) {
//	    $access_result->setReason($message);
//	  }
//	  $user = $this->createStub(AccountInterface::class);
//	  $user
//	    ->method('hasPermission')
//	    ->willReturnMap([
//	      ['allowed', TRUE],
//	      ['denied', FALSE],
//	      ['other', FALSE],
//	    ]);
//	  $route = new Route('', [], $requirements);
//
//	  $this->assertEquals($access_result, $this->accessCheck->access($route, $user));
//	}
func PermissionAccessCheckTest_testAccess(t *testing.T, a testkit.Args) {
	requirements, accessible, contexts, message := testkit.ToArray(a.Get(0, nil)), a.Bool(1), a.Strings(2), a.Str(3)
	accessResult := access.AllowedIf(accessible).AddCacheContexts(contexts)
	if message != "" {
		accessResult.SetReason(message)
	}
	u := &permissionStub{permissions: map[string]bool{"allowed": true, "denied": false, "other": false}}
	route := &routing.Route{Path: "", Requirements: requirements}

	got := permissionAccessCheck.AccessRoute(route, u)
	assert.Equal(t, accessResult.Kind(), got.Kind(), "class")
	assert.Equal(t, accessResult.Reason(), got.Reason(), "reason")
	assert.Equal(t, accessResult.CacheContexts(), got.CacheContexts(), "cache contexts")
	assert.Equal(t, accessResult.CacheTags(), got.CacheTags(), "cache tags")
	assert.Equal(t, accessResult.CacheMaxAge(), got.CacheMaxAge(), "max-age")
}

// permissionStub is the AccountInterface stub: hasPermission() answers from a map.
type permissionStub struct{ permissions map[string]bool }

func (s *permissionStub) ID() int64                   { return 0 }
func (s *permissionStub) Roles() []string             { return nil }
func (s *permissionStub) IsAuthenticated() bool       { return false }
func (s *permissionStub) HasPermission(p string) bool { return s.permissions[p] }
func (s *permissionStub) DisplayName() string         { return "" }
