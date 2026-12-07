package field

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// FieldDefinition is Drupal\Core\Field\FieldDefinition: a bundle field on top of a field
// storage definition.
type FieldDefinition struct {
	typeddata.ListDataDefinition

	fieldStorageDefinition FieldStorageDefinitionInterface
	fieldTypeManager       FieldTypePluginManagerInterface
}

var _ FieldDefinitionInterface = (*FieldDefinition)(nil)

func newFieldDefinition(m FieldTypePluginManagerInterface, values *phparray.Array, item typeddata.DataDefinitionInterface) *FieldDefinition {
	d := &FieldDefinition{fieldTypeManager: m}
	d.InitList(d, values, item)
	return d
}

// CreateFieldDefinitionFromStorage is FieldDefinition::createFromFieldStorageDefinition().
func CreateFieldDefinitionFromStorage(m FieldTypePluginManagerInterface, storage FieldStorageDefinitionInterface) *FieldDefinition {
	return newFieldDefinition(m, nil, nil).SetFieldStorageDefinition(storage)
}

// CreateFieldDefinition is FieldDefinition::create($item_type) (ListDataDefinition's
// createFromItemType()): the item definition comes from the typed data manager.
func CreateFieldDefinition(m FieldTypePluginManagerInterface, tdm typeddata.ManagerInterface, itemType string) (*FieldDefinition, error) {
	var item typeddata.DataDefinitionInterface
	if tdm != nil {
		var err error
		if item, err = tdm.CreateDataDefinition(itemType); err != nil {
			return nil, err
		}
	}
	d := newFieldDefinition(m, nil, item)
	d.SetTypedDataManager(tdm)
	return d, nil
}

// CreateFieldDefinitionFromDataType is FieldDefinition::createFromDataType($type): PHP's
// self::create() makes `new static(['type' => $type])` with "any" items.
func CreateFieldDefinitionFromDataType(m FieldTypePluginManagerInterface, dataType string) *FieldDefinition {
	return newFieldDefinition(m, phparray.Of("type", dataType), typeddata.Create("any"))
}

func (d *FieldDefinition) def() *phparray.Array { return d.Definition() }

func (d *FieldDefinition) item() typeddata.Settable {
	if s, ok := d.ItemDefinition().(typeddata.Settable); ok {
		return s
	}
	return typeddata.Create("any")
}

// Name is getName(): the storage's.
func (d *FieldDefinition) Name() string { return d.fieldStorageDefinition.Name() }

// Type is getType(): the storage's.
func (d *FieldDefinition) Type() string { return d.fieldStorageDefinition.Type() }

// TargetEntityTypeID is getTargetEntityTypeId(): the storage's.
func (d *FieldDefinition) TargetEntityTypeID() string {
	return d.fieldStorageDefinition.TargetEntityTypeID()
}

// SetTargetBundle is setTargetBundle().
func (d *FieldDefinition) SetTargetBundle(bundle string) *FieldDefinition {
	d.def().Set("bundle", bundle)
	return d
}

// TargetBundle is getTargetBundle().
func (d *FieldDefinition) TargetBundle() string {
	return phparray.ScalarString(d.def().Value("bundle"))
}

// SetDisplayConfigurable is setDisplayConfigurable().
func (d *FieldDefinition) SetDisplayConfigurable(displayContext string, configurable bool) *FieldDefinition {
	setDisplayConfigurable(d.def(), displayContext, configurable)
	return d
}

// IsDisplayConfigurable is isDisplayConfigurable().
func (d *FieldDefinition) IsDisplayConfigurable(displayContext string) bool {
	return isDisplayConfigurable(d.def(), displayContext)
}

// SetDisplayOptions is setDisplayOptions().
func (d *FieldDefinition) SetDisplayOptions(displayContext string, options *phparray.Array) *FieldDefinition {
	setDisplayOptions(d.def(), displayContext, options)
	return d
}

// DisplayOptions is getDisplayOptions().
func (d *FieldDefinition) DisplayOptions(displayContext string) *phparray.Array {
	return getDisplayOptions(d.def(), displayContext)
}

// DefaultValueLiteral is getDefaultValueLiteral().
func (d *FieldDefinition) DefaultValueLiteral() *phparray.Array {
	if v, ok := d.def().Value("default_value").(*phparray.Array); ok {
		return v
	}
	return phparray.New()
}

// SetDefaultValueCallback is setDefaultValueCallback().
func (d *FieldDefinition) SetDefaultValueCallback(callback any) (*FieldDefinition, error) {
	if err := checkCallback(callback); err != nil {
		return nil, err
	}
	d.def().Set("default_value_callback", callback)
	return d, nil
}

// DefaultValueCallback is getDefaultValueCallback().
func (d *FieldDefinition) DefaultValueCallback() any { return d.def().Value("default_value_callback") }

// SetDefaultValue is setDefaultValue(): normalized with the storage's main property.
func (d *FieldDefinition) SetDefaultValue(value any) (*FieldDefinition, error) {
	norm, err := NormalizeValue(value, d.fieldStorageDefinition.MainPropertyName())
	if err != nil {
		return nil, err
	}
	d.def().Set("default_value", norm)
	return d, nil
}

// DefaultValue is getDefaultValue().
func (d *FieldDefinition) DefaultValue(entity FieldableEntity) (*phparray.Array, error) {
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
	norm, err := NormalizeValue(value, d.fieldStorageDefinition.MainPropertyName())
	if err != nil {
		return nil, err
	}
	return processDefaultValue(d.Class(), norm, entity, d)
}

// SetTranslatable is setTranslatable().
func (d *FieldDefinition) SetTranslatable(translatable bool) *FieldDefinition {
	d.def().Set("translatable", translatable)
	return d
}

// IsTranslatable is isTranslatable(): only if the storage is translatable too.
func (d *FieldDefinition) IsTranslatable() bool {
	return phparray.ToBool(d.def().Value("translatable")) && d.fieldStorageDefinition.IsTranslatable()
}

// SetFieldStorageDefinition is setFieldStorageDefinition(): a new item definition with the
// field type's default field settings.
func (d *FieldDefinition) SetFieldStorageDefinition(storage FieldStorageDefinitionInterface) *FieldDefinition {
	d.fieldStorageDefinition = storage
	item := CreateFieldItemDataDefinition(d)
	d.SetItemDefinition(item)
	settings := phparray.New()
	if d.fieldTypeManager != nil {
		if s := d.fieldTypeManager.DefaultFieldSettings(storage.Type()); s != nil {
			settings = s.Copy()
		}
	}
	item.SetSettings(settings)
	return d
}

// FieldStorageDefinition is getFieldStorageDefinition().
func (d *FieldDefinition) FieldStorageDefinition() FieldStorageDefinitionInterface {
	return d.fieldStorageDefinition
}

// UniqueIdentifier is getUniqueIdentifier().
func (d *FieldDefinition) UniqueIdentifier() string {
	return d.TargetEntityTypeID() + "-" + d.TargetBundle() + "-" + d.Name()
}

// Setting is getSetting(): the field's, else the storage's.
func (d *FieldDefinition) Setting(name string) any {
	if d.ItemDefinition().Settings().Has(name) {
		return d.ItemDefinition().Setting(name)
	}
	return d.fieldStorageDefinition.Setting(name)
}

// Settings is getSettings(): the field's settings, then the storage's.
func (d *FieldDefinition) Settings() *phparray.Array {
	s := d.ItemDefinition().Settings().Copy()
	for k, v := range d.fieldStorageDefinition.Settings().All() {
		if !s.Has(k) {
			s.Set(k, v)
		}
	}
	return s
}

// SetSetting is setSetting().
func (d *FieldDefinition) SetSetting(name string, value any) *FieldDefinition {
	d.item().SetSetting(name, value)
	return d
}

// SetSettings is setSettings().
func (d *FieldDefinition) SetSettings(settings *phparray.Array) *FieldDefinition {
	for k, v := range settings.All() {
		d.item().SetSetting(phparray.ScalarString(k), v)
	}
	return d
}

// SetLabel is setLabel().
func (d *FieldDefinition) SetLabel(label any) *FieldDefinition {
	d.ListDataDefinition.SetLabel(label)
	return d
}

// SetDescription is setDescription().
func (d *FieldDefinition) SetDescription(description any) *FieldDefinition {
	d.ListDataDefinition.SetDescription(description)
	return d
}

// SetRequired is setRequired().
func (d *FieldDefinition) SetRequired(required bool) *FieldDefinition {
	d.ListDataDefinition.SetRequired(required)
	return d
}

// SetClass is setClass().
func (d *FieldDefinition) SetClass(class string) *FieldDefinition {
	d.ListDataDefinition.SetClass(class)
	return d
}

// SetItemDefinition is setItemDefinition().
func (d *FieldDefinition) SetItemDefinition(definition typeddata.DataDefinitionInterface) *FieldDefinition {
	d.ListDataDefinition.SetItemDefinition(definition)
	return d
}
