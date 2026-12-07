// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Access/AccessManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package access_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// AccessManagerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->container = new ContainerBuilder();
//	  $cache_contexts_manager = $this->prophesize(CacheContextsManager::class)->reveal();
//	  $this->container->set('cache_contexts_manager', $cache_contexts_manager);
//	  $this->container->setParameter('dynamic_access_check_services', []);
//	  \Drupal::setContainer($this->container);
//
//	  $this->routeCollection = new RouteCollection();
//	  $this->routeCollection->add('test_route_1', new Route('/test-route-1'));
//	  $this->routeCollection->add('test_route_2', new Route('/test-route-2', [], ['_access' => 'TRUE']));
//	  $this->routeCollection->add('test_route_3', new Route('/test-route-3', [], ['_access' => 'FALSE']));
//	  $this->routeCollection->add('test_route_4', new Route('/test-route-4/{value}', [], ['_access' => 'TRUE']));
//
//	  $this->routeProvider = $this->createMock('Drupal\Core\Routing\RouteProviderInterface');
//	  $map = [];
//	  foreach ($this->routeCollection->all() as $name => $route) {
//	    $map[] = [$name, $route];
//	  }
//	  $map[] = ['test_route_4', $this->routeCollection->get('test_route_4')];
//	  $this->routeProvider->expects($this->any())
//	    ->method('getRouteByName')
//	    ->willReturnMap($map);
//
//	  $this->paramConverter = $this->createMock('Drupal\Core\ParamConverter\ParamConverterManagerInterface');
//
//	  $this->account = $this->createMock('Drupal\Core\Session\AccountInterface');
//	  $this->currentUser = $this->createMock('Drupal\Core\Session\AccountInterface');
//	  $this->argumentsResolverFactory = $this->createMock('Drupal\Core\Access\AccessArgumentsResolverFactoryInterface');
//	  $this->checkProvider = new CheckProvider([], $this->container);
//
//	  $this->accessManager = new AccessManager($this->routeProvider, $this->paramConverter, $this->argumentsResolverFactory, $this->currentUser, $this->checkProvider);
//	}
func AccessManagerTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: no container; check services are registered with the CheckProvider directly,
	// and the cache_contexts_manager is not needed.

	amRouteCollection = newRouteCollection()
	amRouteCollection.add("test_route_1", newRoute("/test-route-1", nil, nil, nil))
	amRouteCollection.add("test_route_2", newRoute("/test-route-2", nil, phparray.Of("_access", "TRUE"), nil))
	amRouteCollection.add("test_route_3", newRoute("/test-route-3", nil, phparray.Of("_access", "FALSE"), nil))
	amRouteCollection.add("test_route_4", newRoute("/test-route-4/{value}", nil, phparray.Of("_access", "TRUE"), nil))

	amRouteProvider = &fakeRouteProvider{routes: map[string]*testRoute{}}
	for _, name := range amRouteCollection.names {
		amRouteProvider.routes[name] = amRouteCollection.get(name)
	}

	amParamConverter = &fakeParamConverter{t: t}

	amAccount = &testAccount{id: 2}
	amCurrentUser = &testAccount{id: 3}
	amArgumentsResolverFactory = &fakeArgumentsResolverFactory{}
	amCheckProvider = access.NewCheckProvider(nil)

	amAccessManager = access.NewManager(amRouteProvider, amParamConverter, amArgumentsResolverFactory, amCurrentUser, amCheckProvider)
}

// AccessManagerTest_testSetChecks ports:
//
//	public function testSetChecks(): void {
//	  // Check setChecks without any access checker defined yet.
//	  $this->checkProvider->setChecks($this->routeCollection);
//
//	  foreach ($this->routeCollection->all() as $route) {
//	    $this->assertNull($route->getOption('_access_checks'));
//	  }
//
//	  $this->setupAccessChecker();
//
//	  $this->checkProvider->setChecks($this->routeCollection);
//
//	  $this->assertNull($this->routeCollection->get('test_route_1')->getOption('_access_checks'));
//	  $this->assertEquals(['test_access_default'], $this->routeCollection->get('test_route_2')->getOption('_access_checks'));
//	  $this->assertEquals(['test_access_default'], $this->routeCollection->get('test_route_3')->getOption('_access_checks'));
//	}
func AccessManagerTest_testSetChecks(t *testing.T) {
	// Check setChecks without any access checker defined yet.
	assert.NoError(t, amCheckProvider.SetChecks(amRouteCollection.all()))

	for _, name := range amRouteCollection.names {
		assert.Nil(t, amRouteCollection.get(name).option("_access_checks"))
	}

	setupAccessChecker()

	assert.NoError(t, amCheckProvider.SetChecks(amRouteCollection.all()))

	assert.Nil(t, amRouteCollection.get("test_route_1").option("_access_checks"))
	assert.Equal(t, any(phparray.List("test_access_default")), amRouteCollection.get("test_route_2").option("_access_checks"))
	assert.Equal(t, any(phparray.List("test_access_default")), amRouteCollection.get("test_route_3").option("_access_checks"))
}

// AccessManagerTest_testSetChecksWithDynamicAccessChecker ports:
//
//	public function testSetChecksWithDynamicAccessChecker(): void {
//	  // Setup the dynamic access checker.
//	  $access_check = $this->createMock('Drupal\Tests\Core\Access\TestAccessCheckInterface');
//	  $this->container->set('test_access', $access_check);
//	  $this->checkProvider = new CheckProvider(['test_access'], $this->container);
//	  $this->checkProvider->addCheckService('test_access', 'access');
//
//	  // Setup the access manager.
//	  $this->accessManager = new AccessManager($this->routeProvider, $this->paramConverter, $this->argumentsResolverFactory, $this->currentUser, $this->checkProvider);
//
//	  $route = new Route('/test-path', [], ['_foo' => '1', '_bar' => '1']);
//	  $route2 = new Route('/test-path', [], ['_foo' => '1', '_bar' => '2']);
//	  $collection = new RouteCollection();
//	  $collection->add('test_route', $route);
//	  $collection->add('test_route2', $route2);
//
//	  $access_check->expects($this->exactly(2))
//	    ->method('applies')
//	    ->with($this->isInstanceOf('Symfony\Component\Routing\Route'))
//	    ->willReturnCallback(function (Route $route) {
//	      return $route->getRequirement('_bar') == 2;
//	    });
//
//	  $this->checkProvider->setChecks($collection);
//	  $this->assertEmpty($route->getOption('_access_checks'));
//	  $this->assertEquals(['test_access'], $route2->getOption('_access_checks'));
//	}
func AccessManagerTest_testSetChecksWithDynamicAccessChecker(t *testing.T) {
	// Setup the dynamic access checker.
	accessCheck := &testAccessCheck{}
	amCheckProvider = access.NewCheckProvider([]string{"test_access"})
	amCheckProvider.AddCheckService("test_access", accessCheck, nil, false)

	// Setup the access manager.
	amAccessManager = access.NewManager(amRouteProvider, amParamConverter, amArgumentsResolverFactory, amCurrentUser, amCheckProvider)

	route := newRoute("/test-path", nil, phparray.Of("_foo", "1", "_bar", "1"), nil)
	route2 := newRoute("/test-path", nil, phparray.Of("_foo", "1", "_bar", "2"), nil)
	collection := newRouteCollection()
	collection.add("test_route", route)
	collection.add("test_route2", route2)

	accessCheck.applies = func(route access.Route) bool {
		v, _ := route.GetRequirements().Get("_bar")
		return phparray.LooseEqual(v, int64(2))
	}

	assert.NoError(t, amCheckProvider.SetChecks(collection.all()))
	// expects($this->exactly(2))->method('applies').
	assert.Equal(t, 2, accessCheck.appliesCalls, "applies() calls")
	assert.Nil(t, route.option("_access_checks"))
	assert.Equal(t, any(phparray.List("test_access")), route2.option("_access_checks"))
}

// AccessManagerTest_testCheck ports:
//
//	public function testCheck(): void {
//	  $route_matches = [];
//
//	  // Construct route match objects.
//	  foreach ($this->routeCollection->all() as $route_name => $route) {
//	    $route_matches[$route_name] = new RouteMatch($route_name, $route, [], []);
//	  }
//
//	  // Check route access without any access checker defined yet.
//	  foreach ($route_matches as $route_match) {
//	    $this->assertEquals(FALSE, $this->accessManager->check($route_match, $this->account));
//	    $this->assertEquals(AccessResult::neutral(), $this->accessManager->check($route_match, $this->account, NULL, TRUE));
//	  }
//
//	  $this->setupAccessChecker();
//
//	  // An access checker got setup, but the routes haven't been setup using
//	  // setChecks.
//	  foreach ($route_matches as $route_match) {
//	    $this->assertEquals(FALSE, $this->accessManager->check($route_match, $this->account));
//	    $this->assertEquals(AccessResult::neutral(), $this->accessManager->check($route_match, $this->account, NULL, TRUE));
//	  }
//
//	  // Now applicable access checks have been saved on each route object.
//	  $this->checkProvider->setChecks($this->routeCollection);
//	  $this->setupAccessArgumentsResolverFactory();
//
//	  $this->assertEquals(FALSE, $this->accessManager->check($route_matches['test_route_1'], $this->account));
//	  $this->assertEquals(TRUE, $this->accessManager->check($route_matches['test_route_2'], $this->account));
//	  $this->assertEquals(FALSE, $this->accessManager->check($route_matches['test_route_3'], $this->account));
//	  $this->assertEquals(TRUE, $this->accessManager->check($route_matches['test_route_4'], $this->account));
//	  $this->assertEquals(AccessResult::neutral(), $this->accessManager->check($route_matches['test_route_1'], $this->account, NULL, TRUE));
//	  $this->assertEquals(AccessResult::allowed(), $this->accessManager->check($route_matches['test_route_2'], $this->account, NULL, TRUE));
//	  $this->assertEquals(AccessResult::forbidden(), $this->accessManager->check($route_matches['test_route_3'], $this->account, NULL, TRUE));
//	  $this->assertEquals(AccessResult::allowed(), $this->accessManager->check($route_matches['test_route_4'], $this->account, NULL, TRUE));
//	}
func AccessManagerTest_testCheck(t *testing.T) {
	routeMatches := map[string]*access.RouteMatch{}
	// Construct route match objects.
	for _, name := range amRouteCollection.names {
		routeMatches[name] = access.NewRouteMatch(name, amRouteCollection.get(name), phparray.New(), phparray.New())
	}

	// Check route access without any access checker defined yet.
	for _, name := range amRouteCollection.names {
		r := amCheck(t, amAccessManager, routeMatches[name], amAccount)
		assert.Equal(t, false, r.IsAllowed())
		assertResultEquals(t, access.Neutral(), r)
	}

	setupAccessChecker()

	// An access checker got setup, but the routes haven't been setup using setChecks.
	for _, name := range amRouteCollection.names {
		r := amCheck(t, amAccessManager, routeMatches[name], amAccount)
		assert.Equal(t, false, r.IsAllowed())
		assertResultEquals(t, access.Neutral(), r)
	}

	// Now applicable access checks have been saved on each route object.
	assert.NoError(t, amCheckProvider.SetChecks(amRouteCollection.all()))
	setupAccessArgumentsResolverFactory()

	assert.Equal(t, false, amCheck(t, amAccessManager, routeMatches["test_route_1"], amAccount).IsAllowed())
	assert.Equal(t, true, amCheck(t, amAccessManager, routeMatches["test_route_2"], amAccount).IsAllowed())
	assert.Equal(t, false, amCheck(t, amAccessManager, routeMatches["test_route_3"], amAccount).IsAllowed())
	assert.Equal(t, true, amCheck(t, amAccessManager, routeMatches["test_route_4"], amAccount).IsAllowed())
	assertResultEquals(t, access.Neutral(), amCheck(t, amAccessManager, routeMatches["test_route_1"], amAccount))
	assertResultEquals(t, access.Allowed(), amCheck(t, amAccessManager, routeMatches["test_route_2"], amAccount))
	assertResultEquals(t, access.Forbidden(), amCheck(t, amAccessManager, routeMatches["test_route_3"], amAccount))
	assertResultEquals(t, access.Allowed(), amCheck(t, amAccessManager, routeMatches["test_route_4"], amAccount))
}

// AccessManagerTest_testCheckWithNullAccount ports:
//
//	public function testCheckWithNullAccount(): void {
//	  $this->setupAccessChecker();
//	  $this->checkProvider->setChecks($this->routeCollection);
//
//	  $route = $this->routeCollection->get('test_route_2');
//	  $route_match = new RouteMatch('test_route_2', $route, [], []);
//
//	  // Asserts that the current user is passed to the access arguments resolver
//	  // factory.
//	  $this->setupAccessArgumentsResolverFactory()
//	    ->with($route_match, $this->currentUser, NULL);
//
//	  $this->assertTrue($this->accessManager->check($route_match));
//	}
func AccessManagerTest_testCheckWithNullAccount(t *testing.T) {
	setupAccessChecker()
	assert.NoError(t, amCheckProvider.SetChecks(amRouteCollection.all()))

	route := amRouteCollection.get("test_route_2")
	routeMatch := access.NewRouteMatch("test_route_2", route, phparray.New(), phparray.New())

	// Asserts that the current user is passed to the access arguments resolver factory.
	factory := setupAccessArgumentsResolverFactory()

	assert.True(t, amCheck(t, amAccessManager, routeMatch, nil).IsAllowed())
	// ->with($route_match, $this->currentUser, NULL).
	for _, c := range factory.calls {
		assert.True(t, c.routeMatch == routeMatch, "route match argument")
		assert.True(t, c.account == sdk.Account(amCurrentUser), "account argument is the current user")
		assert.True(t, c.request == nil, "request argument is NULL")
	}
}

// AccessManagerTest_testCheckConjunctions ports:
//
//	#[DataProvider('providerTestCheckConjunctions')]
//	public function testCheckConjunctions($name, $condition_one, $condition_two, $expected_access): void {
//	  $this->setupAccessChecker();
//	  $this->container->register('test_access_defined', DefinedTestAccessCheck::class);
//	  $this->checkProvider->addCheckService('test_access_defined', 'access', ['_test_access']);
//
//	  $route_collection = new RouteCollection();
//	  // Setup a test route for each access configuration.
//	  $requirements = [
//	    '_access' => $condition_one,
//	    '_test_access' => $condition_two,
//	  ];
//	  $route = new Route($name, [], $requirements);
//	  $route_collection->add($name, $route);
//
//	  $this->checkProvider->setChecks($route_collection);
//	  $this->setupAccessArgumentsResolverFactory();
//
//	  $route_match = new RouteMatch($name, $route, [], []);
//	  $this->assertEquals($expected_access->isAllowed(), $this->accessManager->check($route_match, $this->account));
//	  $this->assertEquals($expected_access, $this->accessManager->check($route_match, $this->account, NULL, TRUE));
//	}
func AccessManagerTest_testCheckConjunctions(t *testing.T, a testkit.Args) {
	name, conditionOne, conditionTwo := a.Str(0), a.Str(1), a.Str(2)
	var expectedAccess *access.AccessResult
	switch a.Get(3, nil).(testkit.PHP).Source {
	case "AccessResult::allowed()":
		expectedAccess = access.Allowed()
	case "AccessResult::neutral()":
		expectedAccess = access.Neutral()
	case "AccessResult::forbidden()":
		expectedAccess = access.Forbidden()
	}

	setupAccessChecker()
	amCheckProvider.AddCheckService("test_access_defined", definedTestAccessCheck, []string{"_test_access"}, false)

	collection := newRouteCollection()
	// Setup a test route for each access configuration.
	requirements := phparray.Of(
		"_access", conditionOne,
		"_test_access", conditionTwo,
	)
	route := newRoute(name, nil, requirements, nil)
	collection.add(name, route)

	assert.NoError(t, amCheckProvider.SetChecks(collection.all()))
	setupAccessArgumentsResolverFactory()

	routeMatch := access.NewRouteMatch(name, route, phparray.New(), phparray.New())
	assert.Equal(t, expectedAccess.IsAllowed(), amCheck(t, amAccessManager, routeMatch, amAccount).IsAllowed())
	assertResultEquals(t, expectedAccess, amCheck(t, amAccessManager, routeMatch, amAccount))
}

// AccessManagerTest_testCheckNamedRoute ports:
//
//	public function testCheckNamedRoute(): void {
//	  $this->setupAccessChecker();
//	  $this->checkProvider->setChecks($this->routeCollection);
//	  $this->setupAccessArgumentsResolverFactory();
//
//	  $this->paramConverter->expects($this->exactly(4))
//	    ->method('convert')
//	    ->willReturnMap([
//	      [
//	        [
//	          RouteObjectInterface::ROUTE_NAME => 'test_route_2',
//	          RouteObjectInterface::ROUTE_OBJECT => $this->routeCollection->get('test_route_2'),
//	        ],
//	        [],
//	      ],
//	      [
//	        [
//	          'value' => 'example',
//	          RouteObjectInterface::ROUTE_NAME => 'test_route_4',
//	          RouteObjectInterface::ROUTE_OBJECT => $this->routeCollection->get('test_route_4'),
//	        ],
//	        ['value' => 'example'],
//	      ],
//	    ]);
//
//	  // Tests the access with routes with parameters without given request.
//	  $this->assertEquals(TRUE, $this->accessManager->checkNamedRoute('test_route_2', [], $this->account));
//	  $this->assertEquals(AccessResult::allowed(), $this->accessManager->checkNamedRoute('test_route_2', [], $this->account, TRUE));
//	  $this->assertEquals(TRUE, $this->accessManager->checkNamedRoute('test_route_4', ['value' => 'example'], $this->account));
//	  $this->assertEquals(AccessResult::allowed(), $this->accessManager->checkNamedRoute('test_route_4', ['value' => 'example'], $this->account, TRUE));
//	}
func AccessManagerTest_testCheckNamedRoute(t *testing.T) {
	setupAccessChecker()
	assert.NoError(t, amCheckProvider.SetChecks(amRouteCollection.all()))
	setupAccessArgumentsResolverFactory()

	amParamConverter.rows = [][2]*phparray.Array{
		{
			phparray.Of(
				access.RouteName, "test_route_2",
				access.RouteObject, amRouteCollection.get("test_route_2"),
			),
			phparray.New(),
		},
		{
			phparray.Of(
				"value", "example",
				access.RouteName, "test_route_4",
				access.RouteObject, amRouteCollection.get("test_route_4"),
			),
			phparray.Of("value", "example"),
		},
	}
	// expects($this->exactly(4))->method('convert').
	t.Cleanup(func() { assert.Equal(t, 4, amParamConverter.calls, "convert() calls") })

	// Tests the access with routes with parameters without given request.
	assert.Equal(t, true, amCheckNamedRoute(t, amAccessManager, "test_route_2", phparray.New(), amAccount).IsAllowed())
	assertResultEquals(t, access.Allowed(), amCheckNamedRoute(t, amAccessManager, "test_route_2", phparray.New(), amAccount))
	assert.Equal(t, true, amCheckNamedRoute(t, amAccessManager, "test_route_4", phparray.Of("value", "example"), amAccount).IsAllowed())
	assertResultEquals(t, access.Allowed(), amCheckNamedRoute(t, amAccessManager, "test_route_4", phparray.Of("value", "example"), amAccount))
}

// AccessManagerTest_testCheckNamedRouteWithUpcastedValues ports:
//
//	public function testCheckNamedRouteWithUpcastedValues(): void {
//	  $this->routeCollection = new RouteCollection();
//	  $route = new Route('/test-route-1/{value}', [], ['_test_access' => 'TRUE']);
//	  $this->routeCollection->add('test_route_1', $route);
//
//	  $this->routeProvider = $this->createMock('Drupal\Core\Routing\RouteProviderInterface');
//	  $this->routeProvider->expects($this->any())
//	    ->method('getRouteByName')
//	    ->with('test_route_1')
//	    ->willReturn($route);
//
//	  $map[] = ['test_route_1', ['value' => 'example'], '/test-route-1/example'];
//
//	  $this->paramConverter = $this->createMock('Drupal\Core\ParamConverter\ParamConverterManagerInterface');
//	  $this->paramConverter->expects($this->atLeastOnce())
//	    ->method('convert')
//	    ->with([
//	      'value' => 'example',
//	      RouteObjectInterface::ROUTE_NAME => 'test_route_1',
//	      RouteObjectInterface::ROUTE_OBJECT => $route,
//	    ])
//	    ->willReturn(['value' => 'upcasted_value']);
//
//	  $this->setupAccessArgumentsResolverFactory($this->exactly(2))
//	    ->with($this->callback(function ($route_match) {
//	      return $route_match->getParameters()->get('value') == 'upcasted_value';
//	    }));
//
//	  $access_check = $this->createMock('Drupal\Tests\Core\Access\TestAccessCheckInterface');
//	  $access_check->expects($this->atLeastOnce())
//	    ->method('applies')
//	    ->willReturn(TRUE);
//	  $access_check->expects($this->atLeastOnce())
//	    ->method('access')
//	    ->willReturn(AccessResult::forbidden());
//
//	  $this->container->set('test_access', $access_check);
//	  $this->checkProvider = new CheckProvider(['test_access'], $this->container);
//	  $this->checkProvider->addCheckService('test_access', 'access');
//	  $this->checkProvider->setChecks($this->routeCollection);
//
//	  $this->accessManager = new AccessManager($this->routeProvider, $this->paramConverter, $this->argumentsResolverFactory, $this->currentUser, $this->checkProvider);
//
//	  $this->assertEquals(FALSE, $this->accessManager->checkNamedRoute('test_route_1', ['value' => 'example'], $this->account));
//	  $this->assertEquals(AccessResult::forbidden(), $this->accessManager->checkNamedRoute('test_route_1', ['value' => 'example'], $this->account, TRUE));
//	}
func AccessManagerTest_testCheckNamedRouteWithUpcastedValues(t *testing.T) {
	route := newRoute("/test-route-1/{value}", nil, phparray.Of("_test_access", "TRUE"), nil)
	upcastedValueScenario(t, route, phparray.Of("value", "example"))
}

// AccessManagerTest_testCheckNamedRouteWithDefaultValue ports:
//
//	public function testCheckNamedRouteWithDefaultValue(): void {
//	  $this->routeCollection = new RouteCollection();
//	  $route = new Route('/test-route-1/{value}', ['value' => 'example'], ['_test_access' => 'TRUE']);
//	  $this->routeCollection->add('test_route_1', $route);
//
//	  $this->routeProvider = $this->createMock('Drupal\Core\Routing\RouteProviderInterface');
//	  $this->routeProvider->expects($this->any())
//	    ->method('getRouteByName')
//	    ->with('test_route_1')
//	    ->willReturn($route);
//
//	  $map[] = ['test_route_1', ['value' => 'example'], '/test-route-1/example'];
//
//	  $this->paramConverter = $this->createMock('Drupal\Core\ParamConverter\ParamConverterManagerInterface');
//	  $this->paramConverter->expects($this->atLeastOnce())
//	    ->method('convert')
//	    ->with([
//	      'value' => 'example',
//	      RouteObjectInterface::ROUTE_NAME => 'test_route_1',
//	      RouteObjectInterface::ROUTE_OBJECT => $route,
//	    ])
//	    ->willReturn(['value' => 'upcasted_value']);
//
//	  $this->setupAccessArgumentsResolverFactory($this->exactly(2))
//	    ->with($this->callback(function ($route_match) {
//	      return $route_match->getParameters()->get('value') == 'upcasted_value';
//	    }));
//
//	  $access_check = $this->createMock('Drupal\Tests\Core\Access\TestAccessCheckInterface');
//	  $access_check->expects($this->atLeastOnce())
//	    ->method('applies')
//	    ->willReturn(TRUE);
//	  $access_check->expects($this->atLeastOnce())
//	    ->method('access')
//	    ->willReturn(AccessResult::forbidden());
//
//	  $this->container->set('test_access', $access_check);
//	  $this->checkProvider = new CheckProvider(['test_access'], $this->container);
//	  $this->checkProvider->addCheckService('test_access', 'access');
//	  $this->checkProvider->setChecks($this->routeCollection);
//
//	  $this->accessManager = new AccessManager($this->routeProvider, $this->paramConverter, $this->argumentsResolverFactory, $this->currentUser, $this->checkProvider);
//
//	  $this->assertEquals(FALSE, $this->accessManager->checkNamedRoute('test_route_1', [], $this->account));
//	  $this->assertEquals(AccessResult::forbidden(), $this->accessManager->checkNamedRoute('test_route_1', [], $this->account, TRUE));
//	}
func AccessManagerTest_testCheckNamedRouteWithDefaultValue(t *testing.T) {
	route := newRoute("/test-route-1/{value}", phparray.Of("value", "example"), phparray.Of("_test_access", "TRUE"), nil)
	upcastedValueScenario(t, route, phparray.New())
}

// AccessManagerTest_testCheckNamedRouteWithNonExistingRoute ports:
//
//	public function testCheckNamedRouteWithNonExistingRoute(): void {
//	  $this->routeProvider->expects($this->any())
//	    ->method('getRouteByName')
//	    ->will($this->throwException(new RouteNotFoundException()));
//
//	  $this->setupAccessChecker();
//
//	  $this->assertEquals(FALSE, $this->accessManager->checkNamedRoute('test_route_1', [], $this->account), 'A non existing route lead to access.');
//	  $this->assertEquals(AccessResult::forbidden()->addCacheTags(['config:core.extension']), $this->accessManager->checkNamedRoute('test_route_1', [], $this->account, TRUE), 'A non existing route lead to access.');
//	}
func AccessManagerTest_testCheckNamedRouteWithNonExistingRoute(t *testing.T) {
	amRouteProvider.notFound = true

	setupAccessChecker()

	r := amCheckNamedRoute(t, amAccessManager, "test_route_1", phparray.New(), amAccount)
	assert.Equal(t, false, r.IsAllowed(), "A non existing route lead to access.")
	assertResultEquals(t, access.Forbidden().AddCacheTags([]string{"config:core.extension"}), r, "A non existing route lead to access.")
}

// AccessManagerTest_testCheckException ports:
//
//	#[DataProvider('providerCheckException')]
//	public function testCheckException($return_value): void {
//	  $route_provider = $this->createMock('Drupal\Core\Routing\RouteProviderInterface');
//
//	  // Setup a test route for each access configuration.
//	  $requirements = [
//	    '_test_incorrect_value' => 'TRUE',
//	  ];
//	  $options = [
//	    '_access_checks' => [
//	      'test_incorrect_value',
//	    ],
//	  ];
//	  $route = new Route('', [], $requirements, $options);
//
//	  $route_provider->expects($this->any())
//	    ->method('getRouteByName')
//	    ->willReturn($route);
//
//	  $this->paramConverter = $this->createMock('Drupal\Core\ParamConverter\ParamConverterManagerInterface');
//	  $this->paramConverter->expects($this->any())
//	    ->method('convert')
//	    ->willReturn([]);
//
//	  $this->setupAccessArgumentsResolverFactory();
//
//	  $container = new ContainerBuilder();
//
//	  // Register a service that will return an incorrect value.
//	  $access_check = $this->createMock('Drupal\Tests\Core\Access\TestAccessCheckInterface');
//	  $access_check->expects($this->any())
//	    ->method('access')
//	    ->willReturn($return_value);
//	  $container->set('test_incorrect_value', $access_check);
//
//	  $this->checkProvider = new CheckProvider([], $container);
//	  $this->checkProvider->addCheckService('test_incorrect_value', 'access');
//	  $access_manager = new AccessManager($route_provider, $this->paramConverter, $this->argumentsResolverFactory, $this->currentUser, $this->checkProvider);
//
//	  $this->expectException(AccessException::class);
//	  $access_manager->checkNamedRoute('test_incorrect_value', [], $this->account);
//	}
func AccessManagerTest_testCheckException(t *testing.T, a testkit.Args) {
	// Setup a test route for each access configuration.
	requirements := phparray.Of("_test_incorrect_value", "TRUE")
	options := phparray.Of("_access_checks", phparray.List("test_incorrect_value"))
	route := newRoute("", nil, requirements, options)
	routeProvider := &fakeRouteProvider{any: route}

	amParamConverter = &fakeParamConverter{t: t, result: phparray.New()}

	setupAccessArgumentsResolverFactory()

	// Register a service that will return an incorrect value.
	// adapt: Go's access checks return an access.Result, so the provider's [1], 'string', 0
	// and 1 cannot be returned; each data set returns nil, the value Go's type leaves for "not
	// an AccessResultInterface".
	_ = a
	accessCheck := &testAccessCheck{result: nil}

	amCheckProvider = access.NewCheckProvider(nil)
	amCheckProvider.AddCheckService("test_incorrect_value", accessCheck, nil, false)
	accessManager := access.NewManager(routeProvider, amParamConverter, amArgumentsResolverFactory, amCurrentUser, amCheckProvider)

	_, err := accessManager.CheckNamedRoute(context.Background(), "test_incorrect_value", phparray.New(), amAccount)
	assert.ErrorIs(t, err, access.ErrAccess)
}

// routeCollection is Symfony's RouteCollection: routes by name, in the order they were added.
type routeCollection struct {
	names  []string
	routes map[string]*testRoute
}

func (c *routeCollection) add(name string, route *testRoute) {
	if _, ok := c.routes[name]; !ok {
		c.names = append(c.names, name)
	}
	c.routes[name] = route
}

func (c *routeCollection) get(name string) *testRoute { return c.routes[name] }

// all is all() as the list CheckProvider::setChecks() takes.
func (c *routeCollection) all() []access.Route {
	out := make([]access.Route, len(c.names))
	for i, n := range c.names {
		out[i] = c.routes[n]
	}
	return out
}

// Equal makes a route compare as the same object in PHPUnit's argument maps.
func (r *testRoute) Equal(other any) bool {
	o, ok := other.(*testRoute)
	return ok && o == r
}

// fakeRouteProvider is the RouteProviderInterface mock: getRouteByName() answers from a map
// (willReturnMap), or with route for any name, or throws RouteNotFoundException.
type fakeRouteProvider struct {
	routes   map[string]*testRoute
	any      *testRoute
	notFound bool
	asked    []string
}

func (p *fakeRouteProvider) RouteByName(name string) (access.Route, error) {
	p.asked = append(p.asked, name)
	if p.notFound {
		return nil, fmt.Errorf("%w: %s", access.ErrRouteNotFound, name)
	}
	if p.any != nil {
		return p.any, nil
	}
	if r, ok := p.routes[name]; ok {
		return r, nil
	}
	// A willReturnMap() mock without a matching row returns NULL, which getRouteByName()'s
	// callers cannot use; report the route as missing.
	return nil, access.ErrRouteNotFound
}

// fakeParamConverter is the ParamConverterManagerInterface mock: convert() answers from rows
// of [input, output] (willReturnMap, compared with ==) or returns result for any input; with
// checks the argument.
type fakeParamConverter struct {
	rows   [][2]*phparray.Array
	result *phparray.Array
	with   *phparray.Array
	calls  int
	t      *testing.T
}

func (c *fakeParamConverter) Convert(_ context.Context, defaults *phparray.Array) (*phparray.Array, error) {
	c.calls++
	if c.with != nil && !phparray.LooseEqual(c.with, defaults) {
		c.t.Errorf("convert() called with %v, want %v", defaults, c.with)
	}
	if c.result != nil {
		return c.result, nil
	}
	for _, row := range c.rows {
		if phparray.LooseEqual(row[0], defaults) {
			return row[1], nil
		}
	}
	// No matching row: the mock returns NULL.
	return phparray.New(), nil
}

// testAccessCheck is a TestAccessCheckInterface mock: applies() and access() return the
// configured values (via callbacks) and are counted.
type testAccessCheck struct {
	applies      func(route access.Route) bool
	result       access.Result
	appliesCalls int
	accessCalls  int
}

func (c *testAccessCheck) Applies(route access.Route) bool {
	c.appliesCalls++
	if c.applies == nil {
		return false
	}
	return c.applies(route)
}

func (c *testAccessCheck) Access(context.Context, *access.Arguments) (access.Result, error) {
	c.accessCalls++
	return c.result, nil
}

// definedTestAccessCheck is Drupal\router_test\Access\DefinedTestAccessCheck.
var definedTestAccessCheck = access.CheckFunc(func(_ context.Context, args *access.Arguments) (access.Result, error) {
	switch v, ok := args.Route.GetRequirements().Get("_test_access"); {
	case ok && v == "TRUE":
		return access.Allowed(), nil
	case ok && v == "FALSE":
		return access.Forbidden(), nil
	default:
		return access.Neutral(), nil
	}
})

// AccessManagerTest's fixtures, set by setUp().
var (
	amRouteCollection          *routeCollection
	amAccessManager            *access.Manager
	amRouteProvider            *fakeRouteProvider
	amParamConverter           *fakeParamConverter
	amAccount                  *testAccount
	amArgumentsResolverFactory *fakeArgumentsResolverFactory
	amCurrentUser              *testAccount
	amCheckProvider            *access.CheckProvider
)

// check is $this->accessManager->check(...) with $return_as_object TRUE, failing on an
// exception. adapt: Go's check() always returns the object; the boolean form is IsAllowed().

// upcastedValueScenario is the common body of testCheckNamedRouteWithUpcastedValues() and
// testCheckNamedRouteWithDefaultValue().

// setupAccessChecker adds a default access check service to the check provider.

// setupAccessArgumentsResolverFactory adds default expectations to the access arguments
// resolver factory: the resolver gives the access check the route match's route. It returns
// the factory, whose recorded calls stand for the further ->with() constraints.

func newRouteCollection() *routeCollection { return &routeCollection{routes: map[string]*testRoute{}} }

func amCheck(t *testing.T, m *access.Manager, routeMatch *access.RouteMatch, account sdk.Account) access.Result {
	t.Helper()
	r, err := m.Check(context.Background(), routeMatch, account, nil)
	assert.NoError(t, err)
	return r
}

func amCheckNamedRoute(t *testing.T, m *access.Manager, name string, params *phparray.Array, account sdk.Account) access.Result {
	t.Helper()
	r, err := m.CheckNamedRoute(context.Background(), name, params, account)
	assert.NoError(t, err)
	return r
}

func upcastedValueScenario(t *testing.T, route *testRoute, params *phparray.Array) {
	amRouteCollection = newRouteCollection()
	amRouteCollection.add("test_route_1", route)

	amRouteProvider = &fakeRouteProvider{any: route}

	amParamConverter = &fakeParamConverter{
		t: t,
		with: phparray.Of(
			"value", "example",
			access.RouteName, "test_route_1",
			access.RouteObject, route,
		),
		result: phparray.Of("value", "upcasted_value"),
	}

	factory := setupAccessArgumentsResolverFactory()
	accessCheck := &testAccessCheck{
		applies: func(access.Route) bool { return true },
		result:  access.Forbidden(),
	}
	t.Cleanup(func() {
		assert.True(t, amParamConverter.calls >= 1, "convert() is called at least once")
		// expects($this->exactly(2)) with a callback on the route match's parameters.
		assert.Equal(t, 2, len(factory.calls), "getArgumentsResolver() calls")
		for _, c := range factory.calls {
			assert.True(t, phparray.LooseEqual(c.routeMatch.Parameters().Value("value"), "upcasted_value"), "upcasted route match")
		}
		assert.True(t, accessCheck.appliesCalls >= 1, "applies() is called at least once")
		assert.True(t, accessCheck.accessCalls >= 1, "access() is called at least once")
		for _, name := range amRouteProvider.asked {
			assert.Equal(t, "test_route_1", name, "getRouteByName() argument")
		}
	})

	amCheckProvider = access.NewCheckProvider([]string{"test_access"})
	amCheckProvider.AddCheckService("test_access", accessCheck, nil, false)
	assert.NoError(t, amCheckProvider.SetChecks(amRouteCollection.all()))

	amAccessManager = access.NewManager(amRouteProvider, amParamConverter, amArgumentsResolverFactory, amCurrentUser, amCheckProvider)

	assert.Equal(t, false, amCheckNamedRoute(t, amAccessManager, "test_route_1", params, amAccount).IsAllowed())
	assertResultEquals(t, access.Forbidden(), amCheckNamedRoute(t, amAccessManager, "test_route_1", params, amAccount))
}

func setupAccessChecker() {
	amCheckProvider.AddCheckService("test_access_default", access.DefaultAccessCheck{}, []string{"_access"}, false)
}

func setupAccessArgumentsResolverFactory() *fakeArgumentsResolverFactory {
	amArgumentsResolverFactory.callback = func(routeMatch *access.RouteMatch, account sdk.Account, request *http.Request) *access.Arguments {
		return &access.Arguments{Route: routeMatch.RouteObject()}
	}
	return amArgumentsResolverFactory
}
