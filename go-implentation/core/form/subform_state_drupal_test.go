// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/SubformStateTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// SubformStateTest_testGetValues ports:
//
//	#[DataProvider('providerGetValues')]
//	public function testGetValues(array $parents, $expected): void {
//	  $parent_form_state = new FormState();
//	  $parent_form_state->setValues(static::$formStateValues);
//
//	  $subform = NestedArray::getValue($this->parentForm, $parents);
//	  $subform_state = SubformState::createForSubform($subform, $this->parentForm, $parent_form_state);
//	  $subform_state_values = &$subform_state->getValues();
//	  $this->assertSame($expected, $subform_state_values);
//
//	  // Modify the retrieved values and confirm they are modified by reference in
//	  // the parent form state.
//	  $subform_state_values['fish'] = 'Jim';
//	  $this->assertSame($subform_state_values, $subform_state->getValues());
//	}
func SubformStateTest_testGetValues(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// SubformStateTest_testGetValuesBroken ports:
//
//	#[DataProvider('providerGetValuesBroken')]
//	public function testGetValuesBroken(array $parents, $expected): void {
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->testGetValues($parents, $expected);
//	}
func SubformStateTest_testGetValuesBroken(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// SubformStateTest_testGetValue ports:
//
//	#[DataProvider('providerTestGetValue')]
//	public function testGetValue($parents, $key, $expected, $default = NULL): void {
//	  $parent_form_state = new FormState();
//	  $parent_form_state->setValues(static::$formStateValues);
//
//	  $subform = NestedArray::getValue($this->parentForm, $parents);
//	  $subform_state = SubformState::createForSubform($subform, $this->parentForm, $parent_form_state);
//	  $subform_state_value = &$subform_state->getValue($key, $default);
//	  $this->assertSame($expected, $subform_state_value);
//
//	  // Modify the retrieved values and confirm they are modified by reference in
//	  // the parent form state.
//	  $subform_state_value = 'Jim';
//	  $this->assertSame($subform_state_value, $subform_state->getValue($key));
//	}
func SubformStateTest_testGetValue(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// SubformStateTest_testGetValueBroken ports:
//
//	#[DataProvider('providerTestGetValueBroken')]
//	public function testGetValueBroken(array $parents, $key, $expected, $default = NULL): void {
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->testGetValue($parents, $key, $expected, $default);
//	}
func SubformStateTest_testGetValueBroken(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// SubformStateTest_testSetValues ports:
//
//	#[DataProvider('providerTestSetValues')]
//	public function testSetValues($parents, $new_values, $expected): void {
//	  $parent_form_state = new FormState();
//	  $parent_form_state->setValues(static::$formStateValues);
//
//	  $subform = NestedArray::getValue($this->parentForm, $parents);
//	  $subform_state = SubformState::createForSubform($subform, $this->parentForm, $parent_form_state);
//	  $this->assertSame($subform_state, $subform_state->setValues($new_values));
//	  $this->assertSame($expected, $parent_form_state->getValues());
//	}
func SubformStateTest_testSetValues(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// SubformStateTest_testSetValuesBroken ports:
//
//	#[DataProvider('providerTestSetValuesBroken')]
//	public function testSetValuesBroken($parents, $new_values, $expected): void {
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->testSetValues($parents, $new_values, $expected);
//	}
func SubformStateTest_testSetValuesBroken(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// SubformStateTest_testGetCompleteFormStateWithParentCompleteForm ports:
//
//	public function testGetCompleteFormStateWithParentCompleteForm(): void {
//	  $parent_form_state = $this->prophesize(FormStateInterface::class);
//	  $subform_state = SubformState::createForSubform($this->parentForm['dog'], $this->parentForm, $parent_form_state->reveal());
//	  $this->assertSame($parent_form_state->reveal(), $subform_state->getCompleteFormState());
//	}
func SubformStateTest_testGetCompleteFormStateWithParentCompleteForm(t *testing.T) {
	testkit.TODO(t)
}

// SubformStateTest_testGetCompleteFormStateWithParentSubform ports:
//
//	public function testGetCompleteFormStateWithParentSubform(): void {
//	  $complete_form_state = $this->prophesize(FormStateInterface::class);
//	  $parent_form_state = $this->prophesize(SubformStateInterface::class);
//	  $parent_form_state->getCompleteFormState()
//	    ->willReturn($complete_form_state->reveal())
//	    ->shouldBeCalled();
//	  $subform_state = SubformState::createForSubform($this->parentForm['dog'], $this->parentForm, $parent_form_state->reveal());
//	  $this->assertSame($complete_form_state->reveal(), $subform_state->getCompleteFormState());
//	}
func SubformStateTest_testGetCompleteFormStateWithParentSubform(t *testing.T) {
	testkit.TODO(t)
}

// SubformStateTest_testSetLimitValidationErrors ports:
//
//	public function testSetLimitValidationErrors(): void {
//	  $parent_limit_validation_errors = ['dog', 'name'];
//	  $limit_validation_errors = ['name'];
//
//	  $parent_form_state = $this->prophesize(FormStateInterface::class);
//	  $parent_form_state->setLimitValidationErrors($parent_limit_validation_errors)
//	    ->shouldBeCalled();
//
//	  $subform_state = SubformState::createForSubform($this->parentForm['dog'], $this->parentForm, $parent_form_state->reveal());
//	  $this->assertSame($subform_state, $subform_state->setLimitValidationErrors($limit_validation_errors));
//	}
func SubformStateTest_testSetLimitValidationErrors(t *testing.T) {
	testkit.TODO(t)
}

// SubformStateTest_testGetLimitValidationErrors ports:
//
//	public function testGetLimitValidationErrors(): void {
//	  $parent_limit_validation_errors = ['dog', 'name'];
//	  $limit_validation_errors = ['name'];
//
//	  $parent_form_state = $this->prophesize(FormStateInterface::class);
//	  $parent_form_state->getLimitValidationErrors()
//	    ->willReturn($parent_limit_validation_errors)
//	    ->shouldBeCalled();
//
//	  $subform_state = SubformState::createForSubform($this->parentForm['dog'], $this->parentForm, $parent_form_state->reveal());
//	  $this->assertSame($limit_validation_errors, $subform_state->getLimitValidationErrors());
//	}
func SubformStateTest_testGetLimitValidationErrors(t *testing.T) {
	testkit.TODO(t)
}

// SubformStateTest_testSetErrorByName ports:
//
//	public function testSetErrorByName(): void {
//	  $parent_form_error_name = 'dog][name';
//	  $subform_error_name = 'name';
//	  // cSpell:disable-next-line
//	  $message = 'De kat krabt de krullen van de trap.';
//
//	  $parent_form_state = $this->prophesize(FormStateInterface::class);
//	  $parent_form_state->setErrorByName($parent_form_error_name, $message)
//	    ->shouldBeCalled();
//
//	  $subform_state = SubformState::createForSubform($this->parentForm['dog'], $this->parentForm, $parent_form_state->reveal());
//	  $this->assertSame($subform_state, $subform_state->setErrorByName($subform_error_name, $message));
//	}
func SubformStateTest_testSetErrorByName(t *testing.T) {
	testkit.TODO(t)
}

// SubformStateTest_testFormObject ports:
//
//	public function testFormObject(): void {
//	  $parent_form_state = $this->prophesize(FormStateInterface::class);
//	  $parent_form_object = $this->prophesize(FormInterface::class)->reveal();
//	  $parent_form_state->getFormObject()->willReturn($parent_form_object)->shouldBeCalledOnce();
//
//	  $subform_form_object = $this->prophesize(FormInterface::class)->reveal();
//	  $subform_state = SubformState::createForSubform($this->parentForm['dog'], $this->parentForm, $parent_form_state->reveal(), $subform_form_object);
//	  $this->assertSame($subform_form_object, $subform_state->getFormObject());
//	  $this->assertSame($parent_form_object, $subform_state->getCompleteFormState()->getFormObject());
//	}
func SubformStateTest_testFormObject(t *testing.T) {
	testkit.TODO(t)
}
