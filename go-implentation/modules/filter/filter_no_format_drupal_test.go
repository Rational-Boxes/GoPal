// Ported from Drupal 11.4.14 core/modules/filter/tests/src/Kernel/FilterNoFormatTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package filter_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FilterNoFormatTest_testProcessedTextNoFormat ports:
//
//	public function testProcessedTextNoFormat(): void {
//	  $this->installConfig(['filter']);
//
//	  // Create some text. Include some HTML and line breaks, so we get a good
//	  // test of the filtering that is applied to it.
//	  $text = "<strong>" . $this->randomMachineName(32) . "</strong>\n\n<div>" . $this->randomMachineName(32) . "</div>";
//
//	  // Make sure that when this text is processed with no text format, it is
//	  // filtered as though it is in the fallback format.
//	  $this->assertEquals($this->processText($text), $this->processText($text, \Drupal::service(FilterFormatRepositoryInterface::class)->getFallbackFormatId()));
//	}
func FilterNoFormatTest_testProcessedTextNoFormat(t *testing.T) {
	kernel.InstallConfig("filter")
	// Create some text. Include some HTML and line breaks, so we get a good test of the
	// filtering that is applied to it.
	text := "<strong>" + testkit.RandomMachineName(t, 32) + "</strong>\n\n<div>" + testkit.RandomMachineName(t, 32) + "</div>"
	// Make sure that when this text is processed with no text format, it is filtered as
	// though it is in the fallback format.
	fallback, err := kernel.FormatRepository.FallbackFormatID(kernel.Ctx)
	assert.NoError(t, err)
	assert.Equal(t, processText(t, text, nil, "", nil), processText(t, text, fallback, "", nil))
}
