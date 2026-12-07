// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Field/UriItemTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package field_test

import (
	"testing"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field/fieldtype"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UriItemTest_testGenerateSampleValue ports:
//
//	#[DataProvider('providerMaxLength')]
//	public function testGenerateSampleValue(int $max_length): void {
//	  $definition = $this->prophesize(FieldDefinitionInterface::class);
//	  $definition->getSetting('max_length')->willReturn($max_length);
//
//	  for ($i = 0; $i < 1000; $i++) {
//	    $sample_value = UriItem::generateSampleValue($definition->reveal());
//	    $this->assertLessThanOrEqual($max_length, mb_strlen($sample_value['value']));
//	    $this->assertStringNotContainsString(' ', $sample_value['value']);
//	  }
//	}
func UriItemTest_testGenerateSampleValue(t *testing.T, a testkit.Args) {
	maxLength := a.Int(0)
	definition := &sampleFieldDefinition{settings: map[string]any{"max_length": maxLength}}
	for i := 0; i < 1000; i++ {
		sample, err := fieldtype.URIItemGenerateSampleValue(definition)
		if !assert.NoError(t, err) {
			return
		}
		value := phparray.ScalarString(sample.Value("value"))
		if !assert.True(t, int64(utf8.RuneCountInString(value)) <= maxLength, value) {
			return
		}
		if !assert.NotContains(t, " ", value) {
			return
		}
	}
}
