// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/Plugin/DisplayVariant/SimplePageVariantTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package displayvariant_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
}
