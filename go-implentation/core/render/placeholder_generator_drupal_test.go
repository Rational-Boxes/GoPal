// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/PlaceholderGeneratorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PlaceholderGeneratorTest_testCreatePlaceholderGeneratesValidHtmlMarkup ports:
//
//	#[DataProvider('providerCreatePlaceholderGeneratesValidHtmlMarkup')]
//	public function testCreatePlaceholderGeneratesValidHtmlMarkup(array $element): void {
//	  $build = $this->placeholderGenerator->createPlaceholder($element);
//
//	  $original_placeholder_markup = (string) $build['#markup'];
//	  $processed_placeholder_markup = Html::serialize(Html::load($build['#markup']));
//
//	  $this->assertEquals($original_placeholder_markup, $processed_placeholder_markup);
//	}
func PlaceholderGeneratorTest_testCreatePlaceholderGeneratesValidHtmlMarkup(t *testing.T, a testkit.Args) {
	element := testkit.ToArray(a.Get(0, nil))
	build, err := render.CreatePlaceholder(element)
	assert.NoError(t, err)
	if build == nil {
		return
	}

	originalPlaceholderMarkup := str(build.Value("#markup"))
	processedPlaceholderMarkup := utility.Serialize(utility.Load(str(build.Value("#markup"))))

	assert.Equal(t, originalPlaceholderMarkup, processedPlaceholderMarkup)
}

// PlaceholderGeneratorTest_testRenderPlaceholdersDifferentSortedContextsTags ports:
//
//	public function testRenderPlaceholdersDifferentSortedContextsTags(): void {
//	  $contexts_1 = ['user', 'foo'];
//	  $contexts_2 = ['foo', 'user'];
//	  $tags_1 = ['current-temperature', 'foo'];
//	  $tags_2 = ['foo', 'current-temperature'];
//	  $test_element = [
//	    '#cache' => [
//	      'max-age' => Cache::PERMANENT,
//	    ],
//	    '#lazy_builder' => [
//	      'Drupal\Tests\Core\Render\PlaceholdersTest::callback',
//	      ['foo' => TRUE],
//	    ],
//	  ];
//
//	  $test_element['#cache']['contexts'] = $contexts_1;
//	  $test_element['#cache']['tags'] = $tags_1;
//	  $placeholder_element1 = $this->placeholderGenerator->createPlaceholder($test_element);
//
//	  $test_element['#cache']['contexts'] = $contexts_2;
//	  $test_element['#cache']['tags'] = $tags_1;
//	  $placeholder_element2 = $this->placeholderGenerator->createPlaceholder($test_element);
//
//	  $test_element['#cache']['contexts'] = $contexts_1;
//	  $test_element['#cache']['tags'] = $tags_2;
//	  $placeholder_element3 = $this->placeholderGenerator->createPlaceholder($test_element);
//
//	  // Verify placeholder and specially hash are same with different contexts
//	  // order.
//	  $this->assertSame((string) $placeholder_element1['#markup'], (string) $placeholder_element2['#markup']);
//
//	  // Verify placeholder and specially hash are same with different tags order.
//	  $this->assertSame((string) $placeholder_element1['#markup'], (string) $placeholder_element3['#markup']);
//	}
func PlaceholderGeneratorTest_testRenderPlaceholdersDifferentSortedContextsTags(t *testing.T) {
	contexts1 := phparray.List("user", "foo")
	contexts2 := phparray.List("foo", "user")
	tags1 := phparray.List("current-temperature", "foo")
	tags2 := phparray.List("foo", "current-temperature")
	testElement := phparray.Of(
		"#cache", phparray.Of(
			"max-age", int64(cache.Permanent),
		),
		"#lazy_builder", phparray.List(
			`Drupal\Tests\Core\Render\PlaceholdersTest::callback`,
			phparray.Of("foo", true),
		),
	)
	create := func(contexts, tags *phparray.Array) string {
		t.Helper()
		c := testElement.Value("#cache").(*phparray.Array)
		c.Set("contexts", contexts.Copy())
		c.Set("tags", tags.Copy())
		placeholder, err := render.CreatePlaceholder(testElement)
		assert.NoError(t, err)
		if placeholder == nil {
			return ""
		}
		return str(placeholder.Value("#markup"))
	}

	placeholderElement1 := create(contexts1, tags1)
	placeholderElement2 := create(contexts2, tags1)
	placeholderElement3 := create(contexts1, tags2)

	// Verify placeholder and specially hash are same with different contexts
	// order.
	assert.Same(t, placeholderElement1, placeholderElement2)

	// Verify placeholder and specially hash are same with different tags order.
	assert.Same(t, placeholderElement1, placeholderElement3)
}
