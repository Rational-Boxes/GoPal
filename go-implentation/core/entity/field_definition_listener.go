package entity

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
)

// FieldDefinitionStorageListener is FieldDefinitionListenerInterface on a storage handler
// (ContentEntityStorageBase's onFieldDefinitionCreate() and onFieldDefinitionUpdate() do
// nothing; SqlContentEntityStorage marks a deleted bundle field's rows deleted). Each
// method is optional: a storage implements the ones it reacts to.
type FieldDefinitionStorageListener interface {
	OnFieldDefinitionDelete(ctx context.Context, d field.FieldDefinitionInterface) error
}

// FieldDefinitionCreateListener is the onFieldDefinitionCreate() half of a storage.
type FieldDefinitionCreateListener interface {
	OnFieldDefinitionCreate(ctx context.Context, d field.FieldDefinitionInterface) error
}

// FieldDefinitionUpdateListener is the onFieldDefinitionUpdate() half of a storage.
type FieldDefinitionUpdateListener interface {
	OnFieldDefinitionUpdate(ctx context.Context, d, original field.FieldDefinitionInterface) error
}

// FieldMapManager is the part of the entity field manager FieldDefinitionListener uses.
type FieldMapManager interface {
	FieldMap(ctx context.Context) (*phparray.Array, error)
	SetFieldMap(fieldMap *phparray.Array) *EntityFieldManager
}

// FieldDefinitionListener is Drupal\Core\Field\FieldDefinitionListener
// (field_definition.listener): it tells the target entity type's storage about bundle field
// definitions being created, updated and deleted, and keeps the
// entity.definitions.bundle_field_map collection and the field map up to date.
type FieldDefinitionListener struct {
	EntityTypeManager EntityTypeManagerInterface
	FieldManager      FieldMapManager
	KeyValue          kv.Factory
	Cache             cache.Backend
}

// OnFieldDefinitionCreate is onFieldDefinitionCreate().
func (l *FieldDefinitionListener) OnFieldDefinitionCreate(ctx context.Context, d field.FieldDefinitionInterface) error {
	typeID, bundle, name := d.TargetEntityTypeID(), d.TargetBundle(), d.Name()
	storage, err := l.EntityTypeManager.Storage(typeID)
	if err != nil {
		return err
	}
	if s, ok := storage.(FieldDefinitionCreateListener); ok {
		if err := s.OnFieldDefinitionCreate(ctx, d); err != nil {
			return err
		}
	}
	add := func(m *phparray.Array) {
		entry, _ := m.Value(name).(*phparray.Array)
		if entry == nil {
			entry = phparray.Of("type", d.Type(), "bundles", phparray.New())
			m.Set(name, entry)
		}
		bundles, _ := entry.Value("bundles").(*phparray.Array)
		if bundles == nil {
			bundles = phparray.New()
			entry.Set("bundles", bundles)
		}
		bundles.Set(bundle, bundle)
	}
	return l.update(ctx, typeID, add)
}

// OnFieldDefinitionUpdate is onFieldDefinitionUpdate().
func (l *FieldDefinitionListener) OnFieldDefinitionUpdate(ctx context.Context, d, original field.FieldDefinitionInterface) error {
	storage, err := l.EntityTypeManager.Storage(d.TargetEntityTypeID())
	if err != nil {
		return err
	}
	if s, ok := storage.(FieldDefinitionUpdateListener); ok {
		return s.OnFieldDefinitionUpdate(ctx, d, original)
	}
	return nil
}

// OnFieldDefinitionDelete is onFieldDefinitionDelete().
func (l *FieldDefinitionListener) OnFieldDefinitionDelete(ctx context.Context, d field.FieldDefinitionInterface) error {
	typeID, bundle, name := d.TargetEntityTypeID(), d.TargetBundle(), d.Name()
	storage, err := l.EntityTypeManager.Storage(typeID)
	if err != nil {
		return err
	}
	if s, ok := storage.(FieldDefinitionStorageListener); ok {
		if err := s.OnFieldDefinitionDelete(ctx, d); err != nil {
			return err
		}
	}
	remove := func(m *phparray.Array) {
		entry, _ := m.Value(name).(*phparray.Array)
		if entry != nil {
			if bundles, ok := entry.Value("bundles").(*phparray.Array); ok {
				bundles.Delete(bundle)
			}
		}
		if entry == nil || !phparray.ToBool(entry.Value("bundles")) {
			m.Delete(name)
		}
	}
	return l.update(ctx, typeID, remove)
}

// update applies change to the entity type's bundle field map, drops the cached field map
// and applies change to the field manager's field map.
func (l *FieldDefinitionListener) update(ctx context.Context, typeID string, change func(*phparray.Array)) error {
	if l.KeyValue != nil {
		store := l.KeyValue.Get(BundleFieldMapCollection)
		v, err := store.Get(ctx, typeID)
		if err != nil {
			return err
		}
		m, _ := v.(*phparray.Array)
		if m == nil {
			m = phparray.New()
		} else {
			m = m.Copy()
		}
		change(m)
		if err := store.Set(ctx, typeID, m); err != nil {
			return err
		}
	}
	if l.Cache != nil {
		if err := l.Cache.Delete(ctx, "entity_field_map"); err != nil {
			return err
		}
	}
	if l.FieldManager == nil {
		return nil
	}
	fieldMap, err := l.FieldManager.FieldMap(ctx)
	if err != nil {
		return err
	}
	if fieldMap.Len() > 0 {
		byType, _ := fieldMap.Value(typeID).(*phparray.Array)
		if byType == nil {
			byType = phparray.New()
			fieldMap.Set(typeID, byType)
		}
		change(byType)
		l.FieldManager.SetFieldMap(fieldMap)
	}
	return nil
}
