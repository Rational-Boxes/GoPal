// Ported from Drupal 11.4.14 core/modules/user/tests/src/Unit/UserNameItemTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package user_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UserNameItemTest_testGenerateSampleValue ports:
//
//	#[DataProvider('providerMaxLength')]
//	public function testGenerateSampleValue(int $max_length): void {
//	  $definition = $this->prophesize(FieldDefinitionInterface::class);
//	  $definition->getSetting('max_length')->willReturn($max_length);
//
//	  for ($i = 0; $i < 1000; $i++) {
//	    $sample_value = UserNameItem::generateSampleValue($definition->reveal());
//	    $this->assertLessThanOrEqual($max_length, mb_strlen($sample_value['value']));
//	    $this->assertEquals(trim($sample_value['value'], ' '), $sample_value['value']);
//	  }
//	}
func UserNameItemTest_testGenerateSampleValue(t *testing.T, a testkit.Args) {
	maxLength := a[0].(int64)
	definition := maxLengthDefinition{max: maxLength}
	generate := field.LookupClass(user.ClassUserNameItem).GenerateSampleValue
	for range 1000 {
		sample, err := generate(definition)
		assert.NoError(t, err)
		value := phparray.ScalarString(sample.Value("value"))
		assert.True(t, int64(utf8.RuneCountInString(value)) <= maxLength, value)
		assert.Equal(t, strings.Trim(value, " "), value)
	}
}

// maxLengthDefinition is the prophesized FieldDefinitionInterface: getSetting('max_length').
type maxLengthDefinition struct {
	field.FieldDefinitionInterface
	max int64
}

func (d maxLengthDefinition) Setting(name string) any {
	if name == "max_length" {
		return d.max
	}
	return nil
}
