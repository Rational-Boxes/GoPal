// Package constraint is Drupal\Core\Validation\Plugin\Validation\Constraint (Drupal
// 11.4.14): Drupal's constraint plugins and their validators, registered for the
// `Drupal\Core\Validation` namespace and the Symfony validator classes Drupal maps them
// to. Constraint managers built with that namespace find them once this package is
// imported (it registers them in init).
//
// Ported so far: NotNull, Null, PrimitiveType, ComplexData, AllowedValues, Serialized,
// CountryCode, Range, Length, Count, Regex and Email.
package constraint

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Namespace is the namespace these plugins are registered for.
const Namespace = `Drupal\Core\Validation`

const ns = `Drupal\Core\Validation\Plugin\Validation\Constraint\`

// Class names of the constraints and validators.
const (
	ClassNotNullConstraint        = ns + `NotNullConstraint`
	ClassIsNullConstraint         = ns + `IsNullConstraint`
	ClassPrimitiveTypeConstraint  = ns + `PrimitiveTypeConstraint`
	ClassComplexDataConstraint    = ns + `ComplexDataConstraint`
	ClassAllowedValuesConstraint  = ns + `AllowedValuesConstraint`
	ClassSerializedConstraint     = ns + `SerializedConstraint`
	ClassCountryCodeConstraint    = ns + `CountryCodeConstraint`
	ClassRangeConstraint          = ns + `RangeConstraint`
	ClassLengthConstraint         = ns + `LengthConstraint`
	ClassCountConstraint          = ns + `CountConstraint`
	ClassRegexConstraint          = ns + `RegexConstraint`
	ClassEmailConstraint          = validation.ClassEmailConstraint
	ClassSymfonyEmailValidator    = `Symfony\Component\Validator\Constraints\EmailValidator`
	ClassSymfonyLengthValidator   = `Symfony\Component\Validator\Constraints\LengthValidator`
	ClassSymfonyCountValidator    = `Symfony\Component\Validator\Constraints\CountValidator`
	ClassSymfonyRegexValidator    = `Symfony\Component\Validator\Constraints\RegexValidator`
	InterfaceCountryManager       = `Drupal\Core\Locale\CountryManagerInterface`
	EmailInvalidFormatError       = "bd79c0ab-ddba-46cc-a703-a7a4b08de310"
	emailValidationModeStrict     = "strict"
	containerFactoryPluginIface   = `Drupal\Core\Plugin\ContainerFactoryPluginInterface`
	primitiveTypeDefaultMessage   = "This value should be of the correct primitive type."
	serializedDefaultMessage      = "This value should be a serialized object."
	serializedWrongTypeMessage    = `This value should be a string, "{type}" given.`
	complexDataDefaultOptionError = "properties"
)

// CountryManager is CountryManagerInterface::getList(): country code => name.
type CountryManager interface {
	List() *phparray.Array
}

// CreateCountryCodeConstraint is CountryCodeConstraint::create(): a Choice constraint
// whose choices are the country manager's country codes.
func CreateCountryCodeConstraint(container validation.Container, configuration *phparray.Array, pluginID string, definition any) (*validation.Constraint, error) {
	cm, ok := container.Service(InterfaceCountryManager).(CountryManager)
	if !ok {
		return nil, validation.Errorf(validation.ErrLogic, `You have requested a non-existent service "%s".`, InterfaceCountryManager)
	}
	config := phparray.New()
	if configuration != nil {
		config = configuration.Copy()
	}
	choices := phparray.New()
	for _, k := range cm.List().Keys() {
		choices.Append(k)
	}
	config.Set("choices", choices)
	return validation.NewConstraintNamed(validation.ClassChoice, config)
}

func init() {
	reg := validation.RegisterConstraintClass
	reg(validation.ConstraintClass{Name: ClassNotNullConstraint, Parent: validation.ClassNotNull})
	reg(validation.ConstraintClass{Name: ClassIsNullConstraint, Parent: validation.ClassIsNull})
	reg(validation.ConstraintClass{
		Name: ClassPrimitiveTypeConstraint, Parent: validation.ClassConstraintBase,
		Props:  phparray.Of("message", primitiveTypeDefaultMessage),
		Params: []string{"options", "message", "groups", "payload"}, NamedArguments: true,
	})
	reg(validation.ConstraintClass{
		Name: ClassComplexDataConstraint, Parent: validation.ClassConstraintBase,
		Props:  phparray.Of("properties", nil),
		Params: []string{"options", "properties", "groups", "payload"}, Variadic: true, NamedArguments: true,
		DefaultOption: "properties", RequiredOptions: []string{"properties"},
		Construct: constructComplexData,
	})
	reg(validation.ConstraintClass{
		Name: ClassAllowedValuesConstraint, Parent: validation.ClassChoice,
		Construct: func(c *validation.Constraint, args *phparray.Array) error {
			c.Set("strict", true)
			c.Set("minMessage", "You must select at least %limit choice.|You must select at least %limit choices.")
			c.Set("maxMessage", "You must select at most %limit choice.|You must select at most %limit choices.")
			return validation.CallConstruct(validation.ClassChoice, c, args)
		},
	})
	reg(validation.ConstraintClass{
		Name: ClassSerializedConstraint, Parent: validation.ClassConstraintBase,
		Props:  phparray.Of("message", serializedDefaultMessage, "wrongTypeMessage", serializedWrongTypeMessage),
		Params: []string{"options", "message", "wrongTypeMessage", "groups", "payload"},
	})
	reg(validation.ConstraintClass{
		Name: ClassCountryCodeConstraint, Interfaces: []string{containerFactoryPluginIface},
		Create: CreateCountryCodeConstraint,
	})
	reg(validation.ConstraintClass{
		Name: ClassRangeConstraint, Parent: validation.ClassRange,
		Params:         []string{"options", "notInRangeMessage", "minMessage", "maxMessage", "invalidMessage", "invalidDateTimeMessage", "min", "minPropertyPath", "max", "maxPropertyPath", "groups", "payload"},
		NamedArguments: true,
		Construct: func(c *validation.Constraint, args *phparray.Array) error {
			c.Set("notInRangeMessage", "This value should be between %min and %max.")
			c.Set("minMessage", "This value should be %limit or more.")
			c.Set("maxMessage", "This value should be %limit or less.")
			return validation.CallConstruct(validation.ClassRange, c, args)
		},
	})
	withDefaults := func(parent string, defaults *phparray.Array) func(*validation.Constraint, *phparray.Array) error {
		return func(c *validation.Constraint, args *phparray.Array) error {
			args = args.Copy()
			for k, v := range defaults.All() {
				if !args.Has(k) {
					args.Set(k, v)
				}
			}
			return validation.CallConstruct(parent, c, args)
		}
	}
	reg(validation.ConstraintClass{
		Name: ClassLengthConstraint, Parent: validation.ClassLength,
		Params:         []string{"exactly", "min", "max", "charset", "normalizer", "countUnit", "exactMessage", "minMessage", "maxMessage", "charsetMessage", "groups", "payload", "options"},
		NamedArguments: true,
		ValidatedBy:    ClassSymfonyLengthValidator,
		Construct: withDefaults(validation.ClassLength, phparray.Of(
			"exactMessage", "This value should have exactly %limit character.|This value should have exactly %limit characters.",
			"minMessage", "This value is too short. It should have %limit character or more.|This value is too short. It should have %limit characters or more.",
			"maxMessage", "This value is too long. It should have %limit character or less.|This value is too long. It should have %limit characters or less.",
		)),
	})
	reg(validation.ConstraintClass{
		Name: ClassCountConstraint, Parent: validation.ClassCount,
		Params:         []string{"exactly", "min", "max", "divisibleBy", "exactMessage", "minMessage", "maxMessage", "divisibleByMessage", "groups", "payload", "options"},
		NamedArguments: true,
		ValidatedBy:    ClassSymfonyCountValidator,
		Construct: withDefaults(validation.ClassCount, phparray.Of(
			"exactMessage", "This collection should contain exactly %limit element.|This collection should contain exactly %limit elements.",
			"minMessage", "This collection should contain %limit element or more.|This collection should contain %limit elements or more.",
			"maxMessage", "This collection should contain %limit element or less.|This collection should contain %limit elements or less.",
		)),
	})
	reg(validation.ConstraintClass{Name: ClassRegexConstraint, Parent: validation.ClassRegex, ValidatedBy: ClassSymfonyRegexValidator})
	reg(validation.ConstraintClass{
		Name: ClassEmailConstraint, Parent: validation.ClassEmail,
		Params:         []string{"options", "message", "mode", "normalizer", "groups", "payload"},
		NamedArguments: true,
		ValidatedBy:    ClassSymfonyEmailValidator,
		Construct: func(c *validation.Constraint, args *phparray.Array) error {
			if err := validation.CallConstruct(validation.ClassEmail, c, args); err != nil {
				return err
			}
			c.Set("mode", emailValidationModeStrict)
			return nil
		},
	})

	plugin := func(id, label, class string, typ any) {
		validation.RegisterConstraintPlugin(Namespace, id, label, class, typ)
	}
	plugin("NotNull", "NotNull", ClassNotNullConstraint, false)
	plugin("Null", "Null", ClassIsNullConstraint, false)
	plugin("PrimitiveType", "Primitive type", ClassPrimitiveTypeConstraint, nil)
	plugin("ComplexData", "Complex data", ClassComplexDataConstraint, nil)
	plugin("AllowedValues", "Allowed values", ClassAllowedValuesConstraint, nil)
	plugin("Serialized", "Serialized", ClassSerializedConstraint, nil)
	plugin("CountryCode", "CountryCode", ClassCountryCodeConstraint, nil)
	plugin("Range", "Range", ClassRangeConstraint, phparray.List("integer", "float"))
	plugin("Length", "Length", ClassLengthConstraint, phparray.List("string"))
	plugin("Count", "Count", ClassCountConstraint, phparray.List("list"))
	plugin("Regex", "Regex", ClassRegexConstraint, nil)
	plugin("Email", "Email", ClassEmailConstraint, nil)

	v := validation.RegisterValidator
	v(ClassNotNullConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &NotNullConstraintValidator{}, nil
	})
	v(ClassIsNullConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &IsNullConstraintValidator{}, nil
	})
	v(ClassPrimitiveTypeConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &PrimitiveTypeConstraintValidator{}, nil
	})
	v(ClassComplexDataConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &ComplexDataConstraintValidator{}, nil
	})
	v(ClassAllowedValuesConstraint+"Validator", func(c validation.Container) (validation.ConstraintValidatorInterface, error) {
		var account sdk.Account
		if c != nil {
			account, _ = c.Service("current_user").(sdk.Account)
		}
		v := NewAllowedValuesConstraintValidator(account)
		v.services = c
		return v, nil
	})
	v(ClassSerializedConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &SerializedConstraintValidator{}, nil
	})
	v(ClassRangeConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &RangeConstraintValidator{}, nil
	})
	v(ClassSymfonyEmailValidator, func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &EmailValidator{}, nil
	})
}

// constructComplexData is ComplexDataConstraint::__construct(): the properties are given
// as "properties", as the options array, or as other named arguments; constraint arrays
// become constraint objects through the validation.constraint service.
func constructComplexData(c *validation.Constraint, args *phparray.Array) error {
	options := args.Value("options")
	properties, _ := args.Value("properties").(*phparray.Array)
	other := phparray.New()
	for k, v := range args.All() {
		switch phparray.ScalarString(k) {
		case "options", "properties", "groups", "payload":
		default:
			other.Set(k, v)
		}
	}
	if o, ok := options.(*phparray.Array); ok {
		if !o.Has("properties") {
			options = phparray.Of("properties", o)
		}
	} else if properties == nil && other.Len() > 0 {
		properties = other
	}
	if err := c.ConstructBase(options, args.Value("groups"), args.Value("payload")); err != nil {
		return err
	}
	if properties != nil {
		c.Set("properties", properties)
	}
	props, _ := c.Get("properties").(*phparray.Array)
	if props == nil {
		return nil
	}
	manager := c.Manager()
	for name, cs := range props.All() {
		constraints, ok := cs.(*phparray.Array)
		if !ok {
			continue
		}
		for id, opts := range constraints.All() {
			if _, isObject := opts.(*validation.Constraint); isObject {
				continue
			}
			if manager == nil {
				return validation.Errorf(validation.ErrLogic, `You have requested a non-existent service "validation.constraint".`)
			}
			created, err := manager.Create(phparray.ScalarString(id), opts)
			if err != nil {
				return err
			}
			constraints.Set(id, created)
		}
		props.Set(name, constraints)
	}
	return nil
}

// NotNullConstraintValidator is NotNullConstraintValidator: empty lists and complex data
// count as NULL.
type NotNullConstraintValidator struct{ validation.NotNullValidator }

// Validate is validate().
func (v *NotNullConstraintValidator) Validate(value any, c *validation.Constraint) error {
	data, err := typeddata.TypedDataFromContext(v.Context)
	if err != nil {
		return err
	}
	// Config schema's ArrayElement (Mapping, Sequence) is not treated as NULL when empty.
	if _, isArrayElement := data.(ArrayElementMarker); !isArrayElement && isEmptyContainer(data) {
		value = nil
	}
	return v.NotNullValidator.Validate(value, c)
}

// ArrayElementMarker is implemented by config schema's ArrayElement data
// (schema.ArrayElement; the interface avoids checking the concrete types).
type ArrayElementMarker interface{ IsArrayElement() }

func isEmptyContainer(data typeddata.TypedDataInterface) bool {
	switch d := data.(type) {
	case typeddata.ListInterface:
		return d.IsEmpty()
	case typeddata.ComplexDataInterface:
		return d.IsEmpty()
	}
	return false
}

// IsNullConstraintValidator is IsNullConstraintValidator.
type IsNullConstraintValidator struct{ validation.IsNullValidator }

// Validate is validate().
func (v *IsNullConstraintValidator) Validate(value any, c *validation.Constraint) error {
	data, err := typeddata.TypedDataFromContext(v.Context)
	if err != nil {
		return err
	}
	if isEmptyContainer(data) {
		value = nil
	}
	return v.IsNullValidator.Validate(value, c)
}

var decimalPattern = regexp.MustCompile(`(?i)^[+-]?((\d+(\.\d*)?)|(\.\d+))\n?$`)

// PrimitiveTypeConstraintValidator is PrimitiveTypeConstraintValidator.
type PrimitiveTypeConstraintValidator struct{ validation.ConstraintValidator }

// Validate is validate().
func (v *PrimitiveTypeConstraintValidator) Validate(value any, c *validation.Constraint) error {
	if value == nil {
		return nil
	}
	data, err := typeddata.TypedDataFromContext(v.Context)
	if err != nil {
		return err
	}
	valid := true
	if _, ok := data.(typeddata.BinaryInterface); ok {
		if _, isResource := value.(io.Reader); !isResource {
			valid = false
		}
	}
	if _, ok := data.(typeddata.BooleanInterface); ok {
		switch x := value.(type) {
		case bool:
		case int, int64:
			if n := phparray.ToInt(x); n != 0 && n != 1 {
				valid = false
			}
		case string:
			if x != "0" && !phparray.LooseEqual(x, "1") {
				valid = false
			}
		default:
			if !phparray.LooseEqual(value, "1") {
				valid = false
			}
		}
	}
	if _, ok := data.(typeddata.FloatInterface); ok && !FilterValidateFloat(value) {
		valid = false
	}
	if _, ok := data.(typeddata.IntegerInterface); ok && !FilterValidateInt(value) {
		valid = false
	}
	if _, ok := data.(typeddata.DecimalInterface); ok && !decimalPattern.MatchString(phparray.ScalarString(value)) {
		valid = false
	}
	if _, ok := data.(typeddata.StringInterface); ok {
		switch value.(type) {
		case string, bool, int, int64, float64, render.Markup:
		default:
			valid = false
		}
	}
	if _, ok := data.(typeddata.UriInterface); ok {
		u, parsed := utility.ParseURLPHP(phparray.ScalarString(value))
		if !parsed || !u.HasScheme {
			valid = false
		}
	}
	if d, ok := data.(typeddata.DateTimeInterface); ok {
		dt, err := d.DateTime()
		if err != nil || (dt != nil && dt.HasErrors()) {
			valid = false
		}
	}
	if d, ok := data.(typeddata.DurationInterface); ok {
		if _, err := d.Duration(); err != nil {
			valid = false
		}
	}
	if !valid {
		var shown string
		switch x := value.(type) {
		case *phparray.Array:
			shown = "Array"
		case string, bool, int, int64, float64:
			shown = phparray.ScalarString(x)
		default:
			shown = fmt.Sprintf("%T", value)
		}
		v.Context.AddViolation(c.Get("message"), phparray.Of("%value", shown))
	}
	return nil
}

// filterTrim is the whitespace filter_var() trims.
const filterTrim = " \t\n\r\v\x00"

// FilterValidateInt is filter_var($value, FILTER_VALIDATE_INT) !== FALSE.
func FilterValidateInt(value any) bool {
	var s string
	switch x := value.(type) {
	case int, int64:
		return true
	case bool:
		return x
	case float64:
		s = phparray.ScalarString(x)
	case string:
		s = x
	default:
		return false
	}
	s = strings.Trim(s, filterTrim)
	digits := s
	if digits != "" && (digits[0] == '+' || digits[0] == '-') {
		digits = digits[1:]
	}
	if digits == "" || (len(digits) > 1 && digits[0] == '0') {
		return false
	}
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return false
		}
	}
	_, err := strconv.ParseInt(s, 10, 64)
	return err == nil
}

var floatPattern = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$`)

// FilterValidateFloat is filter_var($value, FILTER_VALIDATE_FLOAT) !== FALSE.
func FilterValidateFloat(value any) bool {
	var s string
	switch x := value.(type) {
	case int, int64, float64:
		return true
	case bool:
		return x
	case string:
		s = x
	default:
		return false
	}
	s = strings.Trim(s, filterTrim)
	return floatPattern.MatchString(s)
}

// ComplexDataConstraintValidator is ComplexDataConstraintValidator.
type ComplexDataConstraintValidator struct{ validation.ConstraintValidator }

// Validate is validate(): each property is validated against its constraints, in the
// typed data tree.
func (v *ComplexDataConstraintValidator) Validate(value any, c *validation.Constraint) error {
	data, ok := value.(typeddata.TypedDataInterface)
	if !ok {
		var err error
		if data, err = typeddata.TypedDataFromContext(v.Context); err != nil {
			return err
		}
	}
	complexData, ok := data.(typeddata.ComplexDataInterface)
	if !ok {
		return validation.UnexpectedTypeError(data, "ComplexData")
	}
	props, _ := c.Get("properties").(*phparray.Array)
	if props == nil {
		return nil
	}
	for name, cs := range props.All() {
		property, err := complexData.Get(phparray.ScalarString(name))
		if err != nil {
			return err
		}
		var constraints []*validation.Constraint
		if arr, ok := cs.(*phparray.Array); ok {
			for _, x := range arr.Values() {
				if con, ok := x.(*validation.Constraint); ok {
					constraints = append(constraints, con)
				}
			}
		}
		// Specifically pass along FALSE as root call, as the data is validated as part of
		// the typed data tree.
		if _, err := v.Context.Validator().InContext(v.Context).Validate(property, constraints, nil, false); err != nil {
			return err
		}
	}
	return nil
}

// AllowedValuesConstraintValidator is AllowedValuesConstraintValidator: the choices are
// the data's settable values, compared with the value cast to the data's type.
type AllowedValuesConstraintValidator struct {
	validation.ChoiceValidator
	currentUser sdk.Account
	// services are the container a ContainerChoicesCallback reads.
	services validation.Container
}

// NewAllowedValuesConstraintValidator is `new AllowedValuesConstraintValidator($current_user)`.
func NewAllowedValuesConstraintValidator(currentUser sdk.Account) *AllowedValuesConstraintValidator {
	return &AllowedValuesConstraintValidator{currentUser: currentUser}
}

// Validate is validate().
func (v *AllowedValuesConstraintValidator) Validate(value any, c *validation.Constraint) error {
	data, err := typeddata.TypedDataFromContext(v.Context)
	if err != nil {
		return err
	}
	if op, ok := data.(typeddata.OptionsProviderInterface); ok {
		allowed, err := op.SettableValues(v.currentUser)
		if err != nil {
			return err
		}
		c.Set("choices", allowed)
		// If the data is complex, validate its main property.
		if cd, ok := data.(typeddata.ComplexDataInterface); ok {
			def, _ := cd.DataDefinition().(typeddata.ComplexDataDefinitionInterface)
			name := ""
			if def != nil {
				name = def.MainPropertyName()
			}
			if name == "" {
				return validation.Errorf(validation.ErrLogic, "Cannot validate allowed values for complex data without a main property.")
			}
			if data, err = cd.Get(name); err != nil {
				return err
			}
			value = data.Value()
		}
	}
	// Undefined values are valid, even when no choices are available.
	if value == nil {
		return nil
	}
	primitive, ok := data.(typeddata.PrimitiveInterface)
	if !ok {
		return validation.Errorf(validation.ErrLogic, "The data type must be a PrimitiveInterface at this point.")
	}
	value = primitive.CastedValue()
	if cb := c.Get("callback"); phparray.ToBool(cb) {
		// A PHP callable name resolves to its registered Go function.
		if f := validation.LookupStaticCallable(cb); f != nil {
			cb = f
		}
		var fn func() (*phparray.Array, error)
		ok := true
		switch f := cb.(type) {
		case validation.ChoicesCallback:
			fn = f
		case func() (*phparray.Array, error):
			fn = f
		case validation.ContextChoicesCallback:
			fn = func() (*phparray.Array, error) { return f(v.Context) }
		case func(validation.ExecutionContextInterface) (*phparray.Array, error):
			fn = func() (*phparray.Array, error) { return f(v.Context) }
		case validation.ContainerChoicesCallback:
			fn = func() (*phparray.Array, error) { return f(v.services) }
		default:
			ok = false
		}
		if !ok {
			return validation.Errorf(validation.ErrConstraintDefinition, "The AllowedValuesConstraint constraint expects a valid callback")
		}
		allowed, err := fn()
		if err != nil {
			return err
		}
		c.Set("choices", allowed)
		// parent::validate() does not need to invoke the callback again.
		c.Set("callback", nil)
	}
	// Force the choices to be the same type as the value.
	if choices, ok := c.Get("choices").(*phparray.Array); ok {
		cast := phparray.New()
		for k, ch := range choices.All() {
			cast.Set(k, settype(ch, value))
		}
		c.Set("choices", cast)
	}
	return v.ChoiceValidator.Validate(value, c)
}

// settype is settype($choice, gettype($value)).
func settype(choice, like any) any {
	switch like.(type) {
	case bool:
		return phparray.ToBool(choice)
	case int, int64:
		return phparray.ToInt(choice)
	case float64:
		switch x := choice.(type) {
		case float64:
			return x
		case int:
			return float64(x)
		case int64:
			return float64(x)
		}
		f, _ := strconv.ParseFloat(strings.TrimSpace(phparray.ScalarString(choice)), 64)
		return f
	case string:
		return phparray.ScalarString(choice)
	}
	return choice
}

// SerializedConstraintValidator is SerializedConstraintValidator.
type SerializedConstraintValidator struct{ validation.ConstraintValidator }

// Validate is validate().
func (v *SerializedConstraintValidator) Validate(value any, c *validation.Constraint) error {
	if value == nil {
		return nil
	}
	s, ok := value.(string)
	if !ok {
		v.Context.AddViolation(c.Get("wrongTypeMessage"), phparray.Of("{type}", gettype(value)))
		return nil
	}
	// unserialize() returns FALSE for "b:0;" too; that is valid.
	if s == "b:0;" {
		return nil
	}
	if !IsSerialized(s) {
		v.Context.AddViolation(c.Get("message"), nil)
	}
	return nil
}

// gettype is PHP's gettype().
func gettype(value any) string {
	switch value.(type) {
	case nil:
		return "NULL"
	case bool:
		return "boolean"
	case int, int64:
		return "integer"
	case float64:
		return "double"
	case string:
		return "string"
	case *phparray.Array:
		return "array"
	}
	return "object"
}

// RangeConstraintValidator is RangeConstraintValidator.
type RangeConstraintValidator struct{ validation.ConstraintValidator }

// Validate is validate(). Date ranges (\DateTimeInterface values) are not ported.
func (v *RangeConstraintValidator) Validate(value any, c *validation.Constraint) error {
	if !c.IsA(validation.ClassRange) {
		return validation.UnexpectedTypeError(c, `Drupal\Core\Validation\Plugin\Validation\Constraint\Range`)
	}
	if value == nil {
		return nil
	}
	if !phparray.IsNumeric(value) {
		v.Context.BuildViolation(c.Get("invalidMessage"), nil).
			SetParameter("{{ value }}", validation.FormatValue(value, validation.PrettyDate)).
			SetCode(validation.RangeInvalidCharsError).
			AddViolation()
		return nil
	}
	min, max := c.Get("min"), c.Get("max")
	hasLower, hasUpper := min != nil, max != nil
	lt := func(a, b any) bool { return phparray.Compare(a, b) < 0 }
	if hasLower && hasUpper && (lt(value, min) || lt(max, value)) {
		v.Context.BuildViolation(c.Get("notInRangeMessage"), nil).
			SetParameter("{{ value }}", validation.FormatValue(value, validation.PrettyDate)).
			SetParameter("{{ min }}", validation.FormatValue(min, validation.PrettyDate)).
			SetParameter("{{ max }}", validation.FormatValue(max, validation.PrettyDate)).
			SetCode(validation.RangeNotInRangeError).
			AddViolation()
		return nil
	}
	if hasUpper && lt(max, value) {
		v.Context.BuildViolation(c.Get("maxMessage"), nil).
			SetParameter("{{ value }}", validation.FormatValue(value, validation.PrettyDate)).
			SetParameter("{{ limit }}", validation.FormatValue(max, validation.PrettyDate)).
			SetCode(validation.RangeTooHighError).
			AddViolation()
		return nil
	}
	if hasLower && lt(value, min) {
		v.Context.BuildViolation(c.Get("minMessage"), nil).
			SetParameter("{{ value }}", validation.FormatValue(value, validation.PrettyDate)).
			SetParameter("{{ limit }}", validation.FormatValue(min, validation.PrettyDate)).
			SetCode(validation.RangeTooLowError).
			AddViolation()
	}
	return nil
}

// EmailValidator is Symfony's EmailValidator in Drupal's strict mode: egulias with
// NoRFCWarningsValidation (utility.IsValidEmail). The loose and html5 modes are not
// ported; Drupal's EmailConstraint always uses strict.
type EmailValidator struct{ validation.ConstraintValidator }

// Validate is validate().
func (v *EmailValidator) Validate(value any, c *validation.Constraint) error {
	if !c.IsA(validation.ClassEmail) {
		return validation.UnexpectedTypeError(c, validation.ClassEmail)
	}
	if value == nil || value == "" {
		return nil
	}
	var s string
	switch x := value.(type) {
	case string, bool, int, int64, float64:
		s = phparray.ScalarString(x)
	case fmt.Stringer:
		s = x.String()
	default:
		return validation.UnexpectedValueError(value, "string")
	}
	if n, ok := c.Get("normalizer").(func(string) string); ok {
		s = n(s)
	}
	if s == "" {
		return nil
	}
	if !utility.IsValidEmail(s) {
		v.Context.BuildViolation(c.Get("message"), nil).
			SetParameter("{{ value }}", validation.FormatValue(s, 0)).
			SetCode(EmailInvalidFormatError).
			AddViolation()
	}
	return nil
}
