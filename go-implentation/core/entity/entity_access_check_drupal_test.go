// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/EntityAccessCheckTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// EntityAccessCheckTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $cache_contexts_manager = $this->prophesize(CacheContextsManager::class)->reveal();
//	  $container = new Container();
//	  $container->set('cache_contexts_manager', $cache_contexts_manager);
//	  \Drupal::setContainer($container);
//	}
func EntityAccessCheckTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// The cache contexts manager service in the container has no Go counterpart: access
	// results do not validate cache context tokens against a container.
}

// EntityAccessCheckTest_testAccess ports:
//
//	public function testAccess(): void {
//	  $route = new Route('/foo/{var_name}', [], ['_entity_access' => 'var_name.update'], ['parameters' => ['var_name' => ['type' => 'entity:node']]]);
//	  /** @var \Drupal\Core\Session\AccountInterface $account */
//	  $account = $this->prophesize(AccountInterface::class)->reveal();
//
//	  /** @var \Drupal\node\NodeInterface|\Prophecy\Prophecy\ObjectProphecy $route_match */
//	  $node = $this->prophesize(NodeInterface::class);
//	  $node->access('update', $account, TRUE)->willReturn(AccessResult::allowed());
//	  $node = $node->reveal();
//
//	  /** @var \Drupal\Core\Routing\RouteMatchInterface|\Prophecy\Prophecy\ObjectProphecy $route_match */
//	  $route_match = $this->prophesize(RouteMatchInterface::class);
//	  $route_match->getRawParameters()->willReturn(new InputBag(['var_name' => 1]));
//	  $route_match->getParameters()->willReturn(new ParameterBag(['var_name' => $node]));
//	  $route_match = $route_match->reveal();
//
//	  $access_check = new EntityAccessCheck();
//	  $this->assertEquals(AccessResult::allowed(), $access_check->access($route, $route_match, $account));
//	}
func EntityAccessCheckTest_testAccess(t *testing.T) {
	route := eacRoute("/foo/{var_name}", "entity:node")
	var account sdk.Account = &eacAccount{}
	node := &eacEntity{result: access.Allowed()}
	routeMatch := &eacRouteMatch{
		raw:    phparray.Of("var_name", 1),
		params: phparray.Of("var_name", node),
	}
	got, err := entity.EntityAccessCheck{}.AccessRoute(context.Background(), route, routeMatch, account)
	assert.NoError(t, err)
	assert.Equal(t, access.Result(access.Allowed()), got)
	node.assertCalled(t, "update", account)
}

// EntityAccessCheckTest_testAccessWithTypePlaceholder ports:
//
//	public function testAccessWithTypePlaceholder(): void {
//	  $route = new Route('/foo/{entity_type}/{var_name}', [], ['_entity_access' => 'var_name.update'], ['parameters' => ['var_name' => ['type' => 'entity:{entity_type}']]]);
//	  /** @var \Drupal\Core\Session\AccountInterface $account */
//	  $account = $this->prophesize(AccountInterface::class)->reveal();
//
//	  /** @var \Drupal\node\NodeInterface|\Prophecy\Prophecy\ObjectProphecy $node */
//	  $node = $this->prophesize(NodeInterface::class);
//	  $node->access('update', $account, TRUE)->willReturn(AccessResult::allowed());
//	  $node = $node->reveal();
//
//	  /** @var \Drupal\Core\Routing\RouteMatchInterface|\Prophecy\Prophecy\ObjectProphecy $route_match */
//	  $route_match = $this->createRouteMatchForObject($node);
//
//	  $access_check = new EntityAccessCheck();
//	  $this->assertEquals(AccessResult::allowed(), $access_check->access($route, $route_match, $account));
//	}
func EntityAccessCheckTest_testAccessWithTypePlaceholder(t *testing.T) {
	route := eacRoute("/foo/{entity_type}/{var_name}", "entity:{entity_type}")
	var account sdk.Account = &eacAccount{}
	node := &eacEntity{result: access.Allowed()}
	routeMatch := eacRouteMatchForObject(node)
	got, err := entity.EntityAccessCheck{}.AccessRoute(context.Background(), route, routeMatch, account)
	assert.NoError(t, err)
	assert.Equal(t, access.Result(access.Allowed()), got)
	node.assertCalled(t, "update", account)
}

// EntityAccessCheckTest_testAccessWithDifferentRouteParameters ports:
//
//	public function testAccessWithDifferentRouteParameters(): void {
//	  $route = new Route(
//	    '/foo/{var_name}',
//	    [],
//	    ['_entity_access' => 'var_name.update'],
//	    ['parameters' => ['var_name' => ['type' => 'entity:node']]]
//	  );
//	  /** @var \Drupal\Core\Session\AccountInterface $account */
//	  $account = $this->prophesize(AccountInterface::class)->reveal();
//	  $access_check = new EntityAccessCheck();
//
//	  // Confirm an EntityInterface route parameter's ::access() is called.
//	  /** @var \Drupal\Core\Entity\EntityInterface|\Prophecy\Prophecy\ObjectProphecy $node */
//	  $node = $this->prophesize(EntityInterface::class);
//	  $node->access('update', $account, TRUE)->willReturn(AccessResult::allowed());
//	  $route_match = $this->createRouteMatchForObject($node->reveal());
//	  $this->assertEquals(AccessResult::allowed(), $access_check->access($route, $route_match, $account));
//
//	  // AccessibleInterface is not entity-like: ::access() should not be called.
//	  /** @var \Drupal\Core\Access\AccessibleInterface|\Prophecy\Prophecy\ObjectProphecy $node */
//	  $node = $this->prophesize(AccessibleInterface::class);
//	  $node->access('update', $account, TRUE)->willReturn(AccessResult::allowed());
//	  $route_match = $this->createRouteMatchForObject($node->reveal());
//	  $this->assertEquals(AccessResult::neutral(), $access_check->access($route, $route_match, $account));
//	}
func EntityAccessCheckTest_testAccessWithDifferentRouteParameters(t *testing.T) {
	route := eacRoute("/foo/{var_name}", "entity:node")
	var account sdk.Account = &eacAccount{}
	accessCheck := entity.EntityAccessCheck{}

	// Confirm an EntityInterface route parameter's ::access() is called.
	node := &eacEntity{result: access.Allowed()}
	got, err := accessCheck.AccessRoute(context.Background(), route, eacRouteMatchForObject(node), account)
	assert.NoError(t, err)
	assert.Equal(t, access.Result(access.Allowed()), got)
	node.assertCalled(t, "update", account)

	// AccessibleInterface is not entity-like: ::access() should not be called.
	accessible := &eacAccessible{}
	got, err = accessCheck.AccessRoute(context.Background(), route, eacRouteMatchForObject(accessible), account)
	assert.NoError(t, err)
	assert.Equal(t, access.Result(access.Neutral()), got)
	assert.Equal(t, 0, accessible.calls)
}

// eacRoute is new Route($path, [], ['_entity_access' => 'var_name.update'],
// ['parameters' => ['var_name' => ['type' => $type]]]).
func eacRoute(path, typ string) *routing.Route {
	r := routing.NewRoute(path)
	r.SetRequirements(phparray.Of("_entity_access", "var_name.update"))
	r.SetOption("parameters", phparray.Of("var_name", phparray.Of("type", typ)))
	return r
}

// eacAccount is a prophesized AccountInterface.
type eacAccount struct{ sdk.Account }

// eacEntity is a prophesized EntityInterface (or NodeInterface) whose access('update',
// $account, TRUE) returns result.
type eacEntity struct {
	entity.EntityInterface
	result access.Result
	calls  []string
	acct   []sdk.Account
}

func (e *eacEntity) Access(_ context.Context, operation string, account sdk.Account) (access.Result, error) {
	e.calls = append(e.calls, operation)
	e.acct = append(e.acct, account)
	if operation == "update" {
		return e.result, nil
	}
	return nil, nil
}

// assertCalled checks the prophecy: access($operation, $account, TRUE) was called.
func (e *eacEntity) assertCalled(t *testing.T, operation string, account sdk.Account) {
	t.Helper()
	if assert.Equal(t, 1, len(e.calls)) {
		assert.Equal(t, operation, e.calls[0])
		assert.True(t, e.acct[0] == account, "access() received the account")
	}
}

// eacAccessible is a prophesized AccessibleInterface.
type eacAccessible struct{ calls int }

func (a *eacAccessible) Access(context.Context, string, sdk.Account) access.Result {
	a.calls++
	return access.Allowed()
}

var _ access.Accessible = (*eacAccessible)(nil)

// eacRouteMatch is a prophesized RouteMatchInterface.
type eacRouteMatch struct{ raw, params *phparray.Array }

func (m *eacRouteMatch) Parameters() *phparray.Array    { return m.params }
func (m *eacRouteMatch) RawParameters() *phparray.Array { return m.raw }

// eacRouteMatchForObject is createRouteMatchForObject().
func eacRouteMatchForObject(object any) *eacRouteMatch {
	return &eacRouteMatch{
		raw:    phparray.Of("entity_type", "node", "var_name", 1),
		params: phparray.Of("entity_type", "node", "var_name", object),
	}
}
