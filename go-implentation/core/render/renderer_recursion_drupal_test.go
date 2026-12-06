// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/RendererRecursionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// setUpRenderRecursionComplexElements ports:
//
//	protected function setUpRenderRecursionComplexElements(): array {
//	  $parent_markup = '<p>Rendered!</p>';
//
//	  $complex_child_template = [
//	    '#cache' => [
//	      'tags' => [
//	        'test:complex_child',
//	      ],
//	    ],
//	    '#lazy_builder' => [
//	      'Drupal\Tests\Core\Render\PlaceholdersTest::callback',
//	      [$this->getRandomGenerator()->string()],
//	    ],
//	    '#create_placeholder' => TRUE,
//	  ];
//
//	  return [$parent_markup, $complex_child_template];
//	}
func setUpRenderRecursionComplexElements(t *testing.T) (string, *phparray.Array) {
	parentMarkup := "<p>Rendered!</p>"

	complexChildTemplate := phparray.Of(
		"#cache", phparray.Of(
			"tags", phparray.List("test:complex_child"),
		),
		"#lazy_builder", phparray.List(
			`Drupal\Tests\Core\Render\PlaceholdersTest::callback`,
			phparray.List(testkit.RandomString(t, 8)),
		),
		"#create_placeholder", true,
	)

	return parentMarkup, complexChildTemplate
}

// cacheOf is $element['#cache'], or an empty array.
func cacheOf(element *phparray.Array) *phparray.Array {
	if c, ok := element.Value("#cache").(*phparray.Array); ok {
		return c
	}
	return phparray.New()
}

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
	parentMarkup, complexChildTemplate := setUpRenderRecursionComplexElements(t)
	RendererTestBase_setUpRequest(t, "GET")

	complexChild := complexChildTemplate.Copy()
	callable := render.PreRenderFunc(func(ctx context.Context, elements *phparray.Array) (*phparray.Array, error) {
		_, err := renderer.RenderRoot(ctx, complexChild)
		return elements, err
	})

	page := phparray.Of(
		"content", phparray.Of(
			"#pre_render", phparray.List(callable),
			"#suffix", parentMarkup,
		),
	)
	_, err := renderer.RenderRoot(testCtx, page)
	assert.ErrorIs(t, err, render.ErrLogic)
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
	parentMarkup, complexChildTemplate := setUpRenderRecursionComplexElements(t)
	RendererTestBase_setUpRequest(t, "GET")

	callable := render.PostRenderFunc(func(ctx context.Context, markup crender.Markup, elements *phparray.Array) (crender.Markup, error) {
		assert.True(t, strings.HasPrefix(str(markup), "<drupal-render-placeholder"), "Rendered complex child output as expected, without the placeholder replaced, i.e. with just the placeholder.")
		return markup, nil
	})

	page := phparray.Of(
		"content", phparray.Of(
			"complex_child", complexChildTemplate,
			"#post_render", phparray.List(callable),
			"#suffix", parentMarkup,
		),
	)
	output, err := renderer.RenderRoot(testCtx, page)
	assert.NoError(t, err)

	assert.Equal(t, "<p>This is a rendered placeholder!</p><p>Rendered!</p>", str(output), "Rendered output as expected, with the placeholder replaced.")
	tags := stringList(cacheOf(page).Value("tags"))
	assert.True(t, slices.Contains(tags, "test:complex_child"), "Cache tag bubbling performed.")
	settings, _ := attachedValue(page, "drupalSettings").(*phparray.Array)
	assert.True(t, settings != nil && settings.Has("dynamic_animal"), "Asset bubbling performed.")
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
	parentMarkup, complexChildTemplate := setUpRenderRecursionComplexElements(t)
	RendererTestBase_setUpRequest(t, "GET")

	complexChild := complexChildTemplate.Copy()

	callable := render.PreRenderFunc(func(ctx context.Context, elements *phparray.Array) (*phparray.Array, error) {
		markup, err := renderer.RenderInIsolation(ctx, complexChild)
		if err != nil {
			return nil, err
		}
		elements.Set("#markup", markup)
		assert.Equal(t, "<p>This is a rendered placeholder!</p>", str(elements.Value("#markup")), "Rendered complex child output as expected, with the placeholder replaced.")
		return elements, nil
	})

	page := phparray.Of(
		"content", phparray.Of(
			"#pre_render", phparray.List(callable),
			"#suffix", parentMarkup,
		),
	)
	output, err := renderer.RenderRoot(testCtx, page)
	assert.NoError(t, err)
	assert.Equal(t, "<p>This is a rendered placeholder!</p>"+parentMarkup, str(output), "Rendered output as expected, with the placeholder replaced.")
	tags := stringList(cacheOf(page).Value("tags"))
	assert.False(t, slices.Contains(tags, "test:complex_child"), "Cache tag bubbling not performed.")
	attached, _ := page.Value("#attached").(*phparray.Array)
	assert.True(t, attached == nil || attached.Len() == 0, "Asset bubbling not performed.")
}
