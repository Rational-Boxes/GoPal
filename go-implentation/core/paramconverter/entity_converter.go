package paramconverter

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// EntityTypeManager is the part of EntityTypeManagerInterface the converters use.
type EntityTypeManager interface {
	// HasDefinition is hasDefinition().
	HasDefinition(entityTypeID string) bool
	// Storage is getStorage(); it fails for an unknown entity type
	// (InvalidPluginDefinitionException or PluginNotFoundException).
	Storage(entityTypeID string) (EntityStorage, error)
}

// EntityStorage is the part of RevisionableStorageInterface the converters use.
type EntityStorage interface {
	// LoadRevision is loadRevision(): nil when there is no such revision.
	LoadRevision(ctx context.Context, revisionID any) (any, error)
}

// EntityRepository is the part of EntityRepositoryInterface the converters use. Entities
// are any; nil is NULL.
type EntityRepository interface {
	// Active is getActive($entity_type_id, $entity_id).
	Active(ctx context.Context, entityTypeID string, entityID any) (any, error)
	// Canonical is getCanonical($entity_type_id, $entity_id, $contexts).
	Canonical(ctx context.Context, entityTypeID string, entityID any, contexts *phparray.Array) (any, error)
	// TranslationFromContext is getTranslationFromContext($entity, NULL, $context).
	TranslationFromContext(ctx context.Context, entity Entity, contexts *phparray.Array) (any, error)
}

// Entity is the part of EntityInterface the converters use.
type Entity interface {
	// Bundle is bundle().
	Bundle() string
}

// TranslatableEntity is an EntityInterface that is also a TranslatableInterface.
type TranslatableEntity interface {
	Entity
	// IsTranslatable is isTranslatable().
	IsTranslatable() bool
}

// entityTypeFromDefaults is DynamicEntityTypeParamConverterTrait::getEntityTypeFromDefaults():
// the entity type of "entity:<type>", or of "entity:{slug}" from the defaults.
func entityTypeFromDefaults(definition *phparray.Array, name string, defaults *phparray.Array) (string, error) {
	typ := phparray.ScalarString(definition.Value("type"))
	i := strings.IndexByte(typ, ':')
	if i < 0 {
		return "", &ParamNotConvertedError{Message: fmt.Sprintf(`The type definition "%s" is invalid. The expected format is "entity_revision:<entity_type_id>".`, typ)}
	}
	entityTypeID := typ[i+1:]
	// If the entity type is dynamic, it will be pulled from the route defaults.
	if strings.HasPrefix(entityTypeID, "{") {
		slug := phpSubstrInner(entityTypeID)
		v := defaults.Value(slug)
		if v == nil {
			return "", &ParamNotConvertedError{Message: fmt.Sprintf(`The "%s" parameter was not converted because the "%s" parameter is missing.`, name, slug)}
		}
		entityTypeID = phparray.ScalarString(v)
	}
	return entityTypeID, nil
}

// phpSubstrInner is substr($s, 1, -1).
func phpSubstrInner(s string) string {
	if len(s) < 2 {
		return ""
	}
	return s[1 : len(s)-1]
}

// bundleMismatch reports whether a bundle restriction excludes entity.
func bundleMismatch(definition *phparray.Array, entity any) bool {
	bundles, _ := definition.Value("bundle").(*phparray.Array)
	e, ok := entity.(Entity)
	if bundles.Len() == 0 || !ok {
		return false
	}
	for _, b := range bundles.Values() {
		if s, ok := b.(string); ok && s == e.Bundle() {
			return false
		}
	}
	return true
}

// EntityConverter is Drupal\Core\ParamConverter\EntityConverter: "entity:<type>" parameters
// become the canonical (or, with load_latest_revision, the active) entity.
type EntityConverter struct {
	entityTypeManager EntityTypeManager
	entityRepository  EntityRepository
}

var _ ParamConverter = (*EntityConverter)(nil)

// NewEntityConverter is new EntityConverter($entity_type_manager, $entity_repository).
func NewEntityConverter(entityTypeManager EntityTypeManager, entityRepository EntityRepository) *EntityConverter {
	return &EntityConverter{entityTypeManager: entityTypeManager, entityRepository: entityRepository}
}

// Convert is convert().
func (c *EntityConverter) Convert(ctx context.Context, value any, definition *phparray.Array, name string, defaults *phparray.Array) (any, error) {
	entityTypeID, err := entityTypeFromDefaults(definition, name, defaults)
	if err != nil {
		return nil, err
	}
	var entity any
	// If the entity type is revisionable and the parameter has the "load_latest_revision"
	// flag, load the active variant.
	if phparray.ToBool(definition.Value("load_latest_revision")) {
		entity, err = c.entityRepository.Active(ctx, entityTypeID, value)
	} else {
		entity, err = c.entityRepository.Canonical(ctx, entityTypeID, value, phparray.Of("operation", "entity_upcast"))
	}
	if err != nil {
		return nil, err
	}
	if bundleMismatch(definition, entity) {
		return nil, nil
	}
	return entity, nil
}

// Applies is applies().
func (c *EntityConverter) Applies(definition *phparray.Array, name string, route *routing.Route) bool {
	typ := phparray.ScalarString(definition.Value("type"))
	if !phparray.ToBool(definition.Value("type")) || !strings.HasPrefix(typ, "entity:") {
		return false
	}
	entityTypeID := strings.TrimPrefix(typ, "entity:")
	if strings.Contains(typ, "{") {
		slug := phpSubstrInner(entityTypeID)
		compiled, err := route.Compile()
		return err == nil && name != slug && slices.Contains(compiled.GetVariables(), slug)
	}
	return c.entityTypeManager.HasDefinition(entityTypeID)
}

// EntityRevisionParamConverter is Drupal\Core\ParamConverter\EntityRevisionParamConverter:
// "entity_revision:<type>" parameters become the entity revision (in the current
// translation).
type EntityRevisionParamConverter struct {
	entityTypeManager EntityTypeManager
	entityRepository  EntityRepository
}

var _ ParamConverter = (*EntityRevisionParamConverter)(nil)

// NewEntityRevisionParamConverter is new EntityRevisionParamConverter(…).
func NewEntityRevisionParamConverter(entityTypeManager EntityTypeManager, entityRepository EntityRepository) *EntityRevisionParamConverter {
	return &EntityRevisionParamConverter{entityTypeManager: entityTypeManager, entityRepository: entityRepository}
}

// Convert is convert().
func (c *EntityRevisionParamConverter) Convert(ctx context.Context, value any, definition *phparray.Array, name string, defaults *phparray.Array) (any, error) {
	entityTypeID, err := entityTypeFromDefaults(definition, name, defaults)
	if err != nil {
		return nil, err
	}
	storage, err := c.entityTypeManager.Storage(entityTypeID)
	if err != nil {
		return nil, err
	}
	if storage == nil {
		return nil, fmt.Errorf("paramconverter: no storage for entity type %q", entityTypeID)
	}
	entity, err := storage.LoadRevision(ctx, value)
	if err != nil {
		return nil, err
	}
	// If the entity type is translatable, ensure we return the proper translation object for
	// the current context.
	if t, ok := entity.(TranslatableEntity); ok {
		return c.entityRepository.TranslationFromContext(ctx, t, phparray.Of("operation", "entity_upcast"))
	}
	return entity, nil
}

// Applies is applies().
func (c *EntityRevisionParamConverter) Applies(definition *phparray.Array, name string, route *routing.Route) bool {
	t, ok := definition.Get("type")
	return ok && t != nil && strings.Contains(phparray.ScalarString(t), "entity_revision:")
}
