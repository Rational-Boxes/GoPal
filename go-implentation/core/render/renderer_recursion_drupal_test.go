// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/RendererRecursionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// RendererRecursionTest_testRenderRecursionWithNestedRenderRoot ports:
//
//	public function testRenderRecursionWithNestedRenderRoot(): void {
//	  [$parent_markup, $complex_child_template] = $this->setUpRenderRecursionComplexElements();
//	  $renderer = $this->renderer;
//	  $this->setUpRequest();
//
//	  $complex_child = $complex_child_template;
//	  $callable = function () use ($renderer, $complex_child): void {
//	    $this->expectException(\LogicException::class);
//	    $renderer->renderRoot($complex_child);
//	  };
//
//	  $page = [
//	    'content' => [
//	      '#pre_render' => [
//	        $callable,
//	      ],
//	      '#suffix' => $parent_markup,
//	    ],
//	  ];
//	  $renderer->renderRoot($page);
//	}
func RendererRecursionTest_testRenderRecursionWithNestedRenderRoot(t *testing.T) {
	testkit.TODO(t)
}

// RendererRecursionTest_testRenderRecursionWithNestedRender ports:
//
//	public function testRenderRecursionWithNestedRender(): void {
//	  [$parent_markup, $complex_child_template] = $this->setUpRenderRecursionComplexElements();
//	  $renderer = $this->renderer;
//	  $this->setUpRequest();
//
//	  $callable = function ($markup) {
//	    $this->assertStringStartsWith('<drupal-render-placeholder', (string) $markup, 'Rendered complex child output as expected, without the placeholder replaced, i.e. with just the placeholder.');
//	    return $markup;
//	  };
//
//	  $page = [
//	    'content' => [
//	      'complex_child' => $complex_child_template,
//	      '#post_render' => [
//	        $callable,
//	      ],
//	      '#suffix' => $parent_markup,
//	    ],
//	  ];
//	  $output = $renderer->renderRoot($page);
//
//	  $this->assertEquals('<p>This is a rendered placeholder!</p><p>Rendered!</p>', $output, 'Rendered output as expected, with the placeholder replaced.');
//	  $this->assertContains('test:complex_child', $page['#cache']['tags'], 'Cache tag bubbling performed.');
//	  $this->assertContains('dynamic_animal', array_keys($page['#attached']['drupalSettings']), 'Asset bubbling performed.');
//	}
func RendererRecursionTest_testRenderRecursionWithNestedRender(t *testing.T) {
	testkit.TODO(t)
}

// RendererRecursionTest_testRenderRecursionWithNestedRenderInIsolation ports:
//
//	public function testRenderRecursionWithNestedRenderInIsolation(): void {
//	  [$parent_markup, $complex_child_template] = $this->setUpRenderRecursionComplexElements();
//	  $renderer = $this->renderer;
//	  $this->setUpRequest();
//
//	  $complex_child = $complex_child_template;
//
//	  $callable = function ($elements) use ($renderer, $complex_child) {
//	    $elements['#markup'] = $renderer->renderInIsolation($complex_child);
//	    $this->assertEquals('<p>This is a rendered placeholder!</p>', $elements['#markup'], 'Rendered complex child output as expected, with the placeholder replaced.');
//	    return $elements;
//	  };
//
//	  $page = [
//	    'content' => [
//	      '#pre_render' => [
//	        $callable,
//	      ],
//	      '#suffix' => $parent_markup,
//	    ],
//	  ];
//	  $output = $renderer->renderRoot($page);
//	  $this->assertEquals('<p>This is a rendered placeholder!</p>' . $parent_markup, $output, 'Rendered output as expected, with the placeholder replaced.');
//	  $this->assertNotContains('test:complex_child', $page['#cache']['tags'], 'Cache tag bubbling not performed.');
//	  $this->assertEmpty($page['#attached'], 'Asset bubbling not performed.');
//	}
func RendererRecursionTest_testRenderRecursionWithNestedRenderInIsolation(t *testing.T) {
	testkit.TODO(t)
}
