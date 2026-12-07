package fieldtype

import (
	"math"
	"math/rand/v2"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// NumericItemBase is NumericItemBase: min, max, prefix and suffix field settings.
type NumericItemBase struct{ field.FieldItemBase }

// IsEmpty is isEmpty(): empty($value) && (string) $value !== '0'.
func (i *NumericItemBase) IsEmpty() bool {
	v := valueOf(i.This().(typeddata.ComplexDataInterface), "value")
	return !phparray.ToBool(v) && phparray.ScalarString(v) != "0"
}

// Constraints is getConstraints(): Range constraints for the min and max settings.
func (i *NumericItemBase) Constraints() ([]*validation.Constraint, error) {
	constraints, err := i.FieldItemBase.Constraints()
	if err != nil {
		return nil, err
	}
	settings := i.Settings()
	var label any
	if d := i.FieldDefinition(); d != nil {
		label = d.Label()
	}
	this := i.This()
	if min := settings.Value("min"); min != nil && min != "" {
		c, err := propertyConstraint(this, "value", "Range", phparray.Of(
			"min", min,
			"minMessage", t("%name: the value may be no less than %min.", render.Args{"%name": label, "%min": min}),
		))
		if err != nil {
			return nil, err
		}
		constraints = append(constraints, c)
	}
	if max := settings.Value("max"); max != nil && max != "" {
		c, err := propertyConstraint(this, "value", "Range", phparray.Of(
			"max", max,
			"maxMessage", t("%name: the value may be no greater than %max.", render.Args{"%name": label, "%max": max}),
		))
		if err != nil {
			return nil, err
		}
		constraints = append(constraints, c)
	}
	return constraints, nil
}

// truncateDecimal is NumericItemBase::truncateDecimal().
func truncateDecimal(decimal float64, num int64) float64 {
	p := math.Pow(10, float64(num))
	return math.Floor(decimal*p) / p
}

// IntegerItem is IntegerItem, the "integer" field type.
type IntegerItem struct{ NumericItemBase }

// Constraints is getConstraints(): unsigned integers are at least 0.
func (i *IntegerItem) Constraints() ([]*validation.Constraint, error) {
	constraints, err := i.NumericItemBase.Constraints()
	if err != nil {
		return nil, err
	}
	if phparray.ToBool(i.Setting("unsigned")) {
		var label any
		if d := i.FieldDefinition(); d != nil {
			label = d.Label()
		}
		c, err := propertyConstraint(i.This(), "value", "Range", phparray.Of(
			"min", int64(0),
			"minMessage", t("%name: The integer must be larger or equal to %min.", render.Args{"%name": label, "%min": int64(0)}),
		))
		if err != nil {
			return nil, err
		}
		constraints = append(constraints, c)
	}
	return constraints, nil
}

// DecimalItem is DecimalItem, the "decimal" field type.
type DecimalItem struct{ NumericItemBase }

// PreSave is preSave(): the value is rounded to the scale.
func (i *DecimalItem) PreSave() error {
	v := toFloat(i.Property("value"))
	return i.SetProperty("value", utility.RoundPHP(v, int(phparray.ToInt(i.Setting("scale")))))
}

// decimalDigits is DecimalItem::getDecimalDigits().
func decimalDigits(decimal float64) int64 {
	var digits int64
	for decimal-utility.RoundPHP(decimal, 0) != 0 {
		decimal *= 10
		digits++
	}
	return digits
}

// mtRandFraction is mt_rand() / mt_getrandmax().
func mtRandFraction() float64 {
	const mtGetRandMax = 2147483647
	return float64(rand.Int64N(mtGetRandMax+1)) / mtGetRandMax
}

// FloatItem is FloatItem, the "float" field type.
type FloatItem struct{ NumericItemBase }

func init() {
	registerItem(field.Class{Name: ClassNumericItemBase, Parent: field.ClassFieldItemBase,
		DefaultFieldSettings: func() *phparray.Array {
			return merge(phparray.Of("min", "", "max", "", "prefix", "", "suffix", ""), parent(field.ClassFieldItemBase).DefaultFieldSettings())
		},
	}, nil)

	registerType("id", "integer", "label", "Integer",
		"description", descriptions("Number without decimal part or fraction", "Values are positive, negative, or zero", "Maximum values depend on the system", "Examples: 123, -123, 0, 3 (pi)"),
		"category", "number", "weight", int64(-50),
		"default_widget", "number", "default_formatter", "number_integer",
		"class", ClassIntegerItem)
	registerItem(field.Class{Name: ClassIntegerItem, Parent: ClassNumericItemBase,
		DefaultStorageSettings: func() *phparray.Array {
			return merge(phparray.Of("unsigned", false, "size", "normal"), parent(ClassNumericItemBase).DefaultStorageSettings())
		},
		DefaultFieldSettings: func() *phparray.Array {
			return merge(phparray.Of("min", "", "max", "", "prefix", "", "suffix", ""), parent(ClassNumericItemBase).DefaultFieldSettings())
		},
		PropertyDefinitions: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("value", create("integer").label(t("Integer value", nil)).required().DataDefinition)
		},
		Schema: func(storage field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("columns", phparray.Of("value", phparray.Of(
				"type", "int",
				"unsigned", storage.Setting("unsigned"),
				"size", storage.Setting("size"),
			)))
		},
		GenerateSampleValue: func(d field.FieldDefinitionInterface) (*phparray.Array, error) {
			min := phparray.ToInt(d.Setting("min"))
			max := int64(999)
			if phparray.ToBool(d.Setting("max")) {
				max = phparray.ToInt(d.Setting("max"))
			}
			return phparray.Of("value", mtRand(min, max)), nil
		},
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &IntegerItem{}
		return i, i.InitFieldItem(i, d, n, p)
	})

	registerType("id", "decimal", "label", "Decimal",
		"description", descriptions("Number with a decimal part", "Limit of 32 digits (precision) with 10 decimal places (scale)", "Examples: 1.23, -1.23, 0.00, 3.1415926542653 (pi)"),
		"category", "number", "weight", int64(-30),
		"default_widget", "number", "default_formatter", "number_decimal",
		"class", ClassDecimalItem)
	registerItem(field.Class{Name: ClassDecimalItem, Parent: ClassNumericItemBase,
		DefaultStorageSettings: func() *phparray.Array {
			return merge(phparray.Of("precision", int64(10), "scale", int64(2)), parent(ClassNumericItemBase).DefaultStorageSettings())
		},
		PropertyDefinitions: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("value", create("decimal").label(t("Decimal value", nil)).required().DataDefinition)
		},
		Schema: func(storage field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("columns", phparray.Of("value", phparray.Of(
				"type", "numeric",
				"precision", storage.Setting("precision"),
				"scale", storage.Setting("scale"),
			)))
		},
		GenerateSampleValue: func(d field.FieldDefinitionInterface) (*phparray.Array, error) {
			settings := d.Settings()
			precision, scale := int64(10), int64(2)
			if phparray.ToBool(settings.Value("precision")) {
				precision = phparray.ToInt(settings.Value("precision"))
			}
			if phparray.ToBool(settings.Value("scale")) {
				scale = phparray.ToInt(settings.Value("scale"))
			}
			// $precision - $scale is the number of digits on the left of the decimal point.
			max := math.Pow(10, float64(precision-scale)) - 1
			if phparray.IsNumeric(settings.Value("max")) {
				max = toFloat(settings.Value("max"))
			}
			min := -math.Pow(10, float64(precision-scale)) + 1
			if phparray.IsNumeric(settings.Value("min")) {
				min = toFloat(settings.Value("min"))
			}
			// Get the number of decimal digits for the $max and the $min.
			digits := max64(decimalDigits(max), decimalDigits(min))
			// Do not exceed the number of decimal digits of the $min and $max values.
			scale = mtRand(digits, scale)
			random := min + mtRandFraction()*(max-min)
			return phparray.Of("value", truncateDecimal(random, scale)), nil
		},
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &DecimalItem{}
		return i, i.InitFieldItem(i, d, n, p)
	})

	registerType("id", "float", "label", "Float",
		"description", descriptions("Numbers with decimal parts and exponents", "Accuracy depends on limits from database and/or PHP", "Examples: 1.23, -1.23, 0.00e1, 1e100, 6.02214076e23"),
		"category", "number", "weight", int64(-10), "no_ui", true,
		"default_widget", "number", "default_formatter", "number_decimal",
		"class", ClassFloatItem)
	registerItem(field.Class{Name: ClassFloatItem, Parent: ClassNumericItemBase,
		PropertyDefinitions: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("value", create("float").label(t("Float", nil)).required().DataDefinition)
		},
		Schema: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("columns", phparray.Of("value", phparray.Of("type", "float")))
		},
		GenerateSampleValue: func(d field.FieldDefinitionInterface) (*phparray.Array, error) {
			settings := d.Settings()
			precision := mtRand(10, 32)
			scale := mtRand(0, 2)
			max := math.Pow(10, float64(precision-scale)) - 1
			if phparray.IsNumeric(settings.Value("max")) {
				max = toFloat(settings.Value("max"))
			}
			min := -math.Pow(10, float64(precision-scale)) + 1
			if phparray.IsNumeric(settings.Value("min")) {
				min = toFloat(settings.Value("min"))
			}
			random := min + mtRandFraction()*(max-min)
			return phparray.Of("value", truncateDecimal(random, scale)), nil
		},
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &FloatItem{}
		return i, i.InitFieldItem(i, d, n, p)
	})
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
