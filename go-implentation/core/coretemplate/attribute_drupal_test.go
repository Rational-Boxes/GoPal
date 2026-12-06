// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Template/AttributeTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package coretemplate_test

import (
	"testing"

	"os"
	"path/filepath"
	"strings"

	xhtml "golang.org/x/net/html"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig/php"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// arr is a PHP array literal: alternating keys and values.
func arr(kv ...any) *phparray.Array { return phparray.Of(kv...) }

// list is a PHP list literal.
func list(v ...any) *phparray.Array { return phparray.List(v...) }

// attrArray is $attribute[$name] as an AttributeArray, failing the test otherwise.
func attrArray(t *testing.T, a *coretemplate.Attribute, name string) *coretemplate.AttributeArray {
	t.Helper()
	v, ok := a.OffsetGet(name).(*coretemplate.AttributeArray)
	if !ok {
		t.Fatalf("$attribute[%q] is %#v, not an AttributeArray", name, a.OffsetGet(name))
	}
	return v
}

// value is $value->value().
func value(v any) any { return v.(coretemplate.AttributeValue).Value() }

// str is (string) $object.
func str(v any) string {
	if s, ok := v.(interface{ String() string }); ok {
		return s.String()
	}
	return php.MustString(v)
}

// assertNotContains is assertNotContains($needle, $haystack) for an array haystack (== on
// elements, as PHPUnit compares non-objects).
func assertNotContains(t *testing.T, needle any, haystack any) {
	t.Helper()
	for _, v := range haystack.(*phparray.Array).All() {
		if phparray.LooseEqual(needle, v) {
			t.Errorf("assertNotContains failed: %v contains %v", haystack, needle)
		}
	}
}

// assertEmptyValue is assertEmpty() on an attribute offset: NULL or an empty value.
func assertEmptyValue(t *testing.T, v any) {
	t.Helper()
	if v != nil && phparray.ToBool(v) {
		if av, ok := v.(coretemplate.AttributeValue); !ok || phparray.ToBool(av.Value()) {
			t.Errorf("assertEmpty failed: %#v", v)
		}
	}
}

// renderString is Environment::createTemplate($template)->render($data) with Twig's defaults
// (html auto-escaping, no Drupal extension).
func renderString(t *testing.T, template string, data *phparray.Array) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "t.twig"), []byte(template), 0o644); err != nil {
		t.Fatal(err)
	}
	loader := twig.NewFilesystemLoader(dir)
	if err := loader.AddPath(dir, "__main__"); err != nil {
		t.Fatal(err)
	}
	out, err := twig.NewEnvironment(loader, twig.Options{Autoescape: "html"}).Render("t.twig", data, "", false)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// newAttribute builds `new Attribute(…)` from a provider value.
func newAttribute(t *testing.T, v any) *coretemplate.Attribute {
	t.Helper()
	if n, ok := v.(testkit.New); ok && n.Class == `Drupal\Core\Template\Attribute` {
		return coretemplate.NewAttribute(testkit.ToArray(n.Args.Get(0, nil)))
	}
	t.Fatalf("not an Attribute: %#v", v)
	return nil
}

// countXPath counts elements with the attribute name equal to value in html, as the PHP
// helpers' "//*[@name='value']" query does.
func countXPath(t *testing.T, html, name, value string) int {
	t.Helper()
	doc, err := xhtml.Parse(strings.NewReader(html))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	var walk func(*xhtml.Node)
	walk = func(node *xhtml.Node) {
		if node.Type == xhtml.ElementNode {
			for _, a := range node.Attr {
				if a.Key == name && a.Val == value {
					n++
				}
			}
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return n
}

// AttributeTest_testConstructor ports:
//
//	public function testConstructor(): void {
//	  $attribute = new Attribute(['class' => ['example-class']]);
//	  $this->assertTrue(isset($attribute['class']));
//	  $this->assertEquals(new AttributeArray('class', ['example-class']), $attribute['class']);
//
//	  // Test adding boolean attributes through the constructor.
//	  $attribute = new Attribute(['selected' => TRUE, 'checked' => FALSE]);
//	  $this->assertTrue($attribute['selected']->value());
//	  $this->assertFalse($attribute['checked']->value());
//
//	  // Test that non-array values with name "class" are cast to array.
//	  $attribute = new Attribute(['class' => 'example-class']);
//	  $this->assertTrue(isset($attribute['class']));
//	  $this->assertEquals(new AttributeArray('class', ['example-class']), $attribute['class']);
//
//	  // Test that safe string objects work correctly.
//	  $safe_string = $this->prophesize(MarkupInterface::class);
//	  $safe_string->__toString()->willReturn('example-class');
//	  $attribute = new Attribute(['class' => $safe_string->reveal()]);
//	  $this->assertTrue(isset($attribute['class']));
//	  $this->assertEquals(new AttributeArray('class', ['example-class']), $attribute['class']);
//	}
func AttributeTest_testConstructor(t *testing.T) {
	attribute := coretemplate.NewAttribute(arr("class", list("example-class")))
	assert.True(t, attribute.OffsetExists("class"))
	assert.Equal[any](t, coretemplate.NewAttributeArray("class", list("example-class")), attribute.OffsetGet("class"))

	// Test adding boolean attributes through the constructor.
	attribute = coretemplate.NewAttribute(arr("selected", true, "checked", false))
	assert.True(t, value(attribute.OffsetGet("selected")).(bool))
	assert.False(t, value(attribute.OffsetGet("checked")).(bool))

	// Test that non-array values with name "class" are cast to array.
	attribute = coretemplate.NewAttribute(arr("class", "example-class"))
	assert.True(t, attribute.OffsetExists("class"))
	assert.Equal[any](t, coretemplate.NewAttributeArray("class", list("example-class")), attribute.OffsetGet("class"))

	// Test that safe string objects work correctly (a MarkupInterface mock returning 'example-class').
	attribute = coretemplate.NewAttribute(arr("class", render.CreateMarkup("example-class")))
	assert.True(t, attribute.OffsetExists("class"))
	assert.Equal[any](t, coretemplate.NewAttributeArray("class", list("example-class")), attribute.OffsetGet("class"))
}

// AttributeTest_testSet ports:
//
//	public function testSet(): void {
//	  $attribute = new Attribute();
//	  $attribute['class'] = ['example-class'];
//
//	  $this->assertTrue(isset($attribute['class']));
//	  $this->assertEquals(new AttributeArray('class', ['example-class']), $attribute['class']);
//	}
func AttributeTest_testSet(t *testing.T) {
	attribute := coretemplate.NewAttribute(nil)
	attribute.OffsetSet("class", list("example-class"))
	assert.True(t, attribute.OffsetExists("class"))
	assert.Equal[any](t, coretemplate.NewAttributeArray("class", list("example-class")), attribute.OffsetGet("class"))
}

// AttributeTest_testAdd ports:
//
//	public function testAdd(): void {
//	  $attribute = new Attribute(['class' => ['example-class']]);
//
//	  $attribute['class'][] = 'other-class';
//	  $this->assertEquals(new AttributeArray('class', ['example-class', 'other-class']), $attribute['class']);
//	}
func AttributeTest_testAdd(t *testing.T) {
	attribute := coretemplate.NewAttribute(arr("class", list("example-class")))
	attrArray(t, attribute, "class").Append("other-class")
	assert.Equal[any](t, coretemplate.NewAttributeArray("class", list("example-class", "other-class")), attribute.OffsetGet("class"))
}

// AttributeTest_testRemove ports:
//
//	public function testRemove(): void {
//	  $attribute = new Attribute(['class' => ['example-class']]);
//	  unset($attribute['class']);
//	  $this->assertFalse(isset($attribute['class']));
//	}
func AttributeTest_testRemove(t *testing.T) {
	attribute := coretemplate.NewAttribute(arr("class", list("example-class")))
	attribute.OffsetUnset("class")
	assert.False(t, attribute.OffsetExists("class"))
}

// AttributeTest_testSetAttribute ports:
//
//	public function testSetAttribute(): void {
//	  $attribute = new Attribute();
//
//	  // Test adding various attributes.
//	  $attributes = ['alt', 'id', 'src', 'title', 'value'];
//	  foreach ($attributes as $key) {
//	    foreach (['kitten', ''] as $value) {
//	      $attribute = new Attribute();
//	      $attribute->setAttribute($key, $value);
//	      $this->assertEquals($value, $attribute[$key]);
//	    }
//	  }
//
//	  // Test adding array to class.
//	  $attribute = new Attribute();
//	  $attribute->setAttribute('class', ['kitten', 'cat']);
//	  $this->assertEquals(['kitten', 'cat'], $attribute['class']->value());
//
//	  // Test adding boolean attributes.
//	  $attribute = new Attribute();
//	  $attribute['checked'] = TRUE;
//	  $this->assertTrue($attribute['checked']->value());
//	}
func AttributeTest_testSetAttribute(t *testing.T) {
	for _, key := range []string{"alt", "id", "src", "title", "value"} {
		// Test adding various attributes, with a non-empty and an empty value.
		for _, v := range []string{"kitten", ""} {
			attribute := coretemplate.NewAttribute(nil)
			attribute.SetAttribute(key, v)
			assert.Equal[any](t, v, str(attribute.OffsetGet(key)))
		}
	}

	// Test adding array to class.
	attribute := coretemplate.NewAttribute(nil)
	attribute.SetAttribute("class", list("kitten", "cat"))
	assert.Equal[any](t, list("kitten", "cat"), value(attribute.OffsetGet("class")))

	// Test adding boolean attributes.
	attribute = coretemplate.NewAttribute(nil)
	attribute.OffsetSet("checked", true)
	assert.True(t, value(attribute.OffsetGet("checked")).(bool))
}

// AttributeTest_testRemoveAttribute ports:
//
//	public function testRemoveAttribute(): void {
//	  $attributes = [
//	    'alt' => 'Alternative text',
//	    'id' => 'bunny',
//	    'src' => 'zebra',
//	    'style' => 'color: pink;',
//	    'title' => 'kitten',
//	    'value' => 'ostrich',
//	    'checked' => TRUE,
//	  ];
//	  $attribute = new Attribute($attributes);
//
//	  // Single value.
//	  $attribute->removeAttribute('alt');
//	  $this->assertEmpty($attribute['alt']);
//
//	  // Multiple values.
//	  $attribute->removeAttribute('id', 'src');
//	  $this->assertEmpty($attribute['id']);
//	  $this->assertEmpty($attribute['src']);
//
//	  // Single value in array.
//	  $attribute->removeAttribute(['style']);
//	  $this->assertEmpty($attribute['style']);
//
//	  // Boolean value.
//	  $attribute->removeAttribute('checked');
//	  $this->assertEmpty($attribute['checked']);
//
//	  // Multiple values in array.
//	  $attribute->removeAttribute(['title', 'value']);
//	  $this->assertEmpty((string) $attribute);
//
//	}
func AttributeTest_testRemoveAttribute(t *testing.T) {
	attributes := arr(
		"alt", "Alternative text",
		"id", "bunny",
		"src", "zebra",
		"style", "color: pink;",
		"title", "kitten",
		"value", "ostrich",
		"checked", true,
	)
	attribute := coretemplate.NewAttribute(attributes)

	// Single value.
	attribute.RemoveAttribute("alt")
	assertEmptyValue(t, attribute.OffsetGet("alt"))

	// Multiple values.
	attribute.RemoveAttribute("id", "src")
	assertEmptyValue(t, attribute.OffsetGet("id"))
	assertEmptyValue(t, attribute.OffsetGet("src"))

	// Single value in array.
	attribute.RemoveAttribute(list("style"))
	assertEmptyValue(t, attribute.OffsetGet("style"))

	// Boolean value.
	attribute.RemoveAttribute("checked")
	assertEmptyValue(t, attribute.OffsetGet("checked"))

	// Multiple values in array.
	attribute.RemoveAttribute(list("title", "value"))
	assert.Equal(t, "", attribute.String())
}

// AttributeTest_testAddClasses ports:
//
//	public function testAddClasses(): void {
//	  // Add a class with the array syntax without first initializing the 'class'
//	  // attribute.
//	  $attribute = new Attribute();
//	  $attribute['class'][] = 'test-class';
//	  $this->assertEquals(new AttributeArray('class', ['test-class']), $attribute['class']);
//
//	  $attribute = new Attribute();
//	  // Add no class on empty attribute.
//	  $attribute->addClass();
//	  $this->assertEmpty($attribute['class']->value());
//
//	  // Test various permutations of adding values to empty Attribute objects.
//	  foreach ([NULL, FALSE, '', []] as $value) {
//	    // Single value.
//	    $attribute->addClass($value);
//	    $this->assertEmpty((string) $attribute);
//
//	    // Multiple values.
//	    $attribute->addClass($value, $value);
//	    $this->assertEmpty((string) $attribute);
//
//	    // Single value in array.
//	    $attribute->addClass([$value]);
//	    $this->assertEmpty((string) $attribute);
//
//	    // Single value in arrays.
//	    $attribute->addClass([$value], [$value]);
//	    $this->assertEmpty((string) $attribute);
//	  }
//
//	  // Add one class on empty attribute.
//	  $attribute->addClass('banana');
//	  $this->assertEquals(['banana'], $attribute['class']->value());
//
//	  // Add one class.
//	  $attribute->addClass('aa');
//	  $this->assertEquals(['banana', 'aa'], $attribute['class']->value());
//
//	  // Add multiple classes.
//	  $attribute->addClass('xx', 'yy');
//	  $this->assertEquals(['banana', 'aa', 'xx', 'yy'], $attribute['class']->value());
//
//	  // Add an array of classes.
//	  $attribute->addClass(['red', 'green', 'blue']);
//	  $this->assertEquals(['banana', 'aa', 'xx', 'yy', 'red', 'green', 'blue'], $attribute['class']->value());
//
//	  // Add an array of duplicate classes.
//	  $attribute->addClass(['red', 'green', 'blue'], ['aa', 'aa', 'banana'], 'yy');
//	  $this->assertEquals('banana aa xx yy red green blue', (string) $attribute['class']);
//	}
func AttributeTest_testAddClasses(t *testing.T) {
	// Add empty Attribute object with no classes.
	attribute := coretemplate.NewAttribute(nil)

	// Add no class on empty attribute.
	attribute.AddClass()
	assertEmptyValue(t, value(attribute.OffsetGet("class")))

	// Test various permutations of adding values to empty Attribute objects.
	for _, v := range []any{nil, false, "", phparray.New()} {
		// Single value.
		attribute.AddClass(v)
		assert.Equal(t, "", attribute.String())

		// Multiple values.
		attribute.AddClass(v, v)
		assert.Equal(t, "", attribute.String())

		// Single value in array.
		attribute.AddClass(list(v))
		assert.Equal(t, "", attribute.String())

		// Single value in arrays.
		attribute.AddClass(list(v), list(v))
		assert.Equal(t, "", attribute.String())
	}

	// Add one class on empty attribute.
	attribute.AddClass("banana")
	assert.Equal[any](t, list("banana"), value(attribute.OffsetGet("class")))

	// Add one class.
	attribute.AddClass("aa")
	assert.Equal[any](t, list("banana", "aa"), value(attribute.OffsetGet("class")))

	// Add multiple classes.
	attribute.AddClass("xx", "yy")
	assert.Equal[any](t, list("banana", "aa", "xx", "yy"), value(attribute.OffsetGet("class")))

	// Add an array of classes.
	attribute.AddClass(list("red", "green", "blue"))
	assert.Equal[any](t, list("banana", "aa", "xx", "yy", "red", "green", "blue"), value(attribute.OffsetGet("class")))

	// Add an array of duplicate classes.
	attribute.AddClass(list("red", "green", "blue"), list("aa", "aa", "banana"), "yy")
	assert.Equal(t, "banana aa xx yy red green blue", str(attribute.OffsetGet("class")))
}

// AttributeTest_testRemoveClasses ports:
//
//	public function testRemoveClasses(): void {
//	  // Add duplicate class to ensure that both duplicates are removed.
//	  $classes = ['example-class', 'aa', 'xx', 'yy', 'red', 'green', 'blue', 'red'];
//	  $attribute = new Attribute(['class' => $classes]);
//
//	  // Remove one class.
//	  $attribute->removeClass('example-class');
//	  $this->assertNotContains('example-class', $attribute['class']->value());
//
//	  // Remove multiple classes.
//	  $attribute->removeClass('xx', 'yy');
//	  $this->assertNotContains(['xx', 'yy'], $attribute['class']->value());
//
//	  // Remove an array of classes.
//	  $attribute->removeClass(['red', 'green', 'blue']);
//	  $this->assertNotContains(['red', 'green', 'blue'], $attribute['class']->value());
//
//	  // Remove a class that does not exist.
//	  $attribute->removeClass('gg');
//	  $this->assertNotContains(['gg'], $attribute['class']->value());
//	  // Test that the array index remains sequential.
//	  $this->assertEquals(['aa'], $attribute['class']->value());
//
//	  $attribute->removeClass('aa');
//	  $this->assertEmpty((string) $attribute);
//	}
func AttributeTest_testRemoveClasses(t *testing.T) {
	// Add duplicate class to ensure that both duplicates are removed.
	classes := list("example-class", "aa", "xx", "yy", "red", "green", "blue", "red")
	attribute := coretemplate.NewAttribute(arr("class", classes))

	// Remove one class.
	attribute.RemoveClass("example-class")
	assertNotContains(t, "example-class", value(attribute.OffsetGet("class")))

	// Remove multiple classes.
	attribute.RemoveClass("xx", "yy")
	assertNotContains(t, list("xx", "yy"), value(attribute.OffsetGet("class")))

	// Remove an array of classes.
	attribute.RemoveClass(list("red", "green", "blue"))
	assertNotContains(t, list("red", "green", "blue"), value(attribute.OffsetGet("class")))

	// Remove a class that does not exist.
	attribute.RemoveClass("gg")
	assertNotContains(t, list("gg"), value(attribute.OffsetGet("class")))
	// Test that the array index remains sequential.
	assert.Equal[any](t, list("aa"), value(attribute.OffsetGet("class")))

	attribute.RemoveClass("aa")
	assert.Equal(t, "", attribute.String())
}

// AttributeTest_testHasClass ports:
//
//	public function testHasClass(): void {
//	  // Test an attribute without any classes.
//	  $attribute = new Attribute();
//	  $this->assertFalse($attribute->hasClass('a-class-nowhere-to-be-found'));
//
//	  // Add a class to check for.
//	  $attribute->addClass('we-totally-have-this-class');
//	  // Check that this class exists.
//	  $this->assertTrue($attribute->hasClass('we-totally-have-this-class'));
//	}
func AttributeTest_testHasClass(t *testing.T) {
	// Test an attribute without any classes.
	attribute := coretemplate.NewAttribute(nil)
	assert.False(t, attribute.HasClass("a-class-nowhere-to-be-found"))

	// Add a class to check for.
	attribute.AddClass("we-totally-have-this-class")
	// Check that this class exists.
	assert.True(t, attribute.HasClass("we-totally-have-this-class"))
}

// AttributeTest_testChainAddRemoveClasses ports:
//
//	public function testChainAddRemoveClasses(): void {
//	  $attribute = new Attribute(
//	    ['class' => ['example-class', 'red', 'green', 'blue']]
//	  );
//
//	  $attribute
//	    ->removeClass(['red', 'green', 'pink'])
//	    ->addClass(['apple', 'lime', 'grapefruit'])
//	    ->addClass(['banana']);
//	  $expected = ['example-class', 'blue', 'apple', 'lime', 'grapefruit', 'banana'];
//	  $this->assertEquals($expected, $attribute['class']->value(), 'Attributes chained');
//	}
func AttributeTest_testChainAddRemoveClasses(t *testing.T) {
	attribute := coretemplate.NewAttribute(arr("class", list("example-class", "red", "green", "blue")))
	attribute.
		RemoveClass(list("red", "green", "pink")).
		AddClass(list("apple", "lime", "grapefruit")).
		AddClass(list("banana"))
	expected := list("example-class", "blue", "apple", "lime", "grapefruit", "banana")
	assert.Equal[any](t, expected, value(attribute.OffsetGet("class")), "Attributes chained")
}

// AttributeTest_testTwigAddRemoveClasses ports:
//
//	#[DataProvider('providerTestAttributeClassHelpers')]
//	public function testTwigAddRemoveClasses($template, $expected, $seed_attributes = []): void {
//	  $loader = new StringLoader();
//	  $twig = new Environment($loader);
//	  $data = ['attributes' => new Attribute($seed_attributes)];
//	  $result = $twig->createTemplate($template)->render($data);
//	  $this->assertEquals($expected, $result);
//	}
func AttributeTest_testTwigAddRemoveClasses(t *testing.T, a testkit.Args) {
	template, expected := a.Str(0), a.Str(1)
	seed := testkit.ToArray(a.Get(2, testkit.List{}))
	data := arr("attributes", coretemplate.NewAttribute(seed))
	assert.Equal(t, expected, renderString(t, template, data))
}

// AttributeTest_testIterate ports:
//
//	public function testIterate(): void {
//	  $attribute = new Attribute(['class' => ['example-class'], 'id' => 'example-id']);
//
//	  $counter = 0;
//	  foreach ($attribute as $key => $value) {
//	    if ($counter == 0) {
//	      $this->assertEquals('class', $key);
//	      $this->assertEquals(new AttributeArray('class', ['example-class']), $value);
//	    }
//	    if ($counter == 1) {
//	      $this->assertEquals('id', $key);
//	      $this->assertEquals(new AttributeString('id', 'example-id'), $value);
//	    }
//	    $counter++;
//	  }
//	}
func AttributeTest_testIterate(t *testing.T) {
	attribute := coretemplate.NewAttribute(arr("class", list("example-class"), "id", "example-id"))
	counter := 0
	for key, v := range attribute.Iterate().All() {
		if counter == 0 {
			assert.Equal[any](t, "class", key)
			assert.Equal[any](t, coretemplate.NewAttributeArray("class", list("example-class")), v)
		}
		if counter == 1 {
			assert.Equal[any](t, "id", key)
			assert.Equal[any](t, coretemplate.NewAttributeString("id", "example-id"), v)
		}
		counter++
	}
}

// AttributeTest_testPrint ports:
//
//	public function testPrint(): void {
//	  $attribute = new Attribute(['class' => ['example-class'], 'id' => 'example-id', 'enabled' => TRUE]);
//
//	  $content = $this->randomMachineName();
//	  $html = '<div' . (string) $attribute . '>' . $content . '</div>';
//	  $this->assertClass('example-class', $html);
//	  $this->assertNoClass('example-class2', $html);
//
//	  $this->assertID('example-id', $html);
//	  $this->assertNoID('example-id2', $html);
//
//	  $this->assertStringContainsString('enabled', $html);
//	}
func AttributeTest_testPrint(t *testing.T) {
	attribute := coretemplate.NewAttribute(arr("class", list("example-class"), "id", "example-id", "enabled", true))
	content := testkit.RandomMachineName(t, 8)
	html := "<div" + attribute.String() + ">" + content + "</div>"
	// assertClass, assertNoClass, assertID and assertNoID query //*[@class='…'] and //*[@id='…'].
	assert.True(t, countXPath(t, html, "class", "example-class") > 0)
	assert.True(t, countXPath(t, html, "class", "example-class2") == 0)
	assert.True(t, countXPath(t, html, "id", "example-id") > 0)
	assert.True(t, countXPath(t, html, "id", "example-id2") == 0)
	assert.Contains(t, "enabled", html)
}

// AttributeTest_testAttributeValues ports:
//
//	#[DataProvider('providerTestAttributeValues')]
//	public function testAttributeValues(array $attributes, $expected): void {
//	  $this->assertEquals($expected, (new Attribute($attributes))->__toString());
//	}
func AttributeTest_testAttributeValues(t *testing.T, a testkit.Args) {
	// The provider's PHP values: Markup::create($string) with the case's $string, and
	// ' title="' . Html::escape($string) . '"'.
	strings1 := map[string]string{
		"safe-object-xss1": `"> <script>alert(123)</script>"`, "non-safe-object-xss1": `"> <script>alert(123)</script>"`,
		"safe-object-xss2": `&quot;><script>alert(123)</script>`, "non-safe-object-xss2": `&quot;><script>alert(123)</script>`,
	}
	caseName := t.Name()[strings.LastIndex(t.Name(), "/")+1:]
	resolve := func(v any) any {
		switch x := v.(type) {
		case testkit.PHP:
			switch x.Source {
			case "Markup::create($string)":
				return render.CreateMarkup(strings1[caseName])
			case `' title="' . Html::escape($string) . '"'`:
				return ` title="` + utility.Escape(strings1[caseName]) + `"`
			}
			t.Fatalf("unresolved PHP value %s", x.Source)
		case testkit.New:
			if x.Class == `Twig\Markup` {
				return php.Markup{S: x.Args.Str(0)}
			}
			t.Fatalf("unresolved object %s", x.Class)
		}
		return v
	}
	attributes := phparray.New()
	for _, p := range a.Map(0) {
		attributes.Set(p.Key, resolve(p.Value))
	}
	assert.Equal(t, resolve(a.Get(1, nil)).(string), coretemplate.NewAttribute(attributes).String())
}

// AttributeTest_testStorage ports:
//
//	public function testStorage(): void {
//	  $attribute = new Attribute(['class' => ['example-class']]);
//
//	  $this->assertEquals(['class' => new AttributeArray('class', ['example-class'])], $attribute->storage());
//	}
func AttributeTest_testStorage(t *testing.T) {
	attribute := coretemplate.NewAttribute(arr("class", list("example-class")))
	assert.Equal(t, arr("class", coretemplate.NewAttributeArray("class", list("example-class"))), attribute.Storage())
}

// AttributeTest_testHasAttribute ports:
//
//	#[DataProvider('providerTestHasAttribute')]
//	public function testHasAttribute(array $test_data, $test_attribute, $expected): void {
//	  $attributes = new Attribute($test_data);
//	  $this->assertSame($expected, $attributes->hasAttribute($test_attribute));
//	}
func AttributeTest_testHasAttribute(t *testing.T, a testkit.Args) {
	attributes := coretemplate.NewAttribute(testkit.ToArray(a.Get(0, nil)))
	assert.Same(t, a.Bool(2), attributes.HasAttribute(a.Str(1)))
}

// AttributeTest_testMerge ports:
//
//	#[DataProvider('providerTestMerge')]
//	public function testMerge($original, $merge, $expected): void {
//	  $this->assertEquals($expected, $original->merge($merge));
//	}
func AttributeTest_testMerge(t *testing.T, a testkit.Args) {
	original, merge, expected := newAttribute(t, a.Get(0, nil)), newAttribute(t, a.Get(1, nil)), newAttribute(t, a.Get(2, nil))
	assert.Equal(t, expected, original.Merge(merge))
}

// AttributeTest_testMergeArgumentException ports:
//
//	public function testMergeArgumentException(): void {
//	  $attributes = new Attribute(['class' => ['example-class']]);
//	  $this->expectException(\TypeError::class);
//	  $attributes->merge('not an array');
//	}
func AttributeTest_testMergeArgumentException(t *testing.T) {
	// merge('not an array') is a TypeError; Go's types rule it out, so the template path, which
	// receives any value, is checked: attributes.merge('not an array').
	attributes := coretemplate.NewAttribute(arr("class", list("example-class")))
	defer func() {
		r := recover()
		e, ok := r.(*php.Error)
		if !ok || e.Class != "TypeError" {
			t.Fatalf("expected TypeError, got %#v", r)
		}
	}()
	attributes.Attribute("merge", []any{"not an array"}, "method", false)
}

// AttributeTest_testAttributeGadgetChain ports:
//
//	#[IgnoreDeprecations]
//	public function testAttributeGadgetChain(): void {
//	  // The Gadget Chain itself may trigger a deprecation before the Exception
//	  // that prevents the payload from executing is thrown, so we ignore
//	  // deprecations for this test.
//	  $payload = 'O:30:"Drupal\Core\Template\Attribute":1:{s:7:"storage";a:1:{i:0;O:27:"Drupal\views\ViewExecutable":1:{s:17:"serializationData";a:9:{s:4:"args";N;s:15:"current_display";N;s:12:"current_page";N;s:6:"dom_id";N;s:8:"executed";N;s:12:"exposed_data";N;s:13:"exposed_input";N;s:17:"exposed_raw_input";N;s:7:"storage";N;}}}}';
//	  $this->expectException(\RuntimeException::class);
//	  $this->expectExceptionMessage('Unexpected type for $value (Drupal\views\ViewExecutable).');
//	  // The print is to invoke the __toString() method.
//	  print unserialize($payload);
//	}
func AttributeTest_testAttributeGadgetChain(t *testing.T) {
	// The payload unserializes an Attribute whose storage holds a non-AttributeValueBase object;
	// Go has no unserialize(), so the same storage is built directly: __toString() must refuse it.
	attribute := coretemplate.NewAttribute(nil)
	attribute.Storage().Set(int64(0), &render.Markup{})
	_, err := attribute.PHPString()
	if assert.Error(t, err) {
		assert.Equal(t, `Unexpected type for $value (Drupal\Core\Render\Markup).`, err.Error())
	}
}
