package field

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	cfgentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	corefield "github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	fieldentity "github.com/Rational-Boxes/GoPal/go-implentation/core/field/entity"
)

// FieldConfigEntityType is the field_config entity type (the #[ConfigEntityType]
// attribute of FieldConfig).
func FieldConfigEntityType() (*cfgentity.ConfigEntityType, error) {
	return cfgentity.NewConfigEntityType(phparray.Of(
		"id", "field_config",
		"class", ClassFieldConfig,
		"provider", "field",
		"label", "Field",
		"config_prefix", "field",
		"entity_keys", phparray.Of("id", "id", "label", "label", "uuid", "uuid", "langcode", "langcode", "status", "status"),
		"handlers", phparray.Of("storage", ClassFieldConfigStorage),
		"constraints", phparray.Of(
			"RequiredConfigDependencies", phparray.Of("entityTypes", phparray.List("field_storage_config")),
			"ImmutableProperties", phparray.Of("properties", phparray.List("id", "entity_type", "field_name", "bundle", "field_type"))),
		"config_export", phparray.List("id", "field_name", "entity_type", "bundle", "label", "description", "required",
			"translatable", "default_value", "default_value_callback", "settings", "field_type"),
	))
}

// FieldConfig is Drupal\field\Entity\FieldConfig: a configurable field on one bundle.
type FieldConfig struct {
	fieldentity.FieldConfigBase
	deleted bool
}

var _ fieldentity.FieldConfigInterface = (*FieldConfig)(nil)

// NewFieldConfig is `new FieldConfig($values)`: values need a field_storage (a
// FieldStorageConfig) or a field_name and an entity_type, and a bundle.
func NewFieldConfig(values *phparray.Array, entityTypeID string, s *coreentity.Services) (*FieldConfig, error) {
	if values == nil {
		values = phparray.New()
	}
	values = values.Copy()
	if v := values.Value("field_storage"); v != nil {
		fs, ok := v.(*FieldStorageConfig)
		if !ok {
			return nil, corefield.Errorf(corefield.ErrField, "Attempt to create a configurable field for a non-configurable field storage.")
		}
		values.Set("field_name", fs.Name())
		values.Set("entity_type", fs.TargetEntityTypeID())
		values.Delete("field_storage")
		values.Set("fieldStorage", fs)
	} else {
		if !phparray.ToBool(values.Value("field_name")) {
			return nil, corefield.Errorf(corefield.ErrField, "Attempt to create a field without a field_name.")
		}
		if !phparray.ToBool(values.Value("entity_type")) {
			return nil, corefield.Errorf(corefield.ErrField, "Attempt to create a field '%s' without an entity_type.", phparray.ScalarString(values.Value("field_name")))
		}
	}
	if !phparray.ToBool(values.Value("bundle")) {
		return nil, corefield.Errorf(corefield.ErrField, "Attempt to create a field '%s' without a bundle.", phparray.ScalarString(values.Value("field_name")))
	}
	if entityTypeID == "" {
		entityTypeID = "field_config"
	}
	f := &FieldConfig{}
	if d, ok := values.Value("deleted").(bool); ok {
		f.deleted = d
	}
	values.Delete("deleted")
	f.InitFieldConfig(f, nil, values, entityTypeID, s)
	return f, nil
}

// PostClone keeps the copy's outermost value.
func (f *FieldConfig) PostClone() { f.FieldConfigBase.PostClone() }

// PostCreate is postCreate(): the field storage must exist; the label defaults to the
// field name.
func (f *FieldConfig) PostCreate(ctx context.Context, storage coreentity.StorageInterface) error {
	if _, err := f.LoadFieldStorageDefinition(ctx); err != nil {
		return err
	}
	if err := f.FieldConfigBase.PostCreate(ctx, storage); err != nil {
		return err
	}
	if !phparray.ToBool(f.Property("label")) {
		f.SetProperty("label", f.Name())
	}
	return nil
}

func (f *FieldConfig) definitionListener() (*coreentity.FieldDefinitionListener, error) {
	l, ok := f.Services().Service(ServiceFieldDefinitionListener).(*coreentity.FieldDefinitionListener)
	if !ok {
		return nil, coreentity.Errorf(coreentity.ErrLogic, "no field_definition.listener service")
	}
	return l, nil
}

// PreSave is preSave(): settings are completed and the field definition listener is told.
func (f *FieldConfig) PreSave(ctx context.Context, storage coreentity.StorageInterface) error {
	sd, err := f.LoadFieldStorageDefinition(ctx)
	if err != nil {
		return err
	}
	if m := f.FieldTypeManager(); m != nil {
		f.SetProperty("settings", fieldentity.MergeSettings(f.OwnSettings(), m.DefaultFieldSettings(sd.Type())))
	}
	l, err := f.definitionListener()
	if err != nil {
		return err
	}
	if f.IsNew() {
		if err := l.OnFieldDefinitionCreate(ctx, f.FieldDefinition()); err != nil {
			return err
		}
	} else {
		original, _ := f.Original().(*FieldConfig)
		if original == nil {
			return coreentity.Errorf(coreentity.ErrLogic, "the original field %s is not set", coreentity.ToString(f.ID()))
		}
		if f.TargetEntityTypeID() != original.TargetEntityTypeID() {
			return corefield.Errorf(corefield.ErrField, "Cannot change an existing field's entity_type.")
		}
		if f.TargetBundle() != original.TargetBundle() {
			return corefield.Errorf(corefield.ErrField, "Cannot change an existing field's bundle.")
		}
		osd, err := original.LoadFieldStorageDefinition(ctx)
		if err != nil {
			return err
		}
		if sd.(*FieldStorageConfig).UUID() != osd.(*FieldStorageConfig).UUID() {
			return corefield.Errorf(corefield.ErrField, "Cannot change an existing field's storage.")
		}
		if err := l.OnFieldDefinitionUpdate(ctx, f.FieldDefinition(), original.FieldDefinition()); err != nil {
			return err
		}
	}
	return f.ConfigEntityBase.PreSave(ctx, storage)
}

// CalculateDependencies is calculateDependencies(): the field storage is a config
// dependency.
func (f *FieldConfig) CalculateDependencies(ctx context.Context) (cfgentity.ConfigEntityInterface, error) {
	if _, err := f.FieldConfigBase.CalculateDependencies(ctx); err != nil {
		return nil, err
	}
	sd, err := f.LoadFieldStorageDefinition(ctx)
	if err != nil {
		return nil, err
	}
	f.AddDependency("config", sd.(*FieldStorageConfig).ConfigDependencyName())
	return f, nil
}

// fieldConfigPreDelete is FieldConfig::preDelete(): fields with data are kept as deleted
// until their data is purged.
func fieldConfigPreDelete(ctx context.Context, storage coreentity.StorageInterface, entities []coreentity.EntityInterface) error {
	if err := cfgentity.ConfigEntityPreDelete(ctx, storage, entities); err != nil {
		return err
	}
	for _, e := range entities {
		fc, ok := e.(*FieldConfig)
		if !ok || fc.deleted {
			continue
		}
		s := fc.Services()
		target, err := s.EntityTypeManager.Storage(fc.TargetEntityTypeID())
		if err != nil {
			return err
		}
		counter, ok := target.(FieldDataCounter)
		if !ok {
			continue
		}
		sd, err := fc.LoadFieldStorageDefinition(ctx)
		if err != nil {
			return err
		}
		n, err := counter.CountFieldData(ctx, sd, true)
		if err != nil {
			return err
		}
		if n == 0 {
			continue
		}
		repo, ok := s.Service(ServiceDeletedFieldsRepository).(DeletedFieldsRepository)
		if !ok {
			return coreentity.Errorf(coreentity.ErrLogic, "no entity_field.deleted_fields_repository service")
		}
		clone := coreentity.Clone(fc).(*FieldConfig)
		clone.deleted = true
		clone.SetFieldStorage(nil)
		if err := repo.AddFieldDefinition(ctx, clone.FieldDefinition()); err != nil {
			return err
		}
	}
	return nil
}

// fieldConfigPostDelete is FieldConfig::postDelete(): field storages left without fields
// are deleted.
func fieldConfigPostDelete(ctx context.Context, storage coreentity.StorageInterface, entities []coreentity.EntityInterface) error {
	if err := fieldentity.FieldConfigPostDelete(ctx, storage, entities); err != nil {
		return err
	}
	if len(entities) == 0 {
		return nil
	}
	if ce, ok := entities[0].(cfgentity.ConfigEntityInterface); ok && ce.IsSyncing() {
		return nil
	}
	var toDelete []coreentity.EntityInterface
	seen := map[string]bool{}
	for _, e := range entities {
		fc, ok := e.(*FieldConfig)
		if !ok || fc.deleted || fc.IsUninstalling() {
			continue
		}
		sd, err := fc.LoadFieldStorageDefinition(ctx)
		if err != nil {
			return err
		}
		fs := sd.(*FieldStorageConfig)
		deletable, err := fs.IsDeletable(ctx)
		if err != nil {
			return err
		}
		if deletable && !seen[fs.UUID()] {
			seen[fs.UUID()] = true
			toDelete = append(toDelete, fs)
		}
	}
	if len(toDelete) == 0 {
		return nil
	}
	s, err := entities[0].EntityBase().Services().EntityTypeManager.Storage("field_storage_config")
	if err != nil {
		return err
	}
	return s.Delete(ctx, toDelete)
}

// IsDeleted is isDeleted().
func (f *FieldConfig) IsDeleted() bool { return f.deleted }

// FieldStorageDefinition is getFieldStorageDefinition(); nil when the storage does not exist
// (LoadFieldStorageDefinition reports why). adapt: PHP reads it without a context; Gopal
// uses context.Background() the first time, when no caller has loaded it yet.
func (f *FieldConfig) FieldStorageDefinition() corefield.FieldStorageDefinitionInterface {
	sd, _ := f.LoadFieldStorageDefinition(context.Background())
	if sd == nil {
		return nil
	}
	return sd
}

// LoadFieldStorageDefinition is getFieldStorageDefinition() with its FieldException: the
// entity type's field storage of the field's name, else a deleted one.
func (f *FieldConfig) LoadFieldStorageDefinition(ctx context.Context) (corefield.FieldStorageDefinitionInterface, error) {
	if cached := f.CachedFieldStorage(); cached != nil {
		return cached, nil
	}
	var sd corefield.FieldStorageDefinitionInterface
	fm, ok := f.Services().Service(ServiceEntityFieldManager).(fieldMapper)
	if !ok {
		return nil, coreentity.Errorf(coreentity.ErrLogic, "no entity_field.manager service")
	}
	defs, err := fm.FieldStorageDefinitions(ctx, f.TargetEntityTypeID())
	if err != nil {
		return nil, err
	}
	if d, ok := defs.Value(f.Name()).(corefield.FieldStorageDefinitionInterface); ok {
		sd = d
	} else if f.deleted {
		if repo, ok := f.Services().Service(ServiceDeletedFieldsRepository).(DeletedFieldsRepository); ok {
			deleted, err := repo.FieldStorageDefinitions(ctx)
			if err != nil {
				return nil, err
			}
			for _, v := range deleted.Values() {
				if d, ok := v.(corefield.FieldStorageDefinitionInterface); ok && d.Name() == f.Name() {
					sd = d
				}
			}
		}
	}
	if sd == nil {
		return nil, corefield.Errorf(corefield.ErrField, "Attempted to create, modify or delete an instance of field with name %s on entity type %s when the field storage does not exist.", f.Name(), f.TargetEntityTypeID())
	}
	if _, ok := sd.(*FieldStorageConfig); !ok {
		return nil, corefield.Errorf(corefield.ErrField, "Attempted to create, modify or delete a configurable field of non-configurable field storage %s.", f.Name())
	}
	f.SetFieldStorage(sd)
	return sd, nil
}

// DeletedRecord is the deleted fields repository record: the exported properties with the
// UUID, the deleted flag and the field storage's unique identifier.
func (f *FieldConfig) DeletedRecord() (string, *phparray.Array) {
	record, _ := f.ToArray()
	if record == nil {
		record = phparray.New()
	}
	record.Set("uuid", f.UUID())
	record.Set("deleted", f.deleted)
	// The storage is looked up without keeping it: a deleted field's storage may be
	// deleted after it (PHP's clone has no fieldStorage and finds the deleted one later).
	cached := f.CachedFieldStorage()
	if sd := f.FieldStorageDefinition(); sd != nil {
		record.Set("field_storage_uuid", sd.UniqueStorageIdentifier())
	}
	f.SetFieldStorage(cached)
	return ClassFieldConfig, record
}

// LoadFieldConfigByName is FieldConfig::loadByName().
func LoadFieldConfigByName(ctx context.Context, m coreentity.EntityTypeManagerInterface, entityTypeID, bundle, fieldName string) (*FieldConfig, error) {
	storage, err := m.Storage("field_config")
	if err != nil {
		return nil, err
	}
	e, err := storage.Load(ctx, entityTypeID+"."+bundle+"."+fieldName)
	if err != nil || e == nil {
		return nil, err
	}
	return e.(*FieldConfig), nil
}
