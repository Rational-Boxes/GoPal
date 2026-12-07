// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Validation/Plugin/Validation/Constraint/PrimitiveTypeConstraintValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package constraint_test

import (
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation/constraint"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PrimitiveTypeConstraintValidatorTest_testValidate ports:
//
//	#[DataProvider('provideTestValidate')]
//	public function testValidate(PrimitiveInterface $typed_data, string|TranslatableMarkup|int|float|array|null $value, bool $valid): void {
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
//	  $constraint = new PrimitiveTypeConstraint();
//
//	  $validate = new PrimitiveTypeConstraintValidator();
//	  $validate->initialize($context);
//	  $validate->validate($value, $constraint);
//	}
func PrimitiveTypeConstraintValidatorTest_testValidate(t *testing.T, a testkit.Args) {
	typedData := ptTypedData(t, a[0].(testkit.New))
	value := ptValue(a[1])
	valid := a[2].(bool)

	context := &cvContext{object: typedData}

	c, err := validation.NewConstraint(constraint.ClassPrimitiveTypeConstraint)
	assert.NoError(t, err)

	validate := &constraint.PrimitiveTypeConstraintValidator{}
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

// ptTypedData is `new $class(DataDefinition::create($type))` for the provider's data.
func ptTypedData(t *testing.T, n testkit.New) typeddata.TypedDataInterface {
	src := n.Args[0].(testkit.PHP).Source
	dataType := strings.TrimSuffix(strings.TrimPrefix(src, "DataDefinition::create('"), "')")
	definition := typeddata.Create(dataType)
	class := typeddata.LookupClass(n.Class)
	if class == nil || class.CreateInstance == nil {
		t.Fatalf("class %s is not registered", n.Class)
	}
	data, err := class.CreateInstance(definition, nil, nil)
	assert.NoError(t, err)
	return data
}

// ptValue turns the provider's value into a Go value.
func ptValue(v any) any {
	switch x := v.(type) {
	case testkit.New:
		// new TranslatableMarkup('test')
		return stringtranslation.NewTranslatableMarkup(x.Args[0].(string), nil, nil, nil)
	case testkit.List:
		return phparray.New()
	}
	return v
}
