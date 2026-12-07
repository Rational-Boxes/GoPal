// Package entity holds the config entity classes of Drupal\Core\Field (Drupal 11.4.14):
// FieldConfigBase, BaseFieldOverride, FieldConfigStorageBase and BaseFieldOverrideStorage.
// They extend ConfigEntityBase, and core/config/entity imports core/field, so they cannot
// live in core/field.
//
// A field config entity is also a field definition. Go cannot give one type both
// EntityInterface's ToArray() (*phparray.Array, error) and DataDefinitionInterface's
// ToArray() *phparray.Array, so the entity hands out its definition view, FieldDefinition():
// the same object seen as a field.FieldDefinitionInterface. Every other method is the
// entity's own.
package entity

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	cfgentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// Class names.
const (
	ClassFieldConfigBase          = `Drupal\Core\Field\FieldConfigBase`
	ClassBaseFieldOverride        = `Drupal\Core\Field\Entity\BaseFieldOverride`
	ClassFieldConfigStorageBase   = `Drupal\Core\Field\FieldConfigStorageBase`
	ClassBaseFieldOverrideStorage = `Drupal\Core\Field\BaseFieldOverrideStorage`
	// InterfaceFieldConfigInterface is Drupal\Core\Field\FieldConfigInterface.
	InterfaceFieldConfigInterface = `Drupal\Core\Field\FieldConfigInterface`
)

// Service IDs the field config classes read from the entity services (PHP's \Drupal).
const (
	ServiceFieldTypeManager           = "plugin.manager.field.field_type"
	ServiceEntityFieldManager         = "entity_field.manager"
	ServiceFieldDefinitionListener    = "field_definition.listener"
	ServiceFieldStorageDefinitionList = "field_storage_definition.listener"
)

// FieldConfigInterface is Drupal\Core\Field\FieldConfigInterface: a config entity that is
// a field definition (through FieldDefinition()).
type FieldConfigInterface interface {
	cfgentity.ConfigEntityInterface
	FieldConfig() *FieldConfigBase
	// FieldDefinition is the entity as a field definition.
	FieldDefinition() field.FieldDefinitionInterface

	Name() string
	Type() string
	TargetEntityTypeID() string
	TargetBundle() string
	Description() any
	IsTranslatable() bool
	Settings() *phparray.Array
	Setting(name string) any
	IsRequired() bool
	IsReadOnly() bool
	IsComputed() bool
	IsInternal() bool
	IsDeleted() bool
	Class() string
	DataType() string
	IsList() bool
	Constraints() *phparray.Array
	Constraint(name string) any
	ItemDefinition() typeddata.DataDefinitionInterface
	IsDisplayConfigurable(displayContext string) bool
	DisplayOptions(displayContext string) *phparray.Array
	DefaultValueLiteral() *phparray.Array
	DefaultValueCallback() any
	DefaultValue(entity field.FieldableEntity) (*phparray.Array, error)
	FieldStorageDefinition() field.FieldStorageDefinitionInterface
	UniqueIdentifier() string
	TypedDataManager() typeddata.ManagerInterface
	FieldTypeManager() field.FieldTypePluginManagerInterface
}

// FieldConfigDefinition is a field config entity seen as a field definition: its ToArray()
// is the entity's (PHP's single toArray()) without the error.
type FieldConfigDefinition struct {
	FieldConfigInterface
}

var _ field.FieldDefinitionInterface = (*FieldConfigDefinition)(nil)

// ToArray is toArray() (ConfigEntityBase's): nil when the entity type has no config_export.
func (d *FieldConfigDefinition) ToArray() *phparray.Array {
	a, _ := d.FieldConfigInterface.ToArray()
	return a
}

// DeletedRecord is the entity's deleted fields repository record, when it has one.
func (d *FieldConfigDefinition) DeletedRecord() (string, *phparray.Array) {
	if r, ok := d.FieldConfigInterface.(interface {
		DeletedRecord() (string, *phparray.Array)
	}); ok {
		return r.DeletedRecord()
	}
	return "", nil
}

// Entity returns the field config entity.
func (d *FieldConfigDefinition) Entity() FieldConfigInterface { return d.FieldConfigInterface }

// FieldConfigOf returns the field config entity behind a field definition, or nil.
func FieldConfigOf(d any) FieldConfigInterface {
	switch v := d.(type) {
	case *FieldConfigDefinition:
		return v.FieldConfigInterface
	case FieldConfigInterface:
		return v
	}
	return nil
}

// fieldTypeManager is plugin.manager.field.field_type as the field config classes use it.
type fieldTypeManager interface {
	field.FieldTypePluginManagerInterface
	PluginClass(fieldType string) (string, error)
}

// FieldConfigBase is Drupal\Core\Field\FieldConfigBase. Exported properties (field_name,
// field_type, entity_type, bundle, label, description, settings, required, translatable,
// default_value, default_value_callback) live in the property bag; the field storage, the
// item definition and the constraints are Go fields.
type FieldConfigBase struct {
	cfgentity.ConfigEntityBase

	fthis               FieldConfigInterface
	fieldStorage        field.FieldStorageDefinitionInterface
	itemDefinition      *field.FieldItemDataDefinition
	constraints         *phparray.Array
	propertyConstraints *phparray.Array
	view                *FieldConfigDefinition
}

// FieldConfigDefaults are FieldConfigBase's declared property defaults.
func FieldConfigDefaults() *phparray.Array {
	return phparray.Of("description", "", "settings", phparray.New(), "required", false, "translatable", true,
		"default_value", phparray.New(), "default_value_callback", "")
}

// InitFieldConfig is FieldConfigBase's constructor (ConfigEntityBase::__construct()) for
// the outermost value this. A "fieldStorage" value is taken as the field storage.
func (c *FieldConfigBase) InitFieldConfig(this FieldConfigInterface, defaults, values *phparray.Array, entityTypeID string, s *coreentity.Services) {
	c.fthis = this
	c.constraints = phparray.New()
	c.propertyConstraints = phparray.New()
	if values != nil {
		values = values.Copy()
		if fs, ok := values.Value("fieldStorage").(field.FieldStorageDefinitionInterface); ok {
			c.fieldStorage = fs
		}
		values.Delete("fieldStorage")
	}
	all := FieldConfigDefaults()
	if defaults != nil {
		for k, v := range defaults.All() {
			all.Set(k, v)
		}
	}
	c.InitConfig(this, all, values, entityTypeID, s)
}

// FieldConfig returns c.
func (c *FieldConfigBase) FieldConfig() *FieldConfigBase { return c }

// FieldThis returns the outermost field config entity.
func (c *FieldConfigBase) FieldThis() FieldConfigInterface { return c.fthis }

// PostClone keeps the copy's outermost value; the copy builds its own item definition.
func (c *FieldConfigBase) PostClone() {
	c.ConfigEntityBase.PostClone()
	if this, ok := c.This().(FieldConfigInterface); ok {
		c.fthis = this
	}
	c.view = nil
	c.itemDefinition = nil
	c.constraints = c.constraints.Copy()
	c.propertyConstraints = c.propertyConstraints.Copy()
}

// FieldDefinition is the entity as a field definition.
func (c *FieldConfigBase) FieldDefinition() field.FieldDefinitionInterface {
	if c.view == nil {
		c.view = &FieldConfigDefinition{c.fthis}
	}
	return c.view
}

// SetFieldStorage sets the cached field storage (PHP's $this->fieldStorage).
func (c *FieldConfigBase) SetFieldStorage(s field.FieldStorageDefinitionInterface) {
	c.fieldStorage = s
}

// CachedFieldStorage is $this->fieldStorage.
func (c *FieldConfigBase) CachedFieldStorage() field.FieldStorageDefinitionInterface {
	return c.fieldStorage
}

func (c *FieldConfigBase) str(name string) string { return coreentity.ToString(c.Property(name)) }

func (c *FieldConfigBase) arr(name string) *phparray.Array {
	a, ok := c.Property(name).(*phparray.Array)
	if !ok || a == nil {
		a = phparray.New()
		c.SetProperty(name, a)
	}
	return a
}

// FieldTypeManager is \Drupal::service('plugin.manager.field.field_type').
func (c *FieldConfigBase) FieldTypeManager() field.FieldTypePluginManagerInterface {
	m, _ := c.Services().Service(ServiceFieldTypeManager).(field.FieldTypePluginManagerInterface)
	return m
}

// TypedDataManager is \Drupal::typedDataManager().
func (c *FieldConfigBase) TypedDataManager() typeddata.ManagerInterface {
	if m, ok := c.Services().Service("typed_data_manager").(typeddata.ManagerInterface); ok {
		return m
	}
	if p, ok := c.FieldTypeManager().(interface {
		TypedDataManagerService() typeddata.TypedDataManagerInterface
	}); ok {
		m, _ := p.TypedDataManagerService().(typeddata.ManagerInterface)
		return m
	}
	return nil
}

// ID is id(): "{entity_type}.{bundle}.{field_name}".
func (c *FieldConfigBase) ID() any {
	return c.str("entity_type") + "." + c.str("bundle") + "." + c.str("field_name")
}

// Name is getName().
func (c *FieldConfigBase) Name() string { return c.str("field_name") }

// Type is getType().
func (c *FieldConfigBase) Type() string { return c.str("field_type") }

// TargetEntityTypeID is getTargetEntityTypeId().
func (c *FieldConfigBase) TargetEntityTypeID() string { return c.str("entity_type") }

// TargetBundle is getTargetBundle().
func (c *FieldConfigBase) TargetBundle() string { return c.str("bundle") }

// fieldTypeDefinition is the field type plugin definition.
func (c *FieldConfigBase) fieldTypeDefinition(fieldType string) (*phparray.Array, error) {
	m := c.FieldTypeManager()
	if m == nil {
		return nil, coreentity.Errorf(coreentity.ErrLogic, "no field type manager")
	}
	return m.Definition(fieldType, true)
}

// itemClass is the field type's item class with its static methods.
func itemClass(m field.FieldTypePluginManagerInterface, fieldType string) (*field.Class, error) {
	if m == nil {
		return nil, coreentity.Errorf(coreentity.ErrLogic, "no field type manager")
	}
	def, err := m.Definition(fieldType, true)
	if err != nil {
		return nil, err
	}
	c := field.LookupClass(phparray.ScalarString(def.Value("class")))
	if c == nil {
		return nil, coreentity.Errorf(coreentity.ErrLogic, `Class "%s" not found`, phparray.ScalarString(def.Value("class")))
	}
	return c, nil
}

// CalculateDependencies is calculateDependencies(): the field type's provider and
// dependencies, and the bundle's config dependency.
func (c *FieldConfigBase) CalculateDependencies(ctx context.Context) (cfgentity.ConfigEntityInterface, error) {
	if _, err := c.ConfigEntityBase.CalculateDependencies(ctx); err != nil {
		return nil, err
	}
	def, err := c.fieldTypeDefinition(c.fthis.Type())
	if err != nil {
		return nil, err
	}
	c.AddDependency("module", phparray.ScalarString(def.Value("provider")))
	if deps, ok := def.Value("config_dependencies").(*phparray.Array); ok {
		c.AddDependencies(deps)
	}
	class, err := itemClass(c.FieldTypeManager(), c.fthis.Type())
	if err != nil {
		return nil, err
	}
	if class.CalculateDependencies != nil {
		if deps := class.CalculateDependencies(c.FieldDefinition()); deps != nil {
			c.AddDependencies(deps)
		}
	}
	m := c.Services().EntityTypeManager
	if m == nil {
		return nil, coreentity.Errorf(coreentity.ErrLogic, "no entity type manager")
	}
	et, err := m.Definition(c.TargetEntityTypeID(), true)
	if err != nil {
		return nil, err
	}
	dep, err := et.BundleConfigDependency(ctx, c.TargetBundle())
	if err != nil {
		return nil, err
	}
	c.AddDependency(phparray.ScalarString(dep.Value("type")), phparray.ScalarString(dep.Value("name")))
	return c.fthis, nil
}

// OnDependencyRemoval is onDependencyRemoval(): the field type may fix the field.
func (c *FieldConfigBase) OnDependencyRemoval(ctx context.Context, dependencies *phparray.Array) (bool, error) {
	changed, err := c.ConfigEntityBase.OnDependencyRemoval(ctx, dependencies)
	if err != nil {
		return false, err
	}
	class, err := itemClass(c.FieldTypeManager(), c.fthis.Type())
	if err != nil {
		return false, err
	}
	if class.OnDependencyRemoval != nil && class.OnDependencyRemoval(c.FieldDefinition(), dependencies) {
		changed = true
	}
	return changed, nil
}

// PostCreate is postCreate(): field_type is denormalized from the field storage and the
// settings are completed with the field type's defaults.
func (c *FieldConfigBase) PostCreate(ctx context.Context, storage coreentity.StorageInterface) error {
	if err := c.ConfigEntityBase.PostCreate(ctx, storage); err != nil {
		return err
	}
	if c.str("field_type") == "" {
		fs := c.fthis.FieldStorageDefinition()
		if fs == nil {
			return field.Errorf(field.ErrField, "Attempted to create, modify or delete an instance of field with name %s on entity type %s when the field storage does not exist.", c.Name(), c.TargetEntityTypeID())
		}
		c.SetProperty("field_type", fs.Type())
	}
	m := c.FieldTypeManager()
	if m == nil {
		return nil
	}
	_, err := c.fthis.Set("settings", MergeSettings(c.fthis.Settings(), m.DefaultFieldSettings(c.fthis.Type())))
	return err
}

// MergeSettings is `array_intersect_key($settings, $defaults) + $defaults`: the known
// settings, completed with the defaults.
func MergeSettings(settings, defaults *phparray.Array) *phparray.Array {
	out := phparray.New()
	if defaults == nil {
		defaults = phparray.New()
	}
	if settings != nil {
		for k, v := range settings.All() {
			if defaults.Has(k) {
				out.Set(k, v)
			}
		}
	}
	for k, v := range defaults.All() {
		if !out.Has(k) {
			out.Set(k, v)
		}
	}
	return out
}

// FieldConfigPostDelete is FieldConfigBase::postDelete(): the field definitions are
// cleared and the storages of the fields not yet deleted are told.
func FieldConfigPostDelete(ctx context.Context, storage coreentity.StorageInterface, entities []coreentity.EntityInterface) error {
	if len(entities) == 0 {
		return nil
	}
	s := entities[0].EntityBase().Services()
	if fm, ok := s.Service(ServiceEntityFieldManager).(coreentity.FieldDefinitionsClearer); ok {
		if err := fm.ClearCachedFieldDefinitions(ctx); err != nil {
			return err
		}
	}
	listener, _ := s.Service(ServiceFieldDefinitionListener).(*coreentity.FieldDefinitionListener)
	for _, e := range entities {
		f, ok := e.(FieldConfigInterface)
		if !ok || f.IsDeleted() || listener == nil {
			continue
		}
		if err := listener.OnFieldDefinitionDelete(ctx, f.FieldDefinition()); err != nil {
			return err
		}
	}
	return nil
}

// PostSave is postSave(): the field definitions are cleared. adapt: Gopal has no view
// builders yet, so no render cache is reset.
func (c *FieldConfigBase) PostSave(ctx context.Context, storage coreentity.StorageInterface, update bool) error {
	if err := c.ConfigEntityBase.PostSave(ctx, storage, update); err != nil {
		return err
	}
	if fm, ok := c.Services().Service(ServiceEntityFieldManager).(coreentity.FieldDefinitionsClearer); ok {
		return fm.ClearCachedFieldDefinitions(ctx)
	}
	return nil
}

// Description is getDescription().
func (c *FieldConfigBase) Description() any { return c.Property("description") }

// SetLabel is setLabel().
func (c *FieldConfigBase) SetLabel(label any) FieldConfigInterface {
	c.SetProperty("label", label)
	return c.fthis
}

// SetDescription is setDescription().
func (c *FieldConfigBase) SetDescription(description any) FieldConfigInterface {
	c.SetProperty("description", description)
	return c.fthis
}

// IsTranslatable is isTranslatable(): only when the field storage is translatable.
func (c *FieldConfigBase) IsTranslatable() bool {
	if !phparray.ToBool(c.Property("translatable")) {
		return false
	}
	fs := c.fthis.FieldStorageDefinition()
	return fs != nil && fs.IsTranslatable()
}

// SetTranslatable is setTranslatable().
func (c *FieldConfigBase) SetTranslatable(translatable bool) FieldConfigInterface {
	c.SetProperty("translatable", translatable)
	return c.fthis
}

// OwnSettings is $this->settings.
func (c *FieldConfigBase) OwnSettings() *phparray.Array { return c.arr("settings") }

// Settings is getSettings(): the field's settings, then the storage's.
func (c *FieldConfigBase) Settings() *phparray.Array {
	out := c.arr("settings").Copy()
	if fs := c.fthis.FieldStorageDefinition(); fs != nil {
		for k, v := range fs.Settings().All() {
			if !out.Has(k) {
				out.Set(k, v)
			}
		}
	}
	return out
}

// SetSettings is setSettings(): settings are merged over the current ones.
func (c *FieldConfigBase) SetSettings(settings *phparray.Array) FieldConfigInterface {
	out := settings.Copy()
	for k, v := range c.arr("settings").All() {
		if !out.Has(k) {
			out.Set(k, v)
		}
	}
	c.SetProperty("settings", out)
	return c.fthis
}

// Setting is getSetting().
func (c *FieldConfigBase) Setting(name string) any {
	if s := c.arr("settings"); s.Has(name) {
		return s.Value(name)
	}
	if fs := c.fthis.FieldStorageDefinition(); fs != nil {
		return fs.Setting(name)
	}
	return nil
}

// SetSetting is setSetting().
func (c *FieldConfigBase) SetSetting(name string, value any) FieldConfigInterface {
	c.arr("settings").Set(name, value)
	return c.fthis
}

// IsRequired is isRequired().
func (c *FieldConfigBase) IsRequired() bool { return phparray.ToBool(c.Property("required")) }

// SetRequired is setRequired().
func (c *FieldConfigBase) SetRequired(required bool) FieldConfigInterface {
	c.SetProperty("required", required)
	return c.fthis
}

// DefaultValue is getDefaultValue().
func (c *FieldConfigBase) DefaultValue(entity field.FieldableEntity) (*phparray.Array, error) {
	var value any
	if cb := c.fthis.DefaultValueCallback(); phparray.ToBool(cb) {
		v, err := field.CallDefaultValueCallback(cb, entity, c.FieldDefinition())
		if err != nil {
			return nil, err
		}
		main := ""
		if fs := c.fthis.FieldStorageDefinition(); fs != nil {
			main = fs.MainPropertyName()
		}
		norm, err := field.NormalizeValue(v, main)
		if err != nil {
			return nil, err
		}
		value = norm
	} else {
		value = c.fthis.DefaultValueLiteral()
	}
	a, _ := value.(*phparray.Array)
	return field.ProcessDefaultValue(c.fthis.Class(), a, entity, c.FieldDefinition())
}

// DefaultValueLiteral is getDefaultValueLiteral().
func (c *FieldConfigBase) DefaultValueLiteral() *phparray.Array { return c.arr("default_value") }

// SetDefaultValue is setDefaultValue().
func (c *FieldConfigBase) SetDefaultValue(value any) (FieldConfigInterface, error) {
	main := ""
	if fs := c.fthis.FieldStorageDefinition(); fs != nil {
		main = fs.MainPropertyName()
	}
	norm, err := field.NormalizeValue(value, main)
	if err != nil {
		return nil, err
	}
	c.SetProperty("default_value", norm)
	return c.fthis, nil
}

// DefaultValueCallback is getDefaultValueCallback().
func (c *FieldConfigBase) DefaultValueCallback() any { return c.Property("default_value_callback") }

// SetDefaultValueCallback is setDefaultValueCallback().
func (c *FieldConfigBase) SetDefaultValueCallback(callback any) FieldConfigInterface {
	c.SetProperty("default_value_callback", callback)
	return c.fthis
}

// DataType is getDataType(): 'list'.
func (c *FieldConfigBase) DataType() string { return "list" }

// IsList is isList().
func (c *FieldConfigBase) IsList() bool { return true }

// IsReadOnly is isReadOnly().
func (c *FieldConfigBase) IsReadOnly() bool { return false }

// IsComputed is isComputed().
func (c *FieldConfigBase) IsComputed() bool { return false }

// IsInternal is isInternal(): computed fields are internal.
func (c *FieldConfigBase) IsInternal() bool { return c.fthis.IsComputed() }

// IsDeleted is isDeleted(): a base field override is never deleted.
func (c *FieldConfigBase) IsDeleted() bool { return false }

// IsDisplayConfigurable is isDisplayConfigurable().
func (c *FieldConfigBase) IsDisplayConfigurable(string) bool { return true }

// DisplayOptions is getDisplayOptions().
func (c *FieldConfigBase) DisplayOptions(string) *phparray.Array {
	return phparray.Of("region", "hidden")
}

// UniqueIdentifier is getUniqueIdentifier(): the UUID.
func (c *FieldConfigBase) UniqueIdentifier() string { return c.UUID() }

// FieldStorageDefinition is getFieldStorageDefinition(); subclasses override it.
func (c *FieldConfigBase) FieldStorageDefinition() field.FieldStorageDefinitionInterface {
	return c.fieldStorage
}

// Class is getClass(): the field type's list class.
func (c *FieldConfigBase) Class() string {
	def, err := c.fieldTypeDefinition(c.fthis.Type())
	if err != nil || def == nil {
		return ""
	}
	return phparray.ScalarString(def.Value("list_class"))
}

// Constraints is getConstraints(): the default constraints, then the field's.
func (c *FieldConfigBase) Constraints() *phparray.Array {
	out := phparray.New()
	if m, ok := c.fthis.TypedDataManager().(interface {
		DefaultConstraints(typeddata.DataDefinitionInterface) *phparray.Array
	}); ok {
		if d := m.DefaultConstraints(c.FieldDefinition()); d != nil {
			out = d.Copy()
		}
	}
	for k, v := range c.constraints.All() {
		if !out.Has(k) {
			out.Set(k, v)
		}
	}
	return out
}

// Constraint is getConstraint().
func (c *FieldConfigBase) Constraint(name string) any { return c.fthis.Constraints().Value(name) }

// SetConstraints is setConstraints().
func (c *FieldConfigBase) SetConstraints(constraints *phparray.Array) FieldConfigInterface {
	c.constraints = constraints.Copy()
	return c.fthis
}

// AddConstraint is addConstraint().
func (c *FieldConfigBase) AddConstraint(name string, options any) FieldConfigInterface {
	c.constraints.Set(name, options)
	return c.fthis
}

// SetPropertyConstraints is setPropertyConstraints().
func (c *FieldConfigBase) SetPropertyConstraints(name string, constraints *phparray.Array) FieldConfigInterface {
	c.propertyConstraints.Set(name, constraints)
	c.itemDefinition = nil
	return c.fthis
}

// AddPropertyConstraints is addPropertyConstraints().
func (c *FieldConfigBase) AddPropertyConstraints(name string, constraints *phparray.Array) FieldConfigInterface {
	existing, _ := c.propertyConstraints.Value(name).(*phparray.Array)
	if existing == nil {
		existing = phparray.New()
	}
	for k, v := range constraints.All() {
		existing.Set(k, v)
	}
	c.propertyConstraints.Set(name, existing)
	c.itemDefinition = nil
	return c.fthis
}

// ItemDefinition is getItemDefinition(): built once, with the settings and the property
// constraints.
func (c *FieldConfigBase) ItemDefinition() typeddata.DataDefinitionInterface {
	if c.itemDefinition != nil {
		return c.itemDefinition
	}
	item := field.CreateFieldItemDataDefinition(c.FieldDefinition())
	if m := c.fthis.TypedDataManager(); m != nil {
		item.SetTypedDataManager(m)
	}
	item.SetSettings(c.fthis.Settings())
	c.itemDefinition = item
	if c.propertyConstraints.Len() > 0 {
		var itemConstraints *phparray.Array
		if cd, ok := item.Constraint("ComplexData").(*phparray.Array); ok {
			if p, ok := cd.Value("properties").(*phparray.Array); ok {
				itemConstraints = p.Copy()
			} else {
				itemConstraints = cd.Copy()
			}
		}
		if itemConstraints == nil {
			itemConstraints = phparray.New()
		}
		for name, v := range c.propertyConstraints.All() {
			constraints, _ := v.(*phparray.Array)
			if existing, ok := itemConstraints.Value(name).(*phparray.Array); ok {
				merged := constraints.Copy()
				for k, x := range existing.All() {
					if !merged.Has(k) {
						merged.Set(k, x)
					}
				}
				itemConstraints.Set(name, merged)
			} else {
				itemConstraints.Set(name, constraints)
			}
		}
		item.AddConstraint("ComplexData", phparray.Of("properties", itemConstraints))
	}
	return item
}

// Config is getConfig($bundle).
func (c *FieldConfigBase) Config(string) FieldConfigInterface { return c.fthis }

// AddDependencies is DependencyTrait::addDependencies() over the field's dependencies.
func (c *FieldConfigBase) AddDependencies(deps *phparray.Array) {
	c.ConfigEntityBase.AddDependencies(deps)
}
