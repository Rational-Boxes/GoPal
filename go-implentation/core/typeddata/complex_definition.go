package typeddata

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// ComplexDataDefinitionBase is ComplexDataDefinitionBase. PropertyDefinitions is
// abstract: the outermost value must implement ComplexDataDefinitionInterface.
type ComplexDataDefinitionBase struct {
	DataDefinition
	propertyDefinitions *phparray.Array
}

// PropertyDefinition is getPropertyDefinition().
func (d *ComplexDataDefinitionBase) PropertyDefinition(name string) DataDefinitionInterface {
	cd, ok := d.this.(ComplexDataDefinitionInterface)
	if !ok {
		return nil
	}
	def, _ := cd.PropertyDefinitions().Value(name).(DataDefinitionInterface)
	return def
}

// MainPropertyName is getMainPropertyName(): NULL.
func (d *ComplexDataDefinitionBase) MainPropertyName() string { return "" }

// RawPropertyDefinitions is the protected $this->propertyDefinitions (nil until set).
func (d *ComplexDataDefinitionBase) RawPropertyDefinitions() *phparray.Array {
	return d.propertyDefinitions
}

// SetRawPropertyDefinitions sets the protected $this->propertyDefinitions.
func (d *ComplexDataDefinitionBase) SetRawPropertyDefinitions(defs *phparray.Array) {
	d.propertyDefinitions = defs
}

// MapDataDefinition is MapDataDefinition: a map whose property definitions are set one
// by one.
type MapDataDefinition struct {
	ComplexDataDefinitionBase
	mainPropertyName string
}

var _ ComplexDataDefinitionInterface = (*MapDataDefinition)(nil)

// CreateMapDataDefinition is MapDataDefinition::create($type) ("map" when type is "").
func CreateMapDataDefinition(dataType string) *MapDataDefinition {
	if dataType == "" {
		dataType = "map"
	}
	d := &MapDataDefinition{}
	d.Init(d, phparray.Of("type", dataType))
	return d
}

// NewMapDataDefinition is `new MapDataDefinition($values)`.
func NewMapDataDefinition(values *phparray.Array) *MapDataDefinition {
	d := &MapDataDefinition{}
	d.Init(d, values)
	return d
}

// Clone is `clone $definition`: the definition array is copied, the property definition
// objects are shared.
func (d *MapDataDefinition) Clone() *MapDataDefinition {
	c := &MapDataDefinition{mainPropertyName: d.mainPropertyName}
	c.Init(c, d.definition.Copy())
	c.manager = d.manager
	if d.propertyDefinitions != nil {
		props := phparray.New()
		for k, v := range d.propertyDefinitions.All() {
			props.Set(k, v)
		}
		c.propertyDefinitions = props
	}
	return c
}

// PropertyDefinitions is getPropertyDefinitions().
func (d *MapDataDefinition) PropertyDefinitions() *phparray.Array {
	if d.propertyDefinitions == nil {
		d.propertyDefinitions = phparray.New()
	}
	return d.propertyDefinitions
}

// SetPropertyDefinition is setPropertyDefinition(): a nil definition removes the property.
func (d *MapDataDefinition) SetPropertyDefinition(name string, definition DataDefinitionInterface) *MapDataDefinition {
	if definition != nil {
		d.PropertyDefinitions().Set(name, definition)
	} else if d.propertyDefinitions != nil {
		d.propertyDefinitions.Delete(name)
	}
	return d
}

// MainPropertyName is getMainPropertyName().
func (d *MapDataDefinition) MainPropertyName() string { return d.mainPropertyName }

// SetMainPropertyName is setMainPropertyName().
func (d *MapDataDefinition) SetMainPropertyName(name string) *MapDataDefinition {
	d.mainPropertyName = name
	return d
}

// DataReferenceDefinitionInterface is DataReferenceDefinitionInterface.
type DataReferenceDefinitionInterface interface {
	DataDefinitionInterface
	TargetDefinition() DataDefinitionInterface
}

// DataReferenceDefinition is DataReferenceDefinition: data type "TARGET_reference".
type DataReferenceDefinition struct {
	DataDefinition
	targetDefinition DataDefinitionInterface
}

var _ DataReferenceDefinitionInterface = (*DataReferenceDefinition)(nil)

// CreateDataReferenceDefinition is DataReferenceDefinition::create($target_data_type):
// the target definition comes from the typed data manager.
func CreateDataReferenceDefinition(m TypedDataManagerInterface, targetDataType string) (*DataReferenceDefinition, error) {
	d := &DataReferenceDefinition{}
	d.Init(d, phparray.Of("type", targetDataType+"_reference"))
	if m == nil {
		return nil, logicf("no typed data manager")
	}
	d.SetTypedDataManager(m)
	target, err := m.CreateDataDefinition(targetDataType)
	if err != nil {
		return nil, err
	}
	d.targetDefinition = target
	return d, nil
}

// TargetDefinition is getTargetDefinition().
func (d *DataReferenceDefinition) TargetDefinition() DataDefinitionInterface {
	return d.targetDefinition
}

// SetTargetDefinition is setTargetDefinition().
func (d *DataReferenceDefinition) SetTargetDefinition(definition DataDefinitionInterface) *DataReferenceDefinition {
	d.targetDefinition = definition
	return d
}

// DataReferenceTargetDefinition is DataReferenceTargetDefinition: required, but without
// the NotNull constraint (ValidReference validates the field item instead).
type DataReferenceTargetDefinition struct {
	DataDefinition
}

// CreateDataReferenceTargetDefinition is DataReferenceTargetDefinition::create($type).
func CreateDataReferenceTargetDefinition(dataType string) *DataReferenceTargetDefinition {
	d := &DataReferenceTargetDefinition{}
	d.Init(d, phparray.Of("type", dataType))
	return d
}

// Constraints is getConstraints() without NotNull.
func (d *DataReferenceTargetDefinition) Constraints() *phparray.Array {
	c := d.DataDefinition.Constraints()
	c.Delete("NotNull")
	return c
}

// DataReferenceBase is DataReferenceBase: data that references a target data object.
// Subclasses implement TargetIdentifier().
type DataReferenceBase struct {
	TypedData
	target TypedDataInterface
}

// Target is getTarget().
func (d *DataReferenceBase) Target() TypedDataInterface { return d.target }

// SetRawTarget sets the protected $this->target.
func (d *DataReferenceBase) SetRawTarget(target TypedDataInterface) { d.target = target }

// Value is getValue(): the target's value.
func (d *DataReferenceBase) Value() any {
	if t := d.this.(DataReferenceInterface).Target(); t != nil {
		return t.Value()
	}
	return nil
}

// SetValue is setValue(): the target is created from the value.
func (d *DataReferenceBase) SetValue(value any, notify bool) error {
	rd, ok := d.definition.(DataReferenceDefinitionInterface)
	m := d.this.TypedDataManager()
	if !ok || m == nil {
		return logicf("a data reference needs a reference definition and a typed data manager")
	}
	t, err := m.Create(rd.TargetDefinition(), value, nil, nil)
	if err != nil {
		return err
	}
	d.target = t
	d.NotifyParent(notify)
	return nil
}

// TypeGetter is the getType() method getString() requires of a reference.
type TypeGetter interface{ Type() string }

// String is getString(): "TYPE:TARGET_ID". PHP throws a \BadMethodCallException when
// the class has no getType(); Go returns "".
func (d *DataReferenceBase) String() string {
	t, ok := d.this.(TypeGetter)
	if !ok {
		return ""
	}
	return t.Type() + ":" + phpString(d.this.(DataReferenceInterface).TargetIdentifier())
}

// LanguageReference is the "language_reference" data type.
type LanguageReference struct{ DataReferenceBase }

// NewLanguageReference is `new LanguageReference(...)`.
func NewLanguageReference(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *LanguageReference {
	d := &LanguageReference{}
	d.Init(d, definition, name, parent)
	return d
}

// TargetIdentifier is getTargetIdentifier().
func (d *LanguageReference) TargetIdentifier() any {
	if l, ok := d.target.(*Language); ok && l != nil {
		return l.ID()
	}
	return nil
}

func init() {
	RegisterClass(Class{Name: ClassDataReferenceBase, Parent: ClassTypedData})
	RegisterClass(Class{Name: ClassLanguageReference, Parent: ClassDataReferenceBase,
		CreateInstance: func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) (TypedDataInterface, error) {
			return NewLanguageReference(d, n, p), nil
		}})
	RegisterClass(Class{Name: ClassDataDefinition,
		CreateFromDataType: func(dataType string, _ TypedDataManagerInterface) (DataDefinitionInterface, error) {
			return Create(dataType), nil
		}})
	RegisterClass(Class{Name: ClassDataReferenceTargetDefinition, Parent: ClassDataDefinition,
		CreateFromDataType: func(dataType string, _ TypedDataManagerInterface) (DataDefinitionInterface, error) {
			return CreateDataReferenceTargetDefinition(dataType), nil
		}})
	RegisterClass(Class{Name: ClassListDataDefinition, Parent: ClassDataDefinition,
		CreateFromDataType: func(dataType string, _ TypedDataManagerInterface) (DataDefinitionInterface, error) {
			return CreateListFromDataType(dataType), nil
		},
		CreateFromItemType: func(itemType string, m TypedDataManagerInterface) (DataDefinitionInterface, error) {
			return CreateListFromItemType(m, itemType)
		}})
	RegisterClass(Class{Name: ClassMapDataDefinition, Parent: ClassDataDefinition,
		CreateFromDataType: func(dataType string, _ TypedDataManagerInterface) (DataDefinitionInterface, error) {
			return CreateMapDataDefinition(dataType), nil
		}})
	RegisterClass(Class{Name: ClassDataReferenceDefinition, Parent: ClassDataDefinition,
		CreateFromDataType: func(dataType string, m TypedDataManagerInterface) (DataDefinitionInterface, error) {
			if !strings.HasSuffix(dataType, "_reference") {
				return nil, Errorf(ErrInvalidArgument, `Data type must be of the form "{TARGET_TYPE}_reference"`)
			}
			return CreateDataReferenceDefinition(m, strings.TrimSuffix(dataType, "_reference"))
		}})
}
