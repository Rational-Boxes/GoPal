package field

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	cfgentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	entitysql "github.com/Rational-Boxes/GoPal/go-implentation/core/entity/sql"
	corefield "github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	fieldentity "github.com/Rational-Boxes/GoPal/go-implentation/core/field/entity"
)

func init() {
	coreentity.RegisterClass(coreentity.Class{Name: ClassFieldStorageConfig, Parent: cfgentity.ClassConfigEntityBase,
		Interfaces: []string{InterfaceFieldStorageConfigInterface, `Drupal\Core\Field\FieldStorageDefinitionInterface`},
		NewErr: func(values *phparray.Array, entityTypeID string, s *coreentity.Services) (coreentity.EntityInterface, error) {
			return NewFieldStorageConfig(values, entityTypeID, s)
		},
		Static: &coreentity.StaticMethods{PreDeleteCtx: fieldStorageConfigPreDelete, PostDeleteCtx: fieldStorageConfigPostDelete},
	})
	coreentity.RegisterClass(coreentity.Class{Name: ClassFieldConfig, Parent: fieldentity.ClassFieldConfigBase,
		NewErr: func(values *phparray.Array, entityTypeID string, s *coreentity.Services) (coreentity.EntityInterface, error) {
			return NewFieldConfig(values, entityTypeID, s)
		},
		Static: &coreentity.StaticMethods{PreDeleteCtx: fieldConfigPreDelete, PostDeleteCtx: fieldConfigPostDelete},
	})
	coreentity.RegisterClass(coreentity.Class{Name: ClassFieldStorageConfigStorage, Parent: cfgentity.ClassConfigEntityStorage,
		Handler: func(s *coreentity.Services, et coreentity.EntityTypeInterface) (any, error) {
			return NewFieldStorageConfigStorage(s, et)
		},
	})
	coreentity.RegisterClass(coreentity.Class{Name: ClassFieldConfigStorage, Parent: fieldentity.ClassFieldConfigStorageBase,
		Handler: func(s *coreentity.Services, et coreentity.EntityTypeInterface) (any, error) {
			return NewFieldConfigStorage(s, et)
		},
	})
	entitysql.RegisterDeletedDefinitionCodec(ClassFieldStorageConfig, decodeFieldStorageConfig)
	entitysql.RegisterDeletedDefinitionCodec(ClassFieldConfig, decodeFieldConfig)
}

// decodeFieldStorageConfig restores a deleted field storage from its record.
func decodeFieldStorageConfig(r *entitysql.DeletedFieldsRepository, record *phparray.Array) (any, error) {
	fs, err := NewFieldStorageConfig(record, "field_storage_config", r.Services)
	if err != nil {
		return nil, err
	}
	fs.SetClass(ClassFieldStorageConfig)
	return fs, nil
}

// decodeFieldConfig restores a deleted field from its record; its storage is the deleted
// storage with the recorded identifier, when there is one.
func decodeFieldConfig(r *entitysql.DeletedFieldsRepository, record *phparray.Array) (any, error) {
	storageID := phparray.ScalarString(record.Value("field_storage_uuid"))
	record.Delete("field_storage_uuid")
	fc, err := NewFieldConfig(record, "field_config", r.Services)
	if err != nil {
		return nil, err
	}
	fc.SetClass(ClassFieldConfig)
	if storageID != "" {
		storages, err := r.FieldStorageDefinitions(context.Background())
		if err != nil {
			return nil, err
		}
		if sd, ok := storages.Value(storageID).(*FieldStorageConfig); ok {
			fc.SetFieldStorage(sd)
		}
	}
	return fc, nil
}

// fieldTypeClass is $this->fieldTypeManager->getPluginClass($type) with its static
// methods.
func fieldTypeClass(m corefield.FieldTypePluginManagerInterface, fieldType, configID string) (*corefield.Class, error) {
	if m != nil {
		if def, err := m.Definition(fieldType, false); err == nil && def != nil {
			if c := corefield.LookupClass(phparray.ScalarString(def.Value("class"))); c != nil {
				return c, nil
			}
		}
	}
	return nil, coreentity.Errorf(coreentity.ErrPluginNotFound, "Unable to determine class for field type '%s' found in the '%s' configuration", fieldType, configID)
}

// FieldStorageConfigStorage is Drupal\field\FieldStorageConfigStorage.
type FieldStorageConfigStorage struct {
	cfgentity.ConfigEntityStorage
	fieldTypes corefield.FieldTypePluginManagerInterface
	deleted    DeletedFieldsRepository
}

var _ cfgentity.StorageRecordMapper = (*FieldStorageConfigStorage)(nil)

// NewFieldStorageConfigStorage is FieldStorageConfigStorage::createInstance().
func NewFieldStorageConfigStorage(services *coreentity.Services, et coreentity.EntityTypeInterface) (*FieldStorageConfigStorage, error) {
	cf, mc, err := cfgentity.ConfigStorageServices(services)
	if err != nil {
		return nil, err
	}
	s := &FieldStorageConfigStorage{}
	s.fieldTypes, _ = services.Service(ServiceFieldTypeManager).(corefield.FieldTypePluginManagerInterface)
	s.deleted, _ = services.Service(ServiceDeletedFieldsRepository).(DeletedFieldsRepository)
	s.InitConfigStorage(s, et, cf, services.UUID, services.LanguageManager, mc, services)
	return s, nil
}

// MapFromStorageRecords is mapFromStorageRecords(): storage settings come from their
// config form.
func (s *FieldStorageConfigStorage) MapFromStorageRecords(records []*phparray.Array) ([]coreentity.EntityInterface, error) {
	out := make([]*phparray.Array, 0, len(records))
	for _, r := range records {
		r = r.Copy()
		c, err := fieldTypeClass(s.fieldTypes, phparray.ScalarString(r.Value("type")), s.Prefix()+phparray.ScalarString(r.Value("id")))
		if err != nil {
			return nil, err
		}
		settings, _ := r.Value("settings").(*phparray.Array)
		if settings == nil {
			settings = phparray.New()
		}
		r.Set("settings", c.StorageSettingsFromConfigData(settings))
		out = append(out, r)
	}
	return s.ConfigEntityStorage.MapFromStorageRecords(out)
}

// MapToStorageRecord is mapToStorageRecord(): storage settings take their config form.
func (s *FieldStorageConfigStorage) MapToStorageRecord(e coreentity.EntityInterface) (*phparray.Array, error) {
	record, err := s.ConfigEntityStorage.MapToStorageRecord(e)
	if err != nil {
		return nil, err
	}
	c, err := fieldTypeClass(s.fieldTypes, phparray.ScalarString(record.Value("type")), s.Prefix()+phparray.ScalarString(record.Value("id")))
	if err != nil {
		return nil, err
	}
	settings, _ := record.Value("settings").(*phparray.Array)
	if settings == nil {
		settings = phparray.New()
	}
	record.Set("settings", c.StorageSettingsToConfigData(settings))
	return record, nil
}

// LoadByProperties is loadByProperties(): "include_deleted" adds the deleted storages (keyed
// by UUID); "deleted" selects them.
func (s *FieldStorageConfigStorage) LoadByProperties(ctx context.Context, values *phparray.Array) ([]coreentity.EntityInterface, error) {
	conditions := phparray.New()
	if values != nil {
		conditions = values.Copy()
	}
	includeDeleted := phparray.ToBool(conditions.Value("include_deleted"))
	conditions.Delete("include_deleted")
	var storages []coreentity.EntityInterface
	if !phparray.ToBool(conditions.Value("deleted")) {
		var ids []any
		if conditions.Value("entity_type") != nil && conditions.Value("field_name") != nil {
			ids = []any{phparray.ScalarString(conditions.Value("entity_type")) + "." + phparray.ScalarString(conditions.Value("field_name"))}
		}
		loaded, err := s.LoadMultiple(ctx, ids)
		if err != nil {
			return nil, err
		}
		storages = loaded
	}
	if includeDeleted || phparray.ToBool(conditions.Value("deleted")) {
		if s.deleted != nil {
			deleted, err := s.deleted.FieldStorageDefinitions(ctx)
			if err != nil {
				return nil, err
			}
			for _, v := range deleted.Values() {
				if fs, ok := v.(*FieldStorageConfig); ok {
					storages = append(storages, fs)
				}
			}
		}
	}
	var out []coreentity.EntityInterface
	for _, e := range storages {
		fs := e.(*FieldStorageConfig)
		match := true
		for k, v := range conditions.All() {
			key := phparray.ScalarString(k)
			var checked any
			if key == "deleted" {
				checked = fs.IsDeleted()
			} else {
				checked = fs.Get(key)
			}
			if !phparray.LooseEqual(checked, v) {
				match = false
				break
			}
		}
		if match {
			out = append(out, fs)
		}
	}
	return out, nil
}

// FieldConfigStorage is Drupal\field\FieldConfigStorage.
type FieldConfigStorage struct {
	fieldentity.FieldConfigStorageBase
	deleted DeletedFieldsRepository
}

// NewFieldConfigStorage is FieldConfigStorage::createInstance().
func NewFieldConfigStorage(services *coreentity.Services, et coreentity.EntityTypeInterface) (*FieldConfigStorage, error) {
	s := &FieldConfigStorage{}
	s.deleted, _ = services.Service(ServiceDeletedFieldsRepository).(DeletedFieldsRepository)
	if err := s.InitFieldConfigStorage(s, et, services); err != nil {
		return nil, err
	}
	return s, nil
}

// ImportDelete is importDelete(): a field whose old configuration is gone (deleted with its
// storage) needs nothing.
func (s *FieldConfigStorage) ImportDelete(ctx context.Context, name string, newConfig, oldConfig *config.Config) error {
	if oldConfig == nil || !phparray.ToBool(oldConfig.Get("")) {
		return nil
	}
	return s.FieldConfigStorageBase.ImportDelete(ctx, name, newConfig, oldConfig)
}

// LoadByProperties is loadByProperties(): conditions on field_name, field_id,
// field_storage_uuid, uuid and deleted read the field and its storage; "include_deleted"
// adds the deleted fields (keyed by UUID).
func (s *FieldConfigStorage) LoadByProperties(ctx context.Context, values *phparray.Array) ([]coreentity.EntityInterface, error) {
	conditions := phparray.New()
	if values != nil {
		conditions = values.Copy()
	}
	includeDeleted := phparray.ToBool(conditions.Value("include_deleted"))
	conditions.Delete("include_deleted")
	var fields []*FieldConfig
	if !phparray.ToBool(conditions.Value("deleted")) {
		var ids []any
		if conditions.Value("entity_type") != nil && conditions.Value("bundle") != nil && conditions.Value("field_name") != nil {
			ids = []any{phparray.ScalarString(conditions.Value("entity_type")) + "." + phparray.ScalarString(conditions.Value("bundle")) + "." + phparray.ScalarString(conditions.Value("field_name"))}
		}
		loaded, err := s.LoadMultiple(ctx, ids)
		if err != nil {
			return nil, err
		}
		for _, e := range loaded {
			fields = append(fields, e.(*FieldConfig))
		}
	}
	if includeDeleted || phparray.ToBool(conditions.Value("deleted")) {
		if s.deleted != nil {
			deleted, err := s.deleted.FieldDefinitions(ctx, "")
			if err != nil {
				return nil, err
			}
			for _, v := range deleted.Values() {
				if fc, ok := fieldentity.FieldConfigOf(v).(*FieldConfig); ok {
					fields = append(fields, fc)
				}
			}
		}
	}
	var out []coreentity.EntityInterface
	for _, fc := range fields {
		sd, err := fc.LoadFieldStorageDefinition(ctx)
		if err != nil {
			return nil, err
		}
		fs := sd.(*FieldStorageConfig)
		match := true
		for k, v := range conditions.All() {
			var checked any
			switch key := phparray.ScalarString(k); key {
			case "field_name":
				checked = fs.Name()
			case "field_id", "field_storage_uuid":
				checked = fs.UUID()
			case "uuid":
				checked = fc.UUID()
			case "deleted":
				checked = fc.IsDeleted()
			default:
				checked = fc.Get(key)
			}
			if !phparray.LooseEqual(checked, v) {
				match = false
				break
			}
		}
		if match {
			out = append(out, fc)
		}
	}
	return out, nil
}
