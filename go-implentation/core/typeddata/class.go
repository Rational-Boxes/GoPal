package typeddata

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Errors for the exceptions of typed data code.
var (
	// ErrInvalidArgument is \InvalidArgumentException.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrMissingData is MissingDataException.
	ErrMissingData = errors.New("missing data")
	// ErrReadOnly is ReadOnlyException.
	ErrReadOnly = errors.New("read only")
	// ErrPlugin is PluginException.
	ErrPlugin = errors.New("plugin")
	// ErrBadMethodCall is \BadMethodCallException.
	ErrBadMethodCall = errors.New("bad method call")
)

type kindError struct {
	kind error
	msg  string
}

func (e *kindError) Error() string        { return e.msg }
func (e *kindError) Is(target error) bool { return target == e.kind }

// Errorf returns an error of the kind (ErrLogic, ErrInvalidArgument …) with a formatted
// message.
func Errorf(kind error, format string, args ...any) error {
	return &kindError{kind: kind, msg: fmt.Sprintf(format, args...)}
}

func logicf(format string, args ...any) error { return Errorf(ErrLogic, format, args...) }

// DrupalDateTime is Drupal\Core\Datetime\DrupalDateTime: DateTimePlus with Drupal's
// defaults. Gopal's core datetime package has no DrupalDateTime yet, so date typed data
// returns the component's DateTimePlus.
type DrupalDateTime = *datetime.DateTimePlus

// DateInterval is PHP's \DateInterval.
type DateInterval = datetime.Interval

// Class names of the typed data API.
const (
	ClassTypedData                     = `Drupal\Core\TypedData\TypedData`
	ClassPrimitiveBase                 = `Drupal\Core\TypedData\PrimitiveBase`
	ClassDataReferenceBase             = `Drupal\Core\TypedData\DataReferenceBase`
	InterfacePrimitive                 = `Drupal\Core\TypedData\PrimitiveInterface`
	InterfaceOptionsProvider           = `Drupal\Core\TypedData\OptionsProviderInterface`
	InterfaceComplexData               = `Drupal\Core\TypedData\ComplexDataInterface`
	InterfaceList                      = `Drupal\Core\TypedData\ListInterface`
	ClassDataDefinition                = `Drupal\Core\TypedData\DataDefinition`
	ClassListDataDefinition            = `Drupal\Core\TypedData\ListDataDefinition`
	ClassMapDataDefinition             = `Drupal\Core\TypedData\MapDataDefinition`
	ClassDataReferenceDefinition       = `Drupal\Core\TypedData\DataReferenceDefinition`
	ClassDataReferenceTargetDefinition = `Drupal\Core\TypedData\DataReferenceTargetDefinition`
	datatypeNS                         = `Drupal\Core\TypedData\Plugin\DataType\`
	ClassAny                           = datatypeNS + `Any`
	ClassStringData                    = datatypeNS + `StringData`
	ClassIntegerData                   = datatypeNS + `IntegerData`
	ClassFloatData                     = datatypeNS + `FloatData`
	ClassBooleanData                   = datatypeNS + `BooleanData`
	ClassDecimalData                   = datatypeNS + `DecimalData`
	ClassEmail                         = datatypeNS + `Email`
	ClassURI                           = datatypeNS + `Uri`
	ClassTimestamp                     = datatypeNS + `Timestamp`
	ClassDateTimeIso8601               = datatypeNS + `DateTimeIso8601`
	ClassDurationIso8601               = datatypeNS + `DurationIso8601`
	ClassTimeSpan                      = datatypeNS + `TimeSpan`
	ClassBinaryData                    = datatypeNS + `BinaryData`
	ClassLanguage                      = datatypeNS + `Language`
	ClassLanguageReference             = datatypeNS + `LanguageReference`
	ClassMap                           = datatypeNS + `Map`
	ClassItemList                      = datatypeNS + `ItemList`
)

// Class is a PHP class the typed data manager instantiates by name: a data class (with
// the static createInstance()) or a data definition class (with the static
// createFromDataType() and, for list definitions, createFromItemType()). Nil methods are
// inherited from Parent.
type Class struct {
	Name       string
	Parent     string
	Interfaces []string
	// CreateInstance is TypedDataInterface::createInstance($definition, $name, $parent).
	CreateInstance func(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) (TypedDataInterface, error)
	// CreateFromDataType is DataDefinitionInterface::createFromDataType($data_type). The
	// manager is the one PHP would take from the container.
	CreateFromDataType func(dataType string, m TypedDataManagerInterface) (DataDefinitionInterface, error)
	// CreateFromItemType is ListDataDefinitionInterface::createFromItemType($item_type).
	CreateFromItemType func(itemType string, m TypedDataManagerInterface) (DataDefinitionInterface, error)
}

var (
	classMu sync.RWMutex
	classes = map[string]*Class{}
)

func normalizeClass(n string) string { return strings.TrimPrefix(n, `\`) }

// RegisterClass records a typed data or data definition class.
func RegisterClass(c Class) {
	c.Name, c.Parent = normalizeClass(c.Name), normalizeClass(c.Parent)
	for i, n := range c.Interfaces {
		c.Interfaces[i] = normalizeClass(n)
	}
	classMu.Lock()
	defer classMu.Unlock()
	classes[c.Name] = &c
}

// LookupClass resolves a class with its inherited static methods; nil when unknown.
func LookupClass(name string) *Class {
	classMu.RLock()
	defer classMu.RUnlock()
	c := classes[normalizeClass(name)]
	if c == nil {
		return nil
	}
	out := *c
	seen := map[string]bool{c.Name: true}
	for p := classes[c.Parent]; p != nil && !seen[p.Name]; p = classes[p.Parent] {
		seen[p.Name] = true
		if out.CreateInstance == nil {
			out.CreateInstance = p.CreateInstance
		}
		if out.CreateFromDataType == nil {
			out.CreateFromDataType = p.CreateFromDataType
		}
		if out.CreateFromItemType == nil {
			out.CreateFromItemType = p.CreateFromItemType
		}
	}
	return &out
}

// IsA is is_a($class, $parent, TRUE) for registered classes.
func IsA(class, parent string) bool {
	parent = normalizeClass(parent)
	classMu.RLock()
	defer classMu.RUnlock()
	seen := map[string]bool{}
	var walk func(n string) bool
	walk = func(n string) bool {
		n = normalizeClass(n)
		if n == "" || seen[n] {
			return false
		}
		seen[n] = true
		if n == parent {
			return true
		}
		c := classes[n]
		if c == nil {
			return false
		}
		for _, i := range c.Interfaces {
			if walk(i) {
				return true
			}
		}
		return walk(c.Parent)
	}
	if classes[normalizeClass(class)] == nil {
		return false
	}
	return walk(class)
}

// IsSubclassOf is is_subclass_of($class, $parent).
func IsSubclassOf(class, parent string) bool {
	if normalizeClass(class) == normalizeClass(parent) {
		return false
	}
	return IsA(class, parent)
}

// PostCloner is implemented by data classes with a __clone() method. Clone calls the
// outermost value's PostClone on the copy; an override must call the embedded one, as
// PHP's __clone() calls parent::__clone().
type PostCloner interface {
	PostClone()
}

// Clone is `clone $data`: a shallow copy of the outermost value (pointer fields are
// shared, as PHP shares objects), whose base points at the copy, followed by __clone().
func Clone(data TypedDataInterface) TypedDataInterface {
	if data == nil {
		return nil
	}
	rv := reflect.ValueOf(data)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return data
	}
	nv := reflect.New(rv.Elem().Type())
	nv.Elem().Set(rv.Elem())
	c, ok := nv.Interface().(TypedDataInterface)
	if !ok {
		return data
	}
	if b, ok := c.(interface{ TypedDataBase() *TypedData }); ok {
		base := b.TypedDataBase()
		base.this = c
		// PHP arrays are values: the copy gets its own.
		if a, ok := base.value.(*phparray.Array); ok {
			base.value = a.Copy()
		}
	}
	if pc, ok := c.(PostCloner); ok {
		pc.PostClone()
	}
	return c
}
