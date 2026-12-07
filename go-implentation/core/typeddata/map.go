package typeddata

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// ComplexDataDefinitionInterface is ComplexDataDefinitionInterface.
type ComplexDataDefinitionInterface interface {
	DataDefinitionInterface
	// PropertyDefinition is getPropertyDefinition(): nil when there is none.
	PropertyDefinition(name string) DataDefinitionInterface
	// PropertyDefinitions is getPropertyDefinitions(): name => DataDefinitionInterface.
	PropertyDefinitions() *phparray.Array
	// MainPropertyName is getMainPropertyName(): "" is NULL.
	MainPropertyName() string
}

// Map is the "map" data type, the base of complex data: values by property name, and
// property objects created on first access through the typed data manager. values nil is
// PHP's NULL map.
type Map struct {
	TypedData
	values     *phparray.Array
	valuesNull bool
	properties *phparray.Array
}

var (
	_ ComplexDataInterface = (*Map)(nil)
	_ PostCloner           = (*Map)(nil)
)

// NewMap is `new Map($definition, $name, $parent)`.
func NewMap(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *Map {
	m := &Map{}
	m.InitMap(m, definition, name, parent)
	return m
}

// InitMap is the constructor for the outermost value this.
func (m *Map) InitMap(this TypedDataInterface, definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) {
	m.Init(this, definition, name, parent)
	m.values = phparray.New()
	m.properties = phparray.New()
}

// MapBase returns m.
func (m *Map) MapBase() *Map { return m }

func (m *Map) complexDefinition() ComplexDataDefinitionInterface {
	d, _ := m.definition.(ComplexDataDefinitionInterface)
	return d
}

// RawValues is the protected $this->values (nil is NULL).
func (m *Map) RawValues() *phparray.Array {
	if m.valuesNull {
		return nil
	}
	return m.values
}

// SetRawValues sets the protected $this->values.
func (m *Map) SetRawValues(values *phparray.Array) {
	m.values, m.valuesNull = values, values == nil
	if values == nil {
		m.values = phparray.New()
	}
}

// RawProperties is the protected $this->properties (name => property object).
func (m *Map) RawProperties() *phparray.Array { return m.properties }

// Value is getValue(): the values, updated from the property objects.
func (m *Map) Value() any {
	for name, p := range m.properties.All() {
		property := p.(TypedDataInterface)
		if !property.DataDefinition().IsComputed() {
			value := property.Value()
			// Only write NULL values if the whole map is not NULL.
			if !m.valuesNull || value != nil {
				if m.valuesNull {
					m.valuesNull = false
					m.values = phparray.New()
				}
				m.values.Set(name, value)
			}
		}
	}
	if m.valuesNull {
		return nil
	}
	return m.values
}

// SetValue is setValue(): values is NULL or an array.
func (m *Map) SetValue(values any, notify bool) error {
	arr, ok := values.(*phparray.Array)
	if values != nil && !ok {
		return Errorf(ErrInvalidArgument, "Invalid values given. Values must be represented as an associative array.")
	}
	m.SetRawValues(arr)
	// Update any existing property objects.
	for name, p := range m.properties.All() {
		var value any
		if arr != nil {
			value = arr.Value(name)
		}
		if err := p.(TypedDataInterface).SetValue(value, false); err != nil {
			return err
		}
		// Remove the value from $this->values to ensure it does not contain any value
		// for computed properties.
		m.values.Delete(name)
	}
	m.NotifyParent(notify)
	return nil
}

// String is getString(): the property strings, without empty ones, joined by ", ".
func (m *Map) String() string {
	props, err := m.this.(ComplexDataInterface).Properties(false)
	if err != nil {
		return ""
	}
	var strs []string
	for _, p := range props.Values() {
		if s := p.(TypedDataInterface).String(); s != "" {
			strs = append(strs, s)
		}
	}
	return strings.Join(strs, ", ")
}

// Get is get().
func (m *Map) Get(propertyName string) (TypedDataInterface, error) {
	if p, ok := m.properties.Get(propertyName); ok {
		return p.(TypedDataInterface), nil
	}
	var value any
	if !m.valuesNull {
		value = m.values.Value(propertyName)
	}
	mgr := m.this.TypedDataManager()
	if mgr == nil {
		return nil, logicf("no typed data manager")
	}
	// If the property is unknown, this will return an error.
	p, err := mgr.PropertyInstance(m.this, propertyName, value)
	if err != nil {
		return nil, err
	}
	m.properties.Set(propertyName, p)
	return p, nil
}

// Set is set().
func (m *Map) Set(propertyName string, value any, notify bool) error {
	// Separate the writing in a method, such that onChange implementations can make use
	// of it.
	if err := m.WritePropertyValue(propertyName, value); err != nil {
		return err
	}
	m.this.(TraversableTypedDataInterface).OnChange(propertyName, notify)
	return nil
}

// WritePropertyValue is writePropertyValue().
func (m *Map) WritePropertyValue(propertyName string, value any) error {
	if d := m.complexDefinition(); d != nil && d.PropertyDefinition(propertyName) != nil {
		p, err := m.this.(ComplexDataInterface).Get(propertyName)
		if err != nil {
			return err
		}
		return p.SetValue(value, false)
	}
	// Just set the plain value, which allows adding a new entry to the map.
	if m.valuesNull {
		m.valuesNull = false
		m.values = phparray.New()
	}
	m.values.Set(propertyName, value)
	return nil
}

// Properties is getProperties().
func (m *Map) Properties(includeComputed bool) (*phparray.Array, error) {
	out := phparray.New()
	d := m.complexDefinition()
	if d == nil {
		return out, nil
	}
	for name, def := range d.PropertyDefinitions().All() {
		if includeComputed || !def.(DataDefinitionInterface).IsComputed() {
			p, err := m.this.(ComplexDataInterface).Get(phparray.ScalarString(name))
			if err != nil {
				return nil, err
			}
			out.Set(name, p)
		}
	}
	return out, nil
}

// ToArray is toArray().
func (m *Map) ToArray() (*phparray.Array, error) {
	props, err := m.this.(ComplexDataInterface).Properties(false)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	for name, p := range props.All() {
		out.Set(name, p.(TypedDataInterface).Value())
	}
	return out, nil
}

// Iterator is getIterator(): the non-computed properties.
func (m *Map) Iterator() (*phparray.Array, error) {
	return m.this.(ComplexDataInterface).Properties(false)
}

// IsEmpty is isEmpty().
func (m *Map) IsEmpty() bool {
	for _, p := range m.properties.Values() {
		property := p.(TypedDataInterface)
		if !property.DataDefinition().IsComputed() && property.Value() != nil {
			return false
		}
	}
	if !m.valuesNull {
		for name, value := range m.values.All() {
			if value != nil && !m.properties.Has(name) {
				return false
			}
		}
	}
	return true
}

// PostClone is __clone(): the property objects are cloned too.
func (m *Map) PostClone() {
	m.values = m.values.Copy()
	props := phparray.New()
	for name, p := range m.properties.All() {
		c := Clone(p.(TypedDataInterface))
		c.SetContext(name, m.this.(TraversableTypedDataInterface))
		props.Set(name, c)
	}
	m.properties = props
}

// OnChange is onChange($property_name, $notify).
func (m *Map) OnChange(propertyName any, notify bool) {
	m.NotifyParent(notify)
}

// ApplyDefaultValue is applyDefaultValue(): every property's default.
func (m *Map) ApplyDefaultValue(notify bool) (TypedDataInterface, error) {
	props, err := m.this.(ComplexDataInterface).Properties(false)
	if err != nil {
		return nil, err
	}
	for _, p := range props.Values() {
		if _, err := p.(TypedDataInterface).ApplyDefaultValue(false); err != nil {
			return nil, err
		}
	}
	return m.this, nil
}

// NonInternalProperties is TypedDataInternalPropertiesHelper::getNonInternalProperties().
func NonInternalProperties(data ComplexDataInterface) (*phparray.Array, error) {
	props, err := data.Properties(true)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	for name, p := range props.All() {
		if !p.(TypedDataInterface).DataDefinition().IsInternal() {
			out.Set(name, p)
		}
	}
	return out, nil
}

func init() {
	RegisterClass(Class{Name: ClassMap, Parent: ClassTypedData, Interfaces: []string{InterfaceComplexData},
		CreateInstance: func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) (TypedDataInterface, error) {
			return NewMap(d, n, p), nil
		}})
}
