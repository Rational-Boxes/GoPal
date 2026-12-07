// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/RouteBuilderTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"context"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RouteBuilderTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->dumper = $this->createMock('Drupal\Core\Routing\MatcherDumperInterface');
//	  $this->lock = $this->createMock('Drupal\Core\Lock\LockBackendInterface');
//	  $this->dispatcher = new EventDispatcher();
//	  $this->moduleHandler = $this->createMock('Drupal\Core\Extension\ModuleHandlerInterface');
//	  $this->controllerResolver = $this->createMock('Drupal\Core\Controller\ControllerResolverInterface');
//	  $this->yamlDiscovery = $this->getMockBuilder('\Drupal\Core\Discovery\YamlDiscovery')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->checkProvider = $this->createMock('\Drupal\Core\Access\CheckProviderInterface');
//
//	  $time = new Time();
//	  $cache_backend = new MemoryBackend($time);
//	  $yamlCacheCollector = new YamlCacheCollector('route_discovery', $cache_backend, $this->lock, $time);
//	  $yamlRouteDiscovery = new TestYamlRouteDiscovery($this->moduleHandler, $this->controllerResolver, $yamlCacheCollector);
//	  $yamlRouteDiscovery->setYamlDiscovery($this->yamlDiscovery);
//
//	  $this->dispatcher->addSubscriber($this);
//	  $this->dispatcher->addSubscriber($yamlRouteDiscovery);
//	  $this->routeBuilder = new RouteBuilder($this->dumper, $this->lock, $this->dispatcher, $this->checkProvider);
//	}
func RouteBuilderTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	f := &rbFixture{t: t, dumper: &rbDumper{}, lock: &rbLock{}, checkProvider: &rbCheckProvider{}, yamlDiscovery: &rbYamlDiscovery{}}
	f.dispatcher = routing.NewRouteEventDispatcher()
	f.controllerResolver = &rbControllerResolver{}
	// adapt: TestYamlRouteDiscovery overrides getRouteDefinitions() to read the mocked YAML
	// discovery; the YAML cache collector, module handler and time service it is built with
	// are not used by it.
	yamlRouteDiscovery := &routing.YamlRouteDiscovery{
		Definitions: func(context.Context) (*phparray.Array, error) { return f.yamlDiscovery.findAll(), nil },
		Resolver:    f.controllerResolver,
	}

	// $this->dispatcher->addSubscriber($this): getSubscribedEvents().
	f.dispatcher.AddListener(routing.RoutingEventDynamic, f.onRouteDynamic, 0)
	f.dispatcher.AddListener(routing.RoutingEventAlter, f.onRouteAlter, 0)
	yamlRouteDiscovery.Subscribe(f.dispatcher)
	f.routeBuilder = routing.NewRouteBuilder(f.dumper, f.lock, f.dispatcher, f.checkProvider)
	rb = f
}

// RouteBuilderTest_testRebuildLockingUnlocking ports:
//
//	public function testRebuildLockingUnlocking(): void {
//	  $this->expectedRouteCollection = new RouteCollection();
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with('router_rebuild')
//	    ->willReturn(TRUE);
//
//	  $this->lock->expects($this->once())
//	    ->method('release')
//	    ->with('router_rebuild');
//
//	  $this->yamlDiscovery->expects($this->any())
//	    ->method('findAll')
//	    ->willReturn([]);
//
//	  $this->assertTrue($this->routeBuilder->rebuild());
//	  $this->assertTrue($this->dynamicFired);
//	  $this->assertTrue($this->alterFired);
//	}
func RouteBuilderTest_testRebuildLockingUnlocking(t *testing.T) {
	rb.expectedRouteCollection = routing.NewRouteCollection()
	rb.lock.expectAcquire(t, true)
	rb.lock.expectRelease(t, 1)

	rb.yamlDiscovery.result = phparray.New()

	rebuilt, err := rb.routeBuilder.Rebuild(context.Background())
	assert.NoError(t, err)
	assert.True(t, rebuilt)
	assert.True(t, rb.dynamicFired)
	assert.True(t, rb.alterFired)
}

// RouteBuilderTest_testRebuildBlockingLock ports:
//
//	public function testRebuildBlockingLock(): void {
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with('router_rebuild')
//	    ->willReturn(FALSE);
//
//	  $this->lock->expects($this->once())
//	    ->method('wait')
//	    ->with('router_rebuild');
//
//	  $this->lock->expects($this->never())
//	    ->method('release');
//
//	  $this->yamlDiscovery->expects($this->never())
//	    ->method('findAll');
//
//	  $this->assertFalse($this->routeBuilder->rebuild());
//	  $this->assertFalse($this->dynamicFired);
//	  $this->assertFalse($this->alterFired);
//	}
func RouteBuilderTest_testRebuildBlockingLock(t *testing.T) {
	rb.lock.expectAcquire(t, false)
	rb.lock.expectWait(t)
	rb.lock.expectRelease(t, 0)

	rb.yamlDiscovery.expectCalls(t, 0)

	rebuilt, err := rb.routeBuilder.Rebuild(context.Background())
	assert.NoError(t, err)
	assert.False(t, rebuilt)
	assert.False(t, rb.dynamicFired)
	assert.False(t, rb.alterFired)
}

// RouteBuilderTest_testRebuildWithStaticModuleRoutes ports:
//
//	public function testRebuildWithStaticModuleRoutes(): void {
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with('router_rebuild')
//	    ->willReturn(TRUE);
//
//	  $routing_fixtures = new RoutingFixtures();
//	  $routes = $routing_fixtures->staticSampleRouteCollection();
//
//	  $this->yamlDiscovery->expects($this->once())
//	    ->method('findAll')
//	    ->willReturn(['test_module' => $routes]);
//
//	  $route_collection = $routing_fixtures->sampleRouteCollection();
//	  foreach ($route_collection->all() as $route) {
//	    $route->setOption('compiler_class', RouteCompiler::class);
//	  }
//	  $this->expectedRouteCollection = $route_collection;
//
//	  // Ensure that access checks are set.
//	  $this->checkProvider->expects($this->once())
//	    ->method('setChecks')
//	    ->with($route_collection);
//
//	  // Ensure that the routes are set to the dumper and dumped.
//	  $this->dumper->expects($this->once())
//	    ->method('addRoutes')
//	    ->with($route_collection);
//	  $this->dumper->expects($this->once())
//	    ->method('dump')
//	    ->with();
//
//	  $this->assertTrue($this->routeBuilder->rebuild());
//	  $this->assertTrue($this->dynamicFired);
//	  $this->assertTrue($this->alterFired);
//	}
func RouteBuilderTest_testRebuildWithStaticModuleRoutes(t *testing.T) {
	rb.lock.expectAcquire(t, true)

	routes := staticSampleRouteCollection()

	rb.yamlDiscovery.result = phparray.Of("test_module", routes)
	rb.yamlDiscovery.expectCalls(t, 1)

	routeCollection := sampleRouteCollection()
	for _, route := range routeCollection.All() {
		route.SetOption("compiler_class", routing.RouteCompilerClass)
	}
	rb.expectedRouteCollection = routeCollection

	// Ensure that access checks are set.
	rb.checkProvider.expect(t, routeCollection)

	// Ensure that the routes are set to the dumper and dumped.
	rb.dumper.expect(t, routeCollection)

	rebuilt, err := rb.routeBuilder.Rebuild(context.Background())
	assert.NoError(t, err)
	assert.True(t, rebuilt)
	assert.True(t, rb.dynamicFired)
	assert.True(t, rb.alterFired)
}

// RouteBuilderTest_testRebuildWithProviderBasedRoutes ports:
//
//	public function testRebuildWithProviderBasedRoutes(): void {
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with('router_rebuild')
//	    ->willReturn(TRUE);
//
//	  $this->yamlDiscovery->expects($this->once())
//	    ->method('findAll')
//	    ->willReturn([
//	      'test_module' => [
//	        'route_callbacks' => [
//	          '\Drupal\Tests\Core\Routing\TestRouteSubscriber::routesFromArray',
//	          'test_module.route_service:routesFromCollection',
//	        ],
//	      ],
//	    ]);
//
//	  $container = new ContainerBuilder();
//	  $container->set('test_module.route_service', new TestRouteSubscriber());
//	  $this->controllerResolver->expects($this->any())
//	    ->method('getControllerFromDefinition')
//	    ->willReturnCallback(function ($controller) use ($container) {
//	      $count = substr_count($controller, ':');
//	      if ($count == 1) {
//	        [$service, $method] = explode(':', $controller, 2);
//	        $object = $container->get($service);
//	      }
//	      else {
//	        [$class, $method] = explode('::', $controller, 2);
//	        $object = new $class();
//	      }
//
//	      return [$object, $method];
//	    });
//
//	  $route_collection_filled = new RouteCollection();
//	  $route_collection_filled->add('test_route.1', new Route('/test-route/1'));
//	  $route_collection_filled->add('test_route.2', new Route('/test-route/2'));
//	  $this->expectedRouteCollection = $route_collection_filled;
//
//	  // Ensure that access checks are set.
//	  $this->checkProvider->expects($this->once())
//	    ->method('setChecks')
//	    ->with($route_collection_filled);
//
//	  // Ensure that the routes are set to the dumper and dumped.
//	  $this->dumper->expects($this->once())
//	    ->method('addRoutes')
//	    ->with($route_collection_filled);
//	  $this->dumper->expects($this->once())
//	    ->method('dump');
//
//	  $this->assertTrue($this->routeBuilder->rebuild());
//	  $this->assertTrue($this->dynamicFired);
//	  $this->assertTrue($this->alterFired);
//	}
func RouteBuilderTest_testRebuildWithProviderBasedRoutes(t *testing.T) {
	rb.lock.expectAcquire(t, true)

	rb.yamlDiscovery.result = phparray.Of("test_module", phparray.Of(
		"route_callbacks", phparray.List(
			`\Drupal\Tests\Core\Routing\TestRouteSubscriber::routesFromArray`,
			"test_module.route_service:routesFromCollection",
		),
	))
	rb.yamlDiscovery.expectCalls(t, 1)

	// adapt: getControllerFromDefinition() resolves "service:method" from the container and
	// "Class::method" by instantiating the class; here both name TestRouteSubscriber.
	routeService := testRouteSubscriber{}
	rb.controllerResolver.resolve = func(controller string) func() any {
		var method string
		if strings.Count(controller, ":") == 1 {
			_, method, _ = strings.Cut(controller, ":")
		} else {
			_, method, _ = strings.Cut(controller, "::")
		}
		switch method {
		case "routesFromArray":
			return routeService.routesFromArray
		case "routesFromCollection":
			return routeService.routesFromCollection
		}
		return nil
	}

	routeCollectionFilled := routing.NewRouteCollection()
	routeCollectionFilled.Add("test_route.1", routing.NewRoute("/test-route/1"))
	routeCollectionFilled.Add("test_route.2", routing.NewRoute("/test-route/2"))
	rb.expectedRouteCollection = routeCollectionFilled

	// Ensure that access checks are set.
	rb.checkProvider.expect(t, routeCollectionFilled)

	// Ensure that the routes are set to the dumper and dumped.
	rb.dumper.expect(t, routeCollectionFilled)

	rebuilt, err := rb.routeBuilder.Rebuild(context.Background())
	assert.NoError(t, err)
	assert.True(t, rebuilt)
	assert.True(t, rb.dynamicFired)
	assert.True(t, rb.alterFired)
}

// RouteBuilderTest_testRebuildIfNeeded ports:
//
//	public function testRebuildIfNeeded(): void {
//	  $this->expectedRouteCollection = new RouteCollection();
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with('router_rebuild')
//	    ->willReturn(TRUE);
//
//	  $this->lock->expects($this->once())
//	    ->method('release')
//	    ->with('router_rebuild');
//
//	  $this->yamlDiscovery->expects($this->any())
//	    ->method('findAll')
//	    ->willReturn([]);
//
//	  $this->routeBuilder->setRebuildNeeded();
//
//	  // This will trigger a successful rebuild.
//	  $this->assertTrue($this->routeBuilder->rebuildIfNeeded());
//	  $this->assertTrue($this->dynamicFired);
//	  $this->assertTrue($this->alterFired);
//
//	  $this->dynamicFired = FALSE;
//	  $this->alterFired = FALSE;
//	  // This will not trigger a rebuild.
//	  $this->assertFalse($this->routeBuilder->rebuildIfNeeded());
//	  $this->assertFalse($this->dynamicFired);
//	  $this->assertFalse($this->alterFired);
//	}
func RouteBuilderTest_testRebuildIfNeeded(t *testing.T) {
	rb.expectedRouteCollection = routing.NewRouteCollection()
	rb.lock.expectAcquire(t, true)
	rb.lock.expectRelease(t, 1)

	rb.yamlDiscovery.result = phparray.New()

	rb.routeBuilder.SetRebuildNeeded()

	// This will trigger a successful rebuild.
	rebuilt, err := rb.routeBuilder.RebuildIfNeeded(context.Background())
	assert.NoError(t, err)
	assert.True(t, rebuilt)
	assert.True(t, rb.dynamicFired)
	assert.True(t, rb.alterFired)

	rb.dynamicFired = false
	rb.alterFired = false
	// This will not trigger a rebuild.
	rebuilt, err = rb.routeBuilder.RebuildIfNeeded(context.Background())
	assert.NoError(t, err)
	assert.False(t, rebuilt)
	assert.False(t, rb.dynamicFired)
	assert.False(t, rb.alterFired)
}

// RouteBuilderTest_testRebuildWithOverriddenRouteClass ports:
//
//	public function testRebuildWithOverriddenRouteClass(): void {
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with('router_rebuild')
//	    ->willReturn(TRUE);
//	  $this->yamlDiscovery->expects($this->once())
//	    ->method('findAll')
//	    ->willReturn([
//	      'test_module' => [
//	        'test_route.override' => [
//	          'path' => '/test_route_override',
//	          'options' => [
//	            'compiler_class' => 'Class\Does\Not\Exist',
//	          ],
//	        ],
//	        'test_route' => [
//	          'path' => '/test_route',
//	        ],
//	      ],
//	    ]);
//
//	  $container = new ContainerBuilder();
//	  $container->set('test_module.route_service', new TestRouteSubscriber());
//
//	  // Test that routes can have alternative compiler classes.
//	  $route_collection_filled = new RouteCollection();
//	  $route_collection_filled->add('test_route.override', new Route('/test_route_override', [], [], ['compiler_class' => 'Class\Does\Not\Exist']));
//	  $route_collection_filled->add('test_route', new Route('/test_route', [], [], ['compiler_class' => RouteCompiler::class]));
//	  $this->expectedRouteCollection = $route_collection_filled;
//
//	  $this->assertTrue($this->routeBuilder->rebuild());
//	  $this->assertTrue($this->dynamicFired);
//	  $this->assertTrue($this->alterFired);
//	}
func RouteBuilderTest_testRebuildWithOverriddenRouteClass(t *testing.T) {
	rb.lock.expectAcquire(t, true)
	rb.yamlDiscovery.result = phparray.Of("test_module", phparray.Of(
		"test_route.override", phparray.Of(
			"path", "/test_route_override",
			"options", phparray.Of("compiler_class", `Class\Does\Not\Exist`),
		),
		"test_route", phparray.Of("path", "/test_route"),
	))
	rb.yamlDiscovery.expectCalls(t, 1)

	// Test that routes can have alternative compiler classes.
	routeCollectionFilled := routing.NewRouteCollection()
	routeCollectionFilled.Add("test_route.override", routing.NewRoute("/test_route_override").AddOptions(phparray.Of("compiler_class", `Class\Does\Not\Exist`)))
	routeCollectionFilled.Add("test_route", routing.NewRoute("/test_route").AddOptions(phparray.Of("compiler_class", routing.RouteCompilerClass)))
	rb.expectedRouteCollection = routeCollectionFilled

	rebuilt, err := rb.routeBuilder.Rebuild(context.Background())
	assert.NoError(t, err)
	assert.True(t, rebuilt)
	assert.True(t, rb.dynamicFired)
	assert.True(t, rb.alterFired)
}

// RouteBuilderTest_testDeprecatedConstructorArgs ports:
//
//	#[IgnoreDeprecations]
//	public function testDeprecatedConstructorArgs(): void {
//	  $this->expectDeprecation('Calling Drupal\Core\Routing\RouteBuilder::__construct() with the module handler and controller resolver services is deprecated in drupal:11.4.0 and will be removed in drupal:12.0.0. See https://www.drupal.org/node/3324751');
//	  new RouteBuilder($this->dumper, $this->lock, $this->dispatcher, $this->moduleHandler, $this->controllerResolver, $this->checkProvider);
//	}
func RouteBuilderTest_testDeprecatedConstructorArgs(t *testing.T) {
	testkit.Skip(t, "the deprecated PHP constructor signature (module handler and controller resolver) has no Go counterpart")
}

// rbFixture is RouteBuilderTest's state (the test class is also the event subscriber).
type rbFixture struct {
	t                       *testing.T
	routeBuilder            *routing.RouteBuilder
	dumper                  *rbDumper
	lock                    *rbLock
	dispatcher              *routing.RouteEventDispatcher
	yamlDiscovery           *rbYamlDiscovery
	controllerResolver      *rbControllerResolver
	checkProvider           *rbCheckProvider
	expectedRouteCollection *routing.RouteCollection
	dynamicFired            bool
	alterFired              bool
}

var rb *rbFixture

// onRouteDynamic ports:
//
//	public function onRouteDynamic(RouteBuildEvent $event): void {
//	  $this->dynamicFired = TRUE;
//	  $this->assertEquals($event->getRouteCollection(), $this->expectedRouteCollection);
//	}
func (f *rbFixture) onRouteDynamic(_ context.Context, collection *routing.RouteCollection) error {
	f.dynamicFired = true
	assert.True(f.t, collection.Equal(f.expectedRouteCollection), "the dynamic event gets the expected routes")
	return nil
}

// onRouteAlter ports:
//
//	public function onRouteAlter(RouteBuildEvent $event): void {
//	  $this->alterFired = TRUE;
//	  $this->assertEquals($event->getRouteCollection(), $this->expectedRouteCollection);
//	}
func (f *rbFixture) onRouteAlter(_ context.Context, collection *routing.RouteCollection) error {
	f.alterFired = true
	assert.True(f.t, collection.Equal(f.expectedRouteCollection), "the alter event gets the expected routes")
	return nil
}

// rbDumper is the mocked MatcherDumperInterface.
type rbDumper struct {
	added     []*routing.RouteCollection
	dumpCalls int
}

func (d *rbDumper) AddRoutes(c *routing.RouteCollection) { d.added = append(d.added, c) }
func (d *rbDumper) Dump(context.Context) error           { d.dumpCalls++; return nil }

// expect is expects($this->once())->method('addRoutes')->with($collection) and
// expects($this->once())->method('dump').
func (d *rbDumper) expect(t *testing.T, collection *routing.RouteCollection) {
	t.Cleanup(func() {
		if assert.Len(t, 1, d.added, "addRoutes() is called once") {
			assert.True(t, collection.Equal(d.added[0]), "addRoutes() gets the routes")
		}
		assert.Equal(t, 1, d.dumpCalls, "dump() is called once")
	})
}

// rbLock is the mocked LockBackendInterface.
type rbLock struct {
	acquire                           bool
	acquired, waited, released        int
	acquireNames, waitNames, relNames []string
}

func (l *rbLock) expectAcquire(t *testing.T, result bool) {
	l.acquire = result
	t.Cleanup(func() {
		assert.Equal(t, []string{"router_rebuild"}, l.acquireNames, "acquire('router_rebuild') is called once")
	})
}

func (l *rbLock) expectWait(t *testing.T) {
	t.Cleanup(func() {
		assert.Equal(t, []string{"router_rebuild"}, l.waitNames, "wait('router_rebuild') is called once")
	})
}

func (l *rbLock) expectRelease(t *testing.T, times int) {
	t.Cleanup(func() { assert.Equal(t, times, len(l.relNames), "release('router_rebuild') calls") })
}

func (l *rbLock) Acquire(_ context.Context, name string, _ float64) (bool, error) {
	l.acquireNames = append(l.acquireNames, name)
	return l.acquire, nil
}
func (l *rbLock) LockMayBeAvailable(context.Context, string) (bool, error) { return true, nil }
func (l *rbLock) Wait(_ context.Context, name string, _ int) (bool, error) {
	l.waitNames = append(l.waitNames, name)
	return false, nil
}
func (l *rbLock) Release(_ context.Context, name string) error {
	l.relNames = append(l.relNames, name)
	return nil
}
func (l *rbLock) ReleaseAll(context.Context, string) error { return nil }
func (l *rbLock) LockID() string                           { return "" }

// rbCheckProvider is the mocked CheckProviderInterface.
type rbCheckProvider struct{ set []*routing.RouteCollection }

func (c *rbCheckProvider) SetChecks(collection *routing.RouteCollection) {
	c.set = append(c.set, collection)
}

// expect is expects($this->once())->method('setChecks')->with($collection).
func (c *rbCheckProvider) expect(t *testing.T, collection *routing.RouteCollection) {
	t.Cleanup(func() {
		if assert.Len(t, 1, c.set, "setChecks() is called once") {
			assert.True(t, collection.Equal(c.set[0]), "setChecks() gets the routes")
		}
	})
}

// rbYamlDiscovery is the mocked YamlDiscovery: findAll() returns result.
type rbYamlDiscovery struct {
	result *phparray.Array
	calls  int
}

func (y *rbYamlDiscovery) findAll() *phparray.Array {
	y.calls++
	return y.result
}

func (y *rbYamlDiscovery) expectCalls(t *testing.T, times int) {
	t.Cleanup(func() { assert.Equal(t, times, y.calls, "findAll() calls") })
}

// rbControllerResolver is the mocked ControllerResolverInterface.
type rbControllerResolver struct {
	resolve func(controller string) func() any
}

func (r *rbControllerResolver) ControllerFromDefinition(definition string) (func() any, error) {
	if r.resolve == nil {
		return func() any { return nil }, nil
	}
	return r.resolve(definition), nil
}

// testRouteSubscriber is Drupal\Tests\Core\Routing\TestRouteSubscriber.
type testRouteSubscriber struct{}

// routesFromArray ports:
//
//	public function routesFromArray(): array {
//	  return [
//	    'test_route.1' => new Route('/test-route/1'),
//	  ];
//	}
func (testRouteSubscriber) routesFromArray() any {
	return phparray.Of("test_route.1", routing.NewRoute("/test-route/1"))
}

// routesFromCollection ports:
//
//	public function routesFromCollection(): RouteCollection {
//	  $collection = new RouteCollection();
//	  $collection->add('test_route.2', new Route('/test-route/2'));
//	  return $collection;
//	}
func (testRouteSubscriber) routesFromCollection() any {
	collection := routing.NewRouteCollection()
	collection.Add("test_route.2", routing.NewRoute("/test-route/2"))
	return collection
}
