package entity

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
)

// ClassContentEntityStorageInterface is ContentEntityStorageInterface, which
// ContentEntityType's storage handler must implement.
const ClassContentEntityStorageInterface = `Drupal\Core\Entity\ContentEntityStorageInterface`

// ContentEntityTypeInterface is Drupal\Core\Entity\ContentEntityTypeInterface.
type ContentEntityTypeInterface interface {
	EntityTypeInterface
	// RevisionMetadataKeys is getRevisionMetadataKeys(): key => field name.
	RevisionMetadataKeys() *phparray.Array
	// RevisionMetadataKey is getRevisionMetadataKey(): "" is FALSE.
	RevisionMetadataKey(key string) string
	HasRevisionMetadataKey(key string) bool
	SetRevisionMetadataKey(key string, fieldName *string) ContentEntityTypeInterface
}

// ContentEntityType is Drupal\Core\Entity\ContentEntityType.
type ContentEntityType struct {
	*EntityType
}

var _ ContentEntityTypeInterface = (*ContentEntityType)(nil)

// NewContentEntityType is `new ContentEntityType($definition)`: the storage defaults to
// SqlContentEntityStorage, the view builder to EntityViewBuilder, and the revision_default
// revision metadata key is set.
func NewContentEntityType(definition *phparray.Array) (*ContentEntityType, error) {
	base, err := NewEntityTypeWith(definition, EntityTypeOptions{
		Properties: map[string]any{"revision_metadata_keys": phparray.New()},
		CheckStorageClass: func(class string) error {
			if !IsSubclassOf(class, ClassContentEntityStorageInterface) {
				return Errorf(ErrInvalidArgument, "%s does not implement %s", class, ClassContentEntityStorageInterface)
			}
			return nil
		},
	})
	if err != nil {
		return nil, err
	}
	t := &ContentEntityType{EntityType: base}
	base.SetThis(t)
	union(t.HandlerClasses(), phparray.Of(
		"storage", ClassSqlContentEntityStorage,
		"view_builder", ClassEntityViewBuilder,
	))
	union(t.arrayProp("revision_metadata_keys"), phparray.Of("revision_default", "revision_default"))
	return t, nil
}

// MustContentEntityType is NewContentEntityType for definitions known to be valid (fixtures).
func MustContentEntityType(definition *phparray.Array) *ContentEntityType {
	t, err := NewContentEntityType(definition)
	if err != nil {
		panic(err)
	}
	return t
}

// ConfigDependencyKey is getConfigDependencyKey().
func (t *ContentEntityType) ConfigDependencyKey() string { return "content" }

// RevisionMetadataKeys is getRevisionMetadataKeys().
func (t *ContentEntityType) RevisionMetadataKeys() *phparray.Array {
	return t.arrayProp("revision_metadata_keys")
}

// RevisionMetadataKey is getRevisionMetadataKey().
func (t *ContentEntityType) RevisionMetadataKey(key string) string {
	return ToString(t.RevisionMetadataKeys().Value(key))
}

// HasRevisionMetadataKey is hasRevisionMetadataKey().
func (t *ContentEntityType) HasRevisionMetadataKey(key string) bool {
	return t.RevisionMetadataKeys().Value(key) != nil
}

// SetRevisionMetadataKey is setRevisionMetadataKey(): nil removes the key.
func (t *ContentEntityType) SetRevisionMetadataKey(key string, fieldName *string) ContentEntityTypeInterface {
	if fieldName != nil {
		t.RevisionMetadataKeys().Set(key, *fieldName)
	} else {
		t.RevisionMetadataKeys().Delete(key)
	}
	return t
}

// HasIntegerID is hasIntegerId(): the ID base field is an integer field.
func (t *ContentEntityType) HasIntegerID() bool {
	if !t.HasKey("id") || !t.EntityClassImplements(ClassFieldableEntityInterface) {
		return false
	}
	m, ok := t.Services().Service("entity_field.manager").(interface {
		BaseFieldDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error)
	})
	if !ok {
		// Without a field manager: ContentEntityBase's ID field is an integer.
		return true
	}
	defs, err := m.BaseFieldDefinitions(context.Background(), t.ID())
	if err != nil || defs == nil {
		return false
	}
	d, _ := defs.Value(t.Key("id")).(field.FieldStorageDefinitionInterface)
	return d != nil && d.Type() == "integer"
}

// RevisionMetadataKeysOf returns getRevisionMetadataKeys() of a content entity type, and an
// empty array for other entity types.
func RevisionMetadataKeysOf(et EntityTypeInterface) *phparray.Array {
	if c, ok := et.(interface{ RevisionMetadataKeys() *phparray.Array }); ok {
		return c.RevisionMetadataKeys()
	}
	return phparray.New()
}

// RevisionMetadataKeyOf is getRevisionMetadataKey() of a content entity type ("" for others).
func RevisionMetadataKeyOf(et EntityTypeInterface, key string) string {
	if c, ok := et.(interface{ RevisionMetadataKey(string) string }); ok {
		return c.RevisionMetadataKey(key)
	}
	return ""
}
