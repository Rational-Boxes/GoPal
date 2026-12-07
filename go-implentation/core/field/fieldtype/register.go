package fieldtype

import (
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// Namespace is the PHP namespace of the core field types.
const Namespace = `Drupal\Core\Field\Plugin\Field\FieldType`

// Class names of the core field types.
const (
	ClassStringItemBase      = Namespace + `\StringItemBase`
	ClassStringItem          = Namespace + `\StringItem`
	ClassStringLongItem      = Namespace + `\StringLongItem`
	ClassNumericItemBase     = Namespace + `\NumericItemBase`
	ClassIntegerItem         = Namespace + `\IntegerItem`
	ClassDecimalItem         = Namespace + `\DecimalItem`
	ClassFloatItem           = Namespace + `\FloatItem`
	ClassBooleanItem         = field.ClassBooleanItem
	ClassEmailItem           = Namespace + `\EmailItem`
	ClassURIItem             = Namespace + `\UriItem`
	ClassTimestampItem       = Namespace + `\TimestampItem`
	ClassCreatedItem         = Namespace + `\CreatedItem`
	ClassChangedItem         = Namespace + `\ChangedItem`
	ClassLanguageItem        = Namespace + `\LanguageItem`
	ClassUUIDItem            = Namespace + `\UuidItem`
	ClassMapItem             = Namespace + `\MapItem`
	ClassPasswordItem        = Namespace + `\PasswordItem`
	ClassEntityReferenceItem = Namespace + `\EntityReferenceItem`
)

// creator is a typed data class's createInstance().
type creator func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error)

// registerItem records a field item class: its static methods, and its typed data class
// when it can be instantiated (create is nil for abstract classes).
func registerItem(c field.Class, create creator, interfaces ...string) {
	field.RegisterClass(c)
	typeddata.RegisterClass(typeddata.Class{Name: c.Name, Parent: c.Parent, Interfaces: append([]string{field.InterfaceFieldItem}, interfaces...), CreateInstance: create})
}

// registerType records a field type's #[FieldType] attribute.
func registerType(pairs ...any) {
	field.RegisterFieldType(field.CoreNamespace, phparray.Of(pairs...))
}

// t is new TranslatableMarkup().
func t(s string, args render.Args) *stringtranslation.TranslatableMarkup {
	return stringtranslation.NewTranslatableMarkup(s, args, nil, nil)
}

// descriptions is a #[FieldType] description given as a list of markup.
func descriptions(lines ...string) *phparray.Array {
	out := phparray.New()
	for _, l := range lines {
		out.Append(t(l, nil))
	}
	return out
}

// merge is `$a + $b`.
func merge(a, b *phparray.Array) *phparray.Array {
	out := a.Copy()
	if b != nil {
		for k, v := range b.All() {
			if !out.Has(k) {
				out.Set(k, v)
			}
		}
	}
	return out
}

// parent returns the static methods of a class (for parent:: calls).
func parent(class string) *field.Class {
	if c := field.LookupClass(class); c != nil {
		return c
	}
	return &field.Class{}
}

// constraintManager is \Drupal::typedDataManager()->getValidationConstraintManager().
func constraintManager(data typeddata.TypedDataInterface) (typeddata.ConstraintFactory, error) {
	m := data.TypedDataManager()
	if m == nil || m.ValidationConstraintManager() == nil {
		return nil, typeddata.Errorf(typeddata.ErrLogic, "no validation constraint manager")
	}
	return m.ValidationConstraintManager(), nil
}

// propertyConstraint is a ComplexData constraint with one property's constraint.
func propertyConstraint(data typeddata.TypedDataInterface, property, name string, options *phparray.Array) (*validation.Constraint, error) {
	cm, err := constraintManager(data)
	if err != nil {
		return nil, err
	}
	return cm.Create("ComplexData", phparray.Of("properties", phparray.Of(property, phparray.Of(name, options))))
}

// complexDataRange is the ComplexData range constraint of the timestamp field types.
func complexDataRange() *phparray.Array {
	return phparray.Of("ComplexData", phparray.Of("properties", phparray.Of("value", phparray.Of("Range", phparray.Of("min", "-2147483648", "max", "2147483648")))))
}

// requestTime is \Drupal::time()->getRequestTime().
func requestTime(i field.FieldItemInterface) int64 {
	if t, ok := field.ServiceOf(i.FieldDefinition(), "datetime.time").(interface{ RequestTime() int64 }); ok {
		return t.RequestTime()
	}
	return 0
}

// valueOf is $this->get($name)->getValue().
func valueOf(i typeddata.ComplexDataInterface, name string) any {
	p, err := i.Get(name)
	if err != nil || p == nil {
		return nil
	}
	return p.Value()
}

// mtRand is mt_rand($min, $max).
func mtRand(min, max int64) int64 {
	if max <= min {
		return min
	}
	return min + rand.Int64N(max-min+1)
}

// def is a DataDefinition being built (PHP chains the setters).
type def struct{ *typeddata.DataDefinition }

// create is DataDefinition::create($type).
func create(dataType string) def { return def{typeddata.Create(dataType)} }

func (d def) label(l any) def                    { d.SetLabel(l); return d }
func (d def) description(s any) def              { d.SetDescription(s); return d }
func (d def) setting(name string, value any) def { d.SetSetting(name, value); return d }
func (d def) required() def                      { d.SetRequired(true); return d }

// leadingFloat is the numeric prefix PHP reads from a string.
var leadingFloat = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?`)

// toFloat is PHP's (float) cast.
func toFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int64:
		return float64(x)
	case int:
		return float64(x)
	case bool:
		if x {
			return 1
		}
		return 0
	case string:
		m := leadingFloat.FindString(strings.TrimLeft(x, " \t\n\r\v\f"))
		f, _ := strconv.ParseFloat(m, 64)
		return f
	}
	return float64(phparray.ToInt(v))
}
