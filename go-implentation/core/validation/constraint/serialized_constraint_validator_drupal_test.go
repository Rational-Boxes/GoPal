// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Validation/Plugin/Validation/Constraint/SerializedConstraintValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package constraint_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation/constraint"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// SerializedConstraintValidatorTest_testValidate ports:
//
//	#[DataProvider('provideTestValidate')]
//	public function testValidate($value, bool $valid): void {
//	  $typed_data = new StringData(DataDefinition::create('string'));
//	  $context = $this->createMock(ExecutionContextInterface::class);
//	  $context->expects($this->any())
//	    ->method('getObject')
//	    ->willReturn($typed_data);
//
//	  if ($valid) {
//	    $context->expects($this->never())
//	      ->method('addViolation');
//	  }
//	  else {
//	    $context->expects($this->once())
//	      ->method('addViolation');
//	  }
//
//	  $constraint = new SerializedConstraint();
//
//	  $validate = new SerializedConstraintValidator();
//	  $validate->initialize($context);
//	  $validate->validate($value, $constraint);
//	}
func SerializedConstraintValidatorTest_testValidate(t *testing.T, a testkit.Args) {
	value := serializedValue(t, a[0])
	valid := a[1].(bool)

	typedData := typeddata.NewStringData(typeddata.Create("string"), nil, nil)
	context := &cvContext{object: typedData}

	c, err := validation.NewConstraint(constraint.ClassSerializedConstraint)
	assert.NoError(t, err)

	validate := &constraint.SerializedConstraintValidator{}
	validate.Initialize(context)
	assert.NoError(t, validate.Validate(value, c))

	if valid {
		// ->expects($this->never())->method('addViolation')
		assert.Equal(t, 0, context.violations)
	} else {
		// ->expects($this->once())->method('addViolation')
		assert.Equal(t, 1, context.violations)
	}
}

// serializedValues are the provider's serialize() calls, as PHP evaluates them.
var serializedValues = map[string]string{
	"serialize('')":      `s:0:"";`,
	"serialize('0')":     `s:1:"0";`,
	"serialize('false')": `s:5:"false";`,
	"serialize(0)":       `i:0;`,
	"serialize(1)":       `i:1;`,
	"serialize(TRUE)":    `b:1;`,
	"serialize(FALSE)":   `b:0;`,
}

func serializedValue(t *testing.T, v any) any {
	switch x := v.(type) {
	case testkit.PHP:
		s, ok := serializedValues[x.Source]
		if !ok {
			t.Fatalf("untranslated provider value %s", x.Source)
		}
		return s
	case testkit.New:
		// new \stdClass()
		return &struct{}{}
	}
	return v
}
