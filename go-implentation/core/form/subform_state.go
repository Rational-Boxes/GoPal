package form

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// SubformState is Drupal\Core\Form\SubformState: the form state of a subform (a part of a
// form built by other code, such as a plugin's configuration form), whose values are those
// of the subform's element in the parent form state.
//
// PHP throws from getValues() (and so from the FormStateValuesTrait methods and the limit
// validation errors methods) when the subform does not fit the parent form. Those methods
// cannot return an error in StateInterface: the error is kept, and Err returns the first.
type SubformState struct {
	FormStateDecoratorBase

	parentForm        *phparray.Array
	subform           *phparray.Array
	subformFormObject Form
	err               error
}

// CreateForSubform is SubformState::createForSubform(). subformFormObject may be nil.
func CreateForSubform(subform, parentForm *phparray.Array, parentFormState StateInterface, subformFormObject Form) *SubformState {
	s := &SubformState{parentForm: parentForm, subform: subform, subformFormObject: subformFormObject}
	s.InitFormStateDecorator(parentFormState, s)
	return s
}

// Err is the first exception a method threw (see SubformState), or nil.
func (s *SubformState) Err() error { return s.err }

func (s *SubformState) fail(err error) {
	if s.err == nil {
		s.err = err
	}
}

// parents is the protected getParents(): the subform's property (#parents or
// #array_parents) relative to the parent form's.
func (s *SubformState) parents(property string) ([]any, error) {
	for _, form := range []*phparray.Array{s.subform, s.parentForm} {
		if _, ok := form.Value(property).(*phparray.Array); !ok {
			return nil, newException(ErrRuntime, "The subform and parent form must contain the %s property, which must be an array. Try calling this method from a #process callback instead.", property)
		}
	}
	relative := s.subform.Value(property).(*phparray.Array).Values()
	// Remove all of the subform's parents that are also the parent form's parents, so we
	// are left with the parents relative to the parent form.
	for _, parentFormParent := range s.parentForm.Value(property).(*phparray.Array).Values() {
		// The parent form's parents are the subform's parents as well. If we find no match,
		// the given subform is not contained by the given parent form.
		if len(relative) == 0 || !phparray.Identical(parentFormParent, relative[0]) {
			return nil, newException(ErrUnexpectedValue, "The subform is not contained by the given parent form.")
		}
		relative = relative[1:]
	}
	return relative, nil
}

// values is &getValues(), with its exception.
func (s *SubformState) values() (*phparray.Array, error) {
	parents, err := s.parents("#parents")
	if err != nil {
		return nil, err
	}
	v, exists := getValue(s.FormStateDecoratorBase.Values(), parents)
	if !exists {
		// PHP returns a reference to a new empty array, not one in the parent's values.
		return phparray.New(), nil
	}
	a, ok := v.(*phparray.Array)
	if !ok {
		return nil, newException(ErrUnexpectedValue, "The form state values do not belong to the subform.")
	}
	return a, nil
}

// Values is &getValues(): the subform's values in the parent form state. On an exception
// (see Err) it is a new empty array.
func (s *SubformState) Values() *phparray.Array {
	v, err := s.values()
	if err != nil {
		s.fail(err)
		return phparray.New()
	}
	return v
}

// AssignValues assigns to the subform's values in the parent form state (ValuesHost), as
// setValues() does through the reference getValues() returns.
func (s *SubformState) AssignValues(values *phparray.Array) {
	parents, err := s.parents("#parents")
	if err == nil {
		_, err = s.values()
	}
	if err != nil {
		s.fail(err)
		return
	}
	parentValues := s.FormStateDecoratorBase.Values()
	if len(parents) == 0 {
		s.FormStateDecoratorBase.SetValues(values)
		return
	}
	if !utility.KeyExists(parentValues, parents) {
		// The reference was to a new array: the assignment does not reach the parent.
		return
	}
	_ = utility.SetValue(parentValues, parents, values, true)
}

func (s *SubformState) valuesTrait() FormStateValuesTrait { return NewFormStateValuesTrait(s) }

// Value is &getValue() (FormStateValuesTrait).
func (s *SubformState) Value(key, def any) any { return s.valuesTrait().Value(key, def) }

// SetValues is setValues() (FormStateValuesTrait).
func (s *SubformState) SetValues(values *phparray.Array) StateInterface {
	s.valuesTrait().SetValues(values)
	return s
}

// SetValue is setValue() (FormStateValuesTrait).
func (s *SubformState) SetValue(key, value any) StateInterface {
	s.valuesTrait().SetValue(key, value)
	return s
}

// UnsetValue is unsetValue() (FormStateValuesTrait).
func (s *SubformState) UnsetValue(key any) StateInterface {
	s.valuesTrait().UnsetValue(key)
	return s
}

// HasValue is hasValue() (FormStateValuesTrait).
func (s *SubformState) HasValue(key any) bool { return s.valuesTrait().HasValue(key) }

// IsValueEmpty is isValueEmpty() (FormStateValuesTrait).
func (s *SubformState) IsValueEmpty(key any) bool { return s.valuesTrait().IsValueEmpty(key) }

// SetValueForElement is setValueForElement() (FormStateValuesTrait).
func (s *SubformState) SetValueForElement(element *phparray.Array, value any) StateInterface {
	return s.SetValue(element.Value("#parents"), value)
}

// CompleteFormState is getCompleteFormState(): the form state of the complete form.
func (s *SubformState) CompleteFormState() StateInterface {
	if sub, ok := s.decoratedFormState.(SubformStateInterface); ok {
		return sub.CompleteFormState()
	}
	return s.decoratedFormState
}

// SetLimitValidationErrors is setLimitValidationErrors(): the sections are relative to the
// subform.
func (s *SubformState) SetLimitValidationErrors(limitValidationErrors *phparray.Array) StateInterface {
	if limitValidationErrors != nil {
		parents, err := s.parents("#parents")
		if err != nil {
			s.fail(err)
			return s
		}
		merged := phparray.List(parents...)
		for _, v := range limitValidationErrors.All() {
			merged.Append(v)
		}
		limitValidationErrors = merged
	}
	s.FormStateDecoratorBase.SetLimitValidationErrors(limitValidationErrors)
	return s
}

// LimitValidationErrors is getLimitValidationErrors(): relative to the subform.
func (s *SubformState) LimitValidationErrors() *phparray.Array {
	limit := s.FormStateDecoratorBase.LimitValidationErrors()
	if limit == nil {
		return nil
	}
	parents, err := s.parents("#parents")
	if err != nil {
		s.fail(err)
		return nil
	}
	// array_slice() renumbers the integer keys.
	out := phparray.New()
	i := 0
	for k, v := range limit.All() {
		if i >= len(parents) {
			if _, isInt := k.(int64); isInt {
				out.Append(v)
			} else {
				out.Set(k, v)
			}
		}
		i++
	}
	return out
}

// SetErrorByName is setErrorByName(): name is relative to the subform.
func (s *SubformState) SetErrorByName(name string, message any) (StateInterface, error) {
	var parents []string
	for _, p := range keysOf(s.subform.Value("#array_parents")) {
		parents = append(parents, phparray.ScalarString(p))
	}
	parents = append(parents, name)
	if _, err := s.FormStateDecoratorBase.SetErrorByName(strings.Join(parents, "]["), message); err != nil {
		return nil, err
	}
	return s, nil
}

// FormObject is getFormObject(): the subform's form object if it has one, else the parent
// form state's.
func (s *SubformState) FormObject() Form {
	if s.subformFormObject != nil {
		return s.subformFormObject
	}
	return s.FormStateDecoratorBase.FormObject()
}
