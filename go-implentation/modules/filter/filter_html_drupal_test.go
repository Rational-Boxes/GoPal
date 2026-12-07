// Ported from Drupal 11.4.14 core/modules/filter/tests/src/Unit/FilterHtmlTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package filter_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/filter"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FilterHtmlTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $configuration['settings'] = [
//	    'allowed_html' => '<a href> <p> <em> <strong> <cite> <blockquote> <code class="pretty boring align-*"> <ul alpaca-*="wooly-* strong"> <ol llama-*> <li> <dl> <dt> <dd> <br> <h3 id>',
//	    'filter_html_help' => 1,
//	    'filter_html_nofollow' => 0,
//	  ];
//	  $this->filter = new FilterHtml($configuration, 'filter_html', ['provider' => 'test']);
//	  $this->filter->setStringTranslation($this->getStringTranslationStub());
//	}
func FilterHtmlTest_setUp(t *testing.T) {
	configuration := phparray.Of("settings", phparray.Of(
		"allowed_html", `<a href> <p> <em> <strong> <cite> <blockquote> <code class="pretty boring align-*"> <ul alpaca-*="wooly-* strong"> <ol llama-*> <li> <dl> <dt> <dd> <br> <h3 id>`,
		"filter_html_help", int64(1),
		"filter_html_nofollow", int64(0),
	))
	f, err := filter.NewFilterHTML(nil, configuration, "filter_html", phparray.Of("provider", "test"))
	assert.NoError(t, err)
	htmlFilter = f.(*filter.FilterHTML)
}

// FilterHtmlTest_testFilterAttributes ports:
//
//	#[DataProvider('providerFilterAttributes')]
//	public function testFilterAttributes($html, $expected): void {
//	  $this->assertSame($expected, $this->filter->filterAttributes($html));
//	}
func FilterHtmlTest_testFilterAttributes(t *testing.T, a testkit.Args) {
	html, expected := a.Str(0), a.Str(1)
	assert.Same(t, expected, htmlFilter.FilterAttributes(html))
}

// FilterHtmlTest_testSetConfiguration ports:
//
//	public function testSetConfiguration(): void {
//	  $configuration['settings'] = [
//	    // New lines and spaces are replaced with a single space.
//	    'allowed_html' => "<a>  <br>\r\n  <p>",
//	    'filter_html_help' => 1,
//	    'filter_html_nofollow' => 0,
//	  ];
//	  $filter = new FilterHtml($configuration, 'filter_html', ['provider' => 'test']);
//	  $this->assertSame('<a> <br> <p>', $filter->getConfiguration()['settings']['allowed_html']);
//	}
func FilterHtmlTest_testSetConfiguration(t *testing.T) {
	configuration := phparray.Of("settings", phparray.Of(
		// New lines and spaces are replaced with a single space.
		"allowed_html", "<a>  <br>\r\n  <p>",
		"filter_html_help", int64(1),
		"filter_html_nofollow", int64(0),
	))
	f, err := filter.NewFilterHTML(nil, configuration, "filter_html", phparray.Of("provider", "test"))
	assert.NoError(t, err)
	settings := f.Configuration().Value("settings").(*phparray.Array)
	assert.Same(t, "<a> <br> <p>", settings.Value("allowed_html"))
}
