package sql

import (
	"context"
	"fmt"
	"slices"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
)

// EntityTypeListener is the storage side of EntityTypeListenerInterface: what a storage
// handler does when its entity type is installed, changed or removed.
type EntityTypeListener interface {
	OnFieldableEntityTypeCreate(ctx context.Context, et entity.EntityTypeInterface, defs *phparray.Array) error
	OnEntityTypeUpdate(ctx context.Context, et, original entity.EntityTypeInterface) error
	OnEntityTypeDelete(ctx context.Context, et entity.EntityTypeInterface) error
}

// FieldStorageDefinitionListener is the storage side of
// FieldStorageDefinitionListenerInterface.
type FieldStorageDefinitionListener interface {
	OnFieldStorageDefinitionCreate(ctx context.Context, d field.FieldStorageDefinitionInterface) error
	OnFieldStorageDefinitionUpdate(ctx context.Context, d, original field.FieldStorageDefinitionInterface) error
	OnFieldStorageDefinitionDelete(ctx context.Context, d field.FieldStorageDefinitionInterface) error
}

// DefinitionManagers are what the update manager reads definitions and storages from.
type DefinitionManagers interface {
	Definitions() []entity.EntityTypeInterface
	Definition(entityTypeID string, exceptionOnInvalid bool) (entity.EntityTypeInterface, error)
	Storage(entityTypeID string) (entity.StorageInterface, error)
}

// FieldStorageLister is the part of entity_field.manager the update manager uses.
type FieldStorageLister interface {
	FieldStorageDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error)
	ClearCachedFieldDefinitions(ctx context.Context) error
}

// DefinitionUpdateManager is a minimal EntityDefinitionUpdateManager (with
// EntityTypeListener and FieldStorageDefinitionListener): it installs, updates and
// uninstalls entity types and field storage definitions, telling their storage and
// recording them in the last installed schema repository, and reports the differences
// between the code's definitions and the installed ones.
type DefinitionUpdateManager struct {
	EntityTypes  DefinitionManagers
	Fields       FieldStorageLister
	Installed    *LastInstalledSchemaRepository
	Deleted      *DeletedFieldsRepository
	ClearCaches  func(ctx context.Context) error
	ResetStorage func(entityTypeID string)
	// Dispatch, when set, dispatches the field storage definition events
	// (FieldStorageDefinitionEvents: EventFieldStorageDefinitionCreate …) to subscribers;
	// an error is an exception a subscriber throws.
	Dispatch func(ctx context.Context, eventName string, d field.FieldStorageDefinitionInterface) error
}

// Field storage definition event names (FieldStorageDefinitionEvents).
const (
	EventFieldStorageDefinitionCreate = "field_storage.definition.create"
	EventFieldStorageDefinitionUpdate = "field_storage.definition.update"
	EventFieldStorageDefinitionDelete = "field_storage.definition.delete"
)

func (m *DefinitionUpdateManager) dispatch(ctx context.Context, eventName string, d field.FieldStorageDefinitionInterface) error {
	if m.Dispatch == nil {
		return nil
	}
	return m.Dispatch(ctx, eventName, d)
}

// Change kinds of the change list (EntityDefinitionUpdateManagerInterface constants).
const (
	DefinitionCreated = 1
	DefinitionUpdated = 2
	DefinitionDeleted = 3
)

func (m *DefinitionUpdateManager) storage(et entity.EntityTypeInterface) (any, error) {
	if m.ResetStorage != nil {
		m.ResetStorage(et.ID())
	}
	return m.EntityTypes.Storage(et.ID())
}

func (m *DefinitionUpdateManager) clear(ctx context.Context) error {
	if m.ClearCaches != nil {
		return m.ClearCaches(ctx)
	}
	if m.Fields != nil {
		return m.Fields.ClearCachedFieldDefinitions(ctx)
	}
	return nil
}

// InstallEntityType is installEntityType(): a fieldable entity type gets its field storage
// definitions installed too.
func (m *DefinitionUpdateManager) InstallEntityType(ctx context.Context, et entity.EntityTypeInterface) error {
	if et.EntityClassImplements(entity.ClassFieldableEntityInterface) && m.Fields != nil {
		defs, err := m.Fields.FieldStorageDefinitions(ctx, et.ID())
		if err != nil {
			return err
		}
		return m.InstallFieldableEntityType(ctx, et, defs)
	}
	if err := m.clear(ctx); err != nil {
		return err
	}
	return m.Installed.SetLastInstalledDefinition(ctx, et)
}

// InstallFieldableEntityType is installFieldableEntityType() (onFieldableEntityTypeCreate()).
func (m *DefinitionUpdateManager) InstallFieldableEntityType(ctx context.Context, et entity.EntityTypeInterface, defs *phparray.Array) error {
	if err := m.clear(ctx); err != nil {
		return err
	}
	st, err := m.storage(et)
	if err != nil {
		return err
	}
	if l, ok := st.(EntityTypeListener); ok {
		if err := l.OnFieldableEntityTypeCreate(ctx, et, defs); err != nil {
			return err
		}
	}
	if err := m.Installed.SetLastInstalledDefinition(ctx, et); err != nil {
		return err
	}
	return m.Installed.SetLastInstalledFieldStorageDefinitions(ctx, et.ID(), defs)
}

// UpdateEntityType is updateEntityType().
func (m *DefinitionUpdateManager) UpdateEntityType(ctx context.Context, et entity.EntityTypeInterface) error {
	original, err := m.Installed.LastInstalledDefinition(ctx, et.ID())
	if err != nil {
		return err
	}
	if original == nil {
		return m.InstallEntityType(ctx, et)
	}
	if err := m.clear(ctx); err != nil {
		return err
	}
	st, err := m.storage(et)
	if err != nil {
		return err
	}
	if l, ok := st.(EntityTypeListener); ok {
		if err := l.OnEntityTypeUpdate(ctx, et, original); err != nil {
			return err
		}
	}
	return m.Installed.SetLastInstalledDefinition(ctx, et)
}

// UninstallEntityType is uninstallEntityType().
func (m *DefinitionUpdateManager) UninstallEntityType(ctx context.Context, et entity.EntityTypeInterface) error {
	if err := m.clear(ctx); err != nil {
		return err
	}
	st, err := m.storage(et)
	if err != nil {
		return err
	}
	if l, ok := st.(EntityTypeListener); ok {
		if err := l.OnEntityTypeDelete(ctx, et); err != nil {
			return err
		}
	}
	return m.Installed.DeleteLastInstalledDefinition(ctx, et.ID())
}

// InstallFieldStorageDefinition is installFieldStorageDefinition().
func (m *DefinitionUpdateManager) InstallFieldStorageDefinition(ctx context.Context, name, entityTypeID, provider string, d field.FieldStorageDefinitionInterface) error {
	if b, ok := d.(*field.BaseFieldDefinition); ok {
		b.SetName(name)
		b.SetTargetEntityTypeID(entityTypeID)
		b.SetProvider(provider)
	}
	if err := m.clear(ctx); err != nil {
		return err
	}
	return m.OnFieldStorageDefinitionCreate(ctx, d)
}

// UpdateFieldStorageDefinition is updateFieldStorageDefinition().
func (m *DefinitionUpdateManager) UpdateFieldStorageDefinition(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	installed, err := m.Installed.LastInstalledFieldStorageDefinitions(ctx, d.TargetEntityTypeID())
	if err != nil {
		return err
	}
	original, _ := installed.Value(d.Name()).(field.FieldStorageDefinitionInterface)
	if original == nil {
		return m.InstallFieldStorageDefinition(ctx, d.Name(), d.TargetEntityTypeID(), d.Provider(), d)
	}
	if err := m.clear(ctx); err != nil {
		return err
	}
	return m.OnFieldStorageDefinitionUpdate(ctx, d, original)
}

// UninstallFieldStorageDefinition is uninstallFieldStorageDefinition(): a field with data
// becomes a deleted field (its tables are renamed to field_deleted_*).
func (m *DefinitionUpdateManager) UninstallFieldStorageDefinition(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	if err := m.clear(ctx); err != nil {
		return err
	}
	return m.OnFieldStorageDefinitionDelete(ctx, d)
}

func (m *DefinitionUpdateManager) fieldStorage(d field.FieldStorageDefinitionInterface) (any, error) {
	et, err := m.EntityTypes.Definition(d.TargetEntityTypeID(), true)
	if err != nil {
		return nil, err
	}
	return m.storage(et)
}

// OnFieldStorageDefinitionCreate is FieldStorageDefinitionListener::
// onFieldStorageDefinitionCreate() (field_storage_definition.listener): the storage creates
// the field's tables or columns, the definition is recorded as installed and the field
// definitions are cleared.
func (m *DefinitionUpdateManager) OnFieldStorageDefinitionCreate(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	st, err := m.fieldStorage(d)
	if err != nil {
		return err
	}
	if l, ok := st.(FieldStorageDefinitionListener); ok {
		if err := l.OnFieldStorageDefinitionCreate(ctx, d); err != nil {
			return err
		}
	}
	if err := m.dispatch(ctx, EventFieldStorageDefinitionCreate, d); err != nil {
		return err
	}
	if err := m.Installed.SetLastInstalledFieldStorageDefinition(ctx, d); err != nil {
		return err
	}
	return m.clear(ctx)
}

// OnFieldStorageDefinitionUpdate is FieldStorageDefinitionListener::
// onFieldStorageDefinitionUpdate(). A storage can refuse the change with an error.
func (m *DefinitionUpdateManager) OnFieldStorageDefinitionUpdate(ctx context.Context, d, original field.FieldStorageDefinitionInterface) error {
	st, err := m.fieldStorage(d)
	if err != nil {
		return err
	}
	if l, ok := st.(FieldStorageDefinitionListener); ok {
		if err := l.OnFieldStorageDefinitionUpdate(ctx, d, original); err != nil {
			return err
		}
	}
	if err := m.dispatch(ctx, EventFieldStorageDefinitionUpdate, d); err != nil {
		return err
	}
	if err := m.Installed.SetLastInstalledFieldStorageDefinition(ctx, d); err != nil {
		return err
	}
	return m.clear(ctx)
}

// fieldDataCounter is FieldableEntityStorageInterface::countFieldData().
type fieldDataCounter interface {
	CountFieldData(ctx context.Context, d field.FieldStorageDefinitionInterface, asBool bool) (int64, error)
}

// OnFieldStorageDefinitionDelete is FieldStorageDefinitionListener::
// onFieldStorageDefinitionDelete(): a base field with data is kept in the deleted fields
// repository (as its field and its storage definition) until it is purged; configurable
// fields are put there by FieldStorageConfig::preDelete().
func (m *DefinitionUpdateManager) OnFieldStorageDefinitionDelete(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	st, err := m.fieldStorage(d)
	if err != nil {
		return err
	}
	if b, ok := d.(*field.BaseFieldDefinition); ok && m.Deleted != nil {
		if c, ok := st.(fieldDataCounter); ok {
			n, err := c.CountFieldData(ctx, d, true)
			if err != nil {
				return err
			}
			if n > 0 {
				deleted := b.Clone().SetDeleted(true)
				if err := m.Deleted.AddFieldDefinition(ctx, deleted); err != nil {
					return err
				}
				if err := m.Deleted.AddFieldStorageDefinition(ctx, deleted); err != nil {
					return err
				}
			}
		}
	}
	if l, ok := st.(FieldStorageDefinitionListener); ok {
		if err := l.OnFieldStorageDefinitionDelete(ctx, d); err != nil {
			return err
		}
	}
	if err := m.dispatch(ctx, EventFieldStorageDefinitionDelete, d); err != nil {
		return err
	}
	if err := m.Installed.DeleteLastInstalledFieldStorageDefinition(ctx, d); err != nil {
		return err
	}
	return m.clear(ctx)
}

// EntityType is getEntityType(): the installed definition.
func (m *DefinitionUpdateManager) EntityType(ctx context.Context, entityTypeID string) (entity.EntityTypeInterface, error) {
	return m.Installed.LastInstalledDefinition(ctx, entityTypeID)
}

// FieldStorageDefinition is getFieldStorageDefinition(): the installed definition.
func (m *DefinitionUpdateManager) FieldStorageDefinition(ctx context.Context, name, entityTypeID string) (field.FieldStorageDefinitionInterface, error) {
	defs, err := m.Installed.LastInstalledFieldStorageDefinitions(ctx, entityTypeID)
	if err != nil {
		return nil, err
	}
	d, _ := defs.Value(name).(field.FieldStorageDefinitionInterface)
	return d, nil
}

// ChangeList is getChangeList(): entity type ID => "entity_type" => kind and
// "field_storage_definitions" => field name => kind, for the definitions whose code
// version differs from the installed one.
func (m *DefinitionUpdateManager) ChangeList(ctx context.Context) (*phparray.Array, error) {
	if err := m.clear(ctx); err != nil {
		return nil, err
	}
	out := phparray.New()
	for _, et := range m.EntityTypes.Definitions() {
		id := et.ID()
		changes := phparray.New()
		original, err := m.Installed.LastInstalledDefinition(ctx, id)
		if err != nil {
			return nil, err
		}
		switch {
		case original == nil:
			changes.Set("entity_type", int64(DefinitionCreated))
		case requiresEntityTypeUpdate(et, original):
			changes.Set("entity_type", int64(DefinitionUpdated))
		}
		if original != nil && et.EntityClassImplements(entity.ClassFieldableEntityInterface) && m.Fields != nil {
			current, err := m.Fields.FieldStorageDefinitions(ctx, id)
			if err != nil {
				return nil, err
			}
			installed, err := m.Installed.LastInstalledFieldStorageDefinitions(ctx, id)
			if err != nil {
				return nil, err
			}
			fieldChanges := phparray.New()
			for name, v := range current.All() {
				d, _ := v.(field.FieldStorageDefinitionInterface)
				if d == nil || d.HasCustomStorage() {
					continue
				}
				o, _ := installed.Value(name).(field.FieldStorageDefinitionInterface)
				switch {
				case o == nil:
					fieldChanges.Set(name, int64(DefinitionCreated))
				case requiresFieldStorageUpdate(d, o):
					fieldChanges.Set(name, int64(DefinitionUpdated))
				}
			}
			for name, v := range installed.All() {
				d, _ := v.(field.FieldStorageDefinitionInterface)
				if d != nil && !current.Has(name) && !d.HasCustomStorage() {
					fieldChanges.Set(name, int64(DefinitionDeleted))
				}
			}
			if fieldChanges.Len() > 0 {
				changes.Set("field_storage_definitions", fieldChanges)
			}
		}
		if changes.Len() > 0 {
			out.Set(id, changes)
		}
	}
	// Entity types that are installed but no longer defined.
	all, err := m.Installed.LastInstalledDefinitions(ctx)
	if err != nil {
		return nil, err
	}
	var ids []string
	for id := range all {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		if d, _ := m.EntityTypes.Definition(id, false); d == nil {
			out.Set(id, phparray.Of("entity_type", int64(DefinitionDeleted)))
		}
	}
	return out, nil
}

// NeedsUpdates is needsUpdates().
func (m *DefinitionUpdateManager) NeedsUpdates(ctx context.Context) (bool, error) {
	l, err := m.ChangeList(ctx)
	if err != nil {
		return false, err
	}
	return l.Len() > 0, nil
}

func requiresEntityTypeUpdate(et, original entity.EntityTypeInterface) bool {
	return RequiresEntityStorageSchemaChanges(et, original)
}

func requiresFieldStorageUpdate(d, original field.FieldStorageDefinitionInterface) bool {
	a, b := EncodeFieldStorageDefinition(d), EncodeFieldStorageDefinition(original)
	for _, k := range []string{"type", "cardinality", "translatable", "revisionable", "custom_storage", "base_field"} {
		if fmt.Sprint(a.Value(k)) != fmt.Sprint(b.Value(k)) {
			return true
		}
	}
	ca, errA := d.Columns()
	cb, errB := original.Columns()
	if errA != nil || errB != nil {
		return true
	}
	return !phparray.LooseEqual(ca, cb)
}

// InstallModuleEntityTypes is ModuleInstaller::doInstall()'s entity step for a module: the
// entity types it provides are installed, and the field storage definitions it adds to
// other fieldable entity types (except those of providers still to install, which get
// them with their entity type).
func (m *DefinitionUpdateManager) InstallModuleEntityTypes(ctx context.Context, module string, providersToInstall []string) error {
	for _, et := range m.EntityTypes.Definitions() {
		fieldable := et.EntityClassImplements(entity.ClassFieldableEntityInterface)
		if et.Provider() == module {
			if err := m.InstallEntityType(ctx, et); err != nil {
				return err
			}
			continue
		}
		if !fieldable || slices.Contains(providersToInstall, et.Provider()) || m.Fields == nil {
			continue
		}
		defs, err := m.Fields.FieldStorageDefinitions(ctx, et.ID())
		if err != nil {
			return err
		}
		for name, v := range defs.All() {
			d, _ := v.(field.FieldStorageDefinitionInterface)
			if d != nil && d.Provider() == module {
				// Drupal logs an EntityStorageException here and goes on.
				_ = m.InstallFieldStorageDefinition(ctx, phparray.ScalarString(name), et.ID(), module, d)
			}
		}
	}
	return nil
}

// UninstallModuleEntityTypes is ModuleInstaller::uninstall()'s entity step for a module.
func (m *DefinitionUpdateManager) UninstallModuleEntityTypes(ctx context.Context, module string) error {
	for _, et := range m.EntityTypes.Definitions() {
		if et.Provider() == module {
			if err := m.UninstallEntityType(ctx, et); err != nil {
				return err
			}
			continue
		}
		if !et.EntityClassImplements(entity.ClassFieldableEntityInterface) || m.Fields == nil {
			continue
		}
		defs, err := m.Fields.FieldStorageDefinitions(ctx, et.ID())
		if err != nil {
			return err
		}
		for _, v := range defs.Values() {
			if d, _ := v.(field.FieldStorageDefinitionInterface); d != nil && d.Provider() == module {
				if err := m.UninstallFieldStorageDefinition(ctx, d); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
