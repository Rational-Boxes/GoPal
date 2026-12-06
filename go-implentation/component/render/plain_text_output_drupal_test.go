// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Render/PlainTextOutputTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// PlainTextOutputTest_testRenderFromHtml ports:
//
//	#[DataProvider('providerRenderFromHtml')]
//	public function testRenderFromHtml($expected, $string, $args = []): void {
//	  $markup = new FormattableMarkup($string, $args);
//	  $output = PlainTextOutput::renderFromHtml($markup);
//	  $this->assertSame($expected, $output);
//	}
func PlainTextOutputTest_testRenderFromHtml(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// PlainTextOutputTest_providerRenderFromHtml_manual ports the data provider:
//
//	public static function providerRenderFromHtml() {
//	  $prophet = new Prophet();
//	  $data = [];
//
//	  $data['simple-text'] = ['Giraffes and wombats', 'Giraffes and wombats'];
//	  $data['simple-html'] = ['Giraffes and wombats', '<a href="/muh">Giraffes</a> and <strong>wombats</strong>'];
//	  $data['html-with-quote'] = ['Giraffes and quote"s', '<a href="/muh">Giraffes</a> and <strong>quote"s</strong>'];
//
//	  $expected = 'The <em> tag makes your text look like "this".';
//	  $string = 'The &lt;em&gt; tag makes your text look like <em>"this"</em>.';
//	  $data['escaped-html-with-quotes'] = [$expected, $string];
//
//	  $safe_string = $prophet->prophesize(MarkupInterface::class);
//	  $safe_string->__toString()->willReturn('<em>"this"</em>');
//	  $safe_string = $safe_string->reveal();
//	  $data['escaped-html-with-quotes-and-placeholders'] = [
//	    $expected,
//	    'The @tag tag makes your text look like @result.',
//	    ['@tag' => '<em>', '@result' => $safe_string],
//	  ];
//
//	  $safe_string = $prophet->prophesize(MarkupInterface::class);
//	  $safe_string->__toString()->willReturn($string);
//	  $safe_string = $safe_string->reveal();
//	  $data['safe-string'] = [$expected, $safe_string];
//
//	  return $data;
//	}
func PlainTextOutputTest_providerRenderFromHtml_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}
