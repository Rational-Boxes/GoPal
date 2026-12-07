package entity

import (
	"context"
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/hook"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// AccessChecker holds EntityAccessControlHandler's protected methods a subclass may
// override (checkAccess(), checkCreateAccess(), buildCreateAccessCid(),
// checkFieldAccess()). A Go subclass embeds *EntityAccessControlHandler, defines the methods
// it overrides and calls SetThis with itself so that access() and createAccess() dispatch to
// them, as $this-> does in PHP.
type AccessChecker interface {
	CheckAccess(ctx context.Context, e EntityInterface, operation string, account sdk.Account) (access.Result, error)
	CheckCreateAccess(ctx context.Context, account sdk.Account, context *phparray.Array, bundle string) (access.Result, error)
	// BuildCreateAccessCid is buildCreateAccessCid(): ok false is NULL (uncacheable).
	BuildCreateAccessCid(context *phparray.Array, bundle string) (cid string, ok bool)
	CheckFieldAccess(ctx context.Context, operation string, fieldDefinition AccessFieldDefinition, account sdk.Account, items AccessFieldItemList) (access.Result, error)
}

// AccessFieldDefinition is the part of FieldDefinitionInterface fieldAccess() reads.
// adapt: a local interface, as core/field may come to import core/entity.
type AccessFieldDefinition interface {
	Name() string
	Type() string
}

// AccessFieldItemList is the part of FieldItemListInterface fieldAccess() reads. A nil
// list is PHP's NULL $items.
type AccessFieldItemList interface {
	DefaultAccess(ctx context.Context, operation string, account sdk.Account) (access.Result, error)
	// Entity is getEntity(): nil for none.
	Entity() EntityInterface
}

// accessRevisionable is the part of RevisionableInterface access() reads.
type accessRevisionable interface {
	RevisionID() any
	IsDefaultRevision() bool
}

// accessRevisionMetadataKeyer is the part of ContentEntityTypeInterface checkFieldAccess() reads.
type accessRevisionMetadataKeyer interface {
	RevisionMetadataKey(key string) string
}

// AccessCache is EntityAccessControlHandler::$accessCache:
// [account ID][cid][langcode][operation] => access result.
type AccessCache map[int64]map[string]map[string]map[string]access.Result

// EntityAccessControlHandler is Drupal\Core\Entity\EntityAccessControlHandler. Access()
// and CreateAccess() are access()/createAccess() with $return_as_object TRUE; callers use
// IsAllowed() for PHP's boolean form.
type EntityAccessControlHandler struct {
	EntityHandlerBase
	this AccessChecker

	accessCache  AccessCache
	entityTypeID string
	entityType   EntityTypeInterface

	// ViewLabelOperation is $viewLabelOperation: when false "view label" falls back to
	// "view".
	ViewLabelOperation bool

	currentUser func(ctx context.Context) sdk.Account
}

// NewEntityAccessControlHandler is new EntityAccessControlHandler($entity_type).
func NewEntityAccessControlHandler(entityType EntityTypeInterface) *EntityAccessControlHandler {
	h := &EntityAccessControlHandler{}
	h.Init(entityType)
	return h
}

// Init is the constructor, for subclasses that embed the handler by value.
func (h *EntityAccessControlHandler) Init(entityType EntityTypeInterface) {
	h.entityTypeID = entityType.ID()
	h.entityType = entityType
	h.accessCache = AccessCache{}
	if h.this == nil {
		h.this = h
	}
}

// SetThis makes the overridable methods dispatch to a subclass.
func (h *EntityAccessControlHandler) SetThis(this AccessChecker) { h.this = this }

// EntityType is $this->entityType.
func (h *EntityAccessControlHandler) EntityType() EntityTypeInterface { return h.entityType }

// EntityTypeID is $this->entityTypeId.
func (h *EntityAccessControlHandler) EntityTypeID() string { return h.entityTypeID }

// SetCurrentUser sets what prepareUser() falls back to for a nil account.
// adapt: PHP reads \Drupal::currentUser().
func (h *EntityAccessControlHandler) SetCurrentUser(f func(ctx context.Context) sdk.Account) {
	h.currentUser = f
}

// AccessCacheValue returns the static access cache itself (PHP tests read the protected
// property by reflection).
func (h *EntityAccessControlHandler) AccessCacheValue() AccessCache { return h.accessCache }

// SetAccessCacheValue replaces the static access cache (PHP tests write it by reflection).
func (h *EntityAccessControlHandler) SetAccessCacheValue(c AccessCache) {
	if c == nil {
		c = AccessCache{}
	}
	h.accessCache = c
}

// Access is access().
func (h *EntityAccessControlHandler) Access(ctx context.Context, e EntityInterface, operation string, account sdk.Account) (access.Result, error) {
	account, err := h.prepareUser(ctx, account)
	if err != nil {
		return nil, err
	}
	langcode := ""
	if l := e.Language(); l != nil {
		langcode = l.ID()
	}

	if operation == "view label" && !h.ViewLabelOperation {
		operation = "view"
	}

	// If an entity does not have a UUID, either from not being set or from not having
	// them, use the 'entity type:ID' pattern as the cache $cid.
	cid := e.UUID()
	if !phparray.ToBool(cid) {
		cid = e.EntityTypeID() + ":" + ToString(e.ID())
	}

	// If the entity is revisionable, then append the revision ID to allow individual
	// revisions to have specific access control and be cached separately.
	if rev, ok := e.(accessRevisionable); ok {
		cid += ":" + ToString(rev.RevisionID())
		// It is not possible to delete or revert the default revision.
		if rev.IsDefaultRevision() && (operation == "revert" || operation == "delete revision") {
			return access.Forbidden(), nil
		}
	}

	if r := h.getCache(cid, operation, langcode, account); r != nil {
		// Cache hit, no work necessary.
		return r, nil
	}

	// Invoke hook_entity_access() and hook_ENTITY_TYPE_access(). Hook results take
	// precedence over overridden implementations of checkAccess().
	mh := h.ModuleHandler()
	if mh == nil {
		return nil, Errorf(ErrLogic, "no module handler")
	}
	a, err := mh.InvokeAll(ctx, "entity_access", e, operation, account)
	if err != nil {
		return nil, err
	}
	b, err := mh.InvokeAll(ctx, e.EntityTypeID()+"_access", e, operation, account)
	if err != nil {
		return nil, err
	}
	results, err := hookResults(a, b)
	if err != nil {
		return nil, err
	}
	ret := ProcessAccessHookResults(results)

	// Also execute the default access check except when the access result is already
	// forbidden, as in that case, it can not be anything else.
	if !ret.IsForbidden() {
		def, err := h.this.CheckAccess(ctx, e, operation, account)
		if err != nil {
			return nil, err
		}
		ret = ret.OrIf(def)
	}
	return h.setCache(ret, cid, operation, langcode, account), nil
}

// hookResults is array_merge() of access hook results.
func hookResults(arrays ...*phparray.Array) ([]access.Result, error) {
	var out []access.Result
	for _, arr := range arrays {
		if arr == nil {
			continue
		}
		for _, v := range arr.Values() {
			r, ok := v.(access.Result)
			if !ok {
				return nil, Errorf(ErrLogic, "an access hook returned %T, not an access result", v)
			}
			out = append(out, r)
		}
	}
	return out, nil
}

// ProcessAccessHookResults is processAccessHookResults(): the results OR-ed together;
// neutral for none.
func ProcessAccessHookResults(results []access.Result) access.Result {
	// No results means no opinion.
	if len(results) == 0 {
		return access.Neutral()
	}
	result := results[0]
	for _, other := range results[1:] {
		result = result.OrIf(other)
	}
	return result
}

// CheckAccess is checkAccess().
func (h *EntityAccessControlHandler) CheckAccess(_ context.Context, e EntityInterface, operation string, account sdk.Account) (access.Result, error) {
	if operation == "delete" && e.IsNew() {
		return access.Forbidden().AddCacheableDependency(e), nil
	}
	if adminPermission := h.entityType.AdminPermission(); adminPermission != "" {
		return access.AllowedIfHasPermission(account, adminPermission), nil
	}
	// No opinion.
	return access.Neutral(), nil
}

// getCache is getCache(): nil when nothing is cached.
func (h *EntityAccessControlHandler) getCache(cid, operation, langcode string, account sdk.Account) access.Result {
	return h.accessCache[account.ID()][cid][langcode][operation]
}

// setCache is setCache().
func (h *EntityAccessControlHandler) setCache(r access.Result, cid, operation, langcode string, account sdk.Account) access.Result {
	byCid := h.accessCache[account.ID()]
	if byCid == nil {
		byCid = map[string]map[string]map[string]access.Result{}
		h.accessCache[account.ID()] = byCid
	}
	byLang := byCid[cid]
	if byLang == nil {
		byLang = map[string]map[string]access.Result{}
		byCid[cid] = byLang
	}
	byOp := byLang[langcode]
	if byOp == nil {
		byOp = map[string]access.Result{}
		byLang[langcode] = byOp
	}
	byOp[operation] = r
	return r
}

// ResetCache is resetCache().
func (h *EntityAccessControlHandler) ResetCache() { h.accessCache = AccessCache{} }

// CreateAccess is createAccess(); bundle "" is NULL.
func (h *EntityAccessControlHandler) CreateAccess(ctx context.Context, bundle string, account sdk.Account, context *phparray.Array) (access.Result, error) {
	account, err := h.prepareUser(ctx, account)
	if err != nil {
		return nil, err
	}
	if context == nil {
		context = phparray.New()
	}
	context = context.Copy()
	union(context, phparray.Of(
		"entity_type_id", h.entityTypeID,
		"langcode", "x-default", // LanguageInterface::LANGCODE_DEFAULT
	))
	langcode := ToString(context.Value("langcode"))

	cid, cacheable := h.this.BuildCreateAccessCid(context, bundle)
	if cacheable && cid != "" {
		if r := h.getCache(cid, "create", langcode, account); r != nil {
			// Cache hit, no work necessary.
			return r, nil
		}
	}

	// Invoke hook_entity_create_access() and hook_ENTITY_TYPE_create_access().
	mh := h.ModuleHandler()
	if mh == nil {
		return nil, Errorf(ErrLogic, "no module handler")
	}
	var bundleArg any
	if bundle != "" {
		bundleArg = bundle
	}
	a, err := mh.InvokeAll(ctx, "entity_create_access", account, context, bundleArg)
	if err != nil {
		return nil, err
	}
	b, err := mh.InvokeAll(ctx, h.entityTypeID+"_create_access", account, context, bundleArg)
	if err != nil {
		return nil, err
	}
	results, err := hookResults(a, b)
	if err != nil {
		return nil, err
	}
	ret := ProcessAccessHookResults(results)

	// Also execute the default access check except when the access result is already
	// forbidden, as in that case, it can not be anything else.
	if !ret.IsForbidden() {
		def, err := h.this.CheckCreateAccess(ctx, account, context, bundle)
		if err != nil {
			return nil, err
		}
		ret = ret.OrIf(def)
	}
	if cacheable && cid != "" {
		return h.setCache(ret, cid, "create", langcode, account), nil
	}
	return ret, nil
}

// CheckCreateAccess is checkCreateAccess().
func (h *EntityAccessControlHandler) CheckCreateAccess(_ context.Context, account sdk.Account, _ *phparray.Array, _ string) (access.Result, error) {
	if adminPermission := h.entityType.AdminPermission(); adminPermission != "" {
		return access.AllowedIfHasPermission(account, adminPermission), nil
	}
	// No opinion.
	return access.Neutral(), nil
}

// prepareUser is prepareUser().
func (h *EntityAccessControlHandler) prepareUser(ctx context.Context, account sdk.Account) (sdk.Account, error) {
	if account != nil {
		return account, nil
	}
	if h.currentUser != nil {
		if a := h.currentUser(ctx); a != nil {
			return a, nil
		}
	}
	return nil, Errorf(ErrLogic, "no account given and no current user")
}

// FieldAccess is fieldAccess() with $return_as_object TRUE; items nil is NULL.
func (h *EntityAccessControlHandler) FieldAccess(ctx context.Context, operation string, fieldDefinition AccessFieldDefinition, account sdk.Account, items AccessFieldItemList) (access.Result, error) {
	account, err := h.prepareUser(ctx, account)
	if err != nil {
		return nil, err
	}

	// Get the default access restriction that lives within this field.
	var def access.Result = access.Allowed()
	var e EntityInterface
	if items != nil {
		if def, err = items.DefaultAccess(ctx, operation, account); err != nil {
			return nil, err
		}
		e = items.Entity()
	}

	// Explicitly disallow changing the entity ID and entity UUID.
	if operation == "edit" && e != nil {
		if fieldDefinition.Name() == h.entityType.Key("id") {
			// String IDs can be set when creating the entity.
			if !(e.IsNew() && fieldDefinition.Type() == "string") {
				return access.Forbidden("The entity ID cannot be changed.").AddCacheableDependency(e), nil
			}
		} else if fieldDefinition.Name() == h.entityType.Key("uuid") {
			// UUIDs can be set when creating an entity.
			if !e.IsNew() {
				return access.Forbidden("The entity UUID cannot be changed.").AddCacheableDependency(e), nil
			}
		}
	}

	// Get the default access restriction as specified by the access control handler.
	entityDefault, err := h.this.CheckFieldAccess(ctx, operation, fieldDefinition, account, items)
	if err != nil {
		return nil, err
	}

	// Combine default access, denying access wins.
	def = def.AndIf(entityDefault)

	// Invoke hook and collect grants/denies for field access from other modules. Our
	// default access flag is masked under the ':default' key.
	grants := phparray.Of(":default", def)
	mh := h.ModuleHandler()
	if hi, ok := mh.(HookInvoker); ok {
		var itemsArg any
		if items != nil {
			itemsArg = items
		}
		if err := hi.InvokeAllWith(ctx, "entity_field_access", func(l hook.Listener, module string) error {
			r, err := l(operation, fieldDefinition, account, itemsArg)
			if err != nil {
				return err
			}
			// array_merge(): a numeric module name would be renumbered.
			if k, _ := phparray.NormalizeKey(module); isInt64(k) {
				grants.Append(r)
			} else {
				grants.Set(module, r)
			}
			return nil
		}); err != nil {
			return nil, err
		}
	} else if mh != nil {
		return nil, Errorf(ErrLogic, "the module handler cannot invoke hooks one by one")
	}

	// Also allow modules to alter the returned grants/denies.
	if alt, ok := mh.(Alterer); ok {
		var itemsArg any
		if items != nil {
			itemsArg = items
		}
		ctxArr := phparray.Of("operation", operation, "field_definition", fieldDefinition, "items", itemsArg, "account", account)
		if err := alt.Alter(ctx, "entity_field_access", grants, ctxArr, nil); err != nil {
			return nil, err
		}
	}

	results, err := hookResults(grants)
	if err != nil {
		return nil, err
	}
	return ProcessAccessHookResults(results), nil
}

// CheckFieldAccess is checkFieldAccess().
func (h *EntityAccessControlHandler) CheckFieldAccess(ctx context.Context, operation string, fieldDefinition AccessFieldDefinition, account sdk.Account, items AccessFieldItemList) (access.Result, error) {
	if items == nil || operation != "view" {
		return access.Allowed(), nil
	}
	e := items.Entity()
	isRevisionLogField := false
	if rk, ok := h.entityType.(accessRevisionMetadataKeyer); ok {
		isRevisionLogField = fieldDefinition.Name() == rk.RevisionMetadataKey("revision_log_message")
	}
	if e != nil && isRevisionLogField {
		// The revision log should only be visible to those who can view the revisions OR
		// edit the entity.
		viewRevision, err := e.Access(ctx, "view revision", account)
		if err != nil {
			return nil, err
		}
		update, err := e.Access(ctx, "update", account)
		if err != nil {
			return nil, err
		}
		return viewRevision.OrIf(update), nil
	}
	return access.Allowed(), nil
}

// BuildCreateAccessCid is buildCreateAccessCid(): "create" or "create:<bundle>" when the
// context holds nothing but entity_type_id and langcode, otherwise uncacheable.
func (h *EntityAccessControlHandler) BuildCreateAccessCid(context *phparray.Array, bundle string) (string, bool) {
	extended := 0
	if context != nil {
		for k := range context.All() {
			if key := fmt.Sprint(k); key != "entity_type_id" && key != "langcode" {
				extended++
			}
		}
	}
	if extended == 0 {
		if phparray.ToBool(bundle) {
			return "create:" + bundle, true
		}
		return "create", true
	}
	return "", false
}

func isInt64(v any) bool { _, ok := v.(int64); return ok }

// newEntityAccessControlHandlerInstance is the registry's createInstance() for
// EntityAccessControlHandler.
func newEntityAccessControlHandlerInstance(_ *Services, et EntityTypeInterface) (any, error) {
	if et == nil {
		return nil, Errorf(ErrInvalidArgument, "EntityAccessControlHandler needs an entity type")
	}
	return NewEntityAccessControlHandler(et), nil
}
