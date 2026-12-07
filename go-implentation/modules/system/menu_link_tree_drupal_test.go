// Ported from Drupal 11.4.14 core/modules/system/tests/src/Unit/Menu/MenuLinkTreeTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package system_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu/menutest"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// MenuLinkTreeTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->menuLinkTree = new MenuLinkTree(
//	    $this->createMock('\Drupal\Core\Menu\MenuTreeStorageInterface'),
//	    $this->createMock('\Drupal\Core\Menu\MenuLinkManagerInterface'),
//	    $this->createMock('\Drupal\Core\Routing\RouteProviderInterface'),
//	    $this->createMock('\Drupal\Core\Menu\MenuActiveTrailInterface'),
//	    $this->createMock(CallableResolver::class)
//	  );
//
//	  $cache_contexts_manager = $this->getMockBuilder('Drupal\Core\Cache\Context\CacheContextsManager')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $cache_contexts_manager->method('assertValidTokens')->willReturn(TRUE);
//	  $container = new ContainerBuilder();
//	  $container->set('cache_contexts_manager', $cache_contexts_manager);
//	  \Drupal::setContainer($container);
//	}
func MenuLinkTreeTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: build() needs none of the mocked services, and cache contexts are not
	// validated (no cache_contexts_manager).
	menuLinkTree = &menu.MenuLinkTree{}
}

// MenuLinkTreeTest_testBuildCacheability ports:
//
//	#[DataProvider('providerTestBuildCacheability')]
//	public function testBuildCacheability($description, $tree, $expected_build, $access, array $access_cache_contexts = []): void {
//	  if ($access !== NULL) {
//	    $access->addCacheContexts($access_cache_contexts);
//	  }
//	  $build = $this->menuLinkTree->build($tree);
//	  $this->assertEquals($expected_build, $build, $description);
//	}
func MenuLinkTreeTest_testBuildCacheability(t *testing.T, a testkit.Args) {
	description := a.Str(0)
	tree := a.Get(1, nil).(*phparray.Array)
	expectedBuild := a.Get(2, nil).(*phparray.Array)
	accessCacheContexts, _ := a.Get(4, nil).([]string)
	if access, ok := a.Get(3, nil).(*access.AccessResult); ok && access != nil {
		access.AddCacheContexts(accessCacheContexts)
	}
	build, err := menuLinkTree.Build(context.Background(), tree)
	if !assert.NoError(t, err) {
		return
	}
	// adapt: assertEquals() on Url and Attribute objects compares their properties; they
	// are compared through comparable().
	want, got := comparable(expectedBuild), comparable(build)
	assert.True(t, phparray.LooseEqual(want, got), fmt.Sprintf("%s\nwant: %s\n got: %s", description, phparray.PrintR(want), phparray.PrintR(got)))
}

// MenuLinkTreeTest_providerTestBuildCacheability_manual ports the data provider:
//
//	public static function providerTestBuildCacheability() {
//	  $base_expected_build_empty = [
//	    '#cache' => [
//	      'contexts' => [],
//	      'tags' => [],
//	      'max-age' => Cache::PERMANENT,
//	    ],
//	  ];
//	  $base_expected_build = [
//	    '#cache' => [
//	      'contexts' => [],
//	      'tags' => [
//	        'config:system.menu.mock',
//	      ],
//	      'max-age' => Cache::PERMANENT,
//	    ],
//	    '#sorted' => TRUE,
//	    '#menu_name' => 'mock',
//	    '#theme' => 'menu__mock',
//	    '#items' => [
//	      // To be filled when generating test cases, using $get_built_element().
//	    ],
//	  ];
//
//	  $get_built_element = function (MenuLinkTreeElement $element) {
//	    $return = [
//	      'attributes' => new Attribute(),
//	      'title' => $element->link->getTitle(),
//	      'url' => new Url($element->link->getRouteName(), $element->link->getRouteParameters(), ['set_active_class' => TRUE]),
//	      'below' => [],
//	      'original_link' => $element->link,
//	      'is_expanded' => FALSE,
//	      'is_collapsed' => FALSE,
//	      'in_active_trail' => FALSE,
//	    ];
//
//	    if ($element->hasChildren && !empty($element->subtree)) {
//	      $return['is_expanded'] = TRUE;
//	    }
//	    elseif ($element->hasChildren) {
//	      $return['is_collapsed'] = TRUE;
//	    }
//	    if ($element->inActiveTrail) {
//	      $return['in_active_trail'] = TRUE;
//	    }
//
//	    return $return;
//	  };
//
//	  // The three access scenarios described in this method's documentation.
//	  $access_scenarios = [
//	    [NULL, []],
//	    [AccessResult::allowed(), ['access:allowed']],
//	    [AccessResult::neutral(), ['access:neutral']],
//	  ];
//
//	  // The two links scenarios described in this method's documentation.
//	  $cache_defaults = ['cache_max_age' => Cache::PERMANENT, 'cache_tags' => []];
//	  $links_scenarios = [
//	    [
//	      MenuLinkMock::createMock([
//	        'id' => 'test.example1',
//	        'route_name' => 'example1',
//	        'title' => 'Example 1',
//	      ]),
//	      MenuLinkMock::createMock([
//	        'id' => 'test.example2',
//	        'route_name' => 'example1',
//	        'title' => 'Example 2',
//	        'metadata' => ['cache_contexts' => ['llama']] + $cache_defaults,
//	      ]),
//	    ],
//	    [
//	      MenuLinkMock::createMock([
//	        'id' => 'test.example1',
//	        'route_name' => 'example1',
//	        'title' => 'Example 1',
//	        'metadata' => ['cache_contexts' => ['foo']] + $cache_defaults,
//	      ]),
//	      MenuLinkMock::createMock([
//	        'id' => 'test.example2',
//	        'route_name' => 'example1',
//	        'title' => 'Example 2',
//	        'metadata' => ['cache_contexts' => ['bar']] + $cache_defaults,
//	      ]),
//	    ],
//	  ];
//
//	  $data = [];
//
//	  // Empty tree.
//	  $data[] = [
//	    'description' => 'Empty tree.',
//	    'tree' => [],
//	    'expected_build' => $base_expected_build_empty,
//	    'access' => NULL,
//	    'access_cache_contexts' => [],
//	  ];
//
//	  for ($i = 0; $i < count($access_scenarios); $i++) {
//	    [$access, $access_cache_contexts] = $access_scenarios[$i];
//
//	    for ($j = 0; $j < count($links_scenarios); $j++) {
//	      $links = $links_scenarios[$j];
//
//	      // Single-element tree.
//	      $tree = [
//	        new MenuLinkTreeElement($links[0], FALSE, 0, FALSE, []),
//	      ];
//	      $tree[0]->access = $access;
//	      if ($access === NULL || $access->isAllowed()) {
//	        $expected_build = $base_expected_build;
//	        $expected_build['#items']['test.example1'] = $get_built_element($tree[0]);
//	      }
//	      else {
//	        $expected_build = $base_expected_build_empty;
//	      }
//	      $expected_build['#cache']['contexts'] = array_merge($expected_build['#cache']['contexts'], $access_cache_contexts, $links[0]->getCacheContexts());
//	      $data[] = [
//	        'description' => "Single-item tree; access=$i; link=$j.",
//	        'tree' => $tree,
//	        'expected_build' => $expected_build,
//	        'access' => $access,
//	        'access_cache_contexts' => $access_cache_contexts,
//	      ];
//
//	      // Single-level tree.
//	      $tree = [
//	        new MenuLinkTreeElement($links[0], FALSE, 0, FALSE, []),
//	        new MenuLinkTreeElement($links[1], FALSE, 0, FALSE, []),
//	      ];
//	      $tree[0]->access = $access;
//	      $expected_build = $base_expected_build;
//	      if ($access === NULL || $access->isAllowed()) {
//	        $expected_build['#items']['test.example1'] = $get_built_element($tree[0]);
//	      }
//	      $expected_build['#items']['test.example2'] = $get_built_element($tree[1]);
//	      $expected_build['#cache']['contexts'] = array_merge($expected_build['#cache']['contexts'], $access_cache_contexts, $links[0]->getCacheContexts(), $links[1]->getCacheContexts());
//	      $data[] = [
//	        'description' => "Single-level tree; access=$i; link=$j.",
//	        'tree' => $tree,
//	        'expected_build' => $expected_build,
//	        'access' => $access,
//	        'access_cache_contexts' => $access_cache_contexts,
//	      ];
//
//	      // Multi-level tree.
//	      $multi_level_root_a = MenuLinkMock::createMock([
//	        'id' => 'test.root_a',
//	        'route_name' => 'root_a',
//	        'title' => 'Root A',
//	      ]);
//	      $multi_level_root_b = MenuLinkMock::createMock([
//	        'id' => 'test.root_b',
//	        'route_name' => 'root_b',
//	        'title' => 'Root B',
//	      ]);
//	      $multi_level_parent_c = MenuLinkMock::createMock([
//	        'id' => 'test.parent_c',
//	        'route_name' => 'parent_c',
//	        'title' => 'Parent C',
//	      ]);
//	      $tree = [
//	        new MenuLinkTreeElement($multi_level_root_a, TRUE, 0, FALSE, [
//	          new MenuLinkTreeElement($multi_level_parent_c, TRUE, 0, FALSE, [
//	            new MenuLinkTreeElement($links[0], FALSE, 0, FALSE, []),
//	          ]),
//	        ]),
//	        new MenuLinkTreeElement($multi_level_root_b, TRUE, 0, FALSE, [
//	          new MenuLinkTreeElement($links[1], FALSE, 1, FALSE, []),
//	        ]),
//	      ];
//	      $tree[0]->subtree[0]->subtree[0]->access = $access;
//	      $expected_build = $base_expected_build;
//	      $expected_build['#items']['test.root_a'] = $get_built_element($tree[0]);
//	      $expected_build['#items']['test.root_a']['below']['test.parent_c'] = $get_built_element($tree[0]->subtree[0]);
//	      if ($access === NULL || $access->isAllowed()) {
//	        $expected_build['#items']['test.root_a']['below']['test.parent_c']['below']['test.example1'] = $get_built_element($tree[0]->subtree[0]->subtree[0]);
//	      }
//	      $expected_build['#items']['test.root_b'] = $get_built_element($tree[1]);
//	      $expected_build['#items']['test.root_b']['below']['test.example2'] = $get_built_element($tree[1]->subtree[0]);
//	      $expected_build['#cache']['contexts'] = array_merge($expected_build['#cache']['contexts'], $access_cache_contexts, $links[0]->getCacheContexts(), $links[1]->getCacheContexts());
//	      $data[] = [
//	        'description' => "Multi-level tree; access=$i; link=$j.",
//	        'tree' => $tree,
//	        'expected_build' => $expected_build,
//	        'access' => $access,
//	        'access_cache_contexts' => $access_cache_contexts,
//	      ];
//	    }
//	  }
//
//	  return $data;
//	}
func MenuLinkTreeTest_providerTestBuildCacheability_manual() []testkit.Case {
	baseExpectedBuildEmpty := func() *phparray.Array {
		return phparray.Of(
			"#cache", phparray.Of(
				"contexts", phparray.New(),
				"tags", phparray.New(),
				"max-age", int64(cache.Permanent),
			),
		)
	}
	baseExpectedBuild := func() *phparray.Array {
		return phparray.Of(
			"#cache", phparray.Of(
				"contexts", phparray.New(),
				"tags", phparray.List("config:system.menu.mock"),
				"max-age", int64(cache.Permanent),
			),
			"#sorted", true,
			"#menu_name", "mock",
			"#theme", "menu__mock",
			// To be filled when generating test cases, using getBuiltElement().
			"#items", phparray.New(),
		)
	}

	getBuiltElement := func(element *menu.MenuLinkTreeElement) *phparray.Array {
		ret := phparray.Of(
			"attributes", coretemplate.NewAttribute(nil),
			"title", element.Link.Title(),
			"url", routing.FromRoute(element.Link.RouteName(), element.Link.RouteParameters(), phparray.Of("set_active_class", true)),
			"below", phparray.New(),
			"original_link", element.Link,
			"is_expanded", false,
			"is_collapsed", false,
			"in_active_trail", false,
		)
		if element.HasChildren && element.Subtree.Len() > 0 {
			ret.Set("is_expanded", true)
		} else if element.HasChildren {
			ret.Set("is_collapsed", true)
		}
		if element.InActiveTrail {
			ret.Set("in_active_trail", true)
		}
		return ret
	}

	// The three access scenarios described in this method's documentation.
	type accessScenario struct {
		access   *access.AccessResult
		contexts []string
	}
	accessScenarios := []accessScenario{
		{nil, []string{}},
		{access.Allowed(), []string{"access:allowed"}},
		{access.Neutral(), []string{"access:neutral"}},
	}

	// The two links scenarios described in this method's documentation.
	metadata := func(contexts ...string) *phparray.Array {
		return phparray.Of("cache_contexts", phparray.List(toAny(contexts)...), "cache_max_age", int64(cache.Permanent), "cache_tags", phparray.New())
	}
	linksScenarios := [][2]*menutest.MenuLinkMock{
		{
			menutest.CreateMock(phparray.Of("id", "test.example1", "route_name", "example1", "title", "Example 1")),
			menutest.CreateMock(phparray.Of("id", "test.example2", "route_name", "example1", "title", "Example 2", "metadata", metadata("llama"))),
		},
		{
			menutest.CreateMock(phparray.Of("id", "test.example1", "route_name", "example1", "title", "Example 1", "metadata", metadata("foo"))),
			menutest.CreateMock(phparray.Of("id", "test.example2", "route_name", "example1", "title", "Example 2", "metadata", metadata("bar"))),
		},
	}

	var data []testkit.Case
	add := func(description string, tree, expectedBuild *phparray.Array, a *access.AccessResult, contexts []string) {
		data = append(data, testkit.Case{Name: description, Args: testkit.Args{description, tree, expectedBuild, a, contexts}})
	}
	// setAccess is `$element->access = $access`; NULL stays an unset access.
	setAccess := func(e *menu.MenuLinkTreeElement, a *access.AccessResult) {
		if a != nil {
			e.Access = a
		}
	}
	allowed := func(a *access.AccessResult) bool { return a == nil || a.IsAllowed() }
	setContexts := func(build *phparray.Array, contexts ...[]string) {
		merged := build.Value("#cache").(*phparray.Array).Value("contexts").(*phparray.Array)
		for _, c := range contexts {
			for _, s := range c {
				merged.Append(s)
			}
		}
	}
	items := func(build *phparray.Array) *phparray.Array { return build.Value("#items").(*phparray.Array) }
	el := func(link menu.MenuLink, hasChildren bool, depth int64, subtree ...*menu.MenuLinkTreeElement) *menu.MenuLinkTreeElement {
		st := phparray.New()
		for _, e := range subtree {
			st.Append(e)
		}
		return menu.NewMenuLinkTreeElement(link, hasChildren, depth, false, st)
	}

	// Empty tree.
	add("Empty tree.", phparray.New(), baseExpectedBuildEmpty(), nil, []string{})

	for i, sc := range accessScenarios {
		a, accessCacheContexts := sc.access, sc.contexts

		for j, links := range linksScenarios {
			// Single-element tree.
			e0 := el(links[0], false, 0)
			tree := phparray.List(e0)
			setAccess(e0, a)
			var expectedBuild *phparray.Array
			if allowed(a) {
				expectedBuild = baseExpectedBuild()
				items(expectedBuild).Set("test.example1", getBuiltElement(e0))
			} else {
				expectedBuild = baseExpectedBuildEmpty()
			}
			setContexts(expectedBuild, accessCacheContexts, links[0].CacheContexts())
			add(fmt.Sprintf("Single-item tree; access=%d; link=%d.", i, j), tree, expectedBuild, a, accessCacheContexts)

			// Single-level tree.
			e0, e1 := el(links[0], false, 0), el(links[1], false, 0)
			tree = phparray.List(e0, e1)
			setAccess(e0, a)
			expectedBuild = baseExpectedBuild()
			if allowed(a) {
				items(expectedBuild).Set("test.example1", getBuiltElement(e0))
			}
			items(expectedBuild).Set("test.example2", getBuiltElement(e1))
			setContexts(expectedBuild, accessCacheContexts, links[0].CacheContexts(), links[1].CacheContexts())
			add(fmt.Sprintf("Single-level tree; access=%d; link=%d.", i, j), tree, expectedBuild, a, accessCacheContexts)

			// Multi-level tree.
			multiLevelRootA := menutest.CreateMock(phparray.Of("id", "test.root_a", "route_name", "root_a", "title", "Root A"))
			multiLevelRootB := menutest.CreateMock(phparray.Of("id", "test.root_b", "route_name", "root_b", "title", "Root B"))
			multiLevelParentC := menutest.CreateMock(phparray.Of("id", "test.parent_c", "route_name", "parent_c", "title", "Parent C"))
			leaf0 := el(links[0], false, 0)
			parentC := el(multiLevelParentC, true, 0, leaf0)
			rootA := el(multiLevelRootA, true, 0, parentC)
			leaf1 := el(links[1], false, 1)
			rootB := el(multiLevelRootB, true, 0, leaf1)
			tree = phparray.List(rootA, rootB)
			setAccess(leaf0, a)
			expectedBuild = baseExpectedBuild()
			builtA := getBuiltElement(rootA)
			items(expectedBuild).Set("test.root_a", builtA)
			builtC := getBuiltElement(parentC)
			builtA.Value("below").(*phparray.Array).Set("test.parent_c", builtC)
			if allowed(a) {
				builtC.Value("below").(*phparray.Array).Set("test.example1", getBuiltElement(leaf0))
			}
			builtB := getBuiltElement(rootB)
			items(expectedBuild).Set("test.root_b", builtB)
			builtB.Value("below").(*phparray.Array).Set("test.example2", getBuiltElement(leaf1))
			setContexts(expectedBuild, accessCacheContexts, links[0].CacheContexts(), links[1].CacheContexts())
			add(fmt.Sprintf("Multi-level tree; access=%d; link=%d.", i, j), tree, expectedBuild, a, accessCacheContexts)
		}
	}

	return data
}

// menuLinkTree is the test's $this->menuLinkTree.
var menuLinkTree *menu.MenuLinkTree

func toAny(s []string) []any {
	out := make([]any, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}

// comparable turns a build into plain arrays for assertEquals(): a Url into its route name,
// parameters and options, an Attribute into its rendering, a menu link into its plugin ID
// (MenuLinkMock objects with the same definition are equal in PHP).
func comparable(v any) any {
	switch x := v.(type) {
	case *phparray.Array:
		out := phparray.New()
		for k, e := range x.All() {
			out.Set(k, comparable(e))
		}
		return out
	case *routing.URL:
		return phparray.Of("Url", x.RouteName(), "route_parameters", comparable(x.RouteParameters()), "options", comparable(x.Options()))
	case *coretemplate.Attribute:
		return phparray.Of("Attribute", x.String())
	case menu.MenuLink:
		return phparray.Of("MenuLink", x.PluginID(), "definition", comparable(x.PluginDefinition()))
	}
	return v
}
