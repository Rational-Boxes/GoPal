package typeddata

import (
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// DataTypePluginSubdir is the subdirectory data type plugins are found in.
const DataTypePluginSubdir = "Plugin/DataType"

// CoreNamespace is the namespace of the core data types.
const CoreNamespace = `Drupal\Core\TypedData`

// RegisterDataType records a #[DataType] attribute of a class in namespace. Unset keys
// get the attribute's defaults: definition_class DataDefinition, list_class ItemList,
// list_definition_class ListDataDefinition, constraints [], and
// unwrap_for_canonical_representation TRUE. A label given as a string becomes
// translatable markup.
func RegisterDataType(namespace string, definition *phparray.Array) {
	def := phparray.Of(
		"id", nil, "label", nil, "description", nil,
		"definition_class", ClassDataDefinition,
		"list_class", ClassItemList,
		"list_definition_class", ClassListDataDefinition,
		"constraints", phparray.New(),
		"unwrap_for_canonical_representation", true,
		"deriver", nil,
	)
	for k, v := range definition.All() {
		if s, ok := v.(string); ok && (k == "label" || k == "description") {
			v = stringtranslation.NewTranslatableMarkup(s, nil, nil, nil)
		}
		def.Set(k, v)
	}
	plugin.RegisterDefinition(DataTypePluginSubdir, namespace, def)
}

// castFloat is PHP's (float) cast.
func castFloat(v any) float64 {
	switch x := v.(type) {
	case nil:
		return 0
	case bool:
		if x {
			return 1
		}
		return 0
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case float64:
		return x
	case string:
		return leadingFloat(x)
	case *phparray.Array:
		if x.Len() > 0 {
			return 1
		}
		return 0
	}
	return 1
}

// leadingFloat parses the leading numeric part of a string, as PHP's string to number
// conversion does.
func leadingFloat(s string) float64 {
	s = strings.TrimLeft(s, " \t\n\r\v\f")
	end := 0
	seenDigit, seenDot, seenExp := false, false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			seenDigit = true
			end = i + 1
		case (c == '+' || c == '-') && (i == 0 || s[i-1] == 'e' || s[i-1] == 'E'):
		case c == '.' && !seenDot && !seenExp:
			seenDot = true
		case (c == 'e' || c == 'E') && seenDigit && !seenExp:
			seenExp = true
		default:
			i = len(s)
		}
	}
	f, _ := strconv.ParseFloat(s[:end], 64)
	return f
}

// Any is the "any" data type.
type Any struct{ TypedData }

// NewAny is `new Any($definition, $name, $parent)`.
func NewAny(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *Any {
	d := &Any{}
	d.Init(d, definition, name, parent)
	return d
}

// StringData is the "string" data type.
type StringData struct{ PrimitiveBase }

// NewStringData is `new StringData($definition, $name, $parent)`.
func NewStringData(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *StringData {
	d := &StringData{}
	d.Init(d, definition, name, parent)
	return d
}

// StringType marks StringInterface.
func (d *StringData) StringType() {}

// CastedValue is getCastedValue(): getString().
func (d *StringData) CastedValue() any { return d.this.String() }

// IntegerData is the "integer" data type.
type IntegerData struct{ PrimitiveBase }

// NewIntegerData is `new IntegerData(...)`.
func NewIntegerData(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *IntegerData {
	d := &IntegerData{}
	d.Init(d, definition, name, parent)
	return d
}

// IntegerType marks IntegerInterface.
func (d *IntegerData) IntegerType() {}

// CastedValue is getCastedValue(): (int) $value.
func (d *IntegerData) CastedValue() any { return phparray.ToInt(d.value) }

// FloatData is the "float" data type.
type FloatData struct{ PrimitiveBase }

// NewFloatData is `new FloatData(...)`.
func NewFloatData(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *FloatData {
	d := &FloatData{}
	d.Init(d, definition, name, parent)
	return d
}

// FloatType marks FloatInterface.
func (d *FloatData) FloatType() {}

// CastedValue is getCastedValue(): (float) $value.
func (d *FloatData) CastedValue() any { return castFloat(d.value) }

// BooleanData is the "boolean" data type.
type BooleanData struct{ PrimitiveBase }

// NewBooleanData is `new BooleanData(...)`.
func NewBooleanData(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *BooleanData {
	d := &BooleanData{}
	d.Init(d, definition, name, parent)
	return d
}

// BooleanType marks BooleanInterface.
func (d *BooleanData) BooleanType() {}

// CastedValue is getCastedValue(): (bool) $value.
func (d *BooleanData) CastedValue() any { return phparray.ToBool(d.value) }

// DecimalData is the "decimal" data type (a string).
type DecimalData struct{ StringData }

// NewDecimalData is `new DecimalData(...)`.
func NewDecimalData(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *DecimalData {
	d := &DecimalData{}
	d.Init(d, definition, name, parent)
	return d
}

// DecimalType marks DecimalInterface.
func (d *DecimalData) DecimalType() {}

// CastedValue is getCastedValue(): getString() ?: '0.0'.
func (d *DecimalData) CastedValue() any {
	if s := d.this.String(); phparray.ToBool(s) {
		return s
	}
	return "0.0"
}

// Email is the "email" data type.
type Email struct{ StringData }

// NewEmail is `new Email(...)`.
func NewEmail(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *Email {
	d := &Email{}
	d.Init(d, definition, name, parent)
	return d
}

// URI is the "uri" data type (Uri).
type URI struct{ StringData }

// NewURI is `new Uri(...)`.
func NewURI(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *URI {
	d := &URI{}
	d.Init(d, definition, name, parent)
	return d
}

// UriType marks UriInterface.
func (d *URI) UriType() {}

// Timestamp is the "timestamp" data type.
type Timestamp struct{ IntegerData }

// NewTimestamp is `new Timestamp(...)`.
func NewTimestamp(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *Timestamp {
	d := &Timestamp{}
	d.Init(d, definition, name, parent)
	return d
}

// DateTime is getDateTime(): nil without a value. A value that is not numeric is an
// error, as DrupalDateTime::createFromTimestamp() throws.
func (d *Timestamp) DateTime() (DrupalDateTime, error) {
	if d.value == nil {
		return nil, nil
	}
	if !phparray.IsNumeric(d.value) {
		return nil, Errorf(ErrInvalidArgument, "The timestamp must be numeric.")
	}
	return datetime.CreateFromTimestamp(phparray.ToInt(d.value), "", datetime.Settings{})
}

// SetDateTime is setDateTime().
func (d *Timestamp) SetDateTime(dt DrupalDateTime, notify bool) {
	d.value = dt.Timestamp()
	d.NotifyParent(notify)
}

// DateTimeIso8601 is the "datetime_iso8601" data type.
type DateTimeIso8601 struct{ StringData }

// NewDateTimeIso8601 is `new DateTimeIso8601(...)`.
func NewDateTimeIso8601(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *DateTimeIso8601 {
	d := &DateTimeIso8601{}
	d.Init(d, definition, name, parent)
	return d
}

// DateTime is getDateTime(): the value as a date in UTC; nil without a value.
func (d *DateTimeIso8601) DateTime() (DrupalDateTime, error) {
	if !phparray.ToBool(d.value) {
		return nil, nil
	}
	if a, ok := d.value.(*phparray.Array); ok {
		return datetime.CreateFromArray(a, "UTC", datetime.Settings{})
	}
	return datetime.New(phparray.ScalarString(d.value), "UTC", datetime.Settings{}), nil
}

// SetDateTime is setDateTime(): the value becomes the date in ISO 8601 ('c').
func (d *DateTimeIso8601) SetDateTime(dt DrupalDateTime, notify bool) {
	s, _ := dt.Format("c")
	d.value = s
	d.NotifyParent(notify)
}

// DurationIso8601 is the "duration_iso8601" data type.
type DurationIso8601 struct{ StringData }

// NewDurationIso8601 is `new DurationIso8601(...)`.
func NewDurationIso8601(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *DurationIso8601 {
	d := &DurationIso8601{}
	d.Init(d, definition, name, parent)
	return d
}

// Duration is getDuration(): an error for a value \DateInterval rejects.
func (d *DurationIso8601) Duration() (*DateInterval, error) {
	if !phparray.ToBool(d.value) {
		return nil, nil
	}
	iv, err := datetime.ParseInterval(phparray.ScalarString(d.value))
	if err != nil {
		return nil, err
	}
	return &iv, nil
}

// DurationAsIso8601Abnf is getDurationAsIso8601Abnf().
func (d *DurationIso8601) DurationAsIso8601Abnf() string { return phparray.ScalarString(d.value) }

// SetDuration is setDuration().
func (d *DurationIso8601) SetDuration(duration DateInterval, notify bool) {
	d.value = duration.Format("%rP%yY%mM%dDT%hH%mM%sS")
	d.NotifyParent(notify)
}

// TimeSpan is the "timespan" data type: a duration in seconds.
type TimeSpan struct{ IntegerData }

// NewTimeSpan is `new TimeSpan(...)`.
func NewTimeSpan(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *TimeSpan {
	d := &TimeSpan{}
	d.Init(d, definition, name, parent)
	return d
}

// Duration is getDuration().
func (d *TimeSpan) Duration() (*DateInterval, error) {
	if !phparray.ToBool(d.value) {
		return nil, nil
	}
	iv, err := datetime.ParseInterval(d.DurationAsIso8601Abnf())
	if err != nil {
		return nil, err
	}
	return &iv, nil
}

// DurationAsIso8601Abnf is getDurationAsIso8601Abnf().
func (d *TimeSpan) DurationAsIso8601Abnf() string { return "PT" + phparray.ScalarString(d.value) + "S" }

// SetDuration is setDuration(): months are 30 days and years 365.
func (d *TimeSpan) SetDuration(duration DateInterval, notify bool) {
	d.value = int64(duration.Y*365*24*60*60 + duration.M*30*24*60*60 + duration.D*24*60*60 + duration.H*60*60 + duration.I*60 + duration.S)
	d.NotifyParent(notify)
}

// BinaryData is the "binary" data type. A value set as a string is a file path, opened
// on first read; the value read is an io.Reader (PHP's stream resource), false when the
// file cannot be read. adapt: PHP opens stream wrapper URIs (public://); Gopal opens
// plain paths.
type BinaryData struct {
	PrimitiveBase
	uri    any
	handle any
}

// NewBinaryData is `new BinaryData(...)`.
func NewBinaryData(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *BinaryData {
	d := &BinaryData{}
	d.Init(d, definition, name, parent)
	return d
}

// BinaryType marks BinaryInterface.
func (d *BinaryData) BinaryType() {}

// Value is getValue().
func (d *BinaryData) Value() any {
	if d.handle == nil && d.uri != nil {
		f, err := os.Open(phparray.ScalarString(d.uri))
		if err != nil {
			d.handle = false
		} else {
			d.handle = f
		}
	}
	return d.handle
}

// SetValue is setValue().
func (d *BinaryData) SetValue(value any, notify bool) error {
	switch v := value.(type) {
	case nil:
		d.handle, d.uri = nil, nil
	case string:
		d.uri, d.handle = v, nil
	default:
		d.handle = value
	}
	d.NotifyParent(notify)
	return nil
}

// String is getString(): the content.
func (d *BinaryData) String() string {
	r, ok := d.Value().(io.Reader)
	if !ok {
		return ""
	}
	b, _ := io.ReadAll(r)
	return string(b)
}

// CastedValue is getCastedValue().
func (d *BinaryData) CastedValue() any { return d.Value() }

// LanguageManagerProvider is a typed data manager that knows the language manager
// (\Drupal::languageManager() in PHP).
type LanguageManagerProvider interface {
	LanguageManager() language.ManagerInterface
}

// Language is the "language" data type: a language object, set by langcode or object.
type Language struct {
	TypedData
	id       any
	language *language.Language
}

// NewLanguage is `new Language(...)`.
func NewLanguage(definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) *Language {
	d := &Language{}
	d.Init(d, definition, name, parent)
	return d
}

// Value is getValue(): the language, loaded from the language manager by ID.
func (d *Language) Value() any {
	if d.language == nil && phparray.ToBool(d.id) {
		if p, ok := d.TypedDataManager().(LanguageManagerProvider); ok && p.LanguageManager() != nil {
			d.language = p.LanguageManager().Language(phparray.ScalarString(d.id))
		}
	}
	if d.language == nil {
		return nil
	}
	return d.language
}

// SetValue is setValue().
func (d *Language) SetValue(value any, notify bool) error {
	switch v := value.(type) {
	case *language.Language:
		d.id, d.language = v.ID(), v
	case nil, string, int, int64, float64, bool:
		d.id, d.language = v, nil
	default:
		return Errorf(ErrInvalidArgument, "Value is no valid langcode or language object.")
	}
	d.NotifyParent(notify)
	return nil
}

// String is getString(): the language name.
func (d *Language) String() string {
	if l, ok := d.Value().(*language.Language); ok && l != nil {
		return l.Name()
	}
	return ""
}

// ID is id().
func (d *Language) ID() any {
	if d.id != nil {
		return d.id
	}
	if d.language != nil {
		return d.language.ID()
	}
	return nil
}

func init() {
	reg := func(id, label, class string, extra ...any) {
		def := phparray.Of("id", id, "label", label, "class", class)
		for i := 0; i+1 < len(extra); i += 2 {
			def.Set(extra[i], extra[i+1])
		}
		RegisterDataType(CoreNamespace, def)
	}
	reg("any", "Any data", ClassAny)
	reg("string", "String", ClassStringData)
	reg("integer", "Integer", ClassIntegerData)
	reg("float", "Float", ClassFloatData)
	reg("boolean", "Boolean", ClassBooleanData)
	reg("decimal", "Decimal", ClassDecimalData)
	reg("email", "Email", ClassEmail, "constraints", phparray.Of("Email", phparray.New()))
	reg("uri", "URI", ClassURI)
	reg("timestamp", "Timestamp", ClassTimestamp)
	reg("datetime_iso8601", "Date", ClassDateTimeIso8601)
	reg("duration_iso8601", "Duration", ClassDurationIso8601)
	reg("timespan", "Time span in seconds", ClassTimeSpan)
	reg("binary", "Binary", ClassBinaryData)
	reg("language", "Language", ClassLanguage, "description", "A language object.")
	reg("language_reference", "Language reference", ClassLanguageReference, "definition_class", ClassDataReferenceDefinition)
	reg("map", "Map", ClassMap, "definition_class", ClassMapDataDefinition)
	reg("list", "List of items", ClassItemList, "definition_class", ClassListDataDefinition)

	primitive := []string{InterfacePrimitive}
	creator := func(f func(DataDefinitionInterface, any, TraversableTypedDataInterface) TypedDataInterface) func(DataDefinitionInterface, any, TraversableTypedDataInterface) (TypedDataInterface, error) {
		return func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) (TypedDataInterface, error) {
			return f(d, n, p), nil
		}
	}
	RegisterClass(Class{Name: ClassTypedData, Interfaces: []string{`Drupal\Core\TypedData\TypedDataInterface`}})
	RegisterClass(Class{Name: ClassPrimitiveBase, Parent: ClassTypedData, Interfaces: primitive})
	RegisterClass(Class{Name: ClassAny, Parent: ClassTypedData, CreateInstance: creator(func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) TypedDataInterface {
		return NewAny(d, n, p)
	})})
	RegisterClass(Class{Name: ClassStringData, Parent: ClassPrimitiveBase, Interfaces: []string{`Drupal\Core\TypedData\Type\StringInterface`}, CreateInstance: creator(func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) TypedDataInterface {
		return NewStringData(d, n, p)
	})})
	RegisterClass(Class{Name: ClassIntegerData, Parent: ClassPrimitiveBase, Interfaces: []string{`Drupal\Core\TypedData\Type\IntegerInterface`}, CreateInstance: creator(func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) TypedDataInterface {
		return NewIntegerData(d, n, p)
	})})
	RegisterClass(Class{Name: ClassFloatData, Parent: ClassPrimitiveBase, Interfaces: []string{`Drupal\Core\TypedData\Type\FloatInterface`}, CreateInstance: creator(func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) TypedDataInterface {
		return NewFloatData(d, n, p)
	})})
	RegisterClass(Class{Name: ClassBooleanData, Parent: ClassPrimitiveBase, Interfaces: []string{`Drupal\Core\TypedData\Type\BooleanInterface`}, CreateInstance: creator(func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) TypedDataInterface {
		return NewBooleanData(d, n, p)
	})})
	RegisterClass(Class{Name: ClassDecimalData, Parent: ClassStringData, Interfaces: []string{`Drupal\Core\TypedData\Type\DecimalInterface`}, CreateInstance: creator(func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) TypedDataInterface {
		return NewDecimalData(d, n, p)
	})})
	RegisterClass(Class{Name: ClassEmail, Parent: ClassStringData, CreateInstance: creator(func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) TypedDataInterface {
		return NewEmail(d, n, p)
	})})
	RegisterClass(Class{Name: ClassURI, Parent: ClassStringData, Interfaces: []string{`Drupal\Core\TypedData\Type\UriInterface`}, CreateInstance: creator(func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) TypedDataInterface {
		return NewURI(d, n, p)
	})})
	RegisterClass(Class{Name: ClassTimestamp, Parent: ClassIntegerData, Interfaces: []string{`Drupal\Core\TypedData\Type\DateTimeInterface`}, CreateInstance: creator(func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) TypedDataInterface {
		return NewTimestamp(d, n, p)
	})})
	RegisterClass(Class{Name: ClassDateTimeIso8601, Parent: ClassStringData, Interfaces: []string{`Drupal\Core\TypedData\Type\DateTimeInterface`}, CreateInstance: creator(func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) TypedDataInterface {
		return NewDateTimeIso8601(d, n, p)
	})})
	RegisterClass(Class{Name: ClassDurationIso8601, Parent: ClassStringData, Interfaces: []string{`Drupal\Core\TypedData\Type\DurationInterface`}, CreateInstance: creator(func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) TypedDataInterface {
		return NewDurationIso8601(d, n, p)
	})})
	RegisterClass(Class{Name: ClassTimeSpan, Parent: ClassIntegerData, Interfaces: []string{`Drupal\Core\TypedData\Type\DurationInterface`}, CreateInstance: creator(func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) TypedDataInterface {
		return NewTimeSpan(d, n, p)
	})})
	RegisterClass(Class{Name: ClassBinaryData, Parent: ClassPrimitiveBase, Interfaces: []string{`Drupal\Core\TypedData\Type\BinaryInterface`}, CreateInstance: creator(func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) TypedDataInterface {
		return NewBinaryData(d, n, p)
	})})
	RegisterClass(Class{Name: ClassLanguage, Parent: ClassTypedData, CreateInstance: creator(func(d DataDefinitionInterface, n any, p TraversableTypedDataInterface) TypedDataInterface {
		return NewLanguage(d, n, p)
	})})
}
