// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Render/HtmlEscapedTextTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"encoding/json"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// testMarkup stands in for a prophesized MarkupInterface whose __toString() returns it.
type testMarkup string

func (m testMarkup) String() string { return string(m) }
func (m testMarkup) SafeMarkup()    {}

var _ render.Markup = testMarkup("")

// textOf is (string) $value for a string or MarkupInterface argument.
func textOf(v any) string {
	if m, ok := v.(render.Markup); ok {
		return m.String()
	}
	return testkit.ToStr(v)
}

// HtmlEscapedTextTest_testToString ports:
//
//	#[DataProvider('providerToString')]
//	public function testToString($text, $expected, $message): void {
//	  $escapable_string = new HtmlEscapedText($text);
//	  $this->assertEquals($expected, (string) $escapable_string, $message);
//	  $this->assertEquals($expected, $escapable_string->jsonSerialize());
//	}
func HtmlEscapedTextTest_testToString(t *testing.T, a testkit.Args) {
	// adapt: a MarkupInterface argument is passed as its String(); it is escaped either way.
	text, expected, message := textOf(a.Get(0, nil)), a.Str(1), a.Str(2)
	escapableString := render.NewHTMLEscapedText(text)
	assert.Equal(t, expected, escapableString.String(), message)
	jsonText, err := json.Marshal(escapableString)
	assert.NoError(t, err)
	want, _ := json.Marshal(expected)
	assert.Equal(t, string(want), string(jsonText))
}

// HtmlEscapedTextTest_testCount ports:
//
//	public function testCount(): void {
//	  $string = 'Can I have a <em>kitten</em>';
//	  $escapable_string = new HtmlEscapedText($string);
//	  $this->assertEquals(strlen($string), $escapable_string->count());
//	}
func HtmlEscapedTextTest_testCount(t *testing.T) {
	str := "Can I have a <em>kitten</em>"
	escapableString := render.NewHTMLEscapedText(str)
	assert.Equal(t, len(str), escapableString.Count())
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
	return []testkit.Case{
		// Checks that invalid multi-byte sequences are escaped.
		{Name: "#0", Args: testkit.Args{"Foo\xC0bar", "Foo\uFFFDbar", "Escapes invalid sequence \"Foo\xC0bar\""}},
		{Name: "#1", Args: testkit.Args{"\xc2\"", "\uFFFD&quot;", "Escapes invalid sequence \"\xc2\"\""}},
		{Name: "#2", Args: testkit.Args{"Foo ÿñ", "Foo ÿñ", "Does not escape valid sequence \"Foo ÿñ\""}},
		// Checks that special characters are escaped.
		{Name: "#3", Args: testkit.Args{testMarkup("<script>"), "&lt;script&gt;", "Escapes &lt;script&gt; even inside an object that implements MarkupInterface."}},
		{Name: "#4", Args: testkit.Args{"<script>", "&lt;script&gt;", "Escapes &lt;script&gt;"}},
		{Name: "#5", Args: testkit.Args{"<>&\"'", "&lt;&gt;&amp;&quot;&#039;", "Escapes reserved HTML characters."}},
		{Name: "#6", Args: testkit.Args{testMarkup("<>&\"'"), "&lt;&gt;&amp;&quot;&#039;", "Escapes reserved HTML characters even inside an object that implements MarkupInterface."}},
	}
}
