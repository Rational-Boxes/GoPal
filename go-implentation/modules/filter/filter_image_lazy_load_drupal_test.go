// Ported from Drupal 11.4.14 core/modules/filter/tests/src/Unit/FilterImageLazyLoadTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package filter_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/filter"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FilterImageLazyLoadTest_setUp ports:
//
//	protected function setUp(): void {
//	  $this->filter = new FilterImageLazyLoad([], 'filter_image_lazy_load', ['provider' => 'test']);
//	  parent::setUp();
//	}
func FilterImageLazyLoadTest_setUp(t *testing.T) {
	lazyLoadFilter, _ = filter.NewFilterImageLazyLoad(nil, phparray.New(), "filter_image_lazy_load", phparray.Of("provider", "test"))
}

// FilterImageLazyLoadTest_testProcess ports:
//
//	#[DataProvider('providerHtml')]
//	public function testProcess(string $html, string $expected): void {
//	  $this->assertSame($expected, $this->filter->process($html, 'en')->getProcessedText());
//	}
func FilterImageLazyLoadTest_testProcess(t *testing.T, a testkit.Args) {
	html, expected := a.Str(0), a.Str(1)
	result, err := lazyLoadFilter.Process(context.Background(), html, "en")
	assert.NoError(t, err)
	assert.Same(t, expected, result.ProcessedText())
}
