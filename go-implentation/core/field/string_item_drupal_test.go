// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Field/StringItemTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package field_test

import (
	"testing"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field/fieldtype"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// StringItemTest_testGenerateSampleValue ports:
//
//	#[DataProvider('providerMaxLength')]
//	public function testGenerateSampleValue(int $max_length): void {
//	  foreach ([TRUE, FALSE] as $unique) {
//	    $definition = $this->prophesize(FieldDefinitionInterface::class);
//	    $constraints = $unique ? [$this->prophesize(UniqueFieldConstraint::class)] : [];
//	    $definition->getConstraint('UniqueField')->willReturn($constraints);
//	    $definition->getSetting('max_length')->willReturn($max_length);
//	    for ($i = 0; $i < 1000; $i++) {
//	      $sample_value = StringItem::generateSampleValue($definition->reveal());
//	      // When the field value needs to be unique, the generated sample value
//	      // should match the maximum length to ensure sufficient entropy.
//	      if ($unique) {
//	        $this->assertEquals($max_length, mb_strlen($sample_value['value']));
//	      }
//	      else {
//	        $this->assertLessThanOrEqual($max_length, mb_strlen($sample_value['value']));
//	      }
//	    }
//	  }
//	}
func StringItemTest_testGenerateSampleValue(t *testing.T, a testkit.Args) {
	maxLength := a.Int(0)
	for _, unique := range []bool{true, false} {
		// adapt: the prophesized UniqueFieldConstraint is any value in the array.
		constraints := phparray.New()
		if unique {
			constraints.Append("UniqueFieldConstraint")
		}
		definition := &sampleFieldDefinition{constraints: map[string]any{"UniqueField": constraints}, settings: map[string]any{"max_length": maxLength}}
		for i := 0; i < 1000; i++ {
			sample, err := fieldtype.StringItemGenerateSampleValue(definition)
			if !assert.NoError(t, err) {
				return
			}
			length := int64(utf8.RuneCountInString(phparray.ScalarString(sample.Value("value"))))
			// When the field value needs to be unique, the generated sample value should
			// match the maximum length to ensure sufficient entropy.
			if unique {
				if !assert.Equal(t, maxLength, length) {
					return
				}
			} else if !assert.True(t, length <= maxLength, "length ", length, " <= ", maxLength) {
				return
			}
		}
	}
}

// sampleFieldDefinition is the prophesized FieldDefinitionInterface of the sample value
// tests: getConstraint() and getSetting() return the given values.
type sampleFieldDefinition struct {
	field.FieldDefinitionInterface
	constraints map[string]any
	settings    map[string]any
}

func (d *sampleFieldDefinition) Constraint(name string) any { return d.constraints[name] }
func (d *sampleFieldDefinition) Setting(name string) any    { return d.settings[name] }
