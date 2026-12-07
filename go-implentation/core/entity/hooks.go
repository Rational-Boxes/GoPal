package entity

import (
	"context"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Typed, context-aware forms of the entity hooks (doc 03 §4). The entity system still
// invokes them by name through its module handler (InvokeAll, InvokeAllWith, Alter); their
// sdk bridges let a module handler call implementations registered with sdk.Implement with
// the context of the invocation, so an implementation that saves or deletes entities joins
// the caller's transaction.

// EntityFieldStorageInfoFunc is hook_entity_field_storage_info(): field name => field
// storage definition.
type EntityFieldStorageInfoFunc func(ctx context.Context, et EntityTypeInterface) (*phparray.Array, error)

// EntityBundleFieldInfoFunc is hook_entity_bundle_field_info(): field name => field
// definition of the bundle.
type EntityBundleFieldInfoFunc func(ctx context.Context, et EntityTypeInterface, bundle string, baseFieldDefinitions *phparray.Array) (*phparray.Array, error)

// EntityBundleFunc is hook_entity_bundle_create() and hook_entity_bundle_delete().
type EntityBundleFunc func(ctx context.Context, entityTypeID, bundle string) error

// EntityFunc is a hook on one entity: hook_entity_create(), hook_entity_presave(),
// hook_entity_insert(), hook_entity_update(), hook_entity_predelete(),
// hook_entity_delete() and their hook_ENTITY_TYPE_* forms.
type EntityFunc func(ctx context.Context, e EntityInterface) error

var (
	// HookEntityFieldStorageInfo is hook_entity_field_storage_info().
	HookEntityFieldStorageInfo = sdk.DefineHook[EntityFieldStorageInfoFunc]("entity_field_storage_info")
	// HookEntityBundleFieldInfo is hook_entity_bundle_field_info().
	HookEntityBundleFieldInfo = sdk.DefineHook[EntityBundleFieldInfoFunc]("entity_bundle_field_info")
	// HookEntityBundleCreate is hook_entity_bundle_create().
	HookEntityBundleCreate = sdk.DefineHook[EntityBundleFunc]("entity_bundle_create")
	// HookEntityBundleDelete is hook_entity_bundle_delete().
	HookEntityBundleDelete = sdk.DefineHook[EntityBundleFunc]("entity_bundle_delete")
)

func arrayResult(a *phparray.Array, err error) (any, error) {
	if err != nil || a == nil {
		return nil, err
	}
	return a, nil
}

func init() {
	sdk.Bridge(HookEntityFieldStorageInfo, func(ctx context.Context, fn EntityFieldStorageInfoFunc, args []any) (any, error) {
		et, _ := args[0].(EntityTypeInterface)
		return arrayResult(fn(ctx, et))
	})
	sdk.Bridge(HookEntityBundleFieldInfo, func(ctx context.Context, fn EntityBundleFieldInfoFunc, args []any) (any, error) {
		et, _ := args[0].(EntityTypeInterface)
		bundle, _ := args[1].(string)
		base, _ := args[2].(*phparray.Array)
		return arrayResult(fn(ctx, et, bundle, base))
	})
	bundle := func(ctx context.Context, fn EntityBundleFunc, args []any) (any, error) {
		typeID, _ := args[0].(string)
		b, _ := args[1].(string)
		return nil, fn(ctx, typeID, b)
	}
	sdk.Bridge(HookEntityBundleCreate, bundle)
	sdk.Bridge(HookEntityBundleDelete, bundle)
}

var (
	entityHooksMu sync.Mutex
	entityHooks   = map[string]sdk.Hook[EntityFunc]{}
)

// EntityHook is the typed form of a hook on one entity: "entity_insert",
// "field_storage_config_create" (hook_ENTITY_TYPE_create()) …. The hook and its bridge are
// declared on first use.
func EntityHook(name string) sdk.Hook[EntityFunc] {
	entityHooksMu.Lock()
	defer entityHooksMu.Unlock()
	if h, ok := entityHooks[name]; ok {
		return h
	}
	h := sdk.DefineHook[EntityFunc](name)
	sdk.Bridge(h, func(ctx context.Context, fn EntityFunc, args []any) (any, error) {
		e, _ := args[0].(EntityInterface)
		return nil, fn(ctx, e)
	})
	entityHooks[name] = h
	return h
}
