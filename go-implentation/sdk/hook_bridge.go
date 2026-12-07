package sdk

import (
	"context"
	"fmt"
	"sync"
)

// Typed hooks take the invoking context first (doc 03 §4): an implementation that saves
// or deletes entities joins the caller's transaction through it. Code that still invokes
// hooks by name with PHP-style arguments (a module handler's invokeAll(), invokeAllWith()
// and alter()) reaches typed implementations through the hook's bridge, which the hook's
// defining package declares next to it:
//
//	var HookFieldPurgeField = sdk.DefineHook[FieldPurgeFieldFunc]("field_purge_field")
//
//	func init() {
//		sdk.Bridge(HookFieldPurgeField, func(ctx context.Context, fn FieldPurgeFieldFunc, args []any) (any, error) {
//			return nil, fn(ctx, args[0].(field.FieldDefinitionInterface))
//		})
//	}
//
// A module handler then turns a registered implementation into an untyped listener bound to
// the context of the invocation in progress with Listener.

// HookCaller calls a typed implementation fn of a hook with the invocation's context and its
// untyped arguments.
type HookCaller func(ctx context.Context, fn any, args []any) (any, error)

var (
	bridgeMu sync.RWMutex
	bridges  = map[string]HookCaller{}
)

// Bridge declares how an untyped invocation of h, by name with PHP-style arguments, calls a
// typed implementation. Declaring a hook's bridge again replaces it.
func Bridge[F any](h Hook[F], call func(ctx context.Context, fn F, args []any) (any, error)) {
	bridgeMu.Lock()
	defer bridgeMu.Unlock()
	bridges[h.name] = func(ctx context.Context, fn any, args []any) (any, error) {
		f, ok := fn.(F)
		if !ok {
			return nil, fmt.Errorf("sdk: an implementation of hook %s has type %T", h.name, fn)
		}
		return call(ctx, f, args)
	}
}

// HasBridge reports whether hookName has a bridge.
func HasBridge(hookName string) bool {
	bridgeMu.RLock()
	defer bridgeMu.RUnlock()
	_, ok := bridges[hookName]
	return ok
}

// CallHook calls the typed implementation impl through its hook's bridge.
func CallHook(ctx context.Context, impl HookImplementation, args ...any) (any, error) {
	bridgeMu.RLock()
	call, ok := bridges[impl.Hook]
	bridgeMu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("sdk: hook %s has no bridge for untyped invocation", impl.Hook)
	}
	var out any
	err := func() (err error) {
		defer Recover(impl.Module, &err)
		out, err = call(ctx, impl.Fn, args)
		return err
	}()
	return out, err
}

// Listener is impl as an untyped hook listener (core/hook.Listener's signature) bound to the
// context of the invocation in progress.
func Listener(ctx context.Context, impl HookImplementation) func(args ...any) (any, error) {
	return func(args ...any) (any, error) { return CallHook(ctx, impl, args...) }
}

// NewHookImplementation is fn as the module's implementation of h, for a module handler
// that is not filled from a Registrar (kernel tests, the entity system's fixtures).
func NewHookImplementation[F any](module string, h Hook[F], fn F) HookImplementation {
	return HookImplementation{Hook: h.name, Module: module, Fn: fn}
}
