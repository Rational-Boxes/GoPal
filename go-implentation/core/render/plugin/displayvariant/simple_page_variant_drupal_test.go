// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/Plugin/DisplayVariant/SimplePageVariantTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package displayvariant_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render/plugin/displayvariant"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// SimplePageVariantTest_setUpDisplayVariant ports:
//
//	public function setUpDisplayVariant($configuration = [], $definition = []) {
//	  $container = new Container();
//	  $cache_context_manager = $this->getMockBuilder('Drupal\Core\Cache\Context\CacheContextsManager')
//	    ->disableOriginalConstructor()
//	    ->onlyMethods(['assertValidTokens'])
//	    ->getMock();
//	  $container->set('cache_contexts_manager', $cache_context_manager);
//	  $cache_context_manager->expects($this->any())
//	    ->method('assertValidTokens')
//	    ->willReturn(TRUE);
//	  \Drupal::setContainer($container);
//
//	  $plugin = new SimplePageVariant($configuration, 'test', $definition);
//	  $plugin->setTitle('Test');
//	  $plugin->setMainContent([
//	    '#markup' => 'Test content',
//	  ]);
//	  return $plugin;
//	}
func SimplePageVariantTest_setUpDisplayVariant(t *testing.T, configuration, definition *phparray.Array) *displayvariant.SimplePageVariant {
	// adapt: the cache contexts manager mock only validates tokens, which Gopal's
	// CacheableMetadata does not do; there is no container to set it in.
	plugin := displayvariant.NewSimplePageVariant(configuration, "test", definition)
	plugin.SetTitle("Test")
	plugin.SetMainContent(phparray.Of("#markup", "Test content"))
	return plugin
}

// SimplePageVariantTest_testBuild ports:
//
//	public function testBuild(): void {
//	  $title = $this->randomString();
//	  $content = $this->randomString();
//
//	  $display_variant = $this->setUpDisplayVariant();
//	  $display_variant->setTitle($title);
//	  $display_variant->setMainContent([
//	    '#markup' => $content,
//	  ]);
//
//	  $expected = [
//	    'content' => [
//	      'messages' => [
//	        '#type' => 'status_messages',
//	        '#weight' => -1000,
//	        '#include_fallback' => TRUE,
//	      ],
//	      'page_title' => [
//	        '#type' => 'page_title',
//	        '#title' => $title,
//	        '#weight' => -900,
//	      ],
//	      'main_content' => [
//	        '#weight' => -800,
//	        '#markup' => $content,
//	      ],
//	    ],
//	    '#cache' => [
//	      'contexts' => [],
//	      'tags' => [],
//	      'max-age' => -1,
//	    ],
//	  ];
//	  $this->assertSame($expected, $display_variant->build());
//	}
func SimplePageVariantTest_testBuild(t *testing.T) {
	title := testkit.RandomString(t, 8)
	content := testkit.RandomString(t, 8)

	displayVariant := SimplePageVariantTest_setUpDisplayVariant(t, nil, nil)
	displayVariant.SetTitle(title)
	displayVariant.SetMainContent(phparray.Of("#markup", content))

	expected := phparray.Of(
		"content", phparray.Of(
			"messages", phparray.Of(
				"#type", "status_messages",
				"#weight", int64(-1000),
				"#include_fallback", true,
			),
			"page_title", phparray.Of(
				"#type", "page_title",
				"#title", title,
				"#weight", int64(-900),
			),
			"main_content", phparray.Of(
				"#weight", int64(-800),
				"#markup", content,
			),
		),
		"#cache", phparray.Of(
			"contexts", phparray.New(),
			"tags", phparray.New(),
			"max-age", int64(-1),
		),
	)
	assert.Same(t, expected, displayVariant.Build())
}

// SimplePageVariantTest_testCacheMetadataFromPlugin ports:
//
//	public function testCacheMetadataFromPlugin(): void {
//	  $display_variant = $this->setUpDisplayVariant();
//	  $route_match = $this->createMock(RouteMatchInterface::class);
//
//	  $event = new PageDisplayVariantSelectionEvent($display_variant->getPluginId(), $route_match);
//	  $event->addCacheTags(['my_tag']);
//	  $event->addCacheContexts(['my_context']);
//	  $event->mergeCacheMaxAge(50);
//
//	  $display_variant->addCacheableDependency($event);
//
//	  $expectedCache = [
//	    'contexts' => [
//	      'my_context',
//	    ],
//	    'tags' => [
//	      'my_tag',
//	    ],
//	    'max-age' => 50,
//	  ];
//	  $this->assertSame($expectedCache, $display_variant->build()['#cache']);
//	}
func SimplePageVariantTest_testCacheMetadataFromPlugin(t *testing.T) {
	displayVariant := SimplePageVariantTest_setUpDisplayVariant(t, nil, nil)

	// adapt: PageDisplayVariantSelectionEvent (and the route match it carries) is not
	// ported; the event's cacheability, RefinableCacheableDependencyTrait, is a
	// CacheableMetadata.
	event := cache.NewCacheableMetadata()
	event.AddCacheTags([]string{"my_tag"})
	event.AddCacheContexts([]string{"my_context"})
	event.MergeCacheMaxAge(50)

	displayVariant.AddCacheableDependency(event)

	expectedCache := phparray.Of(
		"contexts", phparray.List("my_context"),
		"tags", phparray.List("my_tag"),
		"max-age", int64(50),
	)
	assert.Same(t, expectedCache, displayVariant.Build().Value("#cache"))
}
