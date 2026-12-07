// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/SubformStateTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// subformStateTestFormStateValues is the form state's values test fixture
// (static::$formStateValues), a new copy each time as PHP copies arrays.
func subformStateTestFormStateValues() *phparray.Array {
	return phparray.Of(
		"foo", "bar",
		"dog", phparray.Of(
			"breed", "Pit bull",
			"name", "Dodger",
		),
	)
}

// subformStateTestParentForm is the parent form ($this->parentForm).
func subformStateTestParentForm() *phparray.Array {
	return phparray.Of(
		"#parents", phparray.List(),
		"foo", phparray.Of(
			"#parents", phparray.List("foo"),
			"#array_parents", phparray.List("foo"),
		),
		"dog", phparray.Of(
			"#parents", phparray.List("dog"),
			"#array_parents", phparray.List("dog"),
			"breed", phparray.Of(
				"#parents", phparray.List("dog", "breed"),
				"#array_parents", phparray.List("dog", "breed"),
			),
			"name", phparray.Of(
				"#parents", phparray.List("dog", "name"),
				"#array_parents", phparray.List("dog", "name"),
			),
		),
	)
}

// subformStateTestValue resolves the provider values PHP evaluates at run time
// (static::$formStateValues['dog']).
func subformStateTestValue(t *testing.T, v any) any {
	t.Helper()
	if p, ok := v.(testkit.PHP); ok {
		switch p.Source {
		case "static::$formStateValues['dog']":
			return subformStateTestFormStateValues().Value("dog")
		case "static::$formStateValues['foo']":
			return subformStateTestFormStateValues().Value("foo")
		}
		t.Fatalf("unsupported PHP expression %q", p.Source)
	}
	if m, ok := v.(testkit.Map); ok {
		a := phparray.New()
		for _, p := range m {
			a.Set(p.Key, subformStateTestValue(t, p.Value))
		}
		return a
	}
	return testkit.Array(v)
}

// subformStateTestSubform is NestedArray::getValue($this->parentForm, $parents).
func subformStateTestSubform(parentForm *phparray.Array, parents any) *phparray.Array {
	v, _ := utility.GetValue(parentForm, testkit.ToArray(parents).Values())
	a, _ := v.(*phparray.Array)
	return a
}

// fakeSubformState is $this->prophesize(SubformStateInterface::class).
type fakeSubformState struct {
	*fakeFormState
}

func (f fakeSubformState) CompleteFormState() form.StateInterface {
	r, _ := f.record("CompleteFormState").(form.StateInterface)
	return r
}

// subformTestForm is $this->prophesize(FormInterface::class)->reveal().
type subformTestForm struct{ id string }

func (f *subformTestForm) FormID() string { return f.id }

func (f *subformTestForm) BuildForm(ctx context.Context, form *phparray.Array, state *form.State) (*phparray.Array, error) {
	return form, nil
}

func (f *subformTestForm) ValidateForm(ctx context.Context, form *phparray.Array, state *form.State) error {
	return nil
}

func (f *subformTestForm) SubmitForm(ctx context.Context, form *phparray.Array, state *form.State) error {
	return nil
}

// adapt: PHP throws from SubformState::getValues(); Go keeps the error in Err(), and the
// helpers return it where PHP would throw, so the Broken tests can expect it.

// subformStateTestGetValues is testGetValues().
func subformStateTestGetValues(t *testing.T, a testkit.Args) error {
	parentFormState := form.NewState()
	parentFormState.SetValues(subformStateTestFormStateValues())

	parentForm := subformStateTestParentForm()
	subform := subformStateTestSubform(parentForm, a.Get(0, nil))
	subformState := form.CreateForSubform(subform, parentForm, parentFormState, nil)
	subformStateValues := subformState.Values()
	if err := subformState.Err(); err != nil {
		return err
	}
	assert.Same(t, subformStateTestValue(t, a.Get(1, nil)), subformStateValues)

	// Modify the retrieved values and confirm they are modified by reference in the parent
	// form state.
	subformStateValues.Set("fish", "Jim")
	assert.Same(t, subformStateValues, subformState.Values())
	return nil
}

// subformStateTestGetValue is testGetValue().
func subformStateTestGetValue(t *testing.T, a testkit.Args) error {
	parentFormState := form.NewState()
	parentFormState.SetValues(subformStateTestFormStateValues())

	parentForm := subformStateTestParentForm()
	subform := subformStateTestSubform(parentForm, a.Get(0, nil))
	subformState := form.CreateForSubform(subform, parentForm, parentFormState, nil)
	key := testkit.Array(a.Get(1, nil))
	subformStateValue := subformState.Value(key, a.Get(3, nil))
	if err := subformState.Err(); err != nil {
		return err
	}
	assert.Same(t, a.Get(2, nil), subformStateValue)

	// Modify the retrieved values and confirm they are modified by reference in the parent
	// form state.
	// adapt: Go returns scalars by value; assigning through the reference is setValue().
	subformState.SetValue(key, "Jim")
	assert.Same(t, "Jim", subformState.Value(key, nil))
	return nil
}

// subformStateTestSetValues is testSetValues().
func subformStateTestSetValues(t *testing.T, a testkit.Args) error {
	parentFormState := form.NewState()
	parentFormState.SetValues(subformStateTestFormStateValues())

	parentForm := subformStateTestParentForm()
	subform := subformStateTestSubform(parentForm, a.Get(0, nil))
	subformState := form.CreateForSubform(subform, parentForm, parentFormState, nil)
	got := subformState.SetValues(testkit.ToArray(a.Get(1, nil)))
	if err := subformState.Err(); err != nil {
		return err
	}
	assertSameObject(t, subformState, got)
	assert.Same(t, subformStateTestValue(t, a.Get(2, nil)), parentFormState.Values())
	return nil
}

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
	assert.NoError(t, subformStateTestGetValues(t, a))
}

// SubformStateTest_testGetValuesBroken ports:
//
//	#[DataProvider('providerGetValuesBroken')]
//	public function testGetValuesBroken(array $parents, $expected): void {
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->testGetValues($parents, $expected);
//	}
func SubformStateTest_testGetValuesBroken(t *testing.T, a testkit.Args) {
	err := subformStateTestGetValues(t, a)
	assert.ErrorIs(t, err, form.ErrUnexpectedValue)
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
	assert.NoError(t, subformStateTestGetValue(t, a))
}

// SubformStateTest_testGetValueBroken ports:
//
//	#[DataProvider('providerTestGetValueBroken')]
//	public function testGetValueBroken(array $parents, $key, $expected, $default = NULL): void {
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->testGetValue($parents, $key, $expected, $default);
//	}
func SubformStateTest_testGetValueBroken(t *testing.T, a testkit.Args) {
	err := subformStateTestGetValue(t, a)
	assert.ErrorIs(t, err, form.ErrUnexpectedValue)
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
	assert.NoError(t, subformStateTestSetValues(t, a))
}

// SubformStateTest_testSetValuesBroken ports:
//
//	#[DataProvider('providerTestSetValuesBroken')]
//	public function testSetValuesBroken($parents, $new_values, $expected): void {
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->testSetValues($parents, $new_values, $expected);
//	}
func SubformStateTest_testSetValuesBroken(t *testing.T, a testkit.Args) {
	err := subformStateTestSetValues(t, a)
	assert.ErrorIs(t, err, form.ErrUnexpectedValue)
}

// SubformStateTest_testGetCompleteFormStateWithParentCompleteForm ports:
//
//	public function testGetCompleteFormStateWithParentCompleteForm(): void {
//	  $parent_form_state = $this->prophesize(FormStateInterface::class);
//	  $subform_state = SubformState::createForSubform($this->parentForm['dog'], $this->parentForm, $parent_form_state->reveal());
//	  $this->assertSame($parent_form_state->reveal(), $subform_state->getCompleteFormState());
//	}
func SubformStateTest_testGetCompleteFormStateWithParentCompleteForm(t *testing.T) {
	parentForm := subformStateTestParentForm()
	parentFormState := newFakeFormState()
	subformState := form.CreateForSubform(parentForm.Value("dog").(*phparray.Array), parentForm, parentFormState, nil)
	assertSameObject(t, parentFormState, subformState.CompleteFormState())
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
	parentForm := subformStateTestParentForm()
	completeFormState := newFakeFormState()
	parentFormState := fakeSubformState{newFakeFormState()}
	parentFormState.willReturn("CompleteFormState", completeFormState)
	parentFormState.shouldBeCalled(t, "CompleteFormState")
	subformState := form.CreateForSubform(parentForm.Value("dog").(*phparray.Array), parentForm, parentFormState, nil)
	assertSameObject(t, completeFormState, subformState.CompleteFormState())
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
	parentLimitValidationErrors := phparray.List("dog", "name")
	limitValidationErrors := phparray.List("name")

	parentForm := subformStateTestParentForm()
	parentFormState := newFakeFormState()
	parentFormState.shouldBeCalled(t, "SetLimitValidationErrors", parentLimitValidationErrors)

	subformState := form.CreateForSubform(parentForm.Value("dog").(*phparray.Array), parentForm, parentFormState, nil)
	assertSameObject(t, subformState, subformState.SetLimitValidationErrors(limitValidationErrors))
	assert.NoError(t, subformState.Err())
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
	parentLimitValidationErrors := phparray.List("dog", "name")
	limitValidationErrors := phparray.List("name")

	parentForm := subformStateTestParentForm()
	parentFormState := newFakeFormState()
	parentFormState.willReturn("LimitValidationErrors", parentLimitValidationErrors)
	parentFormState.shouldBeCalled(t, "LimitValidationErrors")

	subformState := form.CreateForSubform(parentForm.Value("dog").(*phparray.Array), parentForm, parentFormState, nil)
	assert.Same(t, limitValidationErrors, subformState.LimitValidationErrors())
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
	parentFormErrorName := "dog][name"
	subformErrorName := "name"
	// cSpell:disable-next-line
	message := "De kat krabt de krullen van de trap."

	parentForm := subformStateTestParentForm()
	parentFormState := newFakeFormState()
	parentFormState.shouldBeCalled(t, "SetErrorByName", parentFormErrorName, message)

	subformState := form.CreateForSubform(parentForm.Value("dog").(*phparray.Array), parentForm, parentFormState, nil)
	got, err := subformState.SetErrorByName(subformErrorName, message)
	assert.NoError(t, err)
	assertSameObject(t, subformState, got)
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
	parentForm := subformStateTestParentForm()
	parentFormState := newFakeFormState()
	parentFormObject := &subformTestForm{id: "parent"}
	parentFormState.willReturn("FormObject", parentFormObject)
	parentFormState.expectsOnce(t, "FormObject")

	subformFormObject := &subformTestForm{id: "subform"}
	subformState := form.CreateForSubform(parentForm.Value("dog").(*phparray.Array), parentForm, parentFormState, subformFormObject)
	assertSameObject(t, subformFormObject, subformState.FormObject())
	assertSameObject(t, parentFormObject, subformState.CompleteFormState().FormObject())
}
