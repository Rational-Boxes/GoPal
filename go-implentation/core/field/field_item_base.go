package field

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// FieldItemInterface is Drupal\Core\Field\FieldItemInterface: a field item is complex data
// whose properties are the field type's property definitions. PHP's magic property access
// ($item->value) is Property, SetProperty, IssetProperty and UnsetProperty.
type FieldItemInterface interface {
	typeddata.ComplexDataInterface
	// Entity is getEntity(): nil when the item is not attached to an entity.
	Entity() FieldableEntity
	// Langcode is getLangcode().
	Langcode() string
	// FieldDefinition is getFieldDefinition(): nil without a field item definition.
	FieldDefinition() FieldDefinitionInterface
	// Property is __get($name).
	Property(name string) any
	// SetProperty is __set($name, $value).
	SetProperty(name string, value any) error
	// IssetProperty is __isset($name).
	IssetProperty(name string) bool
	// UnsetProperty is __unset($name).
	UnsetProperty(name string) error
	// PreSave is preSave().
	PreSave() error
	// PostSave is postSave($update): whether the item changed and the entity must be
	// re-saved.
	PostSave(update bool) (bool, error)
	// Delete is delete().
	Delete() error
	// DeleteRevision is deleteRevision().
	DeleteRevision() error
}

// FieldItemDataDefinitionInterface is FieldItemDataDefinitionInterface: the item definition
// knows its field definition.
type FieldItemDataDefinitionInterface interface {
	typeddata.ComplexDataDefinitionInterface
	FieldDefinition() FieldDefinitionInterface
}

// FieldItemBase is Drupal\Core\Field\FieldItemBase, the base of field items: a Map whose
// computed properties are created up front (so that they are cloned with the item), whose
// scalar values are the value of the first property, and which accepts values for
// properties it does not define.
type FieldItemBase struct {
	typeddata.Map
}

var _ FieldItemInterface = (*FieldItemBase)(nil)

// InitFieldItem is FieldItemBase::__construct($definition, $name, $parent) for the
// outermost value this. PHP takes the typed data manager from \Drupal; Gopal takes the
// definition's, which the typed data manager sets before it instantiates the item.
func (i *FieldItemBase) InitFieldItem(this FieldItemInterface, definition typeddata.DataDefinitionInterface, name any, parent typeddata.TraversableTypedDataInterface) error {
	i.InitMap(this, definition, name, parent)
	cd, ok := definition.(typeddata.ComplexDataDefinitionInterface)
	if !ok || cd == nil {
		return nil
	}
	// Initialize computed properties by default, such that they get cloned with the
	// whole item.
	for propertyName, d := range cd.PropertyDefinitions().All() {
		pd, ok := d.(typeddata.DataDefinitionInterface)
		if !ok || !pd.IsComputed() {
			continue
		}
		m := definitionManager(definition)
		if m == nil {
			return errorf(ErrLogic, "no typed data manager to create the computed property "+phparray.ScalarString(propertyName))
		}
		p, err := m.PropertyInstance(this, propertyName, nil)
		if err != nil {
			return err
		}
		i.RawProperties().Set(propertyName, p)
	}
	return nil
}

// definitionManager is the typed data manager of a definition (PHP's \Drupal::typedDataManager()).
func definitionManager(definition any) typeddata.TypedDataManagerInterface {
	if d, ok := definition.(interface {
		TypedDataManager() typeddata.ManagerInterface
	}); ok {
		m, _ := d.TypedDataManager().(typeddata.TypedDataManagerInterface)
		return m
	}
	return nil
}

// FieldItemBaseOf returns i (the embedded base, for code that works on any field item).
func (i *FieldItemBase) FieldItemBaseOf() *FieldItemBase { return i }

func (i *FieldItemBase) self() FieldItemInterface {
	if s, ok := i.This().(FieldItemInterface); ok {
		return s
	}
	return i
}

// Entity is getEntity(): the entity of the parent list.
func (i *FieldItemBase) Entity() FieldableEntity {
	if l, ok := i.Parent().(FieldItemListInterface); ok && l != nil {
		return l.Entity()
	}
	return nil
}

// Langcode is getLangcode(): the parent list's language.
func (i *FieldItemBase) Langcode() string {
	if l, ok := i.Parent().(FieldItemListInterface); ok && l != nil {
		return l.Langcode()
	}
	return ""
}

// FieldDefinition is getFieldDefinition().
func (i *FieldItemBase) FieldDefinition() FieldDefinitionInterface {
	if d, ok := i.DataDefinition().(interface {
		FieldDefinition() FieldDefinitionInterface
	}); ok {
		return d.FieldDefinition()
	}
	return nil
}

// Settings is getSettings() (protected in PHP).
func (i *FieldItemBase) Settings() *phparray.Array {
	if d := i.self().FieldDefinition(); d != nil {
		return d.Settings()
	}
	return phparray.New()
}

// Setting is getSetting() (protected in PHP).
func (i *FieldItemBase) Setting(name string) any {
	if d := i.self().FieldDefinition(); d != nil {
		return d.Setting(name)
	}
	return nil
}

func (i *FieldItemBase) propertyDefinitions() *phparray.Array {
	if cd, ok := i.DataDefinition().(typeddata.ComplexDataDefinitionInterface); ok && cd != nil {
		return cd.PropertyDefinitions()
	}
	return phparray.New()
}

// SetValue is setValue(): a value that is not an array is the value of the first
// property.
func (i *FieldItemBase) SetValue(values any, notify bool) error {
	if values != nil {
		if _, ok := values.(*phparray.Array); !ok {
			var key any = ""
			if keys := i.propertyDefinitions().Keys(); len(keys) > 0 {
				key = keys[0]
			}
			values = phparray.Of(key, values)
		}
	}
	return i.Map.SetValue(values, notify)
}

// Set is Map::set() with FieldItemBase's writePropertyValue().
func (i *FieldItemBase) Set(propertyName string, value any, notify bool) error {
	if err := i.WritePropertyValue(propertyName, value); err != nil {
		return err
	}
	i.This().(typeddata.TraversableTypedDataInterface).OnChange(propertyName, notify)
	return nil
}

// WritePropertyValue is writePropertyValue(): an existing property object is updated,
// otherwise the plain value is stored, for defined and undefined properties alike.
func (i *FieldItemBase) WritePropertyValue(propertyName string, value any) error {
	if p, ok := i.RawProperties().Get(propertyName); ok && p != nil {
		return p.(typeddata.TypedDataInterface).SetValue(value, false)
	}
	i.rawValues().Set(propertyName, value)
	return nil
}

// rawValues is $this->values, created when it is NULL.
func (i *FieldItemBase) rawValues() *phparray.Array {
	v := i.RawValues()
	if v == nil {
		v = phparray.New()
		i.SetRawValues(v)
	}
	return v
}

// Property is __get(): the property object's value, else the plain value (possibly of a
// property that is not defined).
func (i *FieldItemBase) Property(name string) any {
	if p, ok := i.RawProperties().Get(name); ok && p != nil {
		return p.(typeddata.TypedDataInterface).Value()
	}
	if v := i.RawValues(); v != nil {
		return v.Value(name)
	}
	return nil
}

// SetProperty is __set(): typed data values are unwrapped.
func (i *FieldItemBase) SetProperty(name string, value any) error {
	if td, ok := value.(typeddata.TypedDataInterface); ok && td != nil {
		value = td.Value()
	}
	return i.This().(typeddata.ComplexDataInterface).Set(name, value, true)
}

// IssetProperty is __isset().
func (i *FieldItemBase) IssetProperty(name string) bool {
	if p, ok := i.RawProperties().Get(name); ok && p != nil {
		return p.(typeddata.TypedDataInterface).Value() != nil
	}
	if v := i.RawValues(); v != nil {
		return v.Value(name) != nil
	}
	return false
}

// UnsetProperty is __unset(): a defined property is set to NULL, a plain value removed.
func (i *FieldItemBase) UnsetProperty(name string) error {
	if cd, ok := i.DataDefinition().(typeddata.ComplexDataDefinitionInterface); ok && cd != nil && cd.PropertyDefinition(name) != nil {
		return i.This().(typeddata.ComplexDataInterface).Set(name, nil, true)
	}
	if v := i.RawValues(); v != nil {
		v.Delete(name)
	}
	return nil
}

// PreSave is preSave().
func (i *FieldItemBase) PreSave() error { return nil }

// PostSave is postSave().
func (i *FieldItemBase) PostSave(bool) (bool, error) { return false, nil }

// Delete is delete().
func (i *FieldItemBase) Delete() error { return nil }

// DeleteRevision is deleteRevision().
func (i *FieldItemBase) DeleteRevision() error { return nil }

// TypedDataManagerOf is the typed data manager field type static methods use (PHP's
// \Drupal::typedDataManager()): the storage definition's, else its field type manager's.
func TypedDataManagerOf(storage any) typeddata.TypedDataManagerInterface {
	if m := definitionManager(storage); m != nil {
		return m
	}
	if d, ok := storage.(interface {
		FieldTypeManager() FieldTypePluginManagerInterface
	}); ok {
		if p, ok := d.FieldTypeManager().(interface {
			TypedDataManagerService() typeddata.TypedDataManagerInterface
		}); ok {
			return p.TypedDataManagerService()
		}
	}
	return nil
}

// ServiceOf is \Drupal::service($id) for field type static methods: the service from the
// container of the definition's field type manager, nil when there is none.
func ServiceOf(definition any, id string) any {
	d, ok := definition.(interface {
		FieldTypeManager() FieldTypePluginManagerInterface
	})
	if !ok {
		return nil
	}
	if s, ok := d.FieldTypeManager().(interface{ Service(id string) any }); ok {
		return s.Service(id)
	}
	return nil
}
