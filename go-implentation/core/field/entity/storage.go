package entity

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	cfgentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
)

// FieldConfigStorageBase is Drupal\Core\Field\FieldConfigStorageBase: field settings are
// converted between their runtime and config forms by the field type's item class.
type FieldConfigStorageBase struct {
	cfgentity.ConfigEntityStorage
	FieldTypes field.FieldTypePluginManagerInterface
}

var _ cfgentity.StorageRecordMapper = (*FieldConfigStorageBase)(nil)

// InitFieldConfigStorage is the constructor for the outermost storage this.
func (s *FieldConfigStorageBase) InitFieldConfigStorage(this coreentity.StorageImplementation, et coreentity.EntityTypeInterface, services *coreentity.Services) error {
	cf, mc, err := cfgentity.ConfigStorageServices(services)
	if err != nil {
		return err
	}
	s.FieldTypes, _ = services.Service(ServiceFieldTypeManager).(field.FieldTypePluginManagerInterface)
	s.InitConfigStorage(this, et, cf, services.UUID, services.LanguageManager, mc, services)
	return nil
}

// settingsClass is the item class of a record's field type.
func (s *FieldConfigStorageBase) settingsClass(fieldType, configID string) (*field.Class, error) {
	c, err := itemClass(s.FieldTypes, fieldType)
	if err != nil {
		return nil, coreentity.Errorf(coreentity.ErrPluginNotFound, "Unable to determine class for field type '%s' found in the '%s' configuration", fieldType, configID)
	}
	return c, nil
}

// MapFromStorageRecords is mapFromStorageRecords(): settings come from their config form.
func (s *FieldConfigStorageBase) MapFromStorageRecords(records []*phparray.Array) ([]coreentity.EntityInterface, error) {
	out := make([]*phparray.Array, 0, len(records))
	for _, r := range records {
		r = r.Copy()
		c, err := s.settingsClass(phparray.ScalarString(r.Value("field_type")), s.Prefix()+phparray.ScalarString(r.Value("id")))
		if err != nil {
			return nil, err
		}
		settings, _ := r.Value("settings").(*phparray.Array)
		if settings == nil {
			settings = phparray.New()
		}
		r.Set("settings", c.FieldSettingsFromConfigData(settings))
		out = append(out, r)
	}
	return s.ConfigEntityStorage.MapFromStorageRecords(out)
}

// MapToStorageRecord is mapToStorageRecord(): settings take their config form.
func (s *FieldConfigStorageBase) MapToStorageRecord(e coreentity.EntityInterface) (*phparray.Array, error) {
	record, err := s.ConfigEntityStorage.MapToStorageRecord(e)
	if err != nil {
		return nil, err
	}
	c, err := itemClass(s.FieldTypes, phparray.ScalarString(record.Value("field_type")))
	if err != nil {
		return nil, err
	}
	settings, _ := record.Value("settings").(*phparray.Array)
	if settings == nil {
		settings = phparray.New()
	}
	record.Set("settings", c.FieldSettingsToConfigData(settings))
	return record, nil
}

// BaseFieldOverrideStorage is Drupal\Core\Field\BaseFieldOverrideStorage.
type BaseFieldOverrideStorage struct {
	FieldConfigStorageBase
}

// NewBaseFieldOverrideStorage is BaseFieldOverrideStorage::createInstance().
func NewBaseFieldOverrideStorage(services *coreentity.Services, et coreentity.EntityTypeInterface) (*BaseFieldOverrideStorage, error) {
	s := &BaseFieldOverrideStorage{}
	if err := s.InitFieldConfigStorage(s, et, services); err != nil {
		return nil, err
	}
	return s, nil
}
