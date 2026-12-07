package form

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// SetDoValidateFormHook replaces the validator's doValidateForm(), as a PHPUnit partial mock
// (onlyMethods(['doValidateForm'])) does.
func SetDoValidateFormHook(v *FormValidator, fn func(ctx context.Context, elements *phparray.Array, state StateInterface, formID string) error) {
	v.doValidateFormHook = fn
}

// SetExecuteValidateHandlersHook replaces the validator's executeValidateHandlers(), as a
// PHPUnit partial mock (onlyMethods(['executeValidateHandlers'])) does.
func SetExecuteValidateHandlersHook(v *FormValidator, fn func(ctx context.Context, form *phparray.Array, state StateInterface) error) {
	v.executeValidateHandlersHook = fn
}
