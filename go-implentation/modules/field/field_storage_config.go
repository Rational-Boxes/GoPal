package field

import (
	"context"
	"regexp"
	"sync/atomic"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	cfgentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	corefield "github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	fieldentity "github.com/Rational-Boxes/GoPal/go-implentation/core/field/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// Class names.
const (
	ClassFieldStorageConfig        = `Drupal\field\Entity\FieldStorageConfig`
	ClassFieldConfig               = `Drupal\field\Entity\FieldConfig`
	ClassFieldStorageConfigStorage = `Drupal\field\FieldStorageConfigStorage`
	ClassFieldConfigStorage        = `Drupal\field\FieldConfigStorage`
	// InterfaceFieldStorageConfigInterface is Drupal\field\FieldStorageConfigInterface.
	InterfaceFieldStorageConfigInterface = `Drupal\field\FieldStorageConfigInterface`
)

// NameMaxLength is FieldStorageConfig::NAME_MAX_LENGTH.
const NameMaxLength = 32

// Service IDs (field.services.yml and core.services.yml) the field module reads.
const (
	ServiceFieldStorageDefinitionListener = "field_storage_definition.listener"
	ServiceFieldDefinitionListener        = "field_definition.listener"
	ServiceDeletedFieldsRepository        = "entity.field.deleted_fields_repository"
	ServiceEntityFieldManager             = "entity_field.manager"
	ServiceFieldTypeManager               = "plugin.manager.field.field_type"
)

// StorageDefinitionListener is FieldStorageDefinitionListenerInterface
// (field_storage_definition.listener).
type StorageDefinitionListener interface {
	OnFieldStorageDefinitionCreate(ctx context.Context, d corefield.FieldStorageDefinitionInterface) error
	OnFieldStorageDefinitionUpdate(ctx context.Context, d, original corefield.FieldStorageDefinitionInterface) error
	OnFieldStorageDefinitionDelete(ctx context.Context, d corefield.FieldStorageDefinitionInterface) error
}

// DeletedFieldsRepository is DeletedFieldsRepositoryInterface
// (entity_field.deleted_fields_repository).
type DeletedFieldsRepository interface {
	FieldStorageDefinitions(ctx context.Context) (*phparray.Array, error)
	FieldDefinitions(ctx context.Context, fieldStorageUniqueID string) (*phparray.Array, error)
	AddFieldDefinition(ctx context.Context, d corefield.FieldDefinitionInterface) error
	AddFieldStorageDefinition(ctx context.Context, d corefield.FieldStorageDefinitionInterface) error
	RemoveFieldDefinition(ctx context.Context, d corefield.FieldDefinitionInterface) error
	RemoveFieldStorageDefinition(ctx context.Context, d corefield.FieldStorageDefinitionInterface) error
}

// FieldDataCounter is FieldableEntityStorageInterface::countFieldData().
type FieldDataCounter interface {
	CountFieldData(ctx context.Context, d corefield.FieldStorageDefinitionInterface, asBool bool) (int64, error)
}

// fieldMapper is the part of entity_field.manager the field module uses.
type fieldMapper interface {
	FieldMap(ctx context.Context) (*phparray.Array, error)
	BaseFieldDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error)
	FieldStorageDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error)
	ClearCachedFieldDefinitions(ctx context.Context) error
}

// FieldStorageConfigEntityType is the field_storage_config entity type (the
// #[ConfigEntityType] attribute of FieldStorageConfig).
func FieldStorageConfigEntityType() (*cfgentity.ConfigEntityType, error) {
	return cfgentity.NewConfigEntityType(phparray.Of(
		"id", "field_storage_config",
		"class", ClassFieldStorageConfig,
		"provider", "field",
		"label", "Field storage",
		"config_prefix", "storage",
		"entity_keys", phparray.Of("id", "id", "label", "id", "uuid", "uuid", "langcode", "langcode", "status", "status"),
		"handlers", phparray.Of("storage", ClassFieldStorageConfigStorage),
		"constraints", phparray.Of("ImmutableProperties", phparray.Of("properties", phparray.List("id", "entity_type", "field_name", "type"))),
		"config_export", phparray.List("id", "field_name", "entity_type", "type", "settings", "module", "locked",
			"cardinality", "translatable", "indexes", "persist_with_no_fields", "custom_storage"),
	))
}

// inDeletion is FieldStorageConfig::$inDeletion.
var inDeletion atomic.Int32

var fieldNamePattern = regexp.MustCompile(`^[_a-z]+[_a-z0-9]*$`)

// FieldStorageConfig is Drupal\field\Entity\FieldStorageConfig: the storage of a
// configurable field. Exported properties live in the property bag; deleted, the schema and
// the property definitions are Go fields.
type FieldStorageConfig struct {
	cfgentity.ConfigEntityBase

	deleted             bool
	schema              *phparray.Array
	propertyDefinitions *phparray.Array
}

var _ corefield.FieldStorageDefinitionInterface = (*FieldStorageConfig)(nil)

// FieldStorageConfigDefaults are FieldStorageConfig's declared property defaults.
func FieldStorageConfigDefaults() *phparray.Array {
	return phparray.Of("settings", phparray.New(), "cardinality", int64(1), "translatable", true, "locked", false,
		"persist_with_no_fields", false, "custom_storage", false, "indexes", phparray.New())
}

// NewFieldStorageConfig is `new FieldStorageConfig($values)`: values need a valid
// field_name, a type and an entity_type.
func NewFieldStorageConfig(values *phparray.Array, entityTypeID string, s *coreentity.Services) (*FieldStorageConfig, error) {
	if values == nil {
		values = phparray.New()
	}
	if !phparray.ToBool(values.Value("field_name")) {
		return nil, corefield.Errorf(corefield.ErrField, "Attempt to create a field storage without a field name.")
	}
	name := phparray.ScalarString(values.Value("field_name"))
	if !fieldNamePattern.MatchString(name) {
		return nil, corefield.Errorf(corefield.ErrField, "Attempt to create a field storage %s with invalid characters. Only lowercase alphanumeric characters and underscores are allowed, and only lowercase letters and underscore are allowed as the first character", name)
	}
	if !phparray.ToBool(values.Value("type")) {
		return nil, corefield.Errorf(corefield.ErrField, "Attempt to create a field storage %s with no type.", name)
	}
	if !phparray.ToBool(values.Value("entity_type")) {
		return nil, corefield.Errorf(corefield.ErrField, "Attempt to create a field storage %s with no entity_type.", name)
	}
	if entityTypeID == "" {
		entityTypeID = "field_storage_config"
	}
	values = values.Copy()
	f := &FieldStorageConfig{}
	if d, ok := values.Value("deleted").(bool); ok {
		f.deleted = d
	}
	values.Delete("deleted")
	// The protected $schema property is assigned by the constructor like the others.
	if sc, ok := values.Value("schema").(*phparray.Array); ok {
		f.schema = sc
	}
	values.Delete("schema")
	f.InitConfig(f, FieldStorageConfigDefaults(), values, entityTypeID, s)
	return f, nil
}

func (f *FieldStorageConfig) str(name string) string { return coreentity.ToString(f.Property(name)) }

func (f *FieldStorageConfig) arr(name string) *phparray.Array {
	a, ok := f.Property(name).(*phparray.Array)
	if !ok || a == nil {
		a = phparray.New()
		f.SetProperty(name, a)
	}
	return a
}

func (f *FieldStorageConfig) fieldTypes() corefield.FieldTypePluginManagerInterface {
	m, _ := f.Services().Service(ServiceFieldTypeManager).(corefield.FieldTypePluginManagerInterface)
	return m
}

// PostClone resets the computed schema and property definitions of the copy.
func (f *FieldStorageConfig) PostClone() {
	f.ConfigEntityBase.PostClone()
	f.schema = nil
	f.propertyDefinitions = nil
}

// ID is id(): "{entity_type}.{field_name}".
func (f *FieldStorageConfig) ID() any { return f.TargetEntityTypeID() + "." + f.Name() }

// PostCreate is postCreate(): the field type must exist; its provider is the module and
// its default storage settings complete the settings.
func (f *FieldStorageConfig) PostCreate(ctx context.Context, storage coreentity.StorageInterface) error {
	if err := f.ConfigEntityBase.PostCreate(ctx, storage); err != nil {
		return err
	}
	m := f.fieldTypes()
	if m == nil {
		return coreentity.Errorf(coreentity.ErrLogic, "no field type manager")
	}
	def, err := m.Definition(f.Type(), false)
	if err != nil {
		return err
	}
	if def == nil {
		return corefield.Errorf(corefield.ErrField, "Attempt to create a field storage of unknown type %s.", f.Type())
	}
	f.SetProperty("module", def.Value("provider"))
	_, err = f.Set("settings", fieldentity.MergeSettings(f.Settings(), m.DefaultStorageSettings(f.Type())))
	return err
}

// PreSave is preSave(): settings are completed; a new storage is checked and created in
// the entity schema, an updated one checked and updated.
func (f *FieldStorageConfig) PreSave(ctx context.Context, storage coreentity.StorageInterface) error {
	f.schema = nil
	if m := f.fieldTypes(); m != nil {
		f.SetProperty("settings", fieldentity.MergeSettings(f.arr("settings"), m.DefaultStorageSettings(f.Type())))
	}
	var err error
	if f.IsNew() {
		err = f.preSaveNew(ctx)
	} else {
		err = f.preSaveUpdated(ctx)
	}
	if err != nil {
		return err
	}
	return f.ConfigEntityBase.PreSave(ctx, storage)
}

func (f *FieldStorageConfig) listener() (StorageDefinitionListener, error) {
	l, ok := f.Services().Service(ServiceFieldStorageDefinitionListener).(StorageDefinitionListener)
	if !ok {
		return nil, coreentity.Errorf(coreentity.ErrLogic, "no field_storage_definition.listener service")
	}
	return l, nil
}

// preSaveNew is preSaveNew().
func (f *FieldStorageConfig) preSaveNew(ctx context.Context) error {
	f.SetProperty("id", f.ID())
	if utf8.RuneCountInString(f.Name()) > NameMaxLength {
		return corefield.Errorf(corefield.ErrField, "Attempt to create a field storage with an name longer than %d characters: %s", NameMaxLength, f.Name())
	}
	fm, ok := f.Services().Service(ServiceEntityFieldManager).(fieldMapper)
	if !ok {
		return coreentity.Errorf(coreentity.ErrLogic, "no entity_field.manager service")
	}
	base, err := fm.BaseFieldDefinitions(ctx, f.TargetEntityTypeID())
	if err != nil {
		return err
	}
	if base.Has(f.Name()) {
		return corefield.Errorf(corefield.ErrField, "Attempt to create field storage %s which is reserved by entity type %s.", f.Name(), f.TargetEntityTypeID())
	}
	l, err := f.listener()
	if err != nil {
		return err
	}
	return l.OnFieldStorageDefinitionCreate(ctx, f)
}

// preSaveUpdated is preSaveUpdated(): the type and the entity type cannot change, and
// hook_field_storage_config_update_forbid() may forbid the update.
func (f *FieldStorageConfig) preSaveUpdated(ctx context.Context) error {
	original, _ := f.Original().(*FieldStorageConfig)
	if original == nil {
		return coreentity.Errorf(coreentity.ErrLogic, "the original field storage %s is not set", coreentity.ToString(f.ID()))
	}
	if f.Type() != original.Type() {
		return corefield.Errorf(corefield.ErrField, "Cannot change the field type for an existing field storage. The field storage %s has the type %s.", coreentity.ToString(f.ID()), original.Type())
	}
	if f.TargetEntityTypeID() != original.TargetEntityTypeID() {
		return corefield.Errorf(corefield.ErrField, "Cannot change the entity type for an existing field storage. The field storage %s has the type %s.", coreentity.ToString(f.ID()), original.TargetEntityTypeID())
	}
	if mh := f.Services().ModuleHandler; mh != nil {
		if _, err := mh.InvokeAll(ctx, HookFieldStorageConfigUpdateForbid.Name(), f, original); err != nil {
			return err
		}
	}
	l, err := f.listener()
	if err != nil {
		return err
	}
	return l.OnFieldStorageDefinitionUpdate(ctx, f, original)
}

// CalculateDependencies is calculateDependencies(): the field type's provider, the field
// type's storage dependencies and the entity type's provider.
func (f *FieldStorageConfig) CalculateDependencies(ctx context.Context) (cfgentity.ConfigEntityInterface, error) {
	if _, err := f.ConfigEntityBase.CalculateDependencies(ctx); err != nil {
		return nil, err
	}
	f.AddDependency("module", f.TypeProvider())
	if c := f.itemClass(); c != nil && c.CalculateStorageDependencies != nil {
		if deps := c.CalculateStorageDependencies(f); deps != nil {
			f.AddDependencies(deps)
		}
	}
	m := f.Services().EntityTypeManager
	if m == nil {
		return nil, coreentity.Errorf(coreentity.ErrLogic, "no entity type manager")
	}
	et, err := m.Definition(f.TargetEntityTypeID(), true)
	if err != nil {
		return nil, err
	}
	f.AddDependency("module", et.Provider())
	return f, nil
}

// fieldStorageConfigPreDelete is FieldStorageConfig::preDelete(): storages with data are
// kept as deleted until their data is purged.
func fieldStorageConfigPreDelete(ctx context.Context, storage coreentity.StorageInterface, entities []coreentity.EntityInterface) error {
	inDeletion.Store(1)
	if err := cfgentity.ConfigEntityPreDelete(ctx, storage, entities); err != nil {
		return err
	}
	for _, e := range entities {
		fs, ok := e.(*FieldStorageConfig)
		if !ok || fs.deleted {
			continue
		}
		s := fs.Services()
		target, err := s.EntityTypeManager.Storage(fs.TargetEntityTypeID())
		if err != nil {
			return err
		}
		counter, ok := target.(FieldDataCounter)
		if !ok {
			continue
		}
		n, err := counter.CountFieldData(ctx, fs, true)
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
		clone := coreentity.Clone(fs).(*FieldStorageConfig)
		clone.deleted = true
		if err := repo.AddFieldStorageDefinition(ctx, clone); err != nil {
			return err
		}
	}
	return nil
}

// fieldStorageConfigPostDelete is FieldStorageConfig::postDelete(): the entity schema
// drops (or keeps, renamed, for purging) the storage.
func fieldStorageConfigPostDelete(ctx context.Context, storage coreentity.StorageInterface, entities []coreentity.EntityInterface) error {
	// As in PHP, parent::postDelete() is not called: the list cache tags are not
	// invalidated here.
	defer inDeletion.Store(0)
	for _, e := range entities {
		fs, ok := e.(*FieldStorageConfig)
		if !ok || fs.deleted {
			continue
		}
		l, err := fs.listener()
		if err != nil {
			return err
		}
		if err := l.OnFieldStorageDefinitionDelete(ctx, fs); err != nil {
			return err
		}
		fs.deleted = true
	}
	return nil
}

// itemClass is getFieldItemClass() with its static methods.
func (f *FieldStorageConfig) itemClass() *corefield.Class {
	m := f.fieldTypes()
	if m == nil {
		return nil
	}
	def, err := m.Definition(f.Type(), false)
	if err != nil || def == nil {
		return nil
	}
	return corefield.LookupClass(phparray.ScalarString(def.Value("class")))
}

// Schema is getSchema(): the field type's schema with the storage's indexes.
func (f *FieldStorageConfig) Schema() (*phparray.Array, error) {
	if f.schema != nil {
		return f.schema, nil
	}
	c := f.itemClass()
	if c == nil || c.Schema == nil {
		return nil, coreentity.Errorf(coreentity.ErrPluginNotFound, "The \"%s\" plugin does not exist.", f.Type())
	}
	schema := c.Schema(f)
	if schema == nil {
		schema = phparray.New()
	} else {
		schema = schema.Copy()
	}
	for _, k := range []string{"columns", "unique keys", "indexes", "foreign keys"} {
		if !schema.Has(k) {
			schema.Set(k, phparray.New())
		}
	}
	indexes := f.arr("indexes").Copy()
	if base, ok := schema.Value("indexes").(*phparray.Array); ok {
		for k, v := range base.All() {
			if !indexes.Has(k) {
				indexes.Set(k, v)
			}
		}
	}
	schema.Set("indexes", indexes)
	f.schema = schema
	return schema, nil
}

// HasCustomStorage is hasCustomStorage().
func (f *FieldStorageConfig) HasCustomStorage() bool {
	return phparray.ToBool(f.Property("custom_storage"))
}

// IsBaseField is isBaseField().
func (f *FieldStorageConfig) IsBaseField() bool { return false }

// Columns is getColumns().
func (f *FieldStorageConfig) Columns() (*phparray.Array, error) {
	s, err := f.Schema()
	if err != nil {
		return nil, err
	}
	c, _ := s.Value("columns").(*phparray.Array)
	if c == nil {
		c = phparray.New()
	}
	return c, nil
}

// Bundles is getBundles(): the bundles with a field of this storage (from the field map).
func (f *FieldStorageConfig) Bundles(ctx context.Context) (*phparray.Array, error) {
	if f.IsDeleted() {
		return phparray.New(), nil
	}
	fm, ok := f.Services().Service(ServiceEntityFieldManager).(fieldMapper)
	if !ok {
		return phparray.New(), nil
	}
	m, err := fm.FieldMap(ctx)
	if err != nil {
		return nil, err
	}
	if byType, ok := m.Value(f.TargetEntityTypeID()).(*phparray.Array); ok {
		if entry, ok := byType.Value(f.Name()).(*phparray.Array); ok {
			if b, ok := entry.Value("bundles").(*phparray.Array); ok {
				return b, nil
			}
		}
	}
	return phparray.New(), nil
}

// Name is getName().
func (f *FieldStorageConfig) Name() string { return f.str("field_name") }

// IsDeleted is isDeleted().
func (f *FieldStorageConfig) IsDeleted() bool { return f.deleted }

// SetDeleted sets $this->deleted (preDelete() sets it on a clone).
func (f *FieldStorageConfig) SetDeleted(deleted bool) { f.deleted = deleted }

// TypeProvider is getTypeProvider().
func (f *FieldStorageConfig) TypeProvider() string { return f.str("module") }

// Type is getType().
func (f *FieldStorageConfig) Type() string { return f.str("type") }

// Settings is getSettings(): the storage's settings, then the field type's defaults.
func (f *FieldStorageConfig) Settings() *phparray.Array {
	out := f.arr("settings").Copy()
	if m := f.fieldTypes(); m != nil {
		for k, v := range m.DefaultStorageSettings(f.Type()).All() {
			if !out.Has(k) {
				out.Set(k, v)
			}
		}
	}
	return out
}

// Setting is getSetting().
func (f *FieldStorageConfig) Setting(name string) any {
	if s := f.arr("settings"); s.Has(name) {
		return s.Value(name)
	}
	return f.Settings().Value(name)
}

// SetSetting is setSetting().
func (f *FieldStorageConfig) SetSetting(name string, value any) *FieldStorageConfig {
	f.arr("settings").Set(name, value)
	return f
}

// SetSettings is setSettings(): settings are merged over the current ones.
func (f *FieldStorageConfig) SetSettings(settings *phparray.Array) *FieldStorageConfig {
	out := settings.Copy()
	for k, v := range f.arr("settings").All() {
		if !out.Has(k) {
			out.Set(k, v)
		}
	}
	f.SetProperty("settings", out)
	return f
}

// IsTranslatable is isTranslatable().
func (f *FieldStorageConfig) IsTranslatable() bool {
	return phparray.ToBool(f.Property("translatable"))
}

// IsRevisionable is isRevisionable(): configurable fields are always revisionable.
func (f *FieldStorageConfig) IsRevisionable() bool { return true }

// SetTranslatable is setTranslatable().
func (f *FieldStorageConfig) SetTranslatable(translatable bool) *FieldStorageConfig {
	f.SetProperty("translatable", translatable)
	return f
}

// Provider is getProvider(): 'field'.
func (f *FieldStorageConfig) Provider() string { return "field" }

// Description is getDescription(): NULL.
func (f *FieldStorageConfig) Description() any { return nil }

// Cardinality is getCardinality(): the field type's enforced cardinality, else the
// storage's. adapt: PHP throws for an invalid enforced cardinality; the interface has no
// error, so the storage's cardinality is returned and CheckCardinality reports it.
func (f *FieldStorageConfig) Cardinality() int {
	c, _ := f.CheckCardinality()
	return c
}

// CheckCardinality is getCardinality() with its FieldException.
func (f *FieldStorageConfig) CheckCardinality() (int, error) {
	own := int(phparray.ToInt(f.Property("cardinality")))
	m := f.fieldTypes()
	if m == nil {
		return own, nil
	}
	def, err := m.Definition(f.Type(), true)
	if err != nil {
		return own, err
	}
	if v := def.Value("cardinality"); v != nil {
		enforced := int(phparray.ToInt(v))
		if enforced < 1 && enforced != corefield.CardinalityUnlimited {
			return own, corefield.Errorf(corefield.ErrField, "Invalid enforced cardinality '%s'. Allowed values: a positive integer or -1.", phparray.ScalarString(v))
		}
		if enforced != 0 {
			return enforced, nil
		}
	}
	return own, nil
}

// SetCardinality is setCardinality().
func (f *FieldStorageConfig) SetCardinality(cardinality int) *FieldStorageConfig {
	f.SetProperty("cardinality", int64(cardinality))
	return f
}

// IsMultiple is isMultiple().
func (f *FieldStorageConfig) IsMultiple() bool {
	c := f.Cardinality()
	return c == corefield.CardinalityUnlimited || c > 1
}

// IsLocked is isLocked().
func (f *FieldStorageConfig) IsLocked() bool { return phparray.ToBool(f.Property("locked")) }

// SetLocked is setLocked().
func (f *FieldStorageConfig) SetLocked(locked bool) *FieldStorageConfig {
	f.SetProperty("locked", locked)
	return f
}

// TargetEntityTypeID is getTargetEntityTypeId().
func (f *FieldStorageConfig) TargetEntityTypeID() string { return f.str("entity_type") }

// HasData is hasData().
func (f *FieldStorageConfig) HasData(ctx context.Context) (bool, error) {
	if f.IsNew() {
		return false, nil
	}
	target, err := f.Services().EntityTypeManager.Storage(f.TargetEntityTypeID())
	if err != nil {
		return false, err
	}
	counter, ok := target.(FieldDataCounter)
	if !ok {
		return false, nil
	}
	n, err := counter.CountFieldData(ctx, f, true)
	return n > 0, err
}

// Constraints is getConstraints(): none.
func (f *FieldStorageConfig) Constraints() *phparray.Array { return phparray.New() }

// Constraint is getConstraint(): NULL.
func (f *FieldStorageConfig) Constraint(string) any { return nil }

// PropertyDefinition is getPropertyDefinition().
func (f *FieldStorageConfig) PropertyDefinition(name string) typeddata.DataDefinitionInterface {
	d, _ := f.PropertyDefinitions().Value(name).(typeddata.DataDefinitionInterface)
	return d
}

// PropertyDefinitions is getPropertyDefinitions(): the item class's.
func (f *FieldStorageConfig) PropertyDefinitions() *phparray.Array {
	if f.propertyDefinitions == nil {
		c := f.itemClass()
		if c == nil || c.PropertyDefinitions == nil {
			return phparray.New()
		}
		f.propertyDefinitions = c.PropertyDefinitions(f)
		if f.propertyDefinitions == nil {
			f.propertyDefinitions = phparray.New()
		}
	}
	return f.propertyDefinitions
}

// PropertyNames is getPropertyNames().
func (f *FieldStorageConfig) PropertyNames() []string {
	out := []string{}
	for _, k := range f.PropertyDefinitions().Keys() {
		out = append(out, phparray.ScalarString(k))
	}
	return out
}

// MainPropertyName is getMainPropertyName().
func (f *FieldStorageConfig) MainPropertyName() string {
	if c := f.itemClass(); c != nil && c.MainPropertyName != nil {
		return c.MainPropertyName()
	}
	return ""
}

// UniqueStorageIdentifier is getUniqueStorageIdentifier(): the UUID.
func (f *FieldStorageConfig) UniqueStorageIdentifier() string { return f.UUID() }

// IsDeletable is isDeletable(): not deleted, not persisted without fields, without
// bundles, and not inside a field storage deletion.
func (f *FieldStorageConfig) IsDeletable(ctx context.Context) (bool, error) {
	if f.deleted || phparray.ToBool(f.Property("persist_with_no_fields")) || inDeletion.Load() != 0 {
		return false, nil
	}
	b, err := f.Bundles(ctx)
	if err != nil {
		return false, err
	}
	return b.Len() == 0, nil
}

// Indexes is getIndexes().
func (f *FieldStorageConfig) Indexes() *phparray.Array { return f.arr("indexes") }

// SetIndexes is setIndexes().
func (f *FieldStorageConfig) SetIndexes(indexes *phparray.Array) *FieldStorageConfig {
	f.SetProperty("indexes", indexes)
	return f
}

// TypedDataManager is the typed data manager of the field type manager (PHP's
// \Drupal::typedDataManager()), for the property definitions' classes.
func (f *FieldStorageConfig) TypedDataManager() typeddata.ManagerInterface {
	if p, ok := f.fieldTypes().(interface {
		TypedDataManagerService() typeddata.TypedDataManagerInterface
	}); ok {
		m, _ := p.TypedDataManagerService().(typeddata.ManagerInterface)
		return m
	}
	return nil
}

// FieldTypeManager is the field type manager.
func (f *FieldStorageConfig) FieldTypeManager() corefield.FieldTypePluginManagerInterface {
	return f.fieldTypes()
}

// DeletedRecord is the deleted fields repository record: the exported properties with the
// UUID and the deleted flag (PHP serializes the object).
func (f *FieldStorageConfig) DeletedRecord() (string, *phparray.Array) {
	record, _ := f.ToArray()
	if record == nil {
		record = phparray.New()
	}
	record.Set("uuid", f.UUID())
	record.Set("deleted", f.deleted)
	return ClassFieldStorageConfig, record
}

// LoadFieldStorageConfigByName is FieldStorageConfig::loadByName().
func LoadFieldStorageConfigByName(ctx context.Context, m coreentity.EntityTypeManagerInterface, entityTypeID, fieldName string) (*FieldStorageConfig, error) {
	storage, err := m.Storage("field_storage_config")
	if err != nil {
		return nil, err
	}
	e, err := storage.Load(ctx, entityTypeID+"."+fieldName)
	if err != nil || e == nil {
		return nil, err
	}
	return e.(*FieldStorageConfig), nil
}
