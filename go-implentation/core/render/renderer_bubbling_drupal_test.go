// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/RendererBubblingTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}
