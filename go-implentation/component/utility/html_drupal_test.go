// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/HtmlTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// htmlTestIDs stands in for Html's static $seenIds/$isAjax, shared by all HtmlTest data sets.
var htmlTestIDs = utility.NewHTMLIDs()

// htmlTestMarkup ports the HtmlTestMarkup fixture class (MarkupInterface + MarkupTrait).
type htmlTestMarkup string

func (m htmlTestMarkup) String() string { return string(m) }

// phpSubstr is PHP substr($s, $start) for a non-negative start: "" past the end.
func phpSubstr(s string, start int) string {
	if start >= len(s) {
		return ""
	}
	return s[start:]
}

// HtmlTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $property = new \ReflectionProperty('Drupal\Component\Utility\Html', 'seenIdsInit');
//	  $property->setValue(NULL, NULL);
//	}
func HtmlTest_setUp(t *testing.T) {
	// PHP clears Html::$seenIdsInit through reflection. Html::$seenIds itself is static and
	// survives between data sets, which providerTestHtmlGetUniqueId relies on ('--2', '--3').
	// Gopal keeps that state in an HTMLIDs value; htmlTestIDs plays the static's role.
}

// HtmlTest_testCleanCssIdentifier ports:
//
//	#[DataProvider('providerTestCleanCssIdentifier')]
//	public function testCleanCssIdentifier($expected, $source, $filter = NULL): void {
//	  if ($filter !== NULL) {
//	    $this->assertSame($expected, Html::cleanCssIdentifier($source, $filter));
//	  }
//	  else {
//	    $this->assertSame($expected, Html::cleanCssIdentifier($source));
//	  }
//	}
func HtmlTest_testCleanCssIdentifier(t *testing.T, a testkit.Args) {
	expected, source := a.Str(0), a.Str(1)
	if !a.IsNull(2) {
		assert.Same(t, expected, utility.CleanCSSIdentifierFilter(source, a.StrMap(2)))
	} else {
		assert.Same(t, expected, utility.CleanCSSIdentifier(source))
	}
}

// HtmlTest_testHtmlClass ports:
//
//	public function testHtmlClass(): void {
//	  // Verify Drupal coding standards are enforced.
//	  $this->assertSame('class-name--ü', Html::getClass('CLASS NAME_[Ü]'), 'Enforce Drupal coding standards.');
//
//	  // Test Html::getClass() handles Drupal\Component\Render\MarkupInterface
//	  // input.
//	  $markup = HtmlTestMarkup::create('CLASS_FROM_OBJECT');
//	  $this->assertSame('class-from-object', Html::getClass($markup), 'Markup object is converted to CSS class.');
//	}
func HtmlTest_testHtmlClass(t *testing.T) {
	// Verify Drupal coding standards are enforced.
	assert.Same(t, "class-name--ü", utility.GetClass("CLASS NAME_[Ü]"), "Enforce Drupal coding standards.")

	// adapt: PHP passes a MarkupInterface object; Go callers pass its String().
	markup := htmlTestMarkup("CLASS_FROM_OBJECT")
	assert.Same(t, "class-from-object", utility.GetClass(markup.String()), "Markup object is converted to CSS class.")
}

// HtmlTest_testHtmlGetUniqueId ports:
//
//	#[DataProvider('providerTestHtmlGetUniqueId')]
//	public function testHtmlGetUniqueId($expected, $source, $reset = FALSE): void {
//	  if ($reset) {
//	    Html::resetSeenIds();
//	  }
//	  $this->assertSame($expected, Html::getUniqueId($source));
//	}
func HtmlTest_testHtmlGetUniqueId(t *testing.T, a testkit.Args) {
	if a.Bool(2) {
		htmlTestIDs.Reset()
	}
	assert.Same(t, a.Str(0), htmlTestIDs.UniqueID(a.Str(1)))
}

// HtmlTest_testHtmlGetUniqueIdWithAjaxIds ports:
//
//	#[DataProvider('providerTestHtmlGetUniqueIdWithAjaxIds')]
//	public function testHtmlGetUniqueIdWithAjaxIds($expected, $source): void {
//	  Html::setIsAjax(TRUE);
//	  $id = Html::getUniqueId($source);
//
//	  // Note, we truncate two hyphens at the end.
//	  // @see \Drupal\Component\Utility\Html::getId()
//	  if (str_contains($source, '--')) {
//	    $random_suffix = substr($id, strlen($source) + 1);
//	  }
//	  else {
//	    $random_suffix = substr($id, strlen($source) + 2);
//	  }
//	  $expected = $expected . $random_suffix;
//	  $this->assertSame($expected, $id);
//	}
func HtmlTest_testHtmlGetUniqueIdWithAjaxIds(t *testing.T, a testkit.Args) {
	expected, source := a.Str(0), a.Str(1)
	htmlTestIDs.SetAjax(true)
	id := htmlTestIDs.UniqueID(source)

	// Note, we truncate two hyphens at the end.
	// @see \Drupal\Component\Utility\Html::getId()
	var randomSuffix string
	if strings.Contains(source, "--") {
		randomSuffix = phpSubstr(id, len(source)+1)
	} else {
		randomSuffix = phpSubstr(id, len(source)+2)
	}
	expected = expected + randomSuffix
	assert.Same(t, expected, id)
}

// HtmlTest_testHtmlGetId ports:
//
//	#[DataProvider('providerTestHtmlGetId')]
//	public function testHtmlGetId($expected, $source): void {
//	  Html::setIsAjax(FALSE);
//	  $this->assertSame($expected, Html::getId($source));
//	}
func HtmlTest_testHtmlGetId(t *testing.T, a testkit.Args) {
	htmlTestIDs.SetAjax(false)
	assert.Same(t, a.Str(0), utility.GetID(a.Str(1)))
}

// HtmlTest_testDecodeEntities ports:
//
//	#[DataProvider('providerDecodeEntities')]
//	public function testDecodeEntities($text, $expected): void {
//	  $this->assertEquals($expected, Html::decodeEntities($text));
//	}
func HtmlTest_testDecodeEntities(t *testing.T, a testkit.Args) {
	text, expected := a.Str(0), a.Str(1)
	assert.Equal(t, expected, utility.DecodeEntities(text))
}

// HtmlTest_testEscape ports:
//
//	#[DataProvider('providerEscape')]
//	public function testEscape($expected, $text): void {
//	  $this->assertEquals($expected, Html::escape($text));
//	}
func HtmlTest_testEscape(t *testing.T, a testkit.Args) {
	expected, text := a.Str(0), a.Str(1)
	assert.Equal(t, expected, utility.Escape(text))
}

// HtmlTest_testDecodeEntitiesAndEscape ports:
//
//	public function testDecodeEntitiesAndEscape(): void {
//	  $string = "<em>répét&eacute;</em>";
//	  $escaped = Html::escape($string);
//	  $this->assertSame('&lt;em&gt;répét&amp;eacute;&lt;/em&gt;', $escaped);
//	  $decoded = Html::decodeEntities($escaped);
//	  $this->assertSame('<em>répét&eacute;</em>', $decoded);
//	  $decoded = Html::decodeEntities($decoded);
//	  $this->assertSame('<em>répété</em>', $decoded);
//	  $escaped = Html::escape($decoded);
//	  $this->assertSame('&lt;em&gt;répété&lt;/em&gt;', $escaped);
//	}
func HtmlTest_testDecodeEntitiesAndEscape(t *testing.T) {
	str := "<em>répét&eacute;</em>"
	escaped := utility.Escape(str)
	assert.Same(t, "&lt;em&gt;répét&amp;eacute;&lt;/em&gt;", escaped)
	decoded := utility.DecodeEntities(escaped)
	assert.Same(t, "<em>répét&eacute;</em>", decoded)
	decoded = utility.DecodeEntities(decoded)
	assert.Same(t, "<em>répété</em>", decoded)
	escaped = utility.Escape(decoded)
	assert.Same(t, "&lt;em&gt;répété&lt;/em&gt;", escaped)
}

// HtmlTest_testSerialize ports:
//
//	public function testSerialize(): void {
//	  $document = new \DOMDocument();
//	  $result = Html::serialize($document);
//	  $this->assertSame('', $result);
//	}
func HtmlTest_testSerialize(t *testing.T) {
	// adapt: PHP's new \DOMDocument() is an empty document node.
	document := &html.Node{Type: html.DocumentNode}
	result := utility.Serialize(document)
	assert.Same(t, "", result)
}

// HtmlTest_testTransformRootRelativeUrlsToAbsolute ports:
//
//	#[DataProvider('providerTestTransformRootRelativeUrlsToAbsolute')]
//	public function testTransformRootRelativeUrlsToAbsolute($html, $scheme_and_host, $expected_html): void {
//	  $this->assertSame($expected_html ?: $html, Html::transformRootRelativeUrlsToAbsolute($html, $scheme_and_host));
//	}
func HtmlTest_testTransformRootRelativeUrlsToAbsolute(t *testing.T, a testkit.Args) {
	htmlText, schemeAndHost := a.Str(0), a.Str(1)
	expectedHTML := htmlText // PHP: $expected_html ?: $html (FALSE means "unchanged")
	if s, ok := a.Get(2, false).(string); ok && s != "" {
		expectedHTML = s
	}
	got, err := utility.TransformRootRelativeURLsToAbsolute(htmlText, schemeAndHost)
	assert.NoError(t, err)
	assert.Same(t, expectedHTML, got)
}

// HtmlTest_testTransformRootRelativeUrlsToAbsoluteAssertion ports:
//
//	#[DataProvider('providerTestTransformRootRelativeUrlsToAbsoluteAssertion')]
//	public function testTransformRootRelativeUrlsToAbsoluteAssertion($scheme_and_host): void {
//	  $this->expectException(\AssertionError::class);
//	  Html::transformRootRelativeUrlsToAbsolute('', $scheme_and_host);
//	}
func HtmlTest_testTransformRootRelativeUrlsToAbsoluteAssertion(t *testing.T, a testkit.Args) {
	// PHP: $this->expectException(\AssertionError::class).
	_, err := utility.TransformRootRelativeURLsToAbsolute("", a.Str(0))
	if assert.Error(t, err) {
		assert.True(t, errors.Is(err, utility.ErrAssertion), "error is utility.ErrAssertion: ", err)
	}
}

// HtmlTest_providerTestTransformRootRelativeUrlsToAbsolute_manual ports the data provider:
//
//	public static function providerTestTransformRootRelativeUrlsToAbsolute() {
//	  $data = [];
//
//	  // Random generator.
//	  $random = new Random();
//
//	  // One random tag name.
//	  $tag_name = strtolower($random->name(8, TRUE));
//
//	  // A site installed either in the root of a domain or a subdirectory.
//	  $base_paths = ['/', '/subdir/' . $random->name(8, TRUE) . '/'];
//
//	  foreach ($base_paths as $base_path) {
//	    // The only attribute that has more than just a URL as its value, is
//	    // 'srcset', so special-case it.
//	    $data += [
//	      "$tag_name, srcset, $base_path: root-relative" => [
//	        "<$tag_name srcset=\"http://example.com{$base_path}already-absolute 200w, {$base_path}root-relative 300w\">root-relative test</$tag_name>",
//	        'http://example.com',
//	        "<$tag_name srcset=\"http://example.com{$base_path}already-absolute 200w, http://example.com{$base_path}root-relative 300w\">root-relative test</$tag_name>",
//	      ],
//	      "$tag_name, srcset, $base_path: protocol-relative" => [
//	        "<$tag_name srcset=\"http://example.com{$base_path}already-absolute 200w, //example.com{$base_path}protocol-relative 300w\">protocol-relative test</$tag_name>",
//	        'http://example.com',
//	        FALSE,
//	      ],
//	      "$tag_name, srcset, $base_path: absolute" => [
//	        "<$tag_name srcset=\"http://example.com{$base_path}already-absolute 200w, http://example.com{$base_path}absolute 300w\">absolute test</$tag_name>",
//	        'http://example.com',
//	        FALSE,
//	      ],
//	      "$tag_name, empty srcset" => [
//	        "<$tag_name srcset>empty test</$tag_name>",
//	        'http://example.com',
//	        FALSE,
//	      ],
//	    ];
//
//	    foreach (['href', 'poster', 'src', 'cite', 'data', 'action', 'formaction', 'about'] as $attribute) {
//	      $data += [
//	        "$tag_name, $attribute, $base_path: root-relative" => [
//	          "<$tag_name $attribute=\"{$base_path}root-relative\">root-relative test</$tag_name>",
//	          'http://example.com',
//	          "<$tag_name $attribute=\"http://example.com{$base_path}root-relative\">root-relative test</$tag_name>",
//	        ],
//	        "$tag_name, $attribute, $base_path: protocol-relative" => [
//	          "<$tag_name $attribute=\"//example.com{$base_path}protocol-relative\">protocol-relative test</$tag_name>",
//	          'http://example.com',
//	          FALSE,
//	        ],
//	        "$tag_name, $attribute, $base_path: absolute" => [
//	          "<$tag_name $attribute=\"http://example.com{$base_path}absolute\">absolute test</$tag_name>",
//	          'http://example.com',
//	          FALSE,
//	        ],
//	      ];
//	    }
//	  }
//
//	  // Double-character carriage return should be normalized.
//	  $data['line break with double special character'] = [
//	    "Test without links but with\r\nsome special characters",
//	    'http://example.com',
//	    "Test without links but with\nsome special characters",
//	  ];
//	  $data['line break with single special character'] = [
//	    "Test without links but with&#13;\nsome special characters",
//	    'http://example.com',
//	    "Test without links but with\nsome special characters",
//	  ];
//	  $data['carriage return within html'] = [
//	    "<a\rhref='/node'>My link</a>",
//	    'http://example.com',
//	    '<a href="http://example.com/node">My link</a>',
//	  ];
//
//	  return $data;
//	}
func HtmlTest_providerTestTransformRootRelativeUrlsToAbsolute_manual() []testkit.Case {
	var data []testkit.Case
	seen := map[string]bool{}
	// PHP's $data += [...] keeps the first value of a key.
	add := func(name string, args ...any) {
		if !seen[name] {
			seen[name] = true
			data = append(data, testkit.Case{Name: name, Args: args})
		}
	}

	// Random generator.
	random := utility.NewRandom()

	// One random tag name.
	tagName := strings.ToLower(randomName(random, 8))

	// A site installed either in the root of a domain or a subdirectory.
	basePaths := []string{"/", "/subdir/" + randomName(random, 8) + "/"}

	for _, basePath := range basePaths {
		// The only attribute that has more than just a URL as its value, is
		// 'srcset', so special-case it.
		add(tagName+", srcset, "+basePath+": root-relative",
			"<"+tagName+` srcset="http://example.com`+basePath+"already-absolute 200w, "+basePath+`root-relative 300w">root-relative test</`+tagName+">",
			"http://example.com",
			"<"+tagName+` srcset="http://example.com`+basePath+"already-absolute 200w, http://example.com"+basePath+`root-relative 300w">root-relative test</`+tagName+">")
		add(tagName+", srcset, "+basePath+": protocol-relative",
			"<"+tagName+` srcset="http://example.com`+basePath+"already-absolute 200w, //example.com"+basePath+`protocol-relative 300w">protocol-relative test</`+tagName+">",
			"http://example.com",
			false)
		add(tagName+", srcset, "+basePath+": absolute",
			"<"+tagName+` srcset="http://example.com`+basePath+"already-absolute 200w, http://example.com"+basePath+`absolute 300w">absolute test</`+tagName+">",
			"http://example.com",
			false)
		add(tagName+", empty srcset",
			"<"+tagName+" srcset>empty test</"+tagName+">",
			"http://example.com",
			false)

		for _, attribute := range []string{"href", "poster", "src", "cite", "data", "action", "formaction", "about"} {
			add(tagName+", "+attribute+", "+basePath+": root-relative",
				"<"+tagName+" "+attribute+`="`+basePath+`root-relative">root-relative test</`+tagName+">",
				"http://example.com",
				"<"+tagName+" "+attribute+`="http://example.com`+basePath+`root-relative">root-relative test</`+tagName+">")
			add(tagName+", "+attribute+", "+basePath+": protocol-relative",
				"<"+tagName+" "+attribute+`="//example.com`+basePath+`protocol-relative">protocol-relative test</`+tagName+">",
				"http://example.com",
				false)
			add(tagName+", "+attribute+", "+basePath+": absolute",
				"<"+tagName+" "+attribute+`="http://example.com`+basePath+`absolute">absolute test</`+tagName+">",
				"http://example.com",
				false)
		}
	}

	// Double-character carriage return should be normalized.
	add("line break with double special character",
		"Test without links but with\r\nsome special characters",
		"http://example.com",
		"Test without links but with\nsome special characters")
	add("line break with single special character",
		"Test without links but with&#13;\nsome special characters",
		"http://example.com",
		"Test without links but with\nsome special characters")
	add("carriage return within html",
		"<a\rhref='/node'>My link</a>",
		"http://example.com",
		`<a href="http://example.com/node">My link</a>`)

	return data
}
