// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Menu/MenuActiveTrailTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package menu_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu/menutest"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// MenuActiveTrailTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->requestStack = new RequestStack();
//	  $this->currentRouteMatch = new CurrentRouteMatch($this->requestStack);
//	  $this->menuLinkManager = $this->createMock('Drupal\Core\Menu\MenuLinkManagerInterface');
//	  $this->cache = $this->createMock('\Drupal\Core\Cache\CacheBackendInterface');
//	  $this->lock = $this->createMock('\Drupal\Core\Lock\LockBackendInterface');
//	  $this->pathMatcher = $this->createMock('\Drupal\Core\Path\PathMatcherInterface');
//	  $this->cacheTagsInvalidator = $this->createMock('\Drupal\Core\Cache\CacheTagsInvalidatorInterface');
//
//	  $this->menuActiveTrail = new MenuActiveTrail($this->menuLinkManager, $this->currentRouteMatch, $this->cache, $this->lock, $this->pathMatcher);
//
//	  $container = new Container();
//	  $container->set('cache_tags.invalidator', $this->cacheTagsInvalidator);
//	  \Drupal::setContainer($container);
//	}
func MenuActiveTrailTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)

	activeTrailTest.requestStack = routing.NewRequestStack()
	activeTrailTest.currentRouteMatch = routing.NewCurrentRouteMatch(activeTrailTest.requestStack)
	activeTrailTest.menuLinkManager = &fakeMenuLinkManager{}
	activeTrailTest.cache = &fakeCache{}
	activeTrailTest.lock = &fakeLock{}
	activeTrailTest.pathMatcher = &fakePathMatcher{}
	activeTrailTest.cacheTagsInvalidator = &fakeInvalidator{}

	activeTrailTest.menuActiveTrail = menu.NewMenuActiveTrail(activeTrailTest.menuLinkManager, activeTrailTest.currentRouteMatch, activeTrailTest.cache, activeTrailTest.lock, activeTrailTest.pathMatcher)

	// adapt: cache_tags.invalidator from the container is the collector's Invalidator.
	activeTrailTest.menuActiveTrail.Collector.Invalidator = activeTrailTest.cacheTagsInvalidator
}

// MenuActiveTrailTest_testGetActiveLink ports:
//
//	#[DataProvider('provider')]
//	public function testGetActiveLink(Request $request, array|false $links, string $menu_name, ?MenuLinkMock $expected_link, array $expected_trail): void {
//	  $this->requestStack->push($request);
//	  if ($links !== FALSE) {
//	    $this->menuLinkManager->expects($this->exactly(2))
//	      ->method('loadLinksByRoute')
//	      ->with('baby_llama')
//	      ->willReturn($links);
//	  }
//	  // Test with menu name.
//	  $this->assertSame($expected_link, $this->menuActiveTrail->getActiveLink($menu_name));
//	  // Test without menu name.
//	  $this->assertSame($expected_link, $this->menuActiveTrail->getActiveLink());
//	}
func MenuActiveTrailTest_testGetActiveLink(t *testing.T, a testkit.Args) {
	c := activeTrailCase(a)
	activeTrailTest.requestStack.Push(c.request)
	m := activeTrailTest.menuLinkManager
	if c.links != nil {
		m.links = func(routeName string) *phparray.Array {
			assert.Equal(t, "baby_llama", routeName, "loadLinksByRoute() route")
			return c.links
		}
		t.Cleanup(func() { assert.Equal(t, 2, m.loadCalls, "loadLinksByRoute() calls") })
	}
	ctx := context.Background()
	// Test with menu name.
	link, err := activeTrailTest.menuActiveTrail.GetActiveLink(ctx, c.menuName)
	assert.NoError(t, err)
	assert.True(t, link == c.expectedLink, "assertSame($expected_link, getActiveLink($menu_name))")
	// Test without menu name.
	link, err = activeTrailTest.menuActiveTrail.GetActiveLink(ctx, "")
	assert.NoError(t, err)
	assert.True(t, link == c.expectedLink, "assertSame($expected_link, getActiveLink())")
}

// MenuActiveTrailTest_testGetActiveLinkReturnsFrontPageLinkAtTheFrontPage ports:
//
//	public function testGetActiveLinkReturnsFrontPageLinkAtTheFrontPage(): void {
//
//	  // Mock the request.
//	  $mock_route = new Route('');
//	  $request = new Request();
//	  $request->attributes->set(RouteObjectInterface::ROUTE_NAME, 'link_1');
//	  $request->attributes->set(RouteObjectInterface::ROUTE_OBJECT, $mock_route);
//	  $request->attributes->set('_raw_variables', new InputBag([]));
//	  $this->requestStack->push($request);
//
//	  // Pretend that the current path is the front page.
//	  $this->pathMatcher
//	    ->method('isFrontPage')
//	    ->willReturn(TRUE);
//
//	  // Make 'link_1' route to have no links and the '<front>' route to have a link.
//	  $home_link = MenuLinkMock::createMock([
//	    'id' => 'home_link',
//	    'route_name' => 'home_link',
//	    'title' => 'Home',
//	    'parent' => NULL,
//	  ]);
//	  $this->menuLinkManager
//	    ->method('loadLinksByRoute')
//	    ->willReturnCallback(function ($route_name) use ($home_link) {
//	      return match ($route_name) {
//	        'link_1' => [],
//	        '<front>' => [$home_link],
//	      };
//	    });
//
//	  // Test.
//	  $this->assertSame($home_link, $this->menuActiveTrail->getActiveLink());
//
//	}
func MenuActiveTrailTest_testGetActiveLinkReturnsFrontPageLinkAtTheFrontPage(t *testing.T) {
	// Mock the request.
	mockRoute := routing.NewRoute("")
	request := routing.NewRequest()
	request.Attributes.Set(routing.RouteNameAttribute, "link_1")
	request.Attributes.Set(routing.RouteObjectAttribute, mockRoute)
	request.Attributes.Set(routing.RawVariablesAttribute, phparray.New())
	activeTrailTest.requestStack.Push(request)

	// Pretend that the current path is the front page.
	activeTrailTest.pathMatcher.front = true

	// Make 'link_1' route to have no links and the '<front>' route to have a link.
	homeLink := menutest.CreateMock(phparray.Of(
		"id", "home_link",
		"route_name", "home_link",
		"title", "Home",
		"parent", nil,
	))
	activeTrailTest.menuLinkManager.links = func(routeName string) *phparray.Array {
		switch routeName {
		case "link_1":
			return phparray.New()
		case "<front>":
			return phparray.List(homeLink)
		}
		t.Errorf("unhandled match case %q", routeName)
		return phparray.New()
	}

	// Test.
	link, err := activeTrailTest.menuActiveTrail.GetActiveLink(context.Background(), "")
	assert.NoError(t, err)
	assert.True(t, link == menu.MenuLink(homeLink), "assertSame($home_link, getActiveLink())")
}

// MenuActiveTrailTest_testGetActiveTrailIds ports:
//
//	#[DataProvider('provider')]
//	public function testGetActiveTrailIds(Request $request, array|false $links, string $menu_name, ?MenuLinkMock $expected_link, array $expected_trail): void {
//	  $expected_trail_ids = array_combine($expected_trail, $expected_trail);
//
//	  $this->requestStack->push($request);
//	  if ($links !== FALSE) {
//	    // We expect exactly two calls, one for the first call, and one after the
//	    // cache clearing below.
//	    $this->menuLinkManager->expects($this->exactly(3))
//	      ->method('loadLinksByRoute')
//	      ->with('baby_llama')
//	      ->willReturn($links);
//	    if ($expected_link !== NULL) {
//	      $this->menuLinkManager->expects($this->exactly(3))
//	        ->method('getParentIds')
//	        ->willReturnMap([
//	          [$expected_link->getPluginId(), $expected_trail_ids],
//	        ]);
//	    }
//	  }
//
//	  // Call out the same twice in order to ensure that static caching works.
//	  $this->assertSame($expected_trail_ids, $this->menuActiveTrail->getActiveTrailIds($menu_name));
//	  $this->assertSame($expected_trail_ids, $this->menuActiveTrail->getActiveTrailIds($menu_name));
//
//	  $this->cacheTagsInvalidator->expects($this->exactly(2))
//	    ->method('invalidateTags')
//	    ->willReturnCallback(fn($tags): NULL =>
//	      match($tags) {
//	        ['config:system.menu.' . $menu_name] => NULL,
//	        [
//	          'config:system.menu.' . $menu_name,
//	          'config:system.menu.' . $menu_name,
//	          'config:menu_list',
//	          'menu_link_content_list',
//	        ] => NULL,
//	      }
//	    );
//	  $this->menuActiveTrail->clear();
//	  $this->assertSame($expected_trail_ids, $this->menuActiveTrail->getActiveTrailIds($menu_name));
//
//	  // Test without menu name.
//	  $this->assertSame($expected_trail_ids, $this->menuActiveTrail->getActiveTrailIds(NULL));
//	  $this->assertSame($expected_trail_ids, $this->menuActiveTrail->getActiveTrailIds(NULL));
//	  $this->menuActiveTrail->clear();
//	}
func MenuActiveTrailTest_testGetActiveTrailIds(t *testing.T, a testkit.Args) {
	c := activeTrailCase(a)
	expectedTrailIDs := phparray.New()
	for _, id := range c.expectedTrail {
		expectedTrailIDs.Set(id, id)
	}

	activeTrailTest.requestStack.Push(c.request)
	m := activeTrailTest.menuLinkManager
	if c.links != nil {
		// We expect exactly two calls, one for the first call, and one after the cache
		// clearing below.
		m.links = func(routeName string) *phparray.Array {
			assert.Equal(t, "baby_llama", routeName, "loadLinksByRoute() route")
			return c.links
		}
		t.Cleanup(func() { assert.Equal(t, 3, m.loadCalls, "loadLinksByRoute() calls") })
		if c.expectedLink != nil {
			m.parentIDs = map[string]*phparray.Array{c.expectedLink.PluginID(): expectedTrailIDs}
			t.Cleanup(func() { assert.Equal(t, 3, m.parentCalls, "getParentIds() calls") })
		}
	}

	ctx := context.Background()
	trail := activeTrailTest.menuActiveTrail
	get := func(menuName string) {
		t.Helper()
		ids, err := trail.GetActiveTrailIds(ctx, menuName)
		assert.NoError(t, err)
		assert.Same(t, expectedTrailIDs, ids)
	}
	// Call out the same twice in order to ensure that static caching works.
	get(c.menuName)
	get(c.menuName)

	inv := activeTrailTest.cacheTagsInvalidator
	t.Cleanup(func() {
		if assert.Equal(t, 2, len(inv.calls), "invalidateTags() calls") {
			assert.Equal(t, []string{"config:system.menu." + c.menuName}, inv.calls[0])
			assert.Equal(t, []string{
				"config:system.menu." + c.menuName,
				"config:system.menu." + c.menuName,
				"config:menu_list",
				"menu_link_content_list",
			}, inv.calls[1])
		}
	})
	assert.NoError(t, trail.Clear(ctx))
	get(c.menuName)

	// Test without menu name.
	// adapt: NULL is "" (getActiveTrailIds() turns NULL into '').
	get("")
	get("")
	assert.NoError(t, trail.Clear(ctx))
}

// MenuActiveTrailTest_testGetCid ports:
//
//	public function testGetCid(): void {
//	  $data = $this->provider()[1];
//	  /** @var \Symfony\Component\HttpFoundation\Request $request */
//	  $request = $data[0];
//	  /** @var \Symfony\Component\Routing\Route $route */
//	  $route = $request->attributes->get(RouteObjectInterface::ROUTE_OBJECT);
//	  $route->setPath('/test/{b}/{a}');
//	  $request->attributes->get('_raw_variables')->add(['b' => 1, 'a' => 0]);
//	  $this->requestStack->push($request);
//
//	  $this->menuLinkManager->expects($this->any())
//	    ->method('loadLinksByRoute')
//	    ->with('baby_llama')
//	    ->willReturn($data[1]);
//
//	  $expected_link = $data[3];
//	  $expected_trail = $data[4];
//	  $expected_trail_ids = array_combine($expected_trail, $expected_trail);
//
//	  $this->menuLinkManager->expects($this->any())
//	    ->method('getParentIds')
//	    ->willReturnMap([
//	      [$expected_link->getPluginId(), $expected_trail_ids],
//	    ]);
//
//	  $this->assertSame($expected_trail_ids, $this->menuActiveTrail->getActiveTrailIds($data[2]));
//
//	  $this->cache->expects($this->once())
//	    ->method('set')
//	    // Ensure we normalize the serialized data by sorting them.
//	    ->with('active-trail:route:baby_llama:route_parameters:' . serialize(['a' => 0, 'b' => 1]));
//	  $this->lock->expects($this->any())
//	    ->method('acquire')
//	    ->willReturn(TRUE);
//	  $this->menuActiveTrail->destruct();
//	}
func MenuActiveTrailTest_testGetCid(t *testing.T) {
	data := activeTrailCase(MenuActiveTrailTest_provider_manual()[1].Args)
	request := data.request
	route := request.Attributes.Value(routing.RouteObjectAttribute).(*routing.Route)
	route.SetPath("/test/{b}/{a}")
	raw := request.Attributes.Value(routing.RawVariablesAttribute).(*phparray.Array)
	raw.Set("b", 1)
	raw.Set("a", 0)
	activeTrailTest.requestStack.Push(request)

	m := activeTrailTest.menuLinkManager
	m.links = func(routeName string) *phparray.Array {
		assert.Equal(t, "baby_llama", routeName, "loadLinksByRoute() route")
		return data.links
	}

	expectedTrailIDs := phparray.New()
	for _, id := range data.expectedTrail {
		expectedTrailIDs.Set(id, id)
	}
	m.parentIDs = map[string]*phparray.Array{data.expectedLink.PluginID(): expectedTrailIDs}

	ctx := context.Background()
	ids, err := activeTrailTest.menuActiveTrail.GetActiveTrailIds(ctx, data.menuName)
	assert.NoError(t, err)
	assert.Same(t, expectedTrailIDs, ids)

	c := activeTrailTest.cache
	t.Cleanup(func() {
		// Ensure we normalize the serialized data by sorting them.
		serialized, err := serialization.PHPSerialize(phparray.Of("a", 0, "b", 1))
		assert.NoError(t, err)
		assert.Equal(t, []string{"active-trail:route:baby_llama:route_parameters:" + serialized}, c.sets, "set() calls")
	})
	assert.NoError(t, activeTrailTest.menuActiveTrail.Destruct(ctx))
}

// MenuActiveTrailTest_provider_manual ports the data provider:
//
//	public static function provider(): array {
//	  $data = [];
//
//	  $mock_route = new Route('');
//
//	  $request = new Request();
//	  $request->attributes->set(RouteObjectInterface::ROUTE_NAME, 'baby_llama');
//	  $request->attributes->set(RouteObjectInterface::ROUTE_OBJECT, $mock_route);
//	  $request->attributes->set('_raw_variables', new InputBag([]));
//
//	  $link_1 = MenuLinkMock::createMock([
//	    'id' => 'baby_llama_link_1',
//	    'route_name' => 'baby_llama',
//	    'title' => 'Baby llama',
//	    'parent' => 'mama_llama_link',
//	  ]);
//	  $link_2 = MenuLinkMock::createMock([
//	    'id' => 'baby_llama_link_2',
//	    'route_name' => 'baby_llama',
//	    'title' => 'Baby llama',
//	    'parent' => 'papa_llama_link',
//	  ]);
//
//	  // @see \Drupal\Core\Menu\MenuLinkManagerInterface::getParentIds()
//	  $link_1_parent_ids = ['baby_llama_link_1', 'mama_llama_link', ''];
//	  $empty_active_trail = [''];
//
//	  // No active link is returned when zero links match the current route.
//	  $data[] = [$request, [], Random::machineName(), NULL, $empty_active_trail];
//
//	  // The first (and only) matching link is returned when one link matches the
//	  // current route.
//	  $data[] = [$request, ['baby_llama_link_1' => $link_1], Random::machineName(), $link_1, $link_1_parent_ids];
//
//	  // The first of multiple matching links is returned when multiple links
//	  // match the current route, where "first" is determined by sorting by key.
//	  $data[] = [
//	    $request,
//	    ['baby_llama_link_1' => $link_1, 'baby_llama_link_2' => $link_2],
//	    Random::machineName(),
//	    $link_1,
//	    $link_1_parent_ids,
//	  ];
//
//	  // Test disabled parent link.
//	  MenuLinkMock::createMock([
//	    'id' => 'baby_llama_link_1',
//	    'route_name' => 'baby_llama',
//	    'title' => 'Baby llama',
//	    'parent' => 'mama_llama_link',
//	    'enabled' => FALSE,
//	  ]);
//	  $link_2 = MenuLinkMock::createMock([
//	    'id' => 'baby_llama_link_2',
//	    'route_name' => 'baby_llama',
//	    'title' => 'Baby llama',
//	    'parent' => 'baby_llama_link_1',
//	  ]);
//
//	  // Skip the "baby_llama_link_1" menu from parent ids as it is disabled.
//	  $link_2_parent_ids = ['mama_llama_link', ''];
//	  $data[] = [$request, ['baby_llama_link_2' => $link_2], Random::machineName(), $link_2, $link_2_parent_ids];
//
//	  // Test disabled child link.
//	  MenuLinkMock::createMock([
//	    'id' => 'baby_llama_link_1',
//	    'route_name' => 'baby_llama',
//	    'title' => 'Baby llama',
//	    'parent' => 'mama_llama_link',
//	  ]);
//	  $link_2 = MenuLinkMock::createMock([
//	    'id' => 'baby_llama_link_2',
//	    'route_name' => 'baby_llama',
//	    'title' => 'Baby llama',
//	    'parent' => 'baby_llama_link_1',
//	    'enabled' => FALSE,
//	  ]);
//
//	  // No active link is returned when the only matching link is disabled.
//	  $data[] = [$request, ['baby_llama_link_2' => $link_2], Random::machineName(), NULL, $empty_active_trail];
//
//	  // No active link is returned in case of a 403.
//	  $request = new Request();
//	  $request->attributes->set('_exception_statuscode', 403);
//	  $data[] = [$request, FALSE, Random::machineName(), NULL, $empty_active_trail];
//
//	  // No active link is returned when the route name is missing.
//	  $request = new Request();
//	  $data[] = [$request, FALSE, Random::machineName(), NULL, $empty_active_trail];
//
//	  return $data;
//	}
func MenuActiveTrailTest_provider_manual() []testkit.Case {
	var data []testkit.Case
	add := func(request *routing.Request, links *phparray.Array, menuName string, expectedLink menu.MenuLink, expectedTrail []string) {
		data = append(data, testkit.Case{Name: fmt.Sprintf("#%d", len(data)), Args: testkit.Args{request, links, menuName, expectedLink, expectedTrail}})
	}

	mockRoute := routing.NewRoute("")

	request := routing.NewRequest()
	request.Attributes.Set(routing.RouteNameAttribute, "baby_llama")
	request.Attributes.Set(routing.RouteObjectAttribute, mockRoute)
	request.Attributes.Set(routing.RawVariablesAttribute, phparray.New())

	link1 := menutest.CreateMock(phparray.Of(
		"id", "baby_llama_link_1",
		"route_name", "baby_llama",
		"title", "Baby llama",
		"parent", "mama_llama_link",
	))
	link2 := menutest.CreateMock(phparray.Of(
		"id", "baby_llama_link_2",
		"route_name", "baby_llama",
		"title", "Baby llama",
		"parent", "papa_llama_link",
	))

	// @see \Drupal\Core\Menu\MenuLinkManagerInterface::getParentIds()
	link1ParentIDs := []string{"baby_llama_link_1", "mama_llama_link", ""}
	emptyActiveTrail := []string{""}

	// No active link is returned when zero links match the current route.
	add(request, phparray.New(), machineName(), nil, emptyActiveTrail)

	// The first (and only) matching link is returned when one link matches the current
	// route.
	add(request, phparray.Of("baby_llama_link_1", link1), machineName(), link1, link1ParentIDs)

	// The first of multiple matching links is returned when multiple links match the
	// current route, where "first" is determined by sorting by key.
	add(request, phparray.Of("baby_llama_link_1", link1, "baby_llama_link_2", link2), machineName(), link1, link1ParentIDs)

	// Test disabled parent link.
	menutest.CreateMock(phparray.Of(
		"id", "baby_llama_link_1",
		"route_name", "baby_llama",
		"title", "Baby llama",
		"parent", "mama_llama_link",
		"enabled", false,
	))
	link2 = menutest.CreateMock(phparray.Of(
		"id", "baby_llama_link_2",
		"route_name", "baby_llama",
		"title", "Baby llama",
		"parent", "baby_llama_link_1",
	))

	// Skip the "baby_llama_link_1" menu from parent ids as it is disabled.
	link2ParentIDs := []string{"mama_llama_link", ""}
	add(request, phparray.Of("baby_llama_link_2", link2), machineName(), link2, link2ParentIDs)

	// Test disabled child link.
	menutest.CreateMock(phparray.Of(
		"id", "baby_llama_link_1",
		"route_name", "baby_llama",
		"title", "Baby llama",
		"parent", "mama_llama_link",
	))
	link2 = menutest.CreateMock(phparray.Of(
		"id", "baby_llama_link_2",
		"route_name", "baby_llama",
		"title", "Baby llama",
		"parent", "baby_llama_link_1",
		"enabled", false,
	))

	// No active link is returned when the only matching link is disabled.
	add(request, phparray.Of("baby_llama_link_2", link2), machineName(), nil, emptyActiveTrail)

	// No active link is returned in case of a 403.
	request = routing.NewRequest()
	request.Attributes.Set("_exception_statuscode", 403)
	// adapt: PHP's FALSE (no links expected) is a nil array.
	add(request, nil, machineName(), nil, emptyActiveTrail)

	// No active link is returned when the route name is missing.
	request = routing.NewRequest()
	add(request, nil, machineName(), nil, emptyActiveTrail)

	return data
}

// activeTrailTest holds the test's properties.
var activeTrailTest struct {
	requestStack         *routing.RequestStack
	currentRouteMatch    *routing.CurrentRouteMatch
	menuLinkManager      *fakeMenuLinkManager
	cache                *fakeCache
	lock                 *fakeLock
	pathMatcher          *fakePathMatcher
	cacheTagsInvalidator *fakeInvalidator
	menuActiveTrail      *menu.MenuActiveTrail
}

// activeTrailData is a data set of provider().
type activeTrailData struct {
	request       *routing.Request
	links         *phparray.Array
	menuName      string
	expectedLink  menu.MenuLink
	expectedTrail []string
}

func activeTrailCase(a testkit.Args) activeTrailData {
	d := activeTrailData{request: a.Get(0, nil).(*routing.Request), menuName: a.Str(2), expectedTrail: a.Get(4, nil).([]string)}
	d.links, _ = a.Get(1, nil).(*phparray.Array)
	if l, ok := a.Get(3, nil).(menu.MenuLink); ok {
		d.expectedLink = l
	}
	return d
}

// machineName is Random::machineName().
func machineName() string {
	name, err := utility.NewRandom().MachineName(8, true)
	if err != nil {
		return "menu_name"
	}
	return name
}

// fakeMenuLinkManager is the mock of MenuLinkManagerInterface: loadLinksByRoute() answers
// with links, getParentIds() from parentIDs (NULL otherwise, as willReturnMap() does).
type fakeMenuLinkManager struct {
	links       func(routeName string) *phparray.Array
	parentIDs   map[string]*phparray.Array
	loadCalls   int
	parentCalls int
}

var _ menu.MenuLinkManagerInterface = (*fakeMenuLinkManager)(nil)

func (m *fakeMenuLinkManager) LoadLinksByRoute(ctx context.Context, routeName string, routeParameters *phparray.Array, menuName string) (*phparray.Array, error) {
	m.loadCalls++
	if m.links == nil {
		return phparray.New(), nil
	}
	return m.links(routeName), nil
}

func (m *fakeMenuLinkManager) GetParentIds(ctx context.Context, id string) (*phparray.Array, error) {
	m.parentCalls++
	if p, ok := m.parentIDs[id]; ok {
		return p.Copy(), nil
	}
	return nil, nil
}

func (m *fakeMenuLinkManager) GetDefinitions(ctx context.Context) (*phparray.Array, error) {
	return phparray.New(), nil
}
func (m *fakeMenuLinkManager) Rebuild(ctx context.Context) error { return nil }
func (m *fakeMenuLinkManager) GetDefinition(ctx context.Context, pluginID string, exceptionOnInvalid bool) (*phparray.Array, error) {
	return nil, nil
}
func (m *fakeMenuLinkManager) HasDefinition(ctx context.Context, pluginID string) (bool, error) {
	return false, nil
}
func (m *fakeMenuLinkManager) CreateInstance(ctx context.Context, pluginID string, configuration *phparray.Array) (menu.MenuLink, error) {
	return nil, nil
}
func (m *fakeMenuLinkManager) DeleteLinksInMenu(ctx context.Context, menuName string) error {
	return nil
}
func (m *fakeMenuLinkManager) RemoveDefinition(ctx context.Context, id string, persist bool) error {
	return nil
}
func (m *fakeMenuLinkManager) MenuNameInUse(ctx context.Context, menuName string) (bool, error) {
	return false, nil
}
func (m *fakeMenuLinkManager) CountMenuLinks(ctx context.Context, menuName string) (int64, error) {
	return 0, nil
}
func (m *fakeMenuLinkManager) GetChildIds(ctx context.Context, id string) (*phparray.Array, error) {
	return nil, nil
}
func (m *fakeMenuLinkManager) AddDefinition(ctx context.Context, id string, definition *phparray.Array) (menu.MenuLink, error) {
	return nil, nil
}
func (m *fakeMenuLinkManager) UpdateDefinition(ctx context.Context, id string, newDefinitionValues *phparray.Array, persist bool) (menu.MenuLink, error) {
	return nil, nil
}
func (m *fakeMenuLinkManager) ResetLink(ctx context.Context, id string) (menu.MenuLink, error) {
	return nil, nil
}
func (m *fakeMenuLinkManager) ResetDefinitions() {}

// fakeCache is the mock of CacheBackendInterface: every get() misses; set() cids are
// recorded.
type fakeCache struct {
	sets []string
}

var _ cache.Backend = (*fakeCache)(nil)

func (c *fakeCache) Get(ctx context.Context, cid string, allowInvalid bool) (*cache.Item, error) {
	return nil, nil
}
func (c *fakeCache) GetMultiple(ctx context.Context, cids []string, allowInvalid bool) (map[string]*cache.Item, []string, error) {
	return map[string]*cache.Item{}, cids, nil
}
func (c *fakeCache) Set(ctx context.Context, cid string, data any, expire int64, tags []string) error {
	c.sets = append(c.sets, cid)
	return nil
}
func (c *fakeCache) SetMultiple(ctx context.Context, items []cache.SetItem) error { return nil }
func (c *fakeCache) Delete(ctx context.Context, cid string) error                 { return nil }
func (c *fakeCache) DeleteMultiple(ctx context.Context, cids []string) error      { return nil }
func (c *fakeCache) DeleteAll(ctx context.Context) error                          { return nil }
func (c *fakeCache) Invalidate(ctx context.Context, cid string) error             { return nil }
func (c *fakeCache) InvalidateMultiple(ctx context.Context, cids []string) error {
	return nil
}
func (c *fakeCache) InvalidateAll(ctx context.Context) error     { return nil }
func (c *fakeCache) GarbageCollection(ctx context.Context) error { return nil }
func (c *fakeCache) RemoveBin(ctx context.Context) error         { return nil }

// fakeLock is the mock of LockBackendInterface: acquire() succeeds.
type fakeLock struct{ lock.Null }

// fakePathMatcher is the mock of PathMatcherInterface.
type fakePathMatcher struct{ front bool }

func (p *fakePathMatcher) IsFrontPage(ctx context.Context) bool { return p.front }

// fakeInvalidator is the mock of CacheTagsInvalidatorInterface: the calls are recorded.
type fakeInvalidator struct{ calls [][]string }

func (i *fakeInvalidator) InvalidateTags(ctx context.Context, tags []string) error {
	i.calls = append(i.calls, append([]string{}, tags...))
	return nil
}
