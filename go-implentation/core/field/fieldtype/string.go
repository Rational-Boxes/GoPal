package fieldtype

import (
	"math"
	"strings"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// StringItemBase is StringItemBase: a "value" string property.
type StringItemBase struct{ field.FieldItemBase }

// IsEmpty is isEmpty(): NULL or "".
func (i *StringItemBase) IsEmpty() bool {
	v := valueOf(i.This().(typeddata.ComplexDataInterface), "value")
	return v == nil || v == ""
}

func stringItemBasePropertyDefinitions(storage field.FieldStorageDefinitionInterface) *phparray.Array {
	return phparray.Of("value", create("string").
		label(t("Text value", nil)).
		setting("case_sensitive", storage.Setting("case_sensitive")).
		required().DataDefinition)
}

// StringItem is StringItem, the "string" field type.
type StringItem struct{ StringItemBase }

// Constraints is getConstraints(): a Length constraint for the maximum length.
func (i *StringItem) Constraints() ([]*validation.Constraint, error) {
	constraints, err := i.StringItemBase.Constraints()
	if err != nil {
		return nil, err
	}
	maxLength := i.Setting("max_length")
	if !phparray.ToBool(maxLength) {
		return constraints, nil
	}
	options := phparray.Of("max", maxLength)
	if d := i.FieldDefinition(); d != nil {
		if label := d.Label(); phparray.ToBool(label) {
			options.Set("maxMessage", t("%name: may not be longer than @max characters.", render.Args{"%name": label, "@max": maxLength}))
		}
	}
	c, err := propertyConstraint(i, "value", "Length", options)
	if err != nil {
		return nil, err
	}
	return append(constraints, c), nil
}

// StringItemGenerateSampleValue is StringItem::generateSampleValue().
func StringItemGenerateSampleValue(definition field.FieldDefinitionInterface) (*phparray.Array, error) {
	random := utility.NewRandom()
	maxLength := phparray.ToInt(definition.Setting("max_length"))
	if maxLength <= 15 || phparray.ToBool(definition.Constraint("UniqueField")) {
		return phparray.Of("value", ucfirst(random.Word(int(maxLength)))), nil
	}
	minLength := int64(math.Max(math.Ceil(float64(maxLength)*0.10), 15))
	// The random value is generated multiple times to create a slight preference towards
	// values that are closer to the minimum length of the string.
	maxLength--
	inner := maxLength
	if maxLength >= 255 {
		inner = mtRand(minLength, maxLength)
	}
	length := mtRand(minLength, mtRand(minLength, inner))
	s := random.Sentences(1, false)
	for int64(utf8.RuneCountInString(s)) < length {
		s += " " + random.Sentences(1, false)
	}
	if int64(utf8.RuneCountInString(s)) > maxLength {
		s = s[:min(int(length), len(s))]
		if p := strings.LastIndex(s, " "); p >= 0 {
			s = s[:p]
		} else {
			s = ""
		}
	}
	// The early return above only allows strings with a length of 15 characters or more,
	// so a trailing period is added only to strings that contain one.
	s = strings.TrimRight(s, " .")
	if strings.Contains(s, ".") {
		s += "."
	}
	return phparray.Of("value", s), nil
}

// ucfirst is PHP's ucfirst().
func ucfirst(s string) string {
	if s == "" {
		return s
	}
	c := s[0]
	if c >= 'a' && c <= 'z' {
		c -= 'a' - 'A'
	}
	return string(c) + s[1:]
}

// StringLongItem is StringLongItem, the "string_long" field type.
type StringLongItem struct{ StringItemBase }

func init() {
	registerItem(field.Class{Name: ClassStringItemBase, Parent: field.ClassFieldItemBase,
		DefaultStorageSettings: func() *phparray.Array {
			return merge(phparray.Of("case_sensitive", false), parent(field.ClassFieldItemBase).DefaultStorageSettings())
		},
		PropertyDefinitions: stringItemBasePropertyDefinitions,
	}, nil)

	registerType("id", "string", "label", "Short text",
		"description", descriptions("Uses a one-line text field for input", "Efficient storage", "Fixed maximum length (up to 16383 characters)", "May be faster for searching and sorting", "Recommended for titles and names"),
		"category", "plain_text", "weight", int64(-10),
		"default_widget", "string_textfield", "default_formatter", "string",
		"class", ClassStringItem)
	registerItem(field.Class{Name: ClassStringItem, Parent: ClassStringItemBase,
		DefaultStorageSettings: func() *phparray.Array {
			return merge(phparray.Of("max_length", int64(255), "is_ascii", false), parent(ClassStringItemBase).DefaultStorageSettings())
		},
		Schema: func(storage field.FieldStorageDefinitionInterface) *phparray.Array {
			typ := "varchar"
			if storage.Setting("is_ascii") == true {
				typ = "varchar_ascii"
			}
			return phparray.Of("columns", phparray.Of("value", phparray.Of(
				"type", typ,
				"length", phparray.ToInt(storage.Setting("max_length")),
				"binary", storage.Setting("case_sensitive"),
			)))
		},
		GenerateSampleValue: StringItemGenerateSampleValue,
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &StringItem{}
		return i, i.InitFieldItem(i, d, n, p)
	})

	registerType("id", "string_long", "label", "Long text",
		"description", descriptions("Uses a text area (multiple rows) for input", "No fixed maximum length", "May use more storage and be slower searching and sorting", "Use for longer text without formatting"),
		"category", "plain_text", "weight", int64(-5),
		"default_widget", "string_textarea", "default_formatter", "basic_string",
		"class", ClassStringLongItem)
	registerItem(field.Class{Name: ClassStringLongItem, Parent: ClassStringItemBase,
		Schema: func(storage field.FieldStorageDefinitionInterface) *phparray.Array {
			typ := "text"
			if phparray.ToBool(storage.Setting("case_sensitive")) {
				typ = "blob"
			}
			return phparray.Of("columns", phparray.Of("value", phparray.Of("type", typ, "size", "big")))
		},
		GenerateSampleValue: func(field.FieldDefinitionInterface) (*phparray.Array, error) {
			return phparray.Of("value", utility.NewRandom().Paragraphs(2)), nil
		},
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &StringLongItem{}
		return i, i.InitFieldItem(i, d, n, p)
	})
}
