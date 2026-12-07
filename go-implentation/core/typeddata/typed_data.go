package typeddata

import (
	"strconv"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// TypedDataInterface is Drupal\Core\TypedData\TypedDataInterface. A name is nil (NULL), a
// string (a property name) or an int (a list delta). Methods that throw in PHP return an
// error.
type TypedDataInterface interface {
	// DataDefinition is getDataDefinition().
	DataDefinition() DataDefinitionInterface
	// Value is getValue().
	Value() any
	// SetValue is setValue($value, $notify).
	SetValue(value any, notify bool) error
	// String is getString().
	String() string
	// Constraints is getConstraints(): the constraint objects of the definition.
	Constraints() ([]*validation.Constraint, error)
	// Validate is validate().
	Validate() (*validation.ConstraintViolationList, error)
	// ApplyDefaultValue is applyDefaultValue($notify).
	ApplyDefaultValue(notify bool) (TypedDataInterface, error)
	// Name is getName().
	Name() any
	// Parent is getParent(): nil when there is none.
	Parent() TraversableTypedDataInterface
	// Root is getRoot().
	Root() TypedDataInterface
	// PropertyPath is getPropertyPath().
	PropertyPath() string
	// SetContext is setContext($name, $parent).
	SetContext(name any, parent TraversableTypedDataInterface)
	// TypedDataManager is getTypedDataManager().
	TypedDataManager() TypedDataManagerInterface
	// SetTypedDataManager is setTypedDataManager().
	SetTypedDataManager(m TypedDataManagerInterface)
	// PluginID is getPluginId(): the data type.
	PluginID() string
}

// TraversableTypedDataInterface is TraversableTypedDataInterface: data with child data
// (lists and complex data), which children notify of changes.
type TraversableTypedDataInterface interface {
	TypedDataInterface
	// OnChange is onChange($name, $notify): a child named name changed. Lists ignore
	// notify (their onChange() always notifies the parent).
	OnChange(name any, notify bool)
	// Iterator is getIterator(): the children by name or delta.
	Iterator() (*phparray.Array, error)
}

// ComplexDataInterface is ComplexDataInterface.
type ComplexDataInterface interface {
	TraversableTypedDataInterface
	// Get is get($property_name).
	Get(propertyName string) (TypedDataInterface, error)
	// Set is set($property_name, $value, $notify).
	Set(propertyName string, value any, notify bool) error
	// Properties is getProperties($include_computed): name => TypedDataInterface.
	Properties(includeComputed bool) (*phparray.Array, error)
	// ToArray is toArray().
	ToArray() (*phparray.Array, error)
	IsEmpty() bool
}

// ListInterface is ListInterface. Deltas are ints, so PHP's "non-numeric delta" errors
// cannot happen.
type ListInterface interface {
	TraversableTypedDataInterface
	IsEmpty() bool
	// ItemDefinition is getItemDefinition().
	ItemDefinition() DataDefinitionInterface
	// Get is get($index): nil when there is no item.
	Get(index int) (TypedDataInterface, error)
	// Set is set($index, $value).
	Set(index int, value any) error
	First() (TypedDataInterface, error)
	Last() (TypedDataInterface, error)
	// AppendItem is appendItem($value).
	AppendItem(value any) (TypedDataInterface, error)
	RemoveItem(index int) error
	// Filter is filter($callback): items for which keep returns false are removed.
	Filter(keep func(item TypedDataInterface) bool) error
	Count() int
}

// PrimitiveInterface is PrimitiveInterface.
type PrimitiveInterface interface {
	TypedDataInterface
	// CastedValue is getCastedValue().
	CastedValue() any
}

// The interfaces of Drupal\Core\TypedData\Type. Each has a marker method, so that the
// validator can ask what kind of primitive a data object is, as PHP's instanceof does.
type (
	BinaryInterface interface {
		PrimitiveInterface
		BinaryType()
	}
	BooleanInterface interface {
		PrimitiveInterface
		BooleanType()
	}
	DecimalInterface interface {
		PrimitiveInterface
		DecimalType()
	}
	FloatInterface interface {
		PrimitiveInterface
		FloatType()
	}
	IntegerInterface interface {
		PrimitiveInterface
		IntegerType()
	}
	StringInterface interface {
		PrimitiveInterface
		StringType()
	}
	UriInterface interface {
		PrimitiveInterface
		UriType()
	}
	// DateTimeInterface is Type\DateTimeInterface: DateTime() is getDateTime() (nil when
	// there is no value).
	DateTimeInterface interface {
		TypedDataInterface
		DateTime() (DrupalDateTime, error)
	}
	// DurationInterface is Type\DurationInterface: Duration() is getDuration() (nil when
	// there is no value).
	DurationInterface interface {
		TypedDataInterface
		Duration() (*DateInterval, error)
	}
)

// DataReferenceInterface is DataReferenceInterface.
type DataReferenceInterface interface {
	TypedDataInterface
	// Target is getTarget(): nil when nothing is referenced.
	Target() TypedDataInterface
	// TargetIdentifier is getTargetIdentifier().
	TargetIdentifier() any
}

// OptionsProviderInterface is OptionsProviderInterface. Values and options are arrays;
// account may be nil (the current user).
type OptionsProviderInterface interface {
	PossibleValues(account sdk.Account) (*phparray.Array, error)
	PossibleOptions(account sdk.Account) (*phparray.Array, error)
	SettableValues(account sdk.Account) (*phparray.Array, error)
	SettableOptions(account sdk.Account) (*phparray.Array, error)
}

// TypedData is Drupal\Core\TypedData\TypedData, the base every data object embeds. Init
// sets the outermost value, through which overridable methods dispatch.
type TypedData struct {
	this       TypedDataInterface
	definition DataDefinitionInterface
	name       any
	parent     TraversableTypedDataInterface
	manager    TypedDataManagerInterface
	// value is the dynamic $this->value of TypedData and PrimitiveBase.
	value any
}

// Init is TypedData::__construct($definition, $name, $parent) for the outermost value
// this.
func (d *TypedData) Init(this TypedDataInterface, definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) {
	d.this = this
	d.definition = definition
	d.name = normalizeName(name)
	d.parent = parent
}

// TypedDataBase returns d (the embedded base, for code that works on any data object).
func (d *TypedData) TypedDataBase() *TypedData { return d }

// This returns the outermost value.
func (d *TypedData) This() TypedDataInterface { return d.this }

func normalizeName(name any) any {
	switch n := name.(type) {
	case int64:
		return int(n)
	case nil:
		return nil
	}
	return name
}

// PluginID is getPluginId().
func (d *TypedData) PluginID() string {
	if d.definition == nil {
		return ""
	}
	return d.definition.DataType()
}

// PluginDefinition is getPluginDefinition().
func (d *TypedData) PluginDefinition() *phparray.Array {
	if d.manager == nil || d.definition == nil {
		return nil
	}
	return d.manager.Definition(d.definition.DataType())
}

// DataDefinition is getDataDefinition().
func (d *TypedData) DataDefinition() DataDefinitionInterface { return d.definition }

// Value is getValue().
func (d *TypedData) Value() any { return d.value }

// SetValue is setValue().
func (d *TypedData) SetValue(value any, notify bool) error {
	d.value = value
	d.NotifyParent(notify)
	return nil
}

// NotifyParent is the "Notify the parent of any changes" step of setValue().
func (d *TypedData) NotifyParent(notify bool) {
	if notify && d.parent != nil {
		d.parent.OnChange(d.name, true)
	}
}

// RawValue returns the protected $this->value.
func (d *TypedData) RawValue() any { return d.value }

// SetRawValue sets the protected $this->value without notifying.
func (d *TypedData) SetRawValue(v any) { d.value = v }

// String is getString(): (string) getValue().
func (d *TypedData) String() string { return phpString(d.this.Value()) }

// phpString is PHP's (string) cast for values typed data holds.
func phpString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case *phparray.Array:
		return "Array"
	case interface{ String() string }:
		return x.String()
	}
	return phparray.ScalarString(v)
}

// Constraints is getConstraints().
func (d *TypedData) Constraints() ([]*validation.Constraint, error) {
	m := d.this.TypedDataManager()
	if m == nil {
		return nil, logicf("no typed data manager")
	}
	cm := m.ValidationConstraintManager()
	var out []*validation.Constraint
	for name, options := range d.definition.Constraints().All() {
		if cm == nil {
			return nil, logicf("no validation constraint manager")
		}
		c, err := cm.Create(phparray.ScalarString(name), options)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// Validate is validate().
func (d *TypedData) Validate() (*validation.ConstraintViolationList, error) {
	m := d.this.TypedDataManager()
	if m == nil {
		return nil, logicf("no typed data manager")
	}
	return m.Validator().Validate(d.this, nil, nil)
}

// ApplyDefaultValue is applyDefaultValue(): no default value.
func (d *TypedData) ApplyDefaultValue(notify bool) (TypedDataInterface, error) {
	if err := d.this.SetValue(nil, notify); err != nil {
		return nil, err
	}
	return d.this, nil
}

// SetContext is setContext().
func (d *TypedData) SetContext(name any, parent TraversableTypedDataInterface) {
	d.parent = parent
	d.name = normalizeName(name)
}

// Name is getName().
func (d *TypedData) Name() any { return d.name }

// Root is getRoot().
func (d *TypedData) Root() TypedDataInterface {
	if d.parent != nil {
		return d.parent.Root()
	}
	return d.this
}

// PropertyPath is getPropertyPath().
func (d *TypedData) PropertyPath() string {
	if d.parent != nil {
		prefix := d.parent.PropertyPath()
		if prefix != "" {
			return prefix + "." + nameString(d.name)
		}
		return nameString(d.name)
	}
	if d.name != nil {
		return nameString(d.name)
	}
	return ""
}

func nameString(name any) string {
	switch n := name.(type) {
	case int:
		return strconv.Itoa(n)
	case nil:
		return ""
	}
	return phparray.ScalarString(name)
}

// Parent is getParent().
func (d *TypedData) Parent() TraversableTypedDataInterface { return d.parent }

// TypedDataManager is TypedDataTrait::getTypedDataManager(). PHP falls back to the
// container's typed_data_manager; Gopal has no container, so the manager that created the
// object (or the one set) is used.
func (d *TypedData) TypedDataManager() TypedDataManagerInterface { return d.manager }

// SetTypedDataManager is setTypedDataManager().
func (d *TypedData) SetTypedDataManager(m TypedDataManagerInterface) { d.manager = m }

// PrimitiveBase is Drupal\Core\TypedData\PrimitiveBase: value is the raw value.
type PrimitiveBase struct {
	TypedData
}
