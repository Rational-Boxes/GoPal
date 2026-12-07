package field

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// BaseFieldDefinition is Drupal\Core\Field\BaseFieldDefinition: a field definition that is
// also its own storage definition. Its definition array uses Drupal's keys (field_name,
// provider, translatable, revisionable, cardinality, display, default_value,
// default_value_callback, initial_value, entity_type, bundle, custom_storage …).
type BaseFieldDefinition struct {
	typeddata.ListDataDefinition

	typ                 string
	propertyDefinitions *phparray.Array
	schema              *phparray.Array
	indexes             *phparray.Array
	fieldTypeManager    FieldTypePluginManagerInterface
}

var (
	_ FieldDefinitionInterface        = (*BaseFieldDefinition)(nil)
	_ FieldStorageDefinitionInterface = (*BaseFieldDefinition)(nil)
)

// CreateBaseFieldDefinition is BaseFieldDefinition::create($type). PHP reads the field type
// manager from \Drupal; Gopal takes it as an argument.
func CreateBaseFieldDefinition(m FieldTypePluginManagerInterface, fieldType string) *BaseFieldDefinition {
	d := &BaseFieldDefinition{typ: fieldType, indexes: phparray.New(), fieldTypeManager: m}
	d.InitList(d, phparray.New(), nil)
	item := CreateFieldItemDataDefinition(d)
	d.SetItemDefinition(item)
	settings := phparray.New()
	if m != nil {
		if s := m.DefaultStorageSettings(fieldType); s != nil {
			settings = s.Copy()
		}
		if f := m.DefaultFieldSettings(fieldType); f != nil {
			for k, v := range f.All() {
				if !settings.Has(k) {
					settings.Set(k, v)
				}
			}
		}
	}
	item.SetSettings(settings)
	// PHP's definitions reach \Drupal::typedDataManager() for getClass(); Gopal's take the
	// field type manager's.
	if tm, ok := m.(interface {
		TypedDataManagerService() typeddata.TypedDataManagerInterface
	}); ok && tm.TypedDataManagerService() != nil {
		if mi, ok := tm.TypedDataManagerService().(typeddata.ManagerInterface); ok {
			d.SetTypedDataManager(mi)
		}
	}
	return d
}

// CreateBaseFieldDefinitionFromItemType is createFromItemType("field_item:TYPE").
func CreateBaseFieldDefinitionFromItemType(m FieldTypePluginManagerInterface, itemType string) *BaseFieldDefinition {
	t := itemType
	for i := 0; i < len(itemType); i++ {
		if itemType[i] == ':' {
			t = itemType[i+1:]
			break
		}
	}
	return CreateBaseFieldDefinition(m, t)
}

// CreateBaseFieldDefinitionFromStorage is createFromFieldStorageDefinition().
func CreateBaseFieldDefinitionFromStorage(m FieldTypePluginManagerInterface, s FieldStorageDefinitionInterface) (*BaseFieldDefinition, error) {
	d := CreateBaseFieldDefinition(m, s.Type()).
		SetCardinality(s.Cardinality()).
		SetConstraints(s.Constraints())
	if _, err := d.SetCustomStorage(s.HasCustomStorage()); err != nil {
		return nil, err
	}
	return d.SetDescription(s.Description()).
		SetLabel(s.Label()).
		SetName(s.Name()).
		SetProvider(s.Provider()).
		SetRevisionable(s.IsRevisionable()).
		SetSettings(s.Settings()).
		SetTargetEntityTypeID(s.TargetEntityTypeID()).
		SetTranslatable(s.IsTranslatable()), nil
}

func (d *BaseFieldDefinition) def() *phparray.Array { return d.Definition() }

func (d *BaseFieldDefinition) item() typeddata.Settable {
	if s, ok := d.ItemDefinition().(typeddata.Settable); ok {
		return s
	}
	return typeddata.Create("any")
}

// FieldTypeManager returns the field type manager the definition was created with.
func (d *BaseFieldDefinition) FieldTypeManager() FieldTypePluginManagerInterface {
	return d.fieldTypeManager
}

// Name is getName().
func (d *BaseFieldDefinition) Name() string {
	return phparray.ScalarString(d.def().Value("field_name"))
}

// SetName is setName().
func (d *BaseFieldDefinition) SetName(name string) *BaseFieldDefinition {
	d.def().Set("field_name", name)
	return d
}

// Type is getType().
func (d *BaseFieldDefinition) Type() string { return d.typ }

// Settings is getSettings(): the item definition's.
func (d *BaseFieldDefinition) Settings() *phparray.Array { return d.ItemDefinition().Settings() }

// SetSettings is setSettings(): each setting is set on the item definition.
func (d *BaseFieldDefinition) SetSettings(settings *phparray.Array) *BaseFieldDefinition {
	if settings != nil {
		for k, v := range settings.All() {
			d.item().SetSetting(phparray.ScalarString(k), v)
		}
	}
	return d
}

// Setting is getSetting().
func (d *BaseFieldDefinition) Setting(name string) any { return d.ItemDefinition().Setting(name) }

// SetSetting is setSetting().
func (d *BaseFieldDefinition) SetSetting(name string, value any) *BaseFieldDefinition {
	d.item().SetSetting(name, value)
	return d
}

// Provider is getProvider().
func (d *BaseFieldDefinition) Provider() string {
	return phparray.ScalarString(d.def().Value("provider"))
}

// SetProvider is setProvider().
func (d *BaseFieldDefinition) SetProvider(provider string) *BaseFieldDefinition {
	d.def().Set("provider", provider)
	return d
}

// IsTranslatable is isTranslatable().
func (d *BaseFieldDefinition) IsTranslatable() bool {
	return phparray.ToBool(d.def().Value("translatable"))
}

// SetTranslatable is setTranslatable().
func (d *BaseFieldDefinition) SetTranslatable(translatable bool) *BaseFieldDefinition {
	d.def().Set("translatable", translatable)
	return d
}

// IsRevisionable is isRevisionable(): multiple-value fields always are.
func (d *BaseFieldDefinition) IsRevisionable() bool {
	return phparray.ToBool(d.def().Value("revisionable")) || d.IsMultiple()
}

// SetRevisionable is setRevisionable().
func (d *BaseFieldDefinition) SetRevisionable(revisionable bool) *BaseFieldDefinition {
	d.def().Set("revisionable", revisionable)
	return d
}

// Cardinality is getCardinality().
func (d *BaseFieldDefinition) Cardinality() int {
	if v := d.def().Value("cardinality"); v != nil {
		return int(phparray.ToInt(v))
	}
	return 1
}

// SetCardinality is setCardinality().
func (d *BaseFieldDefinition) SetCardinality(cardinality int) *BaseFieldDefinition {
	d.def().Set("cardinality", int64(cardinality))
	return d
}

// IsMultiple is isMultiple().
func (d *BaseFieldDefinition) IsMultiple() bool {
	c := d.Cardinality()
	return c == CardinalityUnlimited || c > 1
}

// SetLabel is setLabel().
func (d *BaseFieldDefinition) SetLabel(label any) *BaseFieldDefinition {
	d.ListDataDefinition.SetLabel(label)
	return d
}

// SetDescription is setDescription().
func (d *BaseFieldDefinition) SetDescription(description any) *BaseFieldDefinition {
	d.ListDataDefinition.SetDescription(description)
	return d
}

// SetRequired is setRequired().
func (d *BaseFieldDefinition) SetRequired(required bool) *BaseFieldDefinition {
	d.ListDataDefinition.SetRequired(required)
	return d
}

// SetReadOnly is setReadOnly().
func (d *BaseFieldDefinition) SetReadOnly(readOnly bool) *BaseFieldDefinition {
	d.ListDataDefinition.SetReadOnly(readOnly)
	return d
}

// SetComputed is setComputed().
func (d *BaseFieldDefinition) SetComputed(computed bool) *BaseFieldDefinition {
	d.ListDataDefinition.SetComputed(computed)
	return d
}

// SetInternal is setInternal().
func (d *BaseFieldDefinition) SetInternal(internal bool) *BaseFieldDefinition {
	d.ListDataDefinition.SetInternal(internal)
	return d
}

// SetClass is setClass(): the field item list class.
func (d *BaseFieldDefinition) SetClass(class string) *BaseFieldDefinition {
	d.ListDataDefinition.SetClass(class)
	return d
}

// SetConstraints is setConstraints().
func (d *BaseFieldDefinition) SetConstraints(constraints *phparray.Array) *BaseFieldDefinition {
	d.ListDataDefinition.SetConstraints(constraints)
	return d
}

// AddConstraint is addConstraint().
func (d *BaseFieldDefinition) AddConstraint(name string, options any) *BaseFieldDefinition {
	d.ListDataDefinition.AddConstraint(name, options)
	return d
}

// SetItemDefinition is setItemDefinition().
func (d *BaseFieldDefinition) SetItemDefinition(definition typeddata.DataDefinitionInterface) *BaseFieldDefinition {
	d.ListDataDefinition.SetItemDefinition(definition)
	return d
}

// SetPropertyConstraints is setPropertyConstraints().
func (d *BaseFieldDefinition) SetPropertyConstraints(name string, constraints *phparray.Array) *BaseFieldDefinition {
	c := d.item().Constraints()
	cd, ok := c.Value("ComplexData").(*phparray.Array)
	if !ok {
		cd = phparray.New()
		c.Set("ComplexData", cd)
	}
	props, ok := cd.Value("properties").(*phparray.Array)
	if !ok {
		props = phparray.New()
		cd.Set("properties", props)
	}
	props.Set(name, constraints)
	d.item().SetConstraints(c)
	return d
}

// AddPropertyConstraints is addPropertyConstraints().
func (d *BaseFieldDefinition) AddPropertyConstraints(name string, constraints *phparray.Array) *BaseFieldDefinition {
	complex, _ := d.item().Constraint("ComplexData").(*phparray.Array)
	if complex == nil {
		complex = phparray.New()
	}
	itemConstraints, ok := complex.Value("properties").(*phparray.Array)
	if !ok {
		// Options without a "properties" key are deprecated (drupal:11.4.0).
		itemConstraints = complex.Copy()
	} else {
		itemConstraints = itemConstraints.Copy()
	}
	if existing, ok := itemConstraints.Value(name).(*phparray.Array); ok {
		merged := constraints.Copy()
		for k, v := range existing.All() {
			if !merged.Has(k) {
				merged.Set(k, v)
			}
		}
		itemConstraints.Set(name, merged)
	} else {
		itemConstraints.Set(name, constraints)
	}
	d.item().AddConstraint("ComplexData", phparray.Of("properties", itemConstraints))
	return d
}

// SetDisplayOptions is setDisplayOptions().
func (d *BaseFieldDefinition) SetDisplayOptions(displayContext string, options *phparray.Array) *BaseFieldDefinition {
	setDisplayOptions(d.def(), displayContext, options)
	return d
}

// SetDisplayConfigurable is setDisplayConfigurable().
func (d *BaseFieldDefinition) SetDisplayConfigurable(displayContext string, configurable bool) *BaseFieldDefinition {
	setDisplayConfigurable(d.def(), displayContext, configurable)
	return d
}

// DisplayOptions is getDisplayOptions().
func (d *BaseFieldDefinition) DisplayOptions(displayContext string) *phparray.Array {
	return getDisplayOptions(d.def(), displayContext)
}

// IsDisplayConfigurable is isDisplayConfigurable().
func (d *BaseFieldDefinition) IsDisplayConfigurable(displayContext string) bool {
	return isDisplayConfigurable(d.def(), displayContext)
}

// DefaultValueLiteral is getDefaultValueLiteral().
func (d *BaseFieldDefinition) DefaultValueLiteral() *phparray.Array {
	if v, ok := d.def().Value("default_value").(*phparray.Array); ok {
		return v
	}
	return phparray.New()
}

// DefaultValueCallback is getDefaultValueCallback().
func (d *BaseFieldDefinition) DefaultValueCallback() any {
	return d.def().Value("default_value_callback")
}

// DefaultValue is getDefaultValue(): the callback's or the literal value, normalized, then
// processed by the item list class.
func (d *BaseFieldDefinition) DefaultValue(entity FieldableEntity) (*phparray.Array, error) {
	var value any
	if cb := d.DefaultValueCallback(); phparray.ToBool(cb) {
		v, err := callCallback(cb, entity, d)
		if err != nil {
			return nil, err
		}
		value = v
	} else {
		value = d.DefaultValueLiteral()
	}
	norm, err := NormalizeValue(value, d.MainPropertyName())
	if err != nil {
		return nil, err
	}
	return processDefaultValue(d.Class(), norm, entity, d)
}

// SetDefaultValue is setDefaultValue(): a scalar becomes [[main property => value]], an
// item becomes a list of one item, and NULL an empty list.
func (d *BaseFieldDefinition) SetDefaultValue(value any) *BaseFieldDefinition {
	if value == nil {
		value = phparray.New()
	}
	a, isArray := value.(*phparray.Array)
	switch {
	case !isArray:
		value = phparray.List(phparray.Of(d.MainPropertyName(), value))
	case a.Len() > 0 && !phparray.IsNumeric(a.Keys()[0]):
		value = phparray.Of(int64(0), a)
	}
	d.def().Set("default_value", value)
	return d
}

// SetDefaultValueCallback is setDefaultValueCallback(): callbacks are names (strings).
func (d *BaseFieldDefinition) SetDefaultValueCallback(callback any) (*BaseFieldDefinition, error) {
	if err := checkCallback(callback); err != nil {
		return nil, err
	}
	d.def().Set("default_value_callback", callback)
	return d, nil
}

// InitialValue is getInitialValue().
func (d *BaseFieldDefinition) InitialValue() (*phparray.Array, error) {
	return NormalizeValue(d.def().Value("initial_value"), d.MainPropertyName())
}

// SetInitialValue is setInitialValue(): multiple-value fields have none.
func (d *BaseFieldDefinition) SetInitialValue(value any) (*BaseFieldDefinition, error) {
	if d.IsMultiple() {
		return nil, errorf(ErrField, "Multi-value fields can not have an initial value.")
	}
	norm, err := NormalizeValue(value, d.MainPropertyName())
	if err != nil {
		return nil, err
	}
	d.def().Set("initial_value", norm)
	return d, nil
}

// InitialValueFromField is getInitialValueFromField().
func (d *BaseFieldDefinition) InitialValueFromField() string {
	return phparray.ScalarString(d.def().Value("initial_value_from_field"))
}

// SetInitialValueFromField is setInitialValueFromField().
func (d *BaseFieldDefinition) SetInitialValueFromField(fieldName string, defaultValue any) (*BaseFieldDefinition, error) {
	d.def().Set("initial_value_from_field", fieldName)
	return d.SetInitialValue(defaultValue)
}

// PropertyDefinition is getPropertyDefinition().
func (d *BaseFieldDefinition) PropertyDefinition(name string) typeddata.DataDefinitionInterface {
	p, _ := d.PropertyDefinitions().Value(name).(typeddata.DataDefinitionInterface)
	return p
}

// PropertyDefinitions is getPropertyDefinitions(): the item class's propertyDefinitions().
func (d *BaseFieldDefinition) PropertyDefinitions() *phparray.Array {
	if d.propertyDefinitions == nil {
		if c := LookupClass(d.ItemDefinition().Class()); c != nil && c.PropertyDefinitions != nil {
			d.propertyDefinitions = c.PropertyDefinitions(d)
		}
		if d.propertyDefinitions == nil {
			return phparray.New()
		}
	}
	return d.propertyDefinitions
}

// PropertyNames is getPropertyNames().
func (d *BaseFieldDefinition) PropertyNames() []string {
	out := []string{}
	for _, k := range d.PropertyDefinitions().Keys() {
		out = append(out, phparray.ScalarString(k))
	}
	return out
}

// MainPropertyName is getMainPropertyName(): the item class's mainPropertyName().
func (d *BaseFieldDefinition) MainPropertyName() string {
	return mainPropertyNameOf(d.ItemDefinition())
}

// TargetEntityTypeID is getTargetEntityTypeId().
func (d *BaseFieldDefinition) TargetEntityTypeID() string {
	return phparray.ScalarString(d.def().Value("entity_type"))
}

// SetTargetEntityTypeID is setTargetEntityTypeId().
func (d *BaseFieldDefinition) SetTargetEntityTypeID(entityTypeID string) *BaseFieldDefinition {
	d.def().Set("entity_type", entityTypeID)
	return d
}

// TargetBundle is getTargetBundle().
func (d *BaseFieldDefinition) TargetBundle() string {
	return phparray.ScalarString(d.def().Value("bundle"))
}

// SetTargetBundle is setTargetBundle().
func (d *BaseFieldDefinition) SetTargetBundle(bundle string) *BaseFieldDefinition {
	d.def().Set("bundle", bundle)
	return d
}

// Schema is getSchema(): the field type class's schema() with Drupal's default keys.
func (d *BaseFieldDefinition) Schema() (*phparray.Array, error) {
	if d.schema != nil {
		return d.schema, nil
	}
	if d.fieldTypeManager == nil {
		return nil, errorf(ErrLogic, "no field type manager to read the schema of field type "+d.typ)
	}
	def, err := d.fieldTypeManager.Definition(d.typ, true)
	if err != nil {
		return nil, err
	}
	class := ""
	if def != nil {
		class = phparray.ScalarString(def.Value("class"))
	}
	c := LookupClass(class)
	if c == nil || c.Schema == nil {
		return nil, errorf(ErrLogic, `Class "`+class+`" not found`)
	}
	schema := c.Schema(d).Copy()
	for _, k := range []string{"columns", "unique keys", "indexes", "foreign keys"} {
		if !schema.Has(k) {
			schema.Set(k, phparray.New())
		}
	}
	indexes := d.indexes.Copy()
	if si, ok := schema.Value("indexes").(*phparray.Array); ok {
		for k, v := range si.All() {
			if !indexes.Has(k) {
				indexes.Set(k, v)
			}
		}
	}
	schema.Set("indexes", indexes)
	d.schema = schema
	return schema, nil
}

// Columns is getColumns().
func (d *BaseFieldDefinition) Columns() (*phparray.Array, error) {
	s, err := d.Schema()
	if err != nil {
		return nil, err
	}
	c, _ := s.Value("columns").(*phparray.Array)
	return c, nil
}

// HasCustomStorage is hasCustomStorage(): computed fields always have.
func (d *BaseFieldDefinition) HasCustomStorage() bool {
	return phparray.ToBool(d.def().Value("custom_storage")) || d.IsComputed()
}

// IsBaseField is isBaseField().
func (d *BaseFieldDefinition) IsBaseField() bool { return true }

// SetCustomStorage is setCustomStorage(): computed fields cannot be stored.
func (d *BaseFieldDefinition) SetCustomStorage(customStorage bool) (*BaseFieldDefinition, error) {
	if !customStorage && d.IsComputed() {
		return nil, errorf(ErrLogic, "Entity storage cannot store a computed field.")
	}
	d.def().Set("custom_storage", customStorage)
	return d, nil
}

// FieldStorageDefinition is getFieldStorageDefinition(): the definition itself.
func (d *BaseFieldDefinition) FieldStorageDefinition() FieldStorageDefinitionInterface { return d }

// UniqueStorageIdentifier is getUniqueStorageIdentifier().
func (d *BaseFieldDefinition) UniqueStorageIdentifier() string {
	return d.TargetEntityTypeID() + "-" + d.Name()
}

// UniqueIdentifier is getUniqueIdentifier().
func (d *BaseFieldDefinition) UniqueIdentifier() string {
	if b := d.TargetBundle(); b != "" {
		return d.TargetEntityTypeID() + "-" + b + "-" + d.Name()
	}
	return d.UniqueStorageIdentifier()
}

// IsDeleted is isDeleted().
func (d *BaseFieldDefinition) IsDeleted() bool { return phparray.ToBool(d.def().Value("deleted")) }

// SetDeleted is setDeleted().
func (d *BaseFieldDefinition) SetDeleted(deleted bool) *BaseFieldDefinition {
	d.def().Set("deleted", deleted)
	return d
}

// IsStorageRequired is isStorageRequired().
func (d *BaseFieldDefinition) IsStorageRequired() bool {
	if v := d.def().Value("storage_required"); v != nil {
		return phparray.ToBool(v)
	}
	return d.IsRequired()
}

// SetStorageRequired is setStorageRequired().
func (d *BaseFieldDefinition) SetStorageRequired(required bool) *BaseFieldDefinition {
	d.def().Set("storage_required", required)
	return d
}

// IsInternal is isInternal().
func (d *BaseFieldDefinition) IsInternal() bool { return phparray.ToBool(d.def().Value("internal")) }

// Clone is `clone $definition` (__clone()): the item definition is copied and points at
// the copy, whose property definitions are recomputed.
func (d *BaseFieldDefinition) Clone() *BaseFieldDefinition {
	c := &BaseFieldDefinition{typ: d.typ, schema: d.schema, indexes: d.indexes.Copy(), fieldTypeManager: d.fieldTypeManager}
	c.InitList(c, d.def().Copy(), nil)
	c.SetTypedDataManager(d.TypedDataManager())
	switch item := d.ItemDefinition().(type) {
	case *FieldItemDataDefinition:
		c.SetItemDefinition(item.clone(c))
	default:
		c.SetItemDefinition(item)
	}
	return c
}

// SetTypedDataManager sets the typed data manager of the definition and its item
// definition (PHP's \Drupal::typedDataManager() fallback, which resolves the item class).
func (d *BaseFieldDefinition) SetTypedDataManager(m typeddata.ManagerInterface) {
	d.ListDataDefinition.SetTypedDataManager(m)
	if item, ok := d.ItemDefinition().(*FieldItemDataDefinition); ok {
		item.SetTypedDataManager(m)
	}
}
