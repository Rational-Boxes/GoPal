// Ported from Drupal 11.4.14 core/modules/filter/tests/src/Kernel/FilterSecurityKernelTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package filter_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/filter"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FilterSecurityKernelTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // Create a dedicated text format for this test.
//	  FilterFormat::create([
//	    'format' => 'kernel_filtered_html',
//	    'name' => 'Kernel Filtered HTML',
//	    'filters' => [
//	      'filter_html' => [
//	        'status' => TRUE,
//	        'settings' => [
//	          'allowed_html' => '<p>',
//	        ],
//	      ],
//	    ],
//	  ])->save();
//	}
func FilterSecurityKernelTest_setUp(t *testing.T) {
	KernelTestBase_setUp(t) // parent::setUp()
	// Create a dedicated text format for this test.
	_, err := kernel.CreateFormat(phparray.Of(
		"format", "kernel_filtered_html",
		"name", "Kernel Filtered HTML",
		"filters", phparray.Of(
			"filter_html", phparray.Of(
				"status", true,
				"settings", phparray.Of("allowed_html", "<p>"),
			),
		),
	)).Save(kernel.Ctx)
	assert.NoError(t, err)
}

// FilterSecurityKernelTest_testSkipSecurityFilters ports:
//
//	public function testSkipSecurityFilters(): void {
//	  $text = "Text with some disallowed tags: <script />, <p><object>unicorn</object></p>, <i><table></i>.";
//	  $expected = "Text with some disallowed tags: , <p>unicorn</p>, .";
//
//	  $this->assertSame(
//	    $expected,
//	    (string) $this->processText($text, 'kernel_filtered_html'),
//	    'Expected filter result.'
//	  );
//
//	  $this->assertSame(
//	    $expected,
//	    (string) $this->processText($text, 'kernel_filtered_html', filterTypesToSkip: [FilterInterface::TYPE_HTML_RESTRICTOR]),
//	    'Expected filter result, even when trying to skip security filters.'
//	  );
//	}
func FilterSecurityKernelTest_testSkipSecurityFilters(t *testing.T) {
	text := "Text with some disallowed tags: <script />, <p><object>unicorn</object></p>, <i><table></i>."
	expected := "Text with some disallowed tags: , <p>unicorn</p>, ."
	assert.Same(t, expected, processText(t, text, "kernel_filtered_html", "", nil), "Expected filter result.")
	assert.Same(t, expected, processText(t, text, "kernel_filtered_html", "", []int{filter.TypeHTMLRestrictor}), "Expected filter result, even when trying to skip security filters.")
}
