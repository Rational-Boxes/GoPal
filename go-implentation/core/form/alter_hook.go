package form

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// AlterFunc is an sdk module's hook_form_alter(), hook_form_BASE_FORM_ID_alter() or
// hook_form_FORM_ID_alter() implementation.
type AlterFunc func(ctx context.Context, form *phparray.Array, state *State, formID string) error

// AlterHook is the sdk hook HOOK_alter for hook "form", "form_BASE_FORM_ID" or
// "form_FORM_ID" (Builder.FormAlter's hook names): AlterHook("form_system_cron_settings")
// is hook_form_system_cron_settings_alter().
func AlterHook(hook string) sdk.Hook[AlterFunc] { return sdk.DefineHook[AlterFunc](hook + "_alter") }
