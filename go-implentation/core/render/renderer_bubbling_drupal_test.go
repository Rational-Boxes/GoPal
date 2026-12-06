// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/RendererBubblingTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"context"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// bubblingTestClass is the BubblingTest class, whose static methods render arrays name.
const bubblingTestClass = `Drupal\Tests\Core\Render\BubblingTest`

// bubblingState is \Drupal::state() for BubblingTest's callbacks.
var bubblingState map[string]bool

// attachedValue is $element['#attached'][key].
func attachedValue(element *phparray.Array, key string) any {
	attached, _ := element.Value("#attached").(*phparray.Array)
	if attached == nil {
		return nil
	}
	return attached.Value(key)
}

// bubblingTestBuild converts providerTestBubblingWithPrerender()'s build: the PHP callback
// expression __NAMESPACE__ . '\\BubblingTest::method' becomes the callback's name.
func bubblingTestBuild(t *testing.T, v any) *phparray.Array {
	var resolve func(v any) any
	resolve = func(v any) any {
		switch x := v.(type) {
		case testkit.PHP:
			if i := strings.Index(x.Source, "BubblingTest::"); i >= 0 {
				return bubblingTestClass + "::" + strings.TrimSuffix(x.Source[i+len("BubblingTest::"):], "'")
			}
			t.Fatalf("unresolved PHP value %s", x.Source)
		case testkit.List:
			out := phparray.New()
			for _, e := range x {
				out.Append(resolve(e))
			}
			return out
		case testkit.Map:
			out := phparray.New()
			for _, p := range x {
				out.Set(testkit.Array(p.Key), resolve(p.Value))
			}
			return out
		}
		return v
	}
	build, _ := resolve(v).(*phparray.Array)
	return build
}

// registerBubblingTestCallbacks registers BubblingTest's trusted callbacks with the renderer.
func registerBubblingTestCallbacks() {
	renderer.Callbacks[bubblingTestClass+"::bubblingPreRender"] = render.PreRenderFunc(bubblingPreRender)
	renderer.Callbacks[bubblingTestClass+"::bubblingNestedPreRenderUncached"] = render.PreRenderFunc(func(ctx context.Context, elements *phparray.Array) (*phparray.Array, error) {
		bubblingState["bubbling_nested_pre_render_uncached"] = true
		elements.Set("#markup", "Nested!")
		return elements, nil
	})
	renderer.Callbacks[bubblingTestClass+"::bubblingNestedPreRenderCached"] = render.PreRenderFunc(func(ctx context.Context, elements *phparray.Array) (*phparray.Array, error) {
		bubblingState["bubbling_nested_pre_render_cached"] = true
		return elements, nil
	})
	renderer.Callbacks[bubblingTestClass+"::bubblingPlaceholder"] = render.LazyBuilderFunc(func(ctx context.Context, args []any) (*phparray.Array, error) {
		return phparray.Of("#markup", "Placeholder!"+str(args[0])+str(args[1])), nil
	})
	renderer.Callbacks[bubblingTestClass+"::bubblingCacheOverwritePrerender"] = render.PreRenderFunc(func(ctx context.Context, elements *phparray.Array) (*phparray.Array, error) {
		// Overwrite the #cache entry with new data.
		elements.Set("#cache", phparray.Of("keys", phparray.List("llama", "foo")))
		elements.Set("#markup", "Setting cache keys just now!")
		return elements, nil
	})
}

// bubblingPreRender is BubblingTest::bubblingPreRender(): $elements += the children below.
func bubblingPreRender(ctx context.Context, elements *phparray.Array) (*phparray.Array, error) {
	add := phparray.Of(
		"child_cache_context", phparray.Of(
			"#cache", phparray.Of("contexts", phparray.List("child.cache_context")),
			"#markup", "Cache context!",
		),
		"child_cache_tag", phparray.Of(
			"#cache", phparray.Of("tags", phparray.List("child:cache_tag")),
			"#markup", "Cache tag!",
		),
		"child_asset", phparray.Of(
			"#attached", phparray.Of("drupalSettings", phparray.Of("foo", "bar")),
			"#markup", "Asset!",
		),
		"child_placeholder", phparray.Of(
			"#create_placeholder", true,
			"#lazy_builder", phparray.List(bubblingTestClass+"::bubblingPlaceholder", phparray.List("bar", "stool")),
		),
		"child_nested_pre_render_uncached", phparray.Of(
			"#cache", phparray.Of("keys", phparray.List("uncached_nested")),
			"#pre_render", phparray.List(bubblingTestClass+"::bubblingNestedPreRenderUncached"),
		),
		"child_nested_pre_render_cached", phparray.Of(
			"#cache", phparray.Of("keys", phparray.List("cached_nested")),
			"#pre_render", phparray.List(bubblingTestClass+"::bubblingNestedPreRenderCached"),
		),
	)
	for k, v := range add.All() {
		if !elements.Has(k) {
			elements.Set(k, v)
		}
	}
	return elements, nil
}

// RendererBubblingTest_setUp ports:
//
//	protected function setUp(): void {
//	  // Disable the required cache contexts, so that this test can test just the
//	  // bubbling behavior.
//	  $this->rendererConfig['required_cache_contexts'] = [];
//
//	  parent::setUp();
//	}
func RendererBubblingTest_setUp(t *testing.T) {
	RendererTestBase_setUp(t)
	// Disable the required cache contexts, so that this test can test just the
	// bubbling behavior.
	renderer.RequiredCacheContexts = []string{}
}

// RendererBubblingTest_testBubblingWithoutPreRender ports:
//
//	public function testBubblingWithoutPreRender(): void {
//	  $this->setUpRequest();
//	  $this->setUpMemoryCache();
//
//	  $this->cacheContextsManager->expects($this->any())
//	    ->method('convertTokensToKeys')
//	    ->willReturnArgument(0);
//
//	  // Create an element with a child and subchild. Each element loads a
//	  // different library using #attached.
//	  $element = [
//	    '#type' => 'container',
//	    '#cache' => [
//	      'keys' => ['test', 'renderer', 'children_attached'],
//	    ],
//	    '#attached' => ['library' => ['test/parent']],
//	    '#title' => 'Parent',
//	  ];
//	  $element['child'] = [
//	    '#type' => 'container',
//	    '#attached' => ['library' => ['test/child']],
//	    '#title' => 'Child',
//	  ];
//	  $element['child']['subchild'] = [
//	    '#attached' => ['library' => ['test/subchild']],
//	    '#markup' => 'Subchild',
//	  ];
//
//	  // Render the element and verify the presence of #attached JavaScript.
//	  $this->renderer->renderRoot($element);
//	  $expected_libraries = ['test/parent', 'test/child', 'test/subchild'];
//	  $this->assertEquals($element['#attached']['library'], $expected_libraries, 'The element, child and subchild #attached libraries are included.');
//
//	  // Load the element from cache and verify the presence of the #attached
//	  // JavaScript.
//	  $element = ['#cache' => ['keys' => ['test', 'renderer', 'children_attached']]];
//	  // Verify that the element was retrieved from the cache.
//	  $this->assertNotEmpty($this->renderer->renderRoot($element));
//	  $this->assertEquals($element['#attached']['library'], $expected_libraries, 'The element, child and subchild #attached libraries are included.');
//	}
func RendererBubblingTest_testBubblingWithoutPreRender(t *testing.T) {
	RendererTestBase_setUpRequest(t, "GET")
	RendererTestBase_setUpMemoryCache(t)
	// convertTokensToKeys() keeps the setUp() expectation, which PHPUnit consults first.

	// Create an element with a child and subchild. Each element loads a
	// different library using #attached.
	element := phparray.Of(
		"#type", "container",
		"#cache", phparray.Of("keys", phparray.List("test", "renderer", "children_attached")),
		"#attached", phparray.Of("library", phparray.List("test/parent")),
		"#title", "Parent",
	)
	element.Set("child", phparray.Of(
		"#type", "container",
		"#attached", phparray.Of("library", phparray.List("test/child")),
		"#title", "Child",
	))
	element.Value("child").(*phparray.Array).Set("subchild", phparray.Of(
		"#attached", phparray.Of("library", phparray.List("test/subchild")),
		"#markup", "Subchild",
	))

	// Render the element and verify the presence of #attached JavaScript.
	_, err := renderer.RenderRoot(testCtx, element)
	assert.NoError(t, err)
	expectedLibraries := phparray.List("test/parent", "test/child", "test/subchild")
	assert.Equal[any](t, attachedValue(element, "library"), expectedLibraries, "The element, child and subchild #attached libraries are included.")

	// Load the element from cache and verify the presence of the #attached
	// JavaScript.
	element = phparray.Of("#cache", phparray.Of("keys", phparray.List("test", "renderer", "children_attached")))
	// Verify that the element was retrieved from the cache.
	out, err := renderer.RenderRoot(testCtx, element)
	assert.NoError(t, err)
	assert.True(t, out != nil && out.String() != "")
	assert.Equal[any](t, attachedValue(element, "library"), expectedLibraries, "The element, child and subchild #attached libraries are included.")
}

// RendererBubblingTest_testContextBubblingCustomCacheBin ports:
//
//	public function testContextBubblingCustomCacheBin(): void {
//	  $bin = $this->randomMachineName();
//
//	  $this->setUpRequest();
//	  $this->memoryCache = new VariationCache($this->requestStack, new MemoryBackend(new Time($this->requestStack)), $this->cacheContextsManager);
//	  $custom_cache = new VariationCache($this->requestStack, new MemoryBackend(new Time($this->requestStack)), $this->cacheContextsManager);
//
//	  $this->cacheFactory->expects($this->atLeastOnce())
//	    ->method('get')
//	    ->with($bin)
//	    ->willReturnCallback(function ($requested_bin) use ($bin, $custom_cache) {
//	      if ($requested_bin === $bin) {
//	        return $custom_cache;
//	      }
//	      else {
//	        throw new \Exception();
//	      }
//	    });
//	  $this->cacheContextsManager->expects($this->any())
//	    ->method('convertTokensToKeys')
//	    ->willReturnArgument(0);
//
//	  $build = [
//	    '#cache' => [
//	      'keys' => ['parent'],
//	      'contexts' => ['foo'],
//	      'bin' => $bin,
//	    ],
//	    '#markup' => 'parent',
//	    'child' => [
//	      '#cache' => [
//	        'contexts' => ['bar'],
//	        'max-age' => 3600,
//	      ],
//	    ],
//	  ];
//	  $this->renderer->renderRoot($build);
//
//	  $this->assertRenderCacheItem(['parent'], [
//	    '#attached' => [],
//	    '#cache' => [
//	      'contexts' => ['bar', 'foo'],
//	      'tags' => [],
//	      'max-age' => 3600,
//	    ],
//	    '#markup' => 'parent',
//	  ], $bin);
//	}
func RendererBubblingTest_testContextBubblingCustomCacheBin(t *testing.T) {
	bin := testkit.RandomMachineName(t, 8)

	RendererTestBase_setUpRequest(t, "GET")
	cacheFactory.memory = cache.NewVariationCache(requestTime{}, cache.NewMemoryBackend(requestTime{}), cacheContextsManagerMock{})
	customCache := cache.NewVariationCache(requestTime{}, cache.NewMemoryBackend(requestTime{}), cacheContextsManagerMock{})

	// get() is expected at least once, with $bin; any other bin throws.
	cacheFactory.mode = "bins"
	cacheFactory.bins = map[string]*cache.VariationCache{bin: customCache}

	build := phparray.Of(
		"#cache", phparray.Of(
			"keys", phparray.List("parent"),
			"contexts", phparray.List("foo"),
			"bin", bin,
		),
		"#markup", "parent",
		"child", phparray.Of(
			"#cache", phparray.Of(
				"contexts", phparray.List("bar"),
				"max-age", int64(3600),
			),
		),
	)
	_, err := renderer.RenderRoot(testCtx, build)
	assert.NoError(t, err)

	RendererTestBase_assertRenderCacheItem(t, []string{"parent"}, phparray.Of(
		"#attached", phparray.New(),
		"#cache", phparray.Of(
			"contexts", phparray.List("bar", "foo"),
			"tags", phparray.New(),
			"max-age", int64(3600),
		),
		"#markup", "parent",
	), bin)
}

// RendererBubblingTest_testContextBubblingEdgeCases ports:
//
//	#[DataProvider('providerTestContextBubblingEdgeCases')]
//	public function testContextBubblingEdgeCases(array $element, array $expected_top_level_contexts, $expected_cache_item): void {
//	  $this->setUpRequest();
//	  $this->setUpMemoryCache();
//	  $this->cacheContextsManager->expects($this->any())
//	    ->method('convertTokensToKeys')
//	    ->willReturnArgument(0);
//
//	  $this->renderer->renderRoot($element);
//
//	  $this->assertEqualsCanonicalizing($expected_top_level_contexts, $element['#cache']['contexts'], 'Expected cache contexts found.');
//	  $this->assertRenderCacheItem($element['#cache']['keys'], $expected_cache_item);
//	}
func RendererBubblingTest_testContextBubblingEdgeCases(t *testing.T, a testkit.Args) {
	element := testkit.ToArray(a.Get(0, nil))
	expectedTopLevelContexts := testkit.ToArray(a.Get(1, nil))
	expectedCacheItem := testkit.ToArray(a.Get(2, nil))
	RendererTestBase_setUpRequest(t, "GET")
	RendererTestBase_setUpMemoryCache(t)

	_, err := renderer.RenderRoot(testCtx, element)
	assert.NoError(t, err)

	c, _ := element.Value("#cache").(*phparray.Array)
	if c == nil {
		t.Fatalf("no #cache after rendering: %s", dump(element))
	}
	if !equalsCanonicalizing(expectedTopLevelContexts, c.Value("contexts")) {
		t.Errorf("Expected cache contexts found: got %s, want %s", dump(c.Value("contexts")), dump(expectedTopLevelContexts))
	}
	RendererTestBase_assertRenderCacheItem(t, stringList(c.Value("keys")), expectedCacheItem, "")
}

// RendererBubblingTest_testConditionalCacheContextBubblingSelfHealing ports:
//
//	public function testConditionalCacheContextBubblingSelfHealing(): void {
//	  $current_user_role = &$this->currentUserRole;
//
//	  $this->setUpRequest();
//	  $this->setUpMemoryCache();
//
//	  $test_element = [
//	    '#cache' => [
//	      'keys' => ['parent'],
//	      'tags' => ['a'],
//	    ],
//	    '#markup' => 'parent',
//	    'child' => [
//	      '#cache' => [
//	        'contexts' => ['user.roles'],
//	        'tags' => ['b'],
//	      ],
//	      'grandchild' => [
//	        '#access_callback' => function () use (&$current_user_role) {
//	          // Only role A cannot access this subtree.
//	          return $current_user_role !== 'A';
//	        },
//	        '#cache' => [
//	          'contexts' => ['foo'],
//	          'tags' => ['c'],
//	          // A lower max-age; the redirecting cache item should be updated.
//	          'max-age' => 1800,
//	        ],
//	        'great grandchild' => [
//	          '#access_callback' => function () use (&$current_user_role) {
//	            // Only role C can access this subtree.
//	            return $current_user_role === 'C';
//	          },
//	          '#cache' => [
//	            'contexts' => ['bar'],
//	            'tags' => ['d'],
//	            // A lower max-age; the redirecting cache item should be updated.
//	            'max-age' => 300,
//	          ],
//	        ],
//	      ],
//	    ],
//	  ];
//
//	  // Request 1: role A, the grandchild isn't accessible => bubbled cache
//	  // contexts: user.roles.
//	  $element = $test_element;
//	  $current_user_role = 'A';
//	  $this->renderer->renderRoot($element);
//	  $this->assertRenderCacheItem(['parent'], [
//	    '#attached' => [],
//	    '#cache' => [
//	      'contexts' => ['user.roles'],
//	      'tags' => ['a', 'b'],
//	      'max-age' => Cache::PERMANENT,
//	    ],
//	    '#markup' => 'parent',
//	  ]);
//
//	  // Request 2: role B, the grandchild is accessible => bubbled cache
//	  // contexts: foo, user.roles + merged max-age: 1800.
//	  $element = $test_element;
//	  $current_user_role = 'B';
//	  $this->renderer->renderRoot($element);
//	  $this->assertRenderCacheItem(['parent'], [
//	    '#attached' => [],
//	    '#cache' => [
//	      'contexts' => ['user.roles', 'foo'],
//	      'tags' => ['a', 'b', 'c'],
//	      'max-age' => 1800,
//	    ],
//	    '#markup' => 'parent',
//	  ]);
//
//	  // Verify that request 1 is still cached and accessible.
//	  $current_user_role = 'A';
//	  $this->assertRenderCacheItem(['parent'], [
//	    '#attached' => [],
//	    '#cache' => [
//	      'contexts' => ['user.roles'],
//	      'tags' => ['a', 'b'],
//	      'max-age' => Cache::PERMANENT,
//	    ],
//	    '#markup' => 'parent',
//	  ]);
//
//	  // Request 3: role C, both the grandchild and the great grandchild are
//	  // accessible => bubbled cache contexts: foo, bar, user.roles + merged
//	  // max-age: 300.
//	  $element = $test_element;
//	  $current_user_role = 'C';
//	  $this->renderer->renderRoot($element);
//	  $this->assertRenderCacheItem(['parent'], [
//	    '#attached' => [],
//	    '#cache' => [
//	      'contexts' => ['user.roles', 'foo', 'bar'],
//	      'tags' => ['a', 'b', 'c', 'd'],
//	      'max-age' => 300,
//	    ],
//	    '#markup' => 'parent',
//	  ]);
//
//	  // Verify that request 2 and 3 are still cached and accessible.
//	  $current_user_role = 'A';
//	  $this->assertRenderCacheItem(['parent'], [
//	    '#attached' => [],
//	    '#cache' => [
//	      'contexts' => ['user.roles'],
//	      'tags' => ['a', 'b'],
//	      'max-age' => Cache::PERMANENT,
//	    ],
//	    '#markup' => 'parent',
//	  ]);
//
//	  $current_user_role = 'B';
//	  $this->assertRenderCacheItem(['parent'], [
//	    '#attached' => [],
//	    '#cache' => [
//	      'contexts' => ['user.roles', 'foo'],
//	      'tags' => ['a', 'b', 'c'],
//	      'max-age' => 1800,
//	    ],
//	    '#markup' => 'parent',
//	  ]);
//	}
func RendererBubblingTest_testConditionalCacheContextBubblingSelfHealing(t *testing.T) {
	RendererTestBase_setUpRequest(t, "GET")
	RendererTestBase_setUpMemoryCache(t)

	testElement := phparray.Of(
		"#cache", phparray.Of(
			"keys", phparray.List("parent"),
			"tags", phparray.List("a"),
		),
		"#markup", "parent",
		"child", phparray.Of(
			"#cache", phparray.Of(
				"contexts", phparray.List("user.roles"),
				"tags", phparray.List("b"),
			),
			"grandchild", phparray.Of(
				"#access_callback", render.AccessCallbackFunc(func(context.Context, *phparray.Array) (any, error) {
					// Only role A cannot access this subtree.
					return currentUserRole != "A", nil
				}),
				"#cache", phparray.Of(
					"contexts", phparray.List("foo"),
					"tags", phparray.List("c"),
					// A lower max-age; the redirecting cache item should be updated.
					"max-age", int64(1800),
				),
				"great grandchild", phparray.Of(
					"#access_callback", render.AccessCallbackFunc(func(context.Context, *phparray.Array) (any, error) {
						// Only role C can access this subtree.
						return currentUserRole == "C", nil
					}),
					"#cache", phparray.Of(
						"contexts", phparray.List("bar"),
						"tags", phparray.List("d"),
						// A lower max-age; the redirecting cache item should be updated.
						"max-age", int64(300),
					),
				),
			),
		),
	)
	item := func(contexts, tags []any, maxAge int64) *phparray.Array {
		return phparray.Of(
			"#attached", phparray.New(),
			"#cache", phparray.Of(
				"contexts", phparray.List(contexts...),
				"tags", phparray.List(tags...),
				"max-age", maxAge,
			),
			"#markup", "parent",
		)
	}
	renderTestElement := func() {
		t.Helper()
		element := testElement.Copy()
		_, err := renderer.RenderRoot(testCtx, element)
		assert.NoError(t, err)
	}

	// Request 1: role A, the grandchild isn't accessible => bubbled cache
	// contexts: user.roles.
	currentUserRole = "A"
	renderTestElement()
	RendererTestBase_assertRenderCacheItem(t, []string{"parent"}, item([]any{"user.roles"}, []any{"a", "b"}, cache.Permanent), "")

	// Request 2: role B, the grandchild is accessible => bubbled cache
	// contexts: foo, user.roles + merged max-age: 1800.
	currentUserRole = "B"
	renderTestElement()
	RendererTestBase_assertRenderCacheItem(t, []string{"parent"}, item([]any{"user.roles", "foo"}, []any{"a", "b", "c"}, 1800), "")

	// Verify that request 1 is still cached and accessible.
	currentUserRole = "A"
	RendererTestBase_assertRenderCacheItem(t, []string{"parent"}, item([]any{"user.roles"}, []any{"a", "b"}, cache.Permanent), "")

	// Request 3: role C, both the grandchild and the great grandchild are
	// accessible => bubbled cache contexts: foo, bar, user.roles + merged
	// max-age: 300.
	currentUserRole = "C"
	renderTestElement()
	RendererTestBase_assertRenderCacheItem(t, []string{"parent"}, item([]any{"user.roles", "foo", "bar"}, []any{"a", "b", "c", "d"}, 300), "")

	// Verify that request 2 and 3 are still cached and accessible.
	currentUserRole = "A"
	RendererTestBase_assertRenderCacheItem(t, []string{"parent"}, item([]any{"user.roles"}, []any{"a", "b"}, cache.Permanent), "")

	currentUserRole = "B"
	RendererTestBase_assertRenderCacheItem(t, []string{"parent"}, item([]any{"user.roles", "foo"}, []any{"a", "b", "c"}, 1800), "")
}

// RendererBubblingTest_testBubblingWithPrerender ports:
//
//	#[DataProvider('providerTestBubblingWithPrerender')]
//	public function testBubblingWithPrerender($test_element): void {
//	  $this->setUpRequest();
//	  $this->setUpMemoryCache();
//
//	  // Mock the State service.
//	  $time = $this->prophesize(TimeInterface::class)->reveal();
//	  $memory_state = new State(new KeyValueMemoryFactory(), new MemoryBackend($time), new NullLockBackend());
//	  \Drupal::getContainer()->set('state', $memory_state);
//
//	  // Simulate the theme system/Twig: a recursive call to Renderer::render(),
//	  // just like the theme system or a Twig template would have done.
//	  $this->themeManager->expects($this->any())
//	    ->method('render')
//	    ->willReturnCallback(function ($hook, $vars) {
//	      return $this->renderer->render($vars['foo']);
//	    });
//
//	  // ::bubblingPreRender() verifies that a #pre_render callback for a render
//	  // array that is cacheable and …
//	  // - … is cached does NOT get called. (Also mock a render cache item.)
//	  // - … is not cached DOES get called.
//	  \Drupal::state()->set('bubbling_nested_pre_render_cached', FALSE);
//	  \Drupal::state()->set('bubbling_nested_pre_render_uncached', FALSE);
//	  $cacheability = new CacheableMetadata();
//	  $this->memoryCache->set(
//	    ['cached_nested'],
//	    ['#markup' => 'Cached nested!', '#attached' => [], '#cache' => ['contexts' => [], 'tags' => []]],
//	    $cacheability,
//	    $cacheability
//	  );
//
//	  // Simulate the rendering of an entire response (i.e. a root call).
//	  $output = (string) $this->renderer->renderRoot($test_element);
//
//	  // First, assert the render array is of the expected form.
//	  $this->assertEquals('Cache context!Cache tag!Asset!Placeholder!barstoolNested!Cached nested!', trim($output), 'Expected HTML generated.');
//	  $this->assertEquals(['child.cache_context'], $test_element['#cache']['contexts'], 'Expected cache contexts found.');
//	  $this->assertEquals(['child:cache_tag'], $test_element['#cache']['tags'], 'Expected cache tags found.');
//	  $expected_attached = [
//	    'drupalSettings' => ['foo' => 'bar'],
//	    'placeholders' => [],
//	  ];
//	  $this->assertEquals($expected_attached, $test_element['#attached'], 'Expected attachments found.');
//
//	  // Second, assert that #pre_render callbacks are only executed if they don't
//	  // have a render cache hit (and hence a #pre_render callback for a render
//	  // cached item cannot bubble more metadata).
//	  $this->assertTrue(\Drupal::state()->get('bubbling_nested_pre_render_uncached'));
//	  $this->assertFalse(\Drupal::state()->get('bubbling_nested_pre_render_cached'));
//	}
func RendererBubblingTest_testBubblingWithPrerender(t *testing.T, a testkit.Args) {
	testElement := bubblingTestBuild(t, a.Get(0, nil))
	RendererTestBase_setUpRequest(t, "GET")
	RendererTestBase_setUpMemoryCache(t)

	// adapt: \Drupal::state() (a State over memory key/value and cache backends) is the
	// test-local bubblingState map; Gopal has no global container.
	bubblingState = map[string]bool{}
	registerBubblingTestCallbacks()

	// Simulate the theme system/Twig: a recursive call to Renderer::render(),
	// just like the theme system or a Twig template would have done.
	themeManager.fnCtx = func(ctx context.Context, hook any, vars *phparray.Array) (any, bool) {
		foo, _ := vars.Value("foo").(*phparray.Array)
		out, err := renderer.Render(ctx, foo)
		assert.NoError(t, err)
		return out, true
	}

	// ::bubblingPreRender() verifies that a #pre_render callback for a render
	// array that is cacheable and …
	// - … is cached does NOT get called. (Also mock a render cache item.)
	// - … is not cached DOES get called.
	bubblingState["bubbling_nested_pre_render_cached"] = false
	bubblingState["bubbling_nested_pre_render_uncached"] = false
	cacheability := cache.NewCacheableMetadata()
	err := cacheFactory.memory.Set(testCtx,
		[]string{"cached_nested"},
		phparray.Of("#markup", "Cached nested!", "#attached", phparray.New(), "#cache", phparray.Of("contexts", phparray.New(), "tags", phparray.New())),
		cacheability,
		cacheability,
	)
	assert.NoError(t, err)

	// Simulate the rendering of an entire response (i.e. a root call).
	out, err := renderer.RenderRoot(testCtx, testElement)
	assert.NoError(t, err)
	output := ""
	if out != nil {
		output = out.String()
	}

	// First, assert the render array is of the expected form.
	assert.Equal(t, "Cache context!Cache tag!Asset!Placeholder!barstoolNested!Cached nested!", strings.TrimSpace(output), "Expected HTML generated.")
	c, _ := testElement.Value("#cache").(*phparray.Array)
	if c == nil {
		c = phparray.New()
	}
	assert.Equal[any](t, phparray.List("child.cache_context"), c.Value("contexts"), "Expected cache contexts found.")
	assert.Equal[any](t, phparray.List("child:cache_tag"), c.Value("tags"), "Expected cache tags found.")
	expectedAttached := phparray.Of(
		"drupalSettings", phparray.Of("foo", "bar"),
		"placeholders", phparray.New(),
	)
	assert.Equal[any](t, expectedAttached, testElement.Value("#attached"), "Expected attachments found.")

	// Second, assert that #pre_render callbacks are only executed if they don't
	// have a render cache hit (and hence a #pre_render callback for a render
	// cached item cannot bubble more metadata).
	assert.True(t, bubblingState["bubbling_nested_pre_render_uncached"])
	assert.False(t, bubblingState["bubbling_nested_pre_render_cached"])
}

// RendererBubblingTest_testOverWriteCacheKeys ports:
//
//	public function testOverWriteCacheKeys(): void {
//	  $this->setUpRequest();
//	  $this->setUpMemoryCache();
//
//	  // Ensure a logic exception.
//	  $data = [
//	    '#cache' => [
//	      'keys' => ['llama', 'bar'],
//	    ],
//	    '#pre_render' => [__NAMESPACE__ . '\\BubblingTest::bubblingCacheOverwritePrerender'],
//	  ];
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('Cache keys may not be changed after initial setup. Use the contexts property instead to bubble additional metadata.');
//	  $this->renderer->renderRoot($data);
//	}
func RendererBubblingTest_testOverWriteCacheKeys(t *testing.T) {
	RendererTestBase_setUpRequest(t, "GET")
	RendererTestBase_setUpMemoryCache(t)
	registerBubblingTestCallbacks()

	// Ensure a logic exception.
	data := phparray.Of(
		"#cache", phparray.Of("keys", phparray.List("llama", "bar")),
		"#pre_render", phparray.List(bubblingTestClass+"::bubblingCacheOverwritePrerender"),
	)
	_, err := renderer.RenderRoot(testCtx, data)
	assert.ErrorIs(t, err, render.ErrLogic)
	assert.ErrorContains(t, err, "Cache keys may not be changed after initial setup. Use the contexts property instead to bubble additional metadata.")
}
