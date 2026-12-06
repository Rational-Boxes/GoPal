// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/PlaceholderGeneratorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}
