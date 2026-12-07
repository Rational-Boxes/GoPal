package typeddata

import (
	"errors"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// ErrLogic is PHP's \LogicException in typed data code.
var ErrLogic = errors.New("typed data logic")

type logicError struct{ msg string }

func (e *logicError) Error() string        { return e.msg }
func (e *logicError) Is(target error) bool { return target == ErrLogic }

// ManagerInterface is the part of TypedDataManagerInterface definitions use. Definition is
// getDefinition(): the data type's plugin definition (class, list_class, label …), nil when
// it is unknown.
type ManagerInterface interface {
	Definition(dataType string) *phparray.Array
	// CreateDataDefinition is createDataDefinition().
	CreateDataDefinition(dataType string) (DataDefinitionInterface, error)
	// DefaultConstraints is getDefaultConstraints().
	DefaultConstraints(definition DataDefinitionInterface) *phparray.Array
}

// DataDefinitionInterface is Drupal\Core\TypedData\DataDefinitionInterface. Setters return
// the definition's outermost value.
type DataDefinitionInterface interface {
	DataType() string
	Label() any
	Description() any
	IsList() bool
	IsReadOnly() bool
	IsComputed() bool
	IsRequired() bool
	// Class is getClass(): the definition's class, or the data type's.
	Class() string
	Settings() *phparray.Array
	Setting(name string) any
	Constraints() *phparray.Array
	Constraint(name string) any
	IsInternal() bool
	ToArray() *phparray.Array
}

// Settable is a data definition whose settings and constraints can be changed; the field
// API changes those of item definitions. *DataDefinition implements it.
type Settable interface {
	DataDefinitionInterface
	SetSettings(settings *phparray.Array) DataDefinitionInterface
	SetSetting(name string, value any) DataDefinitionInterface
	SetConstraints(constraints *phparray.Array) DataDefinitionInterface
	AddConstraint(name string, options any) DataDefinitionInterface
}

// ListDataDefinitionInterface is ListDataDefinitionInterface.
type ListDataDefinitionInterface interface {
	DataDefinitionInterface
	ItemDefinition() DataDefinitionInterface
}

// DataDefinition is Drupal\Core\TypedData\DataDefinition. Its definition array is kept as
// Drupal has it (type, label, description, read-only, computed, required, class, settings,
// constraints, internal …), so ToArray() round-trips.
type DataDefinition struct {
	this       DataDefinitionInterface
	definition *phparray.Array
	manager    ManagerInterface
}

var _ Settable = (*DataDefinition)(nil)

// NewDataDefinition is `new DataDefinition($values)`.
func NewDataDefinition(values *phparray.Array) *DataDefinition {
	d := &DataDefinition{}
	d.Init(d, values)
	return d
}

// Create is DataDefinition::create($type) (and createFromDataType()).
func Create(dataType string) *DataDefinition {
	return NewDataDefinition(phparray.Of("type", dataType))
}

// Init sets the outermost value and the definition array (the constructor of a subclass).
func (d *DataDefinition) Init(this DataDefinitionInterface, values *phparray.Array) {
	d.this = this
	if values == nil {
		values = phparray.New()
	}
	d.definition = values
}

// This returns the outermost value.
func (d *DataDefinition) This() DataDefinitionInterface { return d.this }

// Definition returns the definition array itself (the protected $definition).
func (d *DataDefinition) Definition() *phparray.Array { return d.definition }

// SetTypedDataManager is TypedDataTrait::setTypedDataManager(); PHP falls back to
// \Drupal::typedDataManager(), Gopal to no manager.
func (d *DataDefinition) SetTypedDataManager(m ManagerInterface) { d.manager = m }

// TypedDataManager is getTypedDataManager().
func (d *DataDefinition) TypedDataManager() ManagerInterface { return d.manager }

func (d *DataDefinition) str(key string) string {
	return phparray.ScalarString(d.definition.Value(key))
}

// DataType is getDataType(): "any" when unset.
func (d *DataDefinition) DataType() string {
	if t := d.definition.Value("type"); phparray.ToBool(t) {
		return phparray.ScalarString(t)
	}
	return "any"
}

// SetDataType is setDataType().
func (d *DataDefinition) SetDataType(dataType string) (DataDefinitionInterface, error) {
	d.definition.Set("type", dataType)
	return d.this, nil
}

// Label is getLabel().
func (d *DataDefinition) Label() any { return d.definition.Value("label") }

// SetLabel is setLabel().
func (d *DataDefinition) SetLabel(label any) DataDefinitionInterface {
	d.definition.Set("label", label)
	return d.this
}

// Description is getDescription().
func (d *DataDefinition) Description() any { return d.definition.Value("description") }

// SetDescription is setDescription().
func (d *DataDefinition) SetDescription(description any) DataDefinitionInterface {
	d.definition.Set("description", description)
	return d.this
}

// IsList is isList().
func (d *DataDefinition) IsList() bool {
	_, ok := d.this.(ListDataDefinitionInterface)
	return ok
}

// IsReadOnly is isReadOnly().
func (d *DataDefinition) IsReadOnly() bool {
	if d.definition.Value("read-only") == nil {
		return d.this.IsComputed()
	}
	return phparray.ToBool(d.definition.Value("read-only"))
}

// SetReadOnly is setReadOnly().
func (d *DataDefinition) SetReadOnly(readOnly bool) DataDefinitionInterface {
	d.definition.Set("read-only", readOnly)
	return d.this
}

// IsComputed is isComputed().
func (d *DataDefinition) IsComputed() bool { return phparray.ToBool(d.definition.Value("computed")) }

// SetComputed is setComputed().
func (d *DataDefinition) SetComputed(computed bool) DataDefinitionInterface {
	d.definition.Set("computed", computed)
	return d.this
}

// IsRequired is isRequired().
func (d *DataDefinition) IsRequired() bool { return phparray.ToBool(d.definition.Value("required")) }

// SetRequired is setRequired().
func (d *DataDefinition) SetRequired(required bool) DataDefinitionInterface {
	d.definition.Set("required", required)
	return d.this
}

// Class is getClass(): the definition's class, else the data type's ("" without a typed
// data manager that knows the type).
func (d *DataDefinition) Class() string {
	if c := d.definition.Value("class"); c != nil {
		return phparray.ScalarString(c)
	}
	if d.manager == nil {
		return ""
	}
	if def := d.manager.Definition(d.this.DataType()); def != nil {
		return phparray.ScalarString(def.Value("class"))
	}
	return ""
}

// SetClass is setClass().
func (d *DataDefinition) SetClass(class string) DataDefinitionInterface {
	d.definition.Set("class", class)
	return d.this
}

// Settings is getSettings().
func (d *DataDefinition) Settings() *phparray.Array {
	if s, ok := d.definition.Value("settings").(*phparray.Array); ok {
		return s
	}
	return phparray.New()
}

// SetSettings is setSettings().
func (d *DataDefinition) SetSettings(settings *phparray.Array) DataDefinitionInterface {
	if settings == nil {
		settings = phparray.New()
	}
	d.definition.Set("settings", settings)
	return d.this
}

// Setting is getSetting().
func (d *DataDefinition) Setting(name string) any {
	if s, ok := d.definition.Value("settings").(*phparray.Array); ok {
		return s.Value(name)
	}
	return nil
}

// SetSetting is setSetting().
func (d *DataDefinition) SetSetting(name string, value any) DataDefinitionInterface {
	s, ok := d.definition.Value("settings").(*phparray.Array)
	if !ok {
		s = phparray.New()
		d.definition.Set("settings", s)
	}
	s.Set(name, value)
	return d.this
}

// Constraints is getConstraints(): the definition's constraints plus the manager's
// defaults; NotBlank allows NULL on required data.
func (d *DataDefinition) Constraints() *phparray.Array {
	c, ok := d.definition.Value("constraints").(*phparray.Array)
	if ok {
		c = c.Copy()
	} else {
		c = phparray.New()
	}
	if d.manager != nil {
		if defaults := d.manager.DefaultConstraints(d.this); defaults != nil {
			for k, v := range defaults.All() {
				if !c.Has(k) {
					c.Set(k, v)
				}
			}
		}
	}
	if c.Has("NotBlank") && d.this.IsRequired() {
		nb, ok := c.Value("NotBlank").(*phparray.Array)
		if !ok {
			nb = phparray.New()
		}
		nb.Set("allowNull", true)
		c.Set("NotBlank", nb)
	}
	return c
}

// Constraint is getConstraint().
func (d *DataDefinition) Constraint(name string) any { return d.this.Constraints().Value(name) }

// SetConstraints is setConstraints().
func (d *DataDefinition) SetConstraints(constraints *phparray.Array) DataDefinitionInterface {
	d.definition.Set("constraints", constraints)
	return d.this
}

// AddConstraint is addConstraint().
func (d *DataDefinition) AddConstraint(name string, options any) DataDefinitionInterface {
	c, ok := d.definition.Value("constraints").(*phparray.Array)
	if !ok {
		c = phparray.New()
		d.definition.Set("constraints", c)
	}
	c.Set(name, options)
	return d.this
}

// Get is offsetGet() (ArrayAccess).
func (d *DataDefinition) Get(offset string) any { return d.definition.Value(offset) }

// Set is offsetSet() (ArrayAccess).
func (d *DataDefinition) Set(offset string, value any) { d.definition.Set(offset, value) }

// Has is offsetExists() (ArrayAccess).
func (d *DataDefinition) Has(offset string) bool { return d.definition.Value(offset) != nil }

// Unset is offsetUnset() (ArrayAccess).
func (d *DataDefinition) Unset(offset string) { d.definition.Delete(offset) }

// ToArray is toArray().
func (d *DataDefinition) ToArray() *phparray.Array { return d.definition }

// IsInternal is isInternal().
func (d *DataDefinition) IsInternal() bool {
	if v := d.definition.Value("internal"); v != nil {
		return phparray.ToBool(v)
	}
	return d.this.IsComputed()
}

// SetInternal is setInternal().
func (d *DataDefinition) SetInternal(internal bool) DataDefinitionInterface {
	d.definition.Set("internal", internal)
	return d.this
}

// CopyFrom makes d a copy of src's definition array (PHP's shallow clone, with the
// definition array copied as PHP copies arrays).
func (d *DataDefinition) CopyFrom(src *DataDefinition) {
	d.definition = src.definition.Copy()
	d.manager = src.manager
}

// ListDataDefinition is Drupal\Core\TypedData\ListDataDefinition.
type ListDataDefinition struct {
	DataDefinition
	itemDefinition DataDefinitionInterface
}

var _ ListDataDefinitionInterface = (*ListDataDefinition)(nil)

// NewListDataDefinition is `new ListDataDefinition($values, $item_definition)`.
func NewListDataDefinition(values *phparray.Array, item DataDefinitionInterface) *ListDataDefinition {
	l := &ListDataDefinition{}
	l.InitList(l, values, item)
	return l
}

// InitList is ListDataDefinition's constructor for the outermost value this.
func (l *ListDataDefinition) InitList(this DataDefinitionInterface, values *phparray.Array, item DataDefinitionInterface) {
	l.Init(this, values)
	l.itemDefinition = item
}

// CreateListFromItemType is ListDataDefinition::createFromItemType() (and create()).
func CreateListFromItemType(m ManagerInterface, itemType string) (*ListDataDefinition, error) {
	var item DataDefinitionInterface
	if m != nil {
		var err error
		if item, err = m.CreateDataDefinition(itemType); err != nil {
			return nil, err
		}
	}
	l := NewListDataDefinition(nil, item)
	l.SetTypedDataManager(m)
	return l, nil
}

// CreateListFromDataType is ListDataDefinition::createFromDataType(): items are "any".
func CreateListFromDataType(dataType string) *ListDataDefinition {
	return NewListDataDefinition(phparray.Of("type", dataType), Create("any"))
}

// DataType is getDataType(): always "list".
func (l *ListDataDefinition) DataType() string { return "list" }

// SetDataType is setDataType(): lists are always of data type "list".
func (l *ListDataDefinition) SetDataType(dataType string) (DataDefinitionInterface, error) {
	if dataType != "list" {
		return nil, &logicError{`Lists must always be of data type "list".`}
	}
	return l.this, nil
}

// Class is getClass(): the definition's class, else the item type's list class.
func (l *ListDataDefinition) Class() string {
	if c := l.definition.Value("class"); phparray.ToBool(c) {
		return phparray.ScalarString(c)
	}
	if l.manager == nil || l.itemDefinition == nil {
		return ""
	}
	if def := l.manager.Definition(l.itemDefinition.DataType()); def != nil {
		return phparray.ScalarString(def.Value("list_class"))
	}
	return ""
}

// ItemDefinition is getItemDefinition().
func (l *ListDataDefinition) ItemDefinition() DataDefinitionInterface { return l.itemDefinition }

// SetItemDefinition is setItemDefinition().
func (l *ListDataDefinition) SetItemDefinition(definition DataDefinitionInterface) DataDefinitionInterface {
	l.itemDefinition = definition
	return l.this
}
