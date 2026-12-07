package validation

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Symfony constraint classes ported here (symfony/validator 7.4).
const (
	ClassNotNull = `Symfony\Component\Validator\Constraints\NotNull`
	ClassIsNull  = `Symfony\Component\Validator\Constraints\IsNull`
	ClassLength  = `Symfony\Component\Validator\Constraints\Length`
	ClassCount   = `Symfony\Component\Validator\Constraints\Count`
	ClassRegex   = `Symfony\Component\Validator\Constraints\Regex`
	ClassRange   = `Symfony\Component\Validator\Constraints\Range`
	ClassEmail   = `Symfony\Component\Validator\Constraints\Email`
)

// Error codes of the Symfony constraints.
const (
	NotNullIsNullError        = "ad32d13f-c3d4-423b-909a-857b961eb720"
	IsNullNotNullError        = "60d2f30b-8cfa-4372-b155-9656634de120"
	BlankNotBlankError        = "183ad2de-533d-4796-a439-6d3c3852b549"
	NotBlankIsBlankError      = "c1051bb4-d103-4f74-8988-acbcafc7fdc3"
	LengthTooShortError       = "9ff3fdc4-b214-49db-8718-39c315e33d45"
	LengthTooLongError        = "d94b19cc-114f-4f44-9cc4-4138e80a87b9"
	LengthNotEqualLengthError = "4b6f5c76-22b4-409d-af16-fbe823ba9332"
	LengthInvalidCharsError   = "35e6a710-aa2e-4719-b58e-24b35749b767"
	CountTooFewError          = "bef8e338-6ae5-4caf-b8e2-50e7b0579e69"
	CountTooManyError         = "756b1212-697c-468d-a9ad-50dd783bb169"
	CountNotEqualCountError   = "9fe5d43f-3784-4ece-a0e1-473fc02dadbc"
	ChoiceNoSuchChoiceError   = "8e179f1b-97aa-4560-a02f-2a8b42e49df7"
	ChoiceTooFewError         = "11edd7eb-5872-4b6e-9f12-89923999fd0e"
	ChoiceTooManyError        = "9bd98e49-211c-433f-8630-fd1c2d0f08c3"
	RegexFailedError          = "de1e3db3-5ed4-4941-aae4-59f3667cc3a3"
	RangeInvalidCharsError    = "ad9a9798-7a99-4df7-8ce9-46e416a1e60b"
	RangeNotInRangeError      = "04b91c99-a946-4221-afc5-e65ebac401eb"
	RangeTooHighError         = "2d28afcb-e32e-45fb-a815-01c431a86a69"
	RangeTooLowError          = "76454e69-502c-46c5-9643-f447d837c4d5"
)

// CallbackFunc is the Go form of a Callback constraint's closure:
// function ($value, ExecutionContextInterface $context, $payload).
type CallbackFunc func(value any, context ExecutionContextInterface, payload any)

// intOrNil normalises an integer option to int64 (NULL stays nil).
func intOrNil(v any) any {
	switch x := v.(type) {
	case nil:
		return nil
	case int:
		return int64(x)
	case int64:
		return x
	case float64:
		return int64(x)
	case string:
		return phparray.ToInt(x)
	}
	return v
}

// Args reads a constructor argument.
func arg(args *phparray.Array, name string) any { return args.Value(name) }

func messageParams(extra ...string) []string {
	return append([]string{"options", "message"}, append(extra, "groups", "payload")...)
}

func init() {
	// Constraints whose constructor only sets messages and simple options.
	simple := func(name, message string, errorNames map[string]string) {
		RegisterConstraintClass(ConstraintClass{
			Name: name, Parent: ClassConstraintBase,
			Props:  phparray.Of("message", message),
			Params: messageParams(), NamedArguments: true,
			ErrorNames: errorNames,
		})
	}
	simple(ClassNotNull, "This value should not be null.", map[string]string{NotNullIsNullError: "IS_NULL_ERROR"})
	simple(ClassIsNull, "This value should be null.", map[string]string{IsNullNotNullError: "NOT_NULL_ERROR"})
	simple(ClassBlank, "This value should be blank.", map[string]string{BlankNotBlankError: "NOT_BLANK_ERROR"})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassNotBlank, Parent: ClassConstraintBase,
		Props:  phparray.Of("message", "This value should not be blank.", "allowNull", false, "normalizer", nil),
		Params: messageParams("allowNull", "normalizer"), NamedArguments: true,
		ErrorNames: map[string]string{NotBlankIsBlankError: "IS_BLANK_ERROR"},
	})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassCallback, Parent: ClassConstraintBase,
		Props:  phparray.Of("callback", nil),
		Params: []string{"callback", "groups", "payload", "options"}, NamedArguments: true,
		DefaultOption: "callback",
		Targets:       []string{ClassConstraint, PropertyConstraint},
		Construct: func(c *Constraint, args *phparray.Array) error {
			callback, options := arg(args, "callback"), arg(args, "options")
			if a, ok := callback.(*phparray.Array); ok && a.Len() == 1 && a.Value("value") != nil {
				callback = a.Value("value")
			}
			if a, ok := callback.(*phparray.Array); ok && (a.Value("callback") != nil || a.Value("groups") != nil || a.Value("payload") != nil) {
				merged := a.Copy()
				if o, ok := options.(*phparray.Array); ok {
					for k, v := range o.All() {
						merged.Set(k, v)
					}
				}
				options, callback = merged, nil
			}
			if err := c.ConstructBase(options, arg(args, "groups"), arg(args, "payload")); err != nil {
				return err
			}
			if callback != nil {
				c.Set("callback", callback)
			}
			return nil
		},
	})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassLength, Parent: ClassConstraintBase,
		Props: phparray.Of(
			"maxMessage", "This value is too long. It should have {{ limit }} character or less.|This value is too long. It should have {{ limit }} characters or less.",
			"minMessage", "This value is too short. It should have {{ limit }} character or more.|This value is too short. It should have {{ limit }} characters or more.",
			"exactMessage", "This value should have exactly {{ limit }} character.|This value should have exactly {{ limit }} characters.",
			"charsetMessage", "This value does not match the expected {{ charset }} charset.",
			"max", nil, "min", nil, "charset", "UTF-8", "normalizer", nil, "countUnit", "codepoints",
		),
		Params:         []string{"exactly", "min", "max", "charset", "normalizer", "countUnit", "exactMessage", "minMessage", "maxMessage", "charsetMessage", "groups", "payload", "options"},
		NamedArguments: true,
		ErrorNames: map[string]string{LengthTooShortError: "TOO_SHORT_ERROR", LengthTooLongError: "TOO_LONG_ERROR",
			LengthNotEqualLengthError: "NOT_EQUAL_LENGTH_ERROR", LengthInvalidCharsError: "INVALID_CHARACTERS_ERROR"},
		Construct: func(c *Constraint, args *phparray.Array) error {
			min, max, err := exactlyMinMax(args)
			if err != nil {
				return err
			}
			options := args.Value("options")
			if err := c.ConstructBase(options, arg(args, "groups"), arg(args, "payload")); err != nil {
				return err
			}
			c.Set("min", min)
			c.Set("max", max)
			for _, n := range []string{"charset", "normalizer", "countUnit", "exactMessage", "minMessage", "maxMessage", "charsetMessage"} {
				if v := arg(args, n); v != nil {
					c.Set(n, v)
				}
			}
			if c.Get("min") == nil && c.Get("max") == nil {
				return &Error{Kind: ErrMissingOptions, Options: []string{"min", "max"},
					Message: fmt.Sprintf(`Either option "min" or "max" must be given for constraint "%s".`, ClassLength)}
			}
			switch u := phparray.ScalarString(c.Get("countUnit")); u {
			case "bytes", "codepoints", "graphemes":
			default:
				return Errorf(ErrInvalidArgument, `The "countUnit" option must be one of the "%s"::COUNT_* constants ("%s" given).`, ClassLength, u)
			}
			return nil
		},
	})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassCount, Parent: ClassConstraintBase,
		Props: phparray.Of(
			"minMessage", "This collection should contain {{ limit }} element or more.|This collection should contain {{ limit }} elements or more.",
			"maxMessage", "This collection should contain {{ limit }} element or less.|This collection should contain {{ limit }} elements or less.",
			"exactMessage", "This collection should contain exactly {{ limit }} element.|This collection should contain exactly {{ limit }} elements.",
			"divisibleByMessage", "The number of elements in this collection should be a multiple of {{ compared_value }}.",
			"min", nil, "max", nil, "divisibleBy", nil,
		),
		Params:         []string{"exactly", "min", "max", "divisibleBy", "exactMessage", "minMessage", "maxMessage", "divisibleByMessage", "groups", "payload", "options"},
		NamedArguments: true,
		ErrorNames: map[string]string{CountTooFewError: "TOO_FEW_ERROR", CountTooManyError: "TOO_MANY_ERROR",
			CountNotEqualCountError: "NOT_EQUAL_COUNT_ERROR"},
		Construct: func(c *Constraint, args *phparray.Array) error {
			min, max, err := exactlyMinMax(args)
			if err != nil {
				return err
			}
			if err := c.ConstructBase(args.Value("options"), arg(args, "groups"), arg(args, "payload")); err != nil {
				return err
			}
			c.Set("min", min)
			c.Set("max", max)
			for _, n := range []string{"divisibleBy", "exactMessage", "minMessage", "maxMessage", "divisibleByMessage"} {
				if v := arg(args, n); v != nil {
					c.Set(n, v)
				}
			}
			if c.Get("min") == nil && c.Get("max") == nil && c.Get("divisibleBy") == nil {
				return &Error{Kind: ErrMissingOptions, Options: []string{"min", "max", "divisibleBy"},
					Message: fmt.Sprintf(`Either option "min", "max" or "divisibleBy" must be given for constraint "%s".`, ClassCount)}
			}
			return nil
		},
	})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassChoice, Parent: ClassConstraintBase,
		Props: phparray.Of(
			"choices", nil, "callback", nil, "multiple", false, "strict", true, "min", nil, "max", nil,
			"message", "The value you selected is not a valid choice.",
			"multipleMessage", "One or more of the given values is invalid.",
			"minMessage", "You must select at least {{ limit }} choice.|You must select at least {{ limit }} choices.",
			"maxMessage", "You must select at most {{ limit }} choice.|You must select at most {{ limit }} choices.",
			"match", true,
		),
		Params:         []string{"options", "choices", "callback", "multiple", "strict", "min", "max", "message", "multipleMessage", "minMessage", "maxMessage", "groups", "payload", "match"},
		NamedArguments: true,
		DefaultOption:  "choices",
		ErrorNames: map[string]string{ChoiceNoSuchChoiceError: "NO_SUCH_CHOICE_ERROR", ChoiceTooFewError: "TOO_FEW_ERROR",
			ChoiceTooManyError: "TOO_MANY_ERROR"},
		Construct: func(c *Constraint, args *phparray.Array) error {
			args = args.Copy()
			if o, ok := args.Value("options").(*phparray.Array); ok && o.Len() > 0 && o.IsList() {
				if args.Value("choices") == nil {
					args.Set("choices", o)
				}
				args.Delete("options")
			}
			// The callback parameter is typed callable|string|null. adapt: Go has no
			// [class, method] callables, so every array is the TypeError PHP gives for one
			// that is not callable; pass a Go function instead.
			callback := args.Value("callback")
			if o, ok := args.Value("options").(*phparray.Array); ok && callback == nil {
				callback = o.Value("callback")
			}
			if _, isArray := callback.(*phparray.Array); isArray {
				return Errorf(ErrType, "Symfony\\Component\\Validator\\Constraints\\Choice::__construct(): Argument #3 ($callback) must be of type callable|string|null, array given")
			}
			return ConstructDefault(c, args)
		},
	})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassRegex, Parent: ClassConstraintBase,
		Props:           phparray.Of("message", "This value is not valid.", "pattern", nil, "htmlPattern", nil, "match", true, "normalizer", nil),
		Params:          []string{"pattern", "message", "htmlPattern", "match", "normalizer", "groups", "payload", "options"},
		NamedArguments:  true,
		DefaultOption:   "pattern",
		RequiredOptions: []string{"pattern"},
		ErrorNames:      map[string]string{RegexFailedError: "REGEX_FAILED_ERROR"},
		Construct: func(c *Constraint, args *phparray.Array) error {
			pattern, options := arg(args, "pattern"), arg(args, "options")
			o, _ := options.(*phparray.Array)
			if pattern == nil && (o == nil || o.Value("pattern") == nil) {
				return &Error{Kind: ErrMissingOptions, Options: []string{"pattern"},
					Message: fmt.Sprintf(`The options "pattern" must be set for constraint "%s".`, ClassRegex)}
			}
			if p, ok := pattern.(*phparray.Array); ok {
				merged := p.Copy()
				if o != nil {
					for k, v := range o.All() {
						merged.Set(k, v)
					}
				}
				options = merged
				pattern = merged.Value("pattern")
			}
			if err := c.ConstructBase(options, arg(args, "groups"), arg(args, "payload")); err != nil {
				return err
			}
			if pattern != nil {
				c.Set("pattern", pattern)
			}
			for _, n := range []string{"message", "htmlPattern", "match", "normalizer"} {
				if v := arg(args, n); v != nil {
					c.Set(n, v)
				}
			}
			return nil
		},
	})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassRange, Parent: ClassConstraintBase,
		Props: phparray.Of(
			"notInRangeMessage", "This value should be between {{ min }} and {{ max }}.",
			"minMessage", "This value should be {{ limit }} or more.",
			"maxMessage", "This value should be {{ limit }} or less.",
			"invalidMessage", "This value should be a valid number.",
			"invalidDateTimeMessage", "This value is not a valid datetime.",
			"min", nil, "minPropertyPath", nil, "max", nil, "maxPropertyPath", nil,
		),
		Params:         []string{"options", "notInRangeMessage", "minMessage", "maxMessage", "invalidMessage", "invalidDateTimeMessage", "min", "minPropertyPath", "max", "maxPropertyPath", "groups", "payload"},
		NamedArguments: true,
		ErrorNames: map[string]string{RangeInvalidCharsError: "INVALID_CHARACTERS_ERROR", RangeNotInRangeError: "NOT_IN_RANGE_ERROR",
			RangeTooHighError: "TOO_HIGH_ERROR", RangeTooLowError: "TOO_LOW_ERROR"},
		Construct: func(c *Constraint, args *phparray.Array) error {
			if err := ConstructDefault(c, args); err != nil {
				return err
			}
			class := c.Class()
			if c.Get("min") == nil && c.Get("minPropertyPath") == nil && c.Get("max") == nil && c.Get("maxPropertyPath") == nil {
				return &Error{Kind: ErrMissingOptions, Options: []string{"min", "minPropertyPath", "max", "maxPropertyPath"},
					Message: fmt.Sprintf(`Either option "min", "minPropertyPath", "max" or "maxPropertyPath" must be given for constraint "%s".`, ClassRange)}
			}
			if c.Get("min") != nil && c.Get("minPropertyPath") != nil {
				return Errorf(ErrConstraintDefinition, `The "%s" constraint requires only one of the "min" or "minPropertyPath" options to be set, not both.`, class)
			}
			if c.Get("max") != nil && c.Get("maxPropertyPath") != nil {
				return Errorf(ErrConstraintDefinition, `The "%s" constraint requires only one of the "max" or "maxPropertyPath" options to be set, not both.`, class)
			}
			o, _ := args.Value("options").(*phparray.Array)
			if c.Get("min") != nil && c.Get("max") != nil && (phparray.ToBool(args.Value("minMessage")) || phparray.ToBool(args.Value("maxMessage")) || (o != nil && (o.Value("minMessage") != nil || o.Value("maxMessage") != nil))) {
				return Errorf(ErrConstraintDefinition, `The "%s" constraint can not use "minMessage" and "maxMessage" when the "min" and "max" options are both set. Use "notInRangeMessage" instead.`, class)
			}
			return nil
		},
	})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassEmail, Parent: ClassConstraintBase,
		Props:          phparray.Of("message", "This value is not a valid email address.", "mode", nil, "normalizer", nil),
		Params:         []string{"options", "message", "mode", "normalizer", "groups", "payload"},
		NamedArguments: true,
	})

	RegisterValidator(ClassNotNull+"Validator", func(Container) (ConstraintValidatorInterface, error) { return &NotNullValidator{}, nil })
	RegisterValidator(ClassIsNull+"Validator", func(Container) (ConstraintValidatorInterface, error) { return &IsNullValidator{}, nil })
	RegisterValidator(ClassBlank+"Validator", func(Container) (ConstraintValidatorInterface, error) { return &BlankValidator{}, nil })
	RegisterValidator(ClassNotBlank+"Validator", func(Container) (ConstraintValidatorInterface, error) { return &NotBlankValidator{}, nil })
	RegisterValidator(ClassCallback+"Validator", func(Container) (ConstraintValidatorInterface, error) { return &CallbackValidator{}, nil })
	RegisterValidator(ClassLength+"Validator", func(Container) (ConstraintValidatorInterface, error) { return &LengthValidator{}, nil })
	RegisterValidator(ClassCount+"Validator", func(Container) (ConstraintValidatorInterface, error) { return &CountValidator{}, nil })
	RegisterValidator(ClassChoice+"Validator", func(Container) (ConstraintValidatorInterface, error) { return &ChoiceValidator{}, nil })
	RegisterValidator(ClassRegex+"Validator", func(Container) (ConstraintValidatorInterface, error) { return &RegexValidator{}, nil })
}

// exactlyMinMax is the "exactly" handling of Length and Count: an array first argument is
// an options array whose "value" is the exact length.
func exactlyMinMax(args *phparray.Array) (min, max any, err error) {
	exactly := args.Value("exactly")
	options, _ := args.Value("options").(*phparray.Array)
	if e, ok := exactly.(*phparray.Array); ok {
		merged := e.Copy()
		if options != nil {
			for k, v := range options.All() {
				merged.Set(k, v)
			}
		}
		options = merged
		exactly = options.Value("value")
	}
	min, max = intOrNil(args.Value("min")), intOrNil(args.Value("max"))
	if options != nil {
		if min == nil {
			min = intOrNil(options.Value("min"))
		}
		if max == nil {
			max = intOrNil(options.Value("max"))
		}
		options = options.Copy()
		options.Delete("value")
		options.Delete("min")
		options.Delete("max")
		args.Set("options", options)
	}
	if exactly != nil && min == nil && max == nil {
		min, max = intOrNil(exactly), intOrNil(exactly)
	}
	return min, max, nil
}

func unexpectedConstraint(c *Constraint, class string) error {
	if c.IsA(class) {
		return nil
	}
	return UnexpectedTypeError(c, class)
}

// NotNullValidator is Symfony's NotNullValidator.
type NotNullValidator struct{ ConstraintValidator }

// Validate is validate().
func (v *NotNullValidator) Validate(value any, c *Constraint) error {
	if err := unexpectedConstraint(c, ClassNotNull); err != nil {
		return err
	}
	if value == nil {
		v.Context.BuildViolation(c.Get("message"), nil).
			SetParameter("{{ value }}", FormatValue(value, 0)).
			SetCode(NotNullIsNullError).
			AddViolation()
	}
	return nil
}

// IsNullValidator is Symfony's IsNullValidator.
type IsNullValidator struct{ ConstraintValidator }

// Validate is validate().
func (v *IsNullValidator) Validate(value any, c *Constraint) error {
	if err := unexpectedConstraint(c, ClassIsNull); err != nil {
		return err
	}
	if value != nil {
		v.Context.BuildViolation(c.Get("message"), nil).
			SetParameter("{{ value }}", FormatValue(value, 0)).
			SetCode(IsNullNotNullError).
			AddViolation()
	}
	return nil
}

// BlankValidator is Symfony's BlankValidator.
type BlankValidator struct{ ConstraintValidator }

// Validate is validate().
func (v *BlankValidator) Validate(value any, c *Constraint) error {
	if err := unexpectedConstraint(c, ClassBlank); err != nil {
		return err
	}
	if s, ok := value.(string); (ok && s != "") || (!ok && value != nil) {
		v.Context.BuildViolation(c.Get("message"), nil).
			SetParameter("{{ value }}", FormatValue(value, 0)).
			SetCode(BlankNotBlankError).
			AddViolation()
	}
	return nil
}

func callNormalizer(normalizer any, s string) (string, error) {
	switch n := normalizer.(type) {
	case nil:
		return s, nil
	case func(string) string:
		return n(s), nil
	}
	return "", Errorf(ErrInvalidArgument, `The "normalizer" option must be a valid callable ("%s" given).`, DebugType(normalizer))
}

// NotBlankValidator is Symfony's NotBlankValidator.
type NotBlankValidator struct{ ConstraintValidator }

// Validate is validate().
func (v *NotBlankValidator) Validate(value any, c *Constraint) error {
	if err := unexpectedConstraint(c, ClassNotBlank); err != nil {
		return err
	}
	if phparray.ToBool(c.Get("allowNull")) && value == nil {
		return nil
	}
	if s, ok := value.(string); ok && c.Get("normalizer") != nil {
		n, err := callNormalizer(c.Get("normalizer"), s)
		if err != nil {
			return err
		}
		value = n
	}
	if b, ok := value.(bool); (ok && !b) || (!phparray.ToBool(value) && !phparray.LooseEqual("0", value)) {
		v.Context.BuildViolation(c.Get("message"), nil).
			SetParameter("{{ value }}", FormatValue(value, 0)).
			SetCode(NotBlankIsBlankError).
			AddViolation()
	}
	return nil
}

// CallbackValidator is Symfony's CallbackValidator. Callbacks are Go functions
// (CallbackFunc, or func(value, context)); PHP's method-name and [class, method] callbacks
// have no Go counterpart.
type CallbackValidator struct{ ConstraintValidator }

// Validate is validate().
func (v *CallbackValidator) Validate(object any, c *Constraint) error {
	if err := unexpectedConstraint(c, ClassCallback); err != nil {
		return err
	}
	switch m := c.Get("callback").(type) {
	case CallbackFunc:
		m(object, v.Context, c.Payload)
	case func(any, ExecutionContextInterface, any):
		m(object, v.Context, c.Payload)
	case func(any, ExecutionContextInterface):
		m(object, v.Context)
	case nil:
	case *phparray.Array:
		// A [class, method] callable: PHP calls the static method.
		fn := LookupStaticCallable(m)
		if fn == nil {
			return Errorf(ErrConstraintDefinition, "%s targeted by Callback constraint is not a valid callable.", jsonCallable(m))
		}
		return callStatic(fn, object, v.Context, c.Payload)
	default:
		if fn := LookupStaticCallable(m); fn != nil {
			return callStatic(fn, object, v.Context, c.Payload)
		}
		if object != nil {
			return Errorf(ErrConstraintDefinition, `Method "%s" targeted by Callback constraint does not exist in class "%s".`, phparray.ScalarString(m), DebugType(object))
		}
	}
	return nil
}

// callStatic calls a registered static callable as the Callback validator does.
func callStatic(fn any, object any, context ExecutionContextInterface, payload any) error {
	switch f := fn.(type) {
	case CallbackFunc:
		f(object, context, payload)
	case func(any, ExecutionContextInterface, any):
		f(object, context, payload)
	case func(any, ExecutionContextInterface):
		f(object, context)
	case func(any, ExecutionContextInterface) error:
		return f(object, context)
	default:
		return Errorf(ErrConstraintDefinition, "the static callable registered for the Callback constraint has the unsupported type %T", fn)
	}
	return nil
}

// jsonCallable is json_encode() of a [class, method] callable.
func jsonCallable(a *phparray.Array) string {
	parts := make([]string, 0, a.Len())
	for _, v := range a.Values() {
		parts = append(parts, `"`+strings.ReplaceAll(strings.ReplaceAll(phparray.ScalarString(v), `\`, `\\`), `/`, `\/`)+`"`)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

// stringable reports whether a value is a PHP scalar or a \Stringable, and its string.
func stringable(value any) (string, bool) {
	switch x := value.(type) {
	case string, bool, int, int64, float64:
		return phparray.ScalarString(x), true
	case fmt.Stringer:
		return x.String(), true
	}
	return "", false
}

// LengthValidator is Symfony's LengthValidator.
type LengthValidator struct{ ConstraintValidator }

// Validate is validate().
func (v *LengthValidator) Validate(value any, c *Constraint) error {
	if err := unexpectedConstraint(c, ClassLength); err != nil {
		return err
	}
	if value == nil {
		return nil
	}
	s, ok := stringable(value)
	if !ok {
		return UnexpectedValueError(value, "string")
	}
	if c.Get("normalizer") != nil {
		n, err := callNormalizer(c.Get("normalizer"), s)
		if err != nil {
			return err
		}
		s = n
	}
	charset := phparray.ScalarString(c.Get("charset"))
	invalidCharset := false
	switch strings.ToUpper(charset) {
	case "UTF-8", "UTF8":
		invalidCharset = !utf8.ValidString(s)
	case "ASCII", "US-ASCII":
		for i := 0; i < len(s); i++ {
			if s[i] >= 0x80 {
				invalidCharset = true
			}
		}
	}
	length := int64(0)
	if !invalidCharset {
		switch c.Get("countUnit") {
		case "bytes":
			length = int64(len(s))
		default:
			// adapt: graphemes are counted as code points (PHP's grapheme_strlen()
			// needs ICU).
			length = int64(utf8.RuneCountInString(s))
		}
	}
	if invalidCharset {
		v.Context.BuildViolation(c.Get("charsetMessage"), nil).
			SetParameter("{{ value }}", FormatValue(s, 0)).
			SetParameter("{{ charset }}", charset).
			SetInvalidValue(value).
			SetCode(LengthInvalidCharsError).
			AddViolation()
		return nil
	}
	min, max := c.Get("min"), c.Get("max")
	exact := phparray.Identical(min, max)
	if max != nil && length > phparray.ToInt(max) {
		msg := c.Get("maxMessage")
		code := LengthTooLongError
		if exact {
			msg, code = c.Get("exactMessage"), LengthNotEqualLengthError
		}
		b := v.Context.BuildViolation(msg, nil)
		if min != nil {
			b.SetParameter("{{ min }}", min)
		}
		b.SetParameter("{{ value }}", FormatValue(s, 0)).
			SetParameter("{{ limit }}", max).
			SetParameter("{{ max }}", max).
			SetParameter("{{ value_length }}", length).
			SetInvalidValue(value).
			SetPlural(int(phparray.ToInt(max))).
			SetCode(code).
			AddViolation()
		return nil
	}
	if min != nil && length < phparray.ToInt(min) {
		msg := c.Get("minMessage")
		code := LengthTooShortError
		if exact {
			msg, code = c.Get("exactMessage"), LengthNotEqualLengthError
		}
		b := v.Context.BuildViolation(msg, nil)
		if max != nil {
			b.SetParameter("{{ max }}", max)
		}
		b.SetParameter("{{ value }}", FormatValue(s, 0)).
			SetParameter("{{ limit }}", min).
			SetParameter("{{ min }}", min).
			SetParameter("{{ value_length }}", length).
			SetInvalidValue(value).
			SetPlural(int(phparray.ToInt(min))).
			SetCode(code).
			AddViolation()
	}
	return nil
}

// Countable is \Countable.
type Countable interface{ Count() int }

// CountValidator is Symfony's CountValidator. The divisibleBy option is not ported (it
// validates the count with a DivisibleBy constraint).
type CountValidator struct{ ConstraintValidator }

// Validate is validate().
func (v *CountValidator) Validate(value any, c *Constraint) error {
	if err := unexpectedConstraint(c, ClassCount); err != nil {
		return err
	}
	var count int64
	switch x := value.(type) {
	case nil:
		return nil
	case *phparray.Array:
		count = int64(x.Len())
	case Countable:
		count = int64(x.Count())
	default:
		return UnexpectedValueError(value, `array|\Countable`)
	}
	min, max := c.Get("min"), c.Get("max")
	exact := phparray.Identical(min, max)
	if max != nil && count > phparray.ToInt(max) {
		msg, code := c.Get("maxMessage"), CountTooManyError
		if exact {
			msg, code = c.Get("exactMessage"), CountNotEqualCountError
		}
		v.Context.BuildViolation(msg, nil).
			SetParameter("{{ count }}", count).
			SetParameter("{{ limit }}", max).
			SetInvalidValue(value).
			SetPlural(int(phparray.ToInt(max))).
			SetCode(code).
			AddViolation()
		return nil
	}
	if min != nil && count < phparray.ToInt(min) {
		msg, code := c.Get("minMessage"), CountTooFewError
		if exact {
			msg, code = c.Get("exactMessage"), CountNotEqualCountError
		}
		v.Context.BuildViolation(msg, nil).
			SetParameter("{{ count }}", count).
			SetParameter("{{ limit }}", min).
			SetInvalidValue(value).
			SetPlural(int(phparray.ToInt(min))).
			SetCode(code).
			AddViolation()
		return nil
	}
	if c.Get("divisibleBy") != nil {
		return Errorf(ErrLogic, "the divisibleBy option of the Count constraint is not ported")
	}
	return nil
}

// ChoicesCallback is the Go form of a Choice constraint's callback: it returns the choices.
type ChoicesCallback func() (*phparray.Array, error)

// ChoiceValidator is Symfony's ChoiceValidator.
type ChoiceValidator struct{ ConstraintValidator }

// Validate is validate().
func (v *ChoiceValidator) Validate(value any, c *Constraint) error {
	if err := unexpectedConstraint(c, ClassChoice); err != nil {
		return err
	}
	choicesOpt, hasChoices := c.Get("choices").(*phparray.Array)
	if !hasChoices && !phparray.ToBool(c.Get("callback")) {
		return Errorf(ErrConstraintDefinition, `Either "choices" or "callback" must be specified on constraint Choice.`)
	}
	if value == nil {
		return nil
	}
	values, isArray := value.(*phparray.Array)
	if phparray.ToBool(c.Get("multiple")) && !isArray {
		return UnexpectedValueError(value, "array")
	}
	choices := choicesOpt
	if cb := c.Get("callback"); phparray.ToBool(cb) {
		if static := LookupStaticCallable(cb); static != nil {
			cb = static
		}
		fn, ok := cb.(ChoicesCallback)
		if !ok {
			switch f := cb.(type) {
			case func() (*phparray.Array, error):
				fn, ok = f, true
			case ContextChoicesCallback:
				fn, ok = func() (*phparray.Array, error) { return f(v.Context) }, true
			case func(ExecutionContextInterface) (*phparray.Array, error):
				fn, ok = func() (*phparray.Array, error) { return f(v.Context) }, true
			}
		}
		if !ok {
			return Errorf(ErrConstraintDefinition, "The Choice constraint expects a valid callback.")
		}
		var err error
		if choices, err = fn(); err != nil {
			return err
		}
		if choices == nil {
			return Errorf(ErrConstraintDefinition, `The Choice constraint callback "%s" is expected to return an array, but returned "null".`, "callback")
		}
	}
	if !phparray.ToBool(c.Get("strict")) {
		return Errorf(ErrRuntime, `The "strict" option of the Choice constraint should not be used.`)
	}
	match := phparray.ToBool(c.Get("match"))
	in := func(x any) bool {
		for _, ch := range choices.Values() {
			if phparray.Identical(x, ch) {
				return true
			}
		}
		return false
	}
	if phparray.ToBool(c.Get("multiple")) {
		for _, x := range values.Values() {
			if match != in(x) {
				v.Context.BuildViolation(c.Get("multipleMessage"), nil).
					SetParameter("{{ value }}", FormatValue(x, 0)).
					SetParameter("{{ choices }}", FormatValues(choices, 0)).
					SetCode(ChoiceNoSuchChoiceError).
					SetInvalidValue(x).
					AddViolation()
				return nil
			}
		}
		count := int64(values.Len())
		if min := c.Get("min"); min != nil && count < phparray.ToInt(min) {
			v.Context.BuildViolation(c.Get("minMessage"), nil).
				SetParameter("{{ limit }}", min).
				SetPlural(int(phparray.ToInt(min))).
				SetCode(ChoiceTooFewError).
				AddViolation()
			return nil
		}
		if max := c.Get("max"); max != nil && count > phparray.ToInt(max) {
			v.Context.BuildViolation(c.Get("maxMessage"), nil).
				SetParameter("{{ limit }}", max).
				SetPlural(int(phparray.ToInt(max))).
				SetCode(ChoiceTooManyError).
				AddViolation()
		}
		return nil
	}
	if match != in(value) {
		v.Context.BuildViolation(c.Get("message"), nil).
			SetParameter("{{ value }}", FormatValue(value, 0)).
			SetParameter("{{ choices }}", FormatValues(choices, 0)).
			SetCode(ChoiceNoSuchChoiceError).
			AddViolation()
	}
	return nil
}

// RegexValidator is Symfony's RegexValidator, on PregMatch.
type RegexValidator struct{ ConstraintValidator }

// Validate is validate().
func (v *RegexValidator) Validate(value any, c *Constraint) error {
	if err := unexpectedConstraint(c, ClassRegex); err != nil {
		return err
	}
	if value == nil || value == "" {
		return nil
	}
	s, ok := stringable(value)
	if !ok {
		return UnexpectedValueError(value, "string")
	}
	if c.Get("normalizer") != nil {
		n, err := callNormalizer(c.Get("normalizer"), s)
		if err != nil {
			return err
		}
		s = n
	}
	pattern := phparray.ScalarString(c.Get("pattern"))
	matched, err := PregMatch(pattern, s)
	// preg_match() returns FALSE on an invalid pattern, which is never the expected 0 or 1.
	if err != nil || matched != phparray.ToBool(c.Get("match")) {
		v.Context.BuildViolation(c.Get("message"), nil).
			SetParameter("{{ value }}", FormatValue(s, 0)).
			SetParameter("{{ pattern }}", pattern).
			SetCode(RegexFailedError).
			AddViolation()
	}
	return nil
}
