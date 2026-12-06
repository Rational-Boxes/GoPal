// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Render/PlainTextOutputTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// testMarkup is declared in html_escaped_text_drupal_test.go.

// PlainTextOutputTest_testRenderFromHtml ports:
//
//	#[DataProvider('providerRenderFromHtml')]
//	public function testRenderFromHtml($expected, $string, $args = []): void {
//	  $markup = new FormattableMarkup($string, $args);
//	  $output = PlainTextOutput::renderFromHtml($markup);
//	  $this->assertSame($expected, $output);
//	}
func PlainTextOutputTest_testRenderFromHtml(t *testing.T, a testkit.Args) {
	expected := a.Str(0)
	str, ok := a.Get(1, nil).(string)
	if m, isMarkup := a.Get(1, nil).(render.Markup); isMarkup {
		str, ok = m.String(), true // FormattableMarkup casts its $string to string
	}
	if !ok {
		t.Fatalf("argument 1 is %#v", a.Get(1, nil))
	}
	args := render.Args{}
	if m, isArgs := a.Get(2, nil).(render.Args); isArgs {
		args = m
	}
	markup := render.NewFormattableMarkup(str, args)
	output := render.PlainTextRenderFromHTML(markup.String())
	assert.Same(t, expected, output)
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
	expected := `The <em> tag makes your text look like "this".`
	str := `The &lt;em&gt; tag makes your text look like <em>"this"</em>.`
	return []testkit.Case{
		{Name: "simple-text", Args: testkit.Args{"Giraffes and wombats", "Giraffes and wombats"}},
		{Name: "simple-html", Args: testkit.Args{"Giraffes and wombats", `<a href="/muh">Giraffes</a> and <strong>wombats</strong>`}},
		{Name: "html-with-quote", Args: testkit.Args{`Giraffes and quote"s`, `<a href="/muh">Giraffes</a> and <strong>quote"s</strong>`}},
		{Name: "escaped-html-with-quotes", Args: testkit.Args{expected, str}},
		{Name: "escaped-html-with-quotes-and-placeholders", Args: testkit.Args{
			expected,
			"The @tag tag makes your text look like @result.",
			render.Args{"@tag": "<em>", "@result": testMarkup(`<em>"this"</em>`)},
		}},
		{Name: "safe-string", Args: testkit.Args{expected, testMarkup(str)}},
	}
}
