// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/Element/HtmlTagTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package element_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render/element"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// providerValue resolves the PHP expressions in providerPreRenderHtmlTag()'s data
// (Markup::create()) and converts arrays.
func providerValue(v any) any {
	switch x := v.(type) {
	case testkit.PHP:
		if x.Source == "Markup::create('<script>value</script>')" {
			return render.CreateMarkup("<script>value</script>")
		}
		return x
	case testkit.Map:
		a := phparray.New()
		for _, p := range x {
			a.Set(p.Key, providerValue(p.Value))
		}
		return a
	case testkit.List:
		a := phparray.New()
		for _, e := range x {
			a.Append(providerValue(e))
		}
		return a
	}
	return testkit.Array(v)
}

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
	info := element.Types()["html_tag"].Info()
	assert.True(t, info.Has("#pre_render"))
	assert.True(t, info.Has("#attributes"))
	assert.True(t, info.Has("#value"))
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
	el, _ := providerValue(a.Get(0, nil)).(*phparray.Array)
	result, err := element.PreRenderHTMLTag(testCtx, el)
	if !assert.NoError(t, err) {
		return
	}
	for key, child := range result.All() {
		if c, ok := child.(*phparray.Array); ok && c.Has("#tag") && c.Value("#tag") != nil {
			c, err = element.PreRenderHTMLTag(testCtx, c)
			if !assert.NoError(t, err) {
				return
			}
			result.Set(key, c)
		}
	}
	out, err := renderer.RenderRoot(testCtx, result)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, a.Str(1), out.String())
}
