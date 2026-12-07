// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/EntityCreateAccessCheckTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"context"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// EntityCreateAccessCheckTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $cache_contexts_manager = $this->prophesize(CacheContextsManager::class);
//	  $cache_contexts_manager->assertValidTokens()->willReturn(TRUE);
//	  $cache_contexts_manager->reveal();
//	  $container = new Container();
//	  $container->set('cache_contexts_manager', $cache_contexts_manager);
//	  \Drupal::setContainer($container);
//
//	  $this->entityTypeManager = $this->createMock('Drupal\Core\Entity\EntityTypeManagerInterface');
//	}
func EntityCreateAccessCheckTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// The cache contexts manager service in the container has no Go counterpart: access
	// results do not validate cache context tokens against a container.
	entityCreateAccessCheckTest.entityTypeManager = &fcManager{handlers: map[string]map[string]any{}}
}

// EntityCreateAccessCheckTest_testAccess ports:
//
//	#[DataProvider('providerTestAccess')]
//	public function testAccess($entity_bundle, $requirement, $access, $expected, $expect_permission_context = TRUE): void {
//
//	  // Set up the access result objects for allowing or denying access.
//	  $access_result = $access ? AccessResult::allowed()->cachePerPermissions() : AccessResult::neutral()->cachePerPermissions();
//	  $expected_access_result = $expected ? AccessResult::allowed() : AccessResult::neutral();
//	  if ($expect_permission_context) {
//	    $expected_access_result->cachePerPermissions();
//	  }
//	  if (!$entity_bundle && !$expect_permission_context) {
//	    $expected_access_result->setReason("Could not find '{bundle_argument}' request argument, therefore cannot check create access.");
//	  }
//
//	  // Don't expect a call to the access control handler when we have a bundle
//	  // argument requirement but no bundle is provided.
//	  if ($entity_bundle || !str_contains($requirement, '{')) {
//	    $access_control_handler = $this->createMock('Drupal\Core\Entity\EntityAccessControlHandlerInterface');
//	    $access_control_handler->expects($this->once())
//	      ->method('createAccess')
//	      ->with($entity_bundle)
//	      ->willReturn($access_result);
//
//	    $this->entityTypeManager->expects($this->any())
//	      ->method('getAccessControlHandler')
//	      ->willReturn($access_control_handler);
//	  }
//
//	  $applies_check = new EntityCreateAccessCheck($this->entityTypeManager);
//
//	  $route = $this->getMockBuilder('Symfony\Component\Routing\Route')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $route->expects($this->any())
//	    ->method('getRequirement')
//	    ->with('_entity_create_access')
//	    ->willReturn($requirement);
//
//	  $raw_variables = new InputBag();
//	  if ($entity_bundle) {
//	    $raw_variables->set('bundle_argument', $entity_bundle);
//	  }
//
//	  $route_match = $this->createMock('Drupal\Core\Routing\RouteMatchInterface');
//	  $route_match->expects($this->any())
//	    ->method('getRawParameters')
//	    ->willReturn($raw_variables);
//
//	  $account = $this->createMock('Drupal\Core\Session\AccountInterface');
//	  $this->assertEquals($expected_access_result, $applies_check->access($route, $route_match, $account));
//	}
func EntityCreateAccessCheckTest_testAccess(t *testing.T, a testkit.Args) {
	entityBundle, requirement, hasAccess, expected := a.Str(0), a.Str(1), a.Bool(2), a.Bool(3)
	expectPermissionContext := true
	if a.Has(4) {
		expectPermissionContext = a.Bool(4)
	}
	m := entityCreateAccessCheckTest.entityTypeManager

	// Set up the access result objects for allowing or denying access.
	var accessResult *access.AccessResult
	if hasAccess {
		accessResult = access.Allowed().CachePerPermissions()
	} else {
		accessResult = access.Neutral().CachePerPermissions()
	}
	var expectedAccessResult *access.AccessResult
	if expected {
		expectedAccessResult = access.Allowed()
	} else {
		expectedAccessResult = access.Neutral()
	}
	if expectPermissionContext {
		expectedAccessResult.CachePerPermissions()
	}
	if entityBundle == "" && !expectPermissionContext {
		expectedAccessResult.SetReason("Could not find '{bundle_argument}' request argument, therefore cannot check create access.")
	}

	// Don't expect a call to the access control handler when we have a bundle argument
	// requirement but no bundle is provided.
	var handler *ecacAccessControlHandler
	if entityBundle != "" || !strings.Contains(requirement, "{") {
		handler = &ecacAccessControlHandler{result: accessResult}
		m.handlers["entity_test"] = map[string]any{"access": handler}
	}

	appliesCheck := entity.NewEntityCreateAccessCheck(m)

	route := &ecacRoute{requirement: requirement}

	rawVariables := phparray.New()
	if entityBundle != "" {
		rawVariables.Set("bundle_argument", entityBundle)
	}
	routeMatch := &eacRouteMatch{raw: rawVariables, params: phparray.New()}

	var account sdk.Account = &eacAccount{}
	got, err := appliesCheck.AccessRoute(context.Background(), route, routeMatch, account)
	assert.NoError(t, err)
	assert.Equal(t, access.Result(expectedAccessResult), got)
	if handler != nil {
		// expects($this->once())->method('createAccess')->with($entity_bundle)
		if assert.Equal(t, 1, len(handler.bundles)) {
			assert.Equal(t, entityBundle, handler.bundles[0])
		}
	}
}

// entityCreateAccessCheckTest holds the state setUp() builds.
var entityCreateAccessCheckTest struct {
	entityTypeManager *fcManager
}

// ecacAccessControlHandler is a mocked EntityAccessControlHandlerInterface whose
// createAccess() returns result and records the bundles it was asked about.
type ecacAccessControlHandler struct {
	result  access.Result
	bundles []string
}

func (h *ecacAccessControlHandler) Access(context.Context, entity.EntityInterface, string, sdk.Account) (access.Result, error) {
	return nil, nil
}

func (h *ecacAccessControlHandler) CreateAccess(_ context.Context, bundle string, _ sdk.Account, _ *phparray.Array) (access.Result, error) {
	h.bundles = append(h.bundles, bundle)
	return h.result, nil
}

func (h *ecacAccessControlHandler) ResetCache() {}

// ecacRoute is a mocked Route whose getRequirement('_entity_create_access') returns
// requirement. adapt: Go's access.Route exposes the requirements array, not
// getRequirement($key), so the with('_entity_create_access') constraint has no hook.
type ecacRoute struct {
	requirement string
}

func (r *ecacRoute) GetPath() string              { return "" }
func (r *ecacRoute) GetDefaults() *phparray.Array { return phparray.New() }
func (r *ecacRoute) GetOptions() *phparray.Array  { return phparray.New() }
func (r *ecacRoute) GetRequirements() *phparray.Array {
	return phparray.Of("_entity_create_access", r.requirement)
}
