package entity

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	cfgentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
)

func init() {
	coreentity.RegisterClass(coreentity.Class{Name: ClassFieldConfigBase, Parent: cfgentity.ClassConfigEntityBase, Abstract: true,
		Interfaces: []string{InterfaceFieldConfigInterface, `Drupal\Core\Field\FieldDefinitionInterface`}})
	coreentity.RegisterClass(coreentity.Class{Name: ClassBaseFieldOverride, Parent: ClassFieldConfigBase,
		NewErr: func(values *phparray.Array, entityTypeID string, s *coreentity.Services) (coreentity.EntityInterface, error) {
			return NewBaseFieldOverride(values, entityTypeID, s)
		},
		Static: &coreentity.StaticMethods{PostDeleteCtx: baseFieldOverridePostDelete},
	})
	coreentity.RegisterClass(coreentity.Class{Name: ClassFieldConfigStorageBase, Parent: cfgentity.ClassConfigEntityStorage, Abstract: true})
	coreentity.RegisterClass(coreentity.Class{Name: ClassBaseFieldOverrideStorage, Parent: ClassFieldConfigStorageBase,
		Handler: func(s *coreentity.Services, et coreentity.EntityTypeInterface) (any, error) {
			return NewBaseFieldOverrideStorage(s, et)
		},
	})
}

// BaseFieldOverrideEntityType is the base_field_override entity type (the
// #[ConfigEntityType] attribute of BaseFieldOverride).
func BaseFieldOverrideEntityType() (*cfgentity.ConfigEntityType, error) {
	return cfgentity.NewConfigEntityType(phparray.Of(
		"id", "base_field_override",
		"class", ClassBaseFieldOverride,
		"provider", "core",
		"label", "Base field override",
		"config_prefix", "base_field_override",
		"entity_keys", phparray.Of("id", "id", "label", "label", "uuid", "uuid", "langcode", "langcode", "status", "status"),
		"handlers", phparray.Of("storage", ClassBaseFieldOverrideStorage),
		"constraints", phparray.Of("ImmutableProperties", phparray.Of("properties", phparray.List("id", "entity_type", "bundle", "field_name", "field_type"))),
		"config_export", phparray.List("id", "field_name", "entity_type", "bundle", "label", "description", "required",
			"translatable", "default_value", "default_value_callback", "settings", "field_type"),
	))
}

// BaseFieldOverride is Drupal\Core\Field\Entity\BaseFieldOverride: the configurable
// overrides of a base field on one bundle.
type BaseFieldOverride struct {
	FieldConfigBase
	baseFieldDefinition field.FieldDefinitionInterface
}

// NewBaseFieldOverride is `new BaseFieldOverride($values, $entity_type)`: values need a
// field_name, an entity_type and a bundle. A "baseFieldDefinition" value is the overridden
// base field definition.
func NewBaseFieldOverride(values *phparray.Array, entityTypeID string, s *coreentity.Services) (*BaseFieldOverride, error) {
	if values == nil {
		values = phparray.New()
	}
	if !phparray.ToBool(values.Value("field_name")) {
		return nil, field.Errorf(field.ErrField, "Attempt to create a base field bundle override of a field without a field_name")
	}
	name := phparray.ScalarString(values.Value("field_name"))
	if !phparray.ToBool(values.Value("entity_type")) {
		return nil, field.Errorf(field.ErrField, "Attempt to create a base field bundle override of field %s without an entity_type", name)
	}
	if !phparray.ToBool(values.Value("bundle")) {
		return nil, field.Errorf(field.ErrField, "Attempt to create a base field bundle override of field %s without a bundle", name)
	}
	if entityTypeID == "" {
		entityTypeID = "base_field_override"
	}
	o := &BaseFieldOverride{}
	values = values.Copy()
	if d, ok := values.Value("baseFieldDefinition").(field.FieldDefinitionInterface); ok {
		o.baseFieldDefinition = d
	}
	values.Delete("baseFieldDefinition")
	o.InitFieldConfig(o, nil, values, entityTypeID, s)
	return o, nil
}

// CreateFromBaseFieldDefinition is BaseFieldOverride::createFromBaseFieldDefinition().
func CreateFromBaseFieldDefinition(ctx context.Context, m coreentity.EntityTypeManagerInterface, base *field.BaseFieldDefinition, bundle string) (*BaseFieldOverride, error) {
	values := base.ToArray().Copy()
	values.Set("field_name", base.Name())
	values.Set("entity_type", base.TargetEntityTypeID())
	values.Set("bundle", bundle)
	values.Set("baseFieldDefinition", base)
	storage, err := m.Storage("base_field_override")
	if err != nil {
		return nil, err
	}
	e, err := storage.Create(ctx, values)
	if err != nil {
		return nil, err
	}
	return e.(*BaseFieldOverride), nil
}

// LoadBaseFieldOverrideByName is BaseFieldOverride::loadByName().
func LoadBaseFieldOverrideByName(ctx context.Context, m coreentity.EntityTypeManagerInterface, entityTypeID, bundle, fieldName string) (*BaseFieldOverride, error) {
	storage, err := m.Storage("base_field_override")
	if err != nil {
		return nil, err
	}
	e, err := storage.Load(ctx, entityTypeID+"."+bundle+"."+fieldName)
	if err != nil || e == nil {
		return nil, err
	}
	return e.(*BaseFieldOverride), nil
}

// BaseFieldDefinition is getBaseFieldDefinition(): the entity type's base field of the
// same name. adapt: PHP reads it from the entity field manager without a context; Gopal
// passes context.Background() since base field definitions come from code.
func (o *BaseFieldOverride) BaseFieldDefinition() field.FieldDefinitionInterface {
	if o.baseFieldDefinition == nil {
		fm, ok := o.Services().Service(ServiceEntityFieldManager).(interface {
			BaseFieldDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error)
		})
		if !ok {
			return nil
		}
		fields, err := fm.BaseFieldDefinitions(context.Background(), o.TargetEntityTypeID())
		if err != nil || fields == nil {
			return nil
		}
		o.baseFieldDefinition, _ = fields.Value(o.Name()).(field.FieldDefinitionInterface)
	}
	return o.baseFieldDefinition
}

// PostClone keeps the copy's outermost value.
func (o *BaseFieldOverride) PostClone() { o.FieldConfigBase.PostClone() }

// FieldStorageDefinition is getFieldStorageDefinition(): the base field's.
func (o *BaseFieldOverride) FieldStorageDefinition() field.FieldStorageDefinitionInterface {
	if b := o.BaseFieldDefinition(); b != nil {
		return b.FieldStorageDefinition()
	}
	return nil
}

// IsDisplayConfigurable is isDisplayConfigurable(): the base field's.
func (o *BaseFieldOverride) IsDisplayConfigurable(context string) bool {
	if b := o.BaseFieldDefinition(); b != nil {
		return b.IsDisplayConfigurable(context)
	}
	return false
}

// DisplayOptions is getDisplayOptions(): the base field's.
func (o *BaseFieldOverride) DisplayOptions(context string) *phparray.Array {
	if b := o.BaseFieldDefinition(); b != nil {
		return b.DisplayOptions(context)
	}
	return nil
}

// IsReadOnly is isReadOnly(): the base field's.
func (o *BaseFieldOverride) IsReadOnly() bool {
	b := o.BaseFieldDefinition()
	return b != nil && b.IsReadOnly()
}

// IsComputed is isComputed(): the base field's.
func (o *BaseFieldOverride) IsComputed() bool {
	b := o.BaseFieldDefinition()
	return b != nil && b.IsComputed()
}

// IsInternal is isInternal(): the base field's.
func (o *BaseFieldOverride) IsInternal() bool {
	b := o.BaseFieldDefinition()
	return b != nil && b.IsInternal()
}

// Class is getClass(): the base field's.
func (o *BaseFieldOverride) Class() string {
	if b := o.BaseFieldDefinition(); b != nil {
		return b.Class()
	}
	return o.FieldConfigBase.Class()
}

// UniqueIdentifier is getUniqueIdentifier(): the base field's.
func (o *BaseFieldOverride) UniqueIdentifier() string {
	if b := o.BaseFieldDefinition(); b != nil {
		return b.UniqueIdentifier()
	}
	return ""
}

// PreSave is preSave(): settings are completed, and the target entity type's storage is
// told about the changed definition.
func (o *BaseFieldOverride) PreSave(ctx context.Context, storage coreentity.StorageInterface) error {
	if m := o.FieldTypeManager(); m != nil {
		o.SetProperty("settings", MergeSettings(o.OwnSettings(), m.DefaultFieldSettings(o.Type())))
	}
	if err := o.ConfigEntityBase.PreSave(ctx, storage); err != nil {
		return err
	}
	var previous field.FieldDefinitionInterface
	if o.IsNew() {
		previous = o.BaseFieldDefinition()
	} else {
		original, _ := o.Original().(*BaseFieldOverride)
		if original != nil {
			if o.TargetEntityTypeID() != original.TargetEntityTypeID() {
				return field.Errorf(field.ErrField, "Cannot change the entity_type of an existing base field bundle override (entity type:%s, bundle:%s, field name: %s)", o.TargetEntityTypeID(), original.TargetBundle(), o.Name())
			}
			if o.TargetBundle() != original.TargetBundle() {
				return field.Errorf(field.ErrField, "Cannot change the bundle of an existing base field bundle override (entity type:%s, bundle:%s, field name: %s)", o.TargetEntityTypeID(), original.TargetBundle(), o.Name())
			}
			previous = original.FieldDefinition()
		}
	}
	return notifyDefinitionUpdate(ctx, o, o.FieldDefinition(), previous)
}

// notifyDefinitionUpdate is getStorage($target)->onFieldDefinitionUpdate($definition,
// $original).
func notifyDefinitionUpdate(ctx context.Context, e FieldConfigInterface, d, original field.FieldDefinitionInterface) error {
	m := e.EntityBase().Services().EntityTypeManager
	if m == nil {
		return nil
	}
	storage, err := m.Storage(e.TargetEntityTypeID())
	if err != nil {
		return err
	}
	if l, ok := storage.(coreentity.FieldDefinitionUpdateListener); ok {
		return l.OnFieldDefinitionUpdate(ctx, d, original)
	}
	return nil
}

// baseFieldOverridePostDelete is BaseFieldOverride::postDelete(): the storages are told
// that the fields return to their base definitions.
func baseFieldOverridePostDelete(ctx context.Context, _ coreentity.StorageInterface, entities []coreentity.EntityInterface) error {
	if len(entities) == 0 {
		return nil
	}
	s := entities[0].EntityBase().Services()
	if fm, ok := s.Service(ServiceEntityFieldManager).(coreentity.FieldDefinitionsClearer); ok {
		if err := fm.ClearCachedFieldDefinitions(ctx); err != nil {
			return err
		}
	}
	for _, e := range entities {
		o, ok := e.(*BaseFieldOverride)
		if !ok {
			continue
		}
		if err := notifyDefinitionUpdate(ctx, o, o.BaseFieldDefinition(), o.FieldDefinition()); err != nil {
			return err
		}
	}
	return nil
}
