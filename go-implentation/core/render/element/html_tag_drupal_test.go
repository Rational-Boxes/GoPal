// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/Element/HtmlTagTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package element_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// HtmlTagTest_testGetInfo ports:
//
//	public function testGetInfo(): void {
//	  $htmlTag = new HtmlTag([], 'test', 'test');
//	  $info = $htmlTag->getInfo();
//	  $this->assertArrayHasKey('#pre_render', $info);
//	  $this->assertArrayHasKey('#attributes', $info);
//	  $this->assertArrayHasKey('#value', $info);
//	}
func HtmlTagTest_testGetInfo(t *testing.T) {
	testkit.TODO(t)
}

// HtmlTagTest_testPreRenderHtmlTag ports:
//
//	#[DataProvider('providerPreRenderHtmlTag')]
//	public function testPreRenderHtmlTag($element, $expected): void {
//	  $result = HtmlTag::preRenderHtmlTag($element);
//	  foreach ($result as &$child) {
//	    if (is_array($child) && isset($child['#tag'])) {
//	      $child = HtmlTag::preRenderHtmlTag($child);
//	    }
//	  }
//	  $this->assertEquals($expected, (string) $this->renderer->renderRoot($result));
//	}
func HtmlTagTest_testPreRenderHtmlTag(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}
