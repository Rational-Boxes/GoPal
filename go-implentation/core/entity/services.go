package entity

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/uuid"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Services are the services entity code takes from \Drupal in PHP. Gopal has no global
// container: a storage gives its Services to the entities it creates, and a test builds one
// from fakes. Nil members are services the caller does not need.
type Services struct {
	EntityTypeManager    EntityTypeManagerInterface
	EntityTypeRepository EntityTypeRepositoryInterface
	BundleInfo           EntityTypeBundleInfoInterface
	UUID                 uuid.Generator
	LanguageManager      language.ManagerInterface
	ModuleHandler        ModuleHandler
	ThemeHandler         ThemeHandler
	CacheTagsInvalidator cache.TagsInvalidator
	StringTranslation    stringtranslation.Translation
	// Extra holds further services by their Drupal service ID (config.typed,
	// entity.query.config, config.manager, entity_field.manager …), for code that needs a
	// service the fields above do not name.
	Extra map[string]any
}

// Service returns an Extra service by ID, or nil.
func (s *Services) Service(id string) any {
	if s == nil || s.Extra == nil {
		return nil
	}
	return s.Extra[id]
}

// ModuleHandler is the part of ModuleHandlerInterface entity code uses
// (*extension.ModuleHandler implements it).
type ModuleHandler interface {
	ModuleExists(module string) bool
	InvokeAll(ctx context.Context, hookName string, args ...any) (*phparray.Array, error)
}

// ThemeHandler is the part of ThemeHandlerInterface entity code uses
// (*extension.ThemeHandler implements it).
type ThemeHandler interface {
	ThemeExists(ctx context.Context, theme string) (bool, error)
}

// EntityTypeManagerInterface is Drupal\Core\Entity\EntityTypeManagerInterface, with the
// PluginManagerInterface methods it inherits that entity code uses.
type EntityTypeManagerInterface interface {
	// Definition is getDefinition(): nil without an error when the entity type does not
	// exist and exceptionOnInvalid is false.
	Definition(entityTypeID string, exceptionOnInvalid bool) (EntityTypeInterface, error)
	// Definitions is getDefinitions(), in definition order.
	Definitions() []EntityTypeInterface
	HasDefinition(entityTypeID string) bool
	ClearCachedDefinitions()
	// Storage is getStorage().
	Storage(entityTypeID string) (StorageInterface, error)
	// AccessControlHandler is getAccessControlHandler().
	AccessControlHandler(entityTypeID string) (AccessControlHandlerInterface, error)
	// Handler is getHandler().
	Handler(entityTypeID, handlerType string) (any, error)
	// HasHandler is hasHandler().
	HasHandler(entityTypeID, handlerType string) bool
	// CreateHandlerInstance is createHandlerInstance().
	CreateHandlerInstance(class string, definition EntityTypeInterface) (any, error)
}

// EntityTypeRepositoryInterface is Drupal\Core\Entity\EntityTypeRepositoryInterface.
type EntityTypeRepositoryInterface interface {
	// EntityTypeLabels is getEntityTypeLabels(): ID to label, or group label to (ID to
	// label) when grouped.
	EntityTypeLabels(group bool) *phparray.Array
	// EntityTypeFromClass is getEntityTypeFromClass().
	EntityTypeFromClass(className string) (string, error)
	ClearCachedDefinitions()
}

// EntityTypeBundleInfoInterface is Drupal\Core\Entity\EntityTypeBundleInfoInterface.
type EntityTypeBundleInfoInterface interface {
	// AllBundleInfo is getAllBundleInfo().
	AllBundleInfo(ctx context.Context) (*phparray.Array, error)
	// BundleInfo is getBundleInfo().
	BundleInfo(ctx context.Context, entityTypeID string) (*phparray.Array, error)
	ClearCachedBundles()
}

// AccessControlHandlerInterface is EntityAccessControlHandlerInterface. PHP's
// $return_as_object is always TRUE: callers take IsAllowed() of the result.
type AccessControlHandlerInterface interface {
	Access(ctx context.Context, e EntityInterface, operation string, account sdk.Account) (access.Result, error)
	CreateAccess(ctx context.Context, bundle string, account sdk.Account, context *phparray.Array) (access.Result, error)
	ResetCache()
}

// Return values of EntityStorageInterface::save().
const (
	SavedNew     = 1 // SAVED_NEW
	SavedUpdated = 2 // SAVED_UPDATED
	SavedDeleted = 3 // SAVED_DELETED
)

// StorageInterface is Drupal\Core\Entity\EntityStorageInterface. Entity lists keep PHP's
// array order; their keys are the entities' IDs.
type StorageInterface interface {
	ResetCache(ids []any)
	// LoadMultiple is loadMultiple(): nil ids is NULL (every entity).
	LoadMultiple(ctx context.Context, ids []any) ([]EntityInterface, error)
	Load(ctx context.Context, id any) (EntityInterface, error)
	LoadUnchanged(ctx context.Context, id any) (EntityInterface, error)
	LoadByProperties(ctx context.Context, values *phparray.Array) ([]EntityInterface, error)
	Create(ctx context.Context, values *phparray.Array) (EntityInterface, error)
	Delete(ctx context.Context, entities []EntityInterface) error
	Save(ctx context.Context, e EntityInterface) (int, error)
	Restore(ctx context.Context, e EntityInterface) error
	HasData(ctx context.Context) (bool, error)
	// Query is getQuery().
	Query(conjunction string) (QueryInterface, error)
	// AggregateQuery is getAggregateQuery().
	AggregateQuery(conjunction string) (QueryInterface, error)
	EntityTypeID() string
	EntityType() EntityTypeInterface
	// EntityClass is getEntityClass().
	EntityClass(bundle string) (string, error)
}

// QueryInterface is Drupal\Core\Entity\Query\QueryInterface (the parts used so far).
type QueryInterface interface {
	EntityTypeID() string
	// Condition is condition(); operator "" is PHP's NULL (= or IN).
	Condition(field string, value any, operator, langcode string) QueryInterface
	Exists(field, langcode string) QueryInterface
	NotExists(field, langcode string) QueryInterface
	Range(start, length *int) QueryInterface
	Sort(field, direction, langcode string) QueryInterface
	Count() QueryInterface
	AccessCheck(check bool) QueryInterface
	// Execute is execute(): the matching IDs (*phparray.Array, ID to ID or revision ID to
	// ID), or the number of them (int64) for a count query.
	Execute(ctx context.Context) (any, error)
}

// QueryFactoryInterface is Drupal\Core\Entity\Query\QueryFactoryInterface.
type QueryFactoryInterface interface {
	Get(entityType EntityTypeInterface, conjunction string) (QueryInterface, error)
	GetAggregate(entityType EntityTypeInterface, conjunction string) (QueryInterface, error)
}
