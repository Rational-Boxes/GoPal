// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Render/HtmlEscapedTextTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// HtmlEscapedTextTest_testToString ports:
//
//	#[DataProvider('providerToString')]
//	public function testToString($text, $expected, $message): void {
//	  $escapable_string = new HtmlEscapedText($text);
//	  $this->assertEquals($expected, (string) $escapable_string, $message);
//	  $this->assertEquals($expected, $escapable_string->jsonSerialize());
//	}
func HtmlEscapedTextTest_testToString(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// HtmlEscapedTextTest_testCount ports:
//
//	public function testCount(): void {
//	  $string = 'Can I have a <em>kitten</em>';
//	  $escapable_string = new HtmlEscapedText($string);
//	  $this->assertEquals(strlen($string), $escapable_string->count());
//	}
func HtmlEscapedTextTest_testCount(t *testing.T) {
	testkit.TODO(t)
}

// HtmlEscapedTextTest_providerToString_manual ports the data provider:
//
//	public static function providerToString(): array {
//	  $prophet = new Prophet();
//
//	  // Checks that invalid multi-byte sequences are escaped.
//	  $tests[] = ["Foo\xC0bar", 'Foo�bar', 'Escapes invalid sequence "Foo\xC0bar"'];
//	  $tests[] = ["\xc2\"", '�&quot;', 'Escapes invalid sequence "\xc2\""'];
//	  $tests[] = ["Foo ÿñ", "Foo ÿñ", 'Does not escape valid sequence "Foo ÿñ"'];
//
//	  // Checks that special characters are escaped.
//	  $script_tag = $prophet->prophesize(MarkupInterface::class);
//	  $script_tag->__toString()->willReturn('<script>');
//	  $script_tag = $script_tag->reveal();
//	  $tests[] = [
//	    $script_tag,
//	    '&lt;script&gt;',
//	    'Escapes &lt;script&gt; even inside an object that implements MarkupInterface.',
//	  ];
//	  $tests[] = ["<script>", '&lt;script&gt;', 'Escapes &lt;script&gt;'];
//	  $tests[] = [
//	    '<>&"\'',
//	    '&lt;&gt;&amp;&quot;&#039;',
//	    'Escapes reserved HTML characters.',
//	  ];
//	  $special_chars = $prophet->prophesize(MarkupInterface::class);
//	  $special_chars->__toString()->willReturn('<>&"\'');
//	  $special_chars = $special_chars->reveal();
//	  $tests[] = [
//	    $special_chars,
//	    '&lt;&gt;&amp;&quot;&#039;',
//	    'Escapes reserved HTML characters even inside an object that implements MarkupInterface.',
//	  ];
//
//	  return $tests;
//	}
func HtmlEscapedTextTest_providerToString_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}
