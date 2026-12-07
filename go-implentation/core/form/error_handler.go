package form

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
)

// FormErrorHandler is Drupal\Core\Form\FormErrorHandler: it shows a form's errors as
// messages and records them on the elements.
type FormErrorHandler struct {
	// Messenger is MessengerTrait::messenger(); nil shows no messages.
	Messenger Messenger
}

var _ ErrorHandler = (*FormErrorHandler)(nil)

// HandleFormErrors is handleFormErrors().
func (h *FormErrorHandler) HandleFormErrors(ctx context.Context, form *phparray.Array, state StateInterface) {
	// After validation check if there are errors.
	if state.Errors().Len() > 0 {
		// Display error messages for each element.
		h.displayErrorMessages(ctx, state)
		// Loop through and assign each element its errors.
		h.setElementErrorsFromFormState(form, state, form)
	}
}

// displayErrorMessages is displayErrorMessages().
func (h *FormErrorHandler) displayErrorMessages(ctx context.Context, state StateInterface) {
	if h.Messenger == nil {
		return
	}
	for _, e := range state.Errors().Values() {
		h.Messenger.AddMessage(ctx, e, "error")
	}
}

// setElementErrorsFromFormState is setElementErrorsFromFormState(): elements is the part of
// form being processed (the whole form at the start).
func (h *FormErrorHandler) setElementErrorsFromFormState(form *phparray.Array, state StateInterface, elements *phparray.Array) {
	// Recurse through all element children.
	children, _ := render.Children(elements, false)
	for _, key := range children {
		child, ok := elements.Value(key).(*phparray.Array)
		if !ok || child.Len() == 0 {
			continue
		}
		// Traverse up the form tree; the child holds the next elements to process.
		h.setElementErrorsFromFormState(form, state, child)

		childrenErrors := phparray.New()
		// Inherit all recorded "children errors" of the direct child.
		if ce, ok := child.Value("#children_errors").(*phparray.Array); ok && ce.Len() > 0 {
			childrenErrors = ce.Copy()
		}
		// Additionally store the errors of the direct child itself, keyed by its parents.
		if e := child.Value("#errors"); phparray.ToBool(e) {
			var parts []string
			for _, p := range keysOf(child.Value("#array_parents")) {
				parts = append(parts, phparray.ScalarString(p))
			}
			childrenErrors.Set(strings.Join(parts, "]["), e)
		}

		if existing, ok := elements.Value("#children_errors").(*phparray.Array); ok && existing.Len() > 0 {
			addDefaults(existing, childrenErrors)
		} else {
			elements.Set("#children_errors", childrenErrors)
		}

		// If this direct child belongs to a group populate the grouping element with the
		// children errors.
		if group := child.Value("#group"); phparray.ToBool(group) {
			parents := []any{}
			for _, p := range strings.Split(phparray.ScalarString(group), "][") {
				parents = append(parents, p)
			}
			groupValue, _ := utility.GetValue(form, parents)
			groupElement, ok := groupValue.(*phparray.Array)
			if !ok {
				groupElement = phparray.New()
			} else {
				groupElement = groupElement.Copy()
			}
			if ge, ok := groupElement.Get("#children_errors"); ok && ge != nil {
				merged := arrayOf(ge).Copy()
				addDefaults(merged, childrenErrors)
				groupElement.Set("#children_errors", merged)
			} else {
				groupElement.Set("#children_errors", childrenErrors.Copy())
			}
			setInPlace(form, parents, groupElement)
		}
	}
	// Store the errors for this element on the element directly.
	elements.Set("#errors", state.Error(elements))
}

// setInPlace is NestedArray::setValue($form, $parents, $value) for a form that other code
// holds pointers into: an existing array at parents is updated in place, so the pointers
// see the new value.
func setInPlace(form *phparray.Array, parents []any, value *phparray.Array) {
	if existing, ok := utility.GetValue(form, parents); ok {
		if a, ok := existing.(*phparray.Array); ok {
			replaceContents(a, value)
			return
		}
	}
	_ = utility.SetValue(form, parents, value, false)
}
