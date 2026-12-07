package validation

import (
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Symfony's composite constraints (symfony/validator 7.4): Composite, AtLeastOneOf,
// Sequentially, Collection and its Existence fields Required and Optional, and Uuid.
const (
	ClassAtLeastOneOf = `Symfony\Component\Validator\Constraints\AtLeastOneOf`
	ClassSequentially = `Symfony\Component\Validator\Constraints\Sequentially`
	ClassCollection   = `Symfony\Component\Validator\Constraints\Collection`
	ClassExistence    = `Symfony\Component\Validator\Constraints\Existence`
	ClassRequired     = `Symfony\Component\Validator\Constraints\Required`
	ClassOptional     = `Symfony\Component\Validator\Constraints\Optional`
	ClassUuid         = `Symfony\Component\Validator\Constraints\Uuid`
	ClassAll          = `Symfony\Component\Validator\Constraints\All`
	ClassValid        = `Symfony\Component\Validator\Constraints\Valid`
)

// Error codes of the composite constraints and Uuid.
const (
	AtLeastOneOfError                 = "f27e6d6c-261a-4056-b391-6673a623531c"
	CollectionMissingFieldError       = "2fa2158c-2a7f-484b-98aa-975522539ff8"
	CollectionNoSuchFieldError        = "7703c766-b5d5-4cef-ace7-ae0dd82304e9"
	UuidTooShortError                 = "aa314679-dac9-4f54-bf97-b2049df8f2a3"
	UuidTooLongError                  = "494897dd-36f8-4d31-8923-71a8d5f3000d"
	UuidInvalidCharactersError        = "51120b12-a2bc-41bf-aa53-cd73daf330d0"
	UuidInvalidHyphenPlacementError   = "98469c83-0309-4f5d-bf95-a496dcaa869c"
	UuidInvalidVersionError           = "21ba13b4-b185-4882-ac6f-d147355987eb"
	UuidInvalidTimeBasedVersionError  = "484081ca-6fbd-11ed-ade8-a3bdfd0fcf2f"
	UuidInvalidVariantError           = "164ef693-2b9d-46de-ad7f-836201f0c2db"
	uuidStrictLength                  = 36
	uuidStrictFirstHyphenPosition     = 8
	uuidStrictLastHyphenPosition      = 23
	uuidStrictVersionPosition         = 14
	uuidStrictVariantPosition         = 19
	uuidLooseMaxLength                = 39
	uuidLooseFirstHyphenPosition      = 4
	compositeNotConstraintMessage     = `The value "%s" is not an instance of Constraint in constraint "%s".`
	compositeValidNestedMessage       = `The constraint Valid cannot be nested inside constraint "%s". You can only declare the Valid constraint directly on a field or method.`
	compositeExcessGroupsMessage      = `The group(s) "%s" passed to the constraint "%s" should also be passed to its containing constraint "%s".`
	collectionMissingFieldsOptionsMsg = `The options "fields" must be set for constraint "%s".`
)

// GroupsSet reports whether the constraint's groups were set explicitly (PHP:
// isset(((array) $constraint)['groups'])); Symfony initialises them lazily.
func (c *Constraint) GroupsSet() bool { return c.groups != nil }

// NestedConstraints is Composite::getNestedConstraints(): the constraints of the composite
// option, in order.
func (c *Constraint) NestedConstraints() []*Constraint {
	option := c.CompositeOption()
	if option == "" {
		return nil
	}
	return constraintsOf(c.Get(option))
}

// constraintsOf is (array) $this->$option for a composite option: a constraint or an
// array of them.
func constraintsOf(v any) []*Constraint {
	switch x := v.(type) {
	case *Constraint:
		return []*Constraint{x}
	case *phparray.Array:
		var out []*Constraint
		for _, n := range x.Values() {
			if c, ok := n.(*Constraint); ok {
				out = append(out, c)
			}
		}
		return out
	}
	return nil
}

// constructComposite is Composite::__construct($options, $groups, $payload) after the
// subclass constructor stored its nested constraints: the base constructor, then
// initializeNestedConstraints(), then the checks and group merging of every composite
// option.
func constructComposite(c *Constraint, options, groups, payload any, initialize func(*Constraint) error) error {
	if err := c.ConstructBase(options, groups, payload); err != nil {
		return err
	}
	if initialize != nil {
		if err := initialize(c); err != nil {
			return err
		}
	}
	option := c.CompositeOption()
	if option == "" {
		return nil
	}
	raw := c.Get(option)
	nested, isArray := raw.(*phparray.Array)
	if !isArray {
		nested = phparray.List(raw)
	}
	for _, n := range nested.Values() {
		nc, ok := n.(*Constraint)
		if !ok {
			return Errorf(ErrConstraintDefinition, compositeNotConstraintMessage, DebugType(n), c.Class())
		}
		if nc.IsA(ClassValid) {
			return Errorf(ErrConstraintDefinition, compositeValidNestedMessage, c.Class())
		}
	}
	if !c.GroupsSet() {
		var merged []string
		seen := map[string]bool{}
		for _, n := range nested.Values() {
			for _, g := range n.(*Constraint).Groups() {
				if !seen[g] {
					seen[g] = true
					merged = append(merged, g)
				}
			}
		}
		if len(merged) == 0 {
			// Prevent empty composite constraint to have empty groups.
			merged = []string{DefaultGroup}
		}
		c.groups = merged
		c.props.Set(option, nested)
		return nil
	}
	for _, n := range nested.Values() {
		nc := n.(*Constraint)
		if nc.GroupsSet() {
			var excess []string
			for _, g := range nc.groups {
				found := false
				for _, own := range c.groups {
					found = found || own == g
				}
				if !found {
					excess = append(excess, g)
				}
			}
			if len(excess) > 0 {
				return Errorf(ErrConstraintDefinition, compositeExcessGroupsMessage, strings.Join(excess, `", "`), nc.Class(), c.Class())
			}
		} else {
			nc.groups = append([]string(nil), c.groups...)
		}
	}
	c.props.Set(option, nested)
	return nil
}

// isConstraintList is the check the AtLeastOneOf, Sequentially and Existence constructors
// make: a constraint or a list (anything else is an options array).
func isConstraintList(v any) bool {
	if _, ok := v.(*Constraint); ok {
		return true
	}
	a, ok := v.(*phparray.Array)
	return ok && a.IsList()
}

// constructConstraintsComposite is the constructor of AtLeastOneOf and Sequentially:
// constraints is required; an associative array is an options array.
func constructConstraintsComposite(c *Constraint, args *phparray.Array, class string, extra ...string) error {
	constraints := args.Value("constraints")
	if a, ok := constraints.(*phparray.Array); constraints == nil || (ok && a.Len() == 0) {
		return &Error{Kind: ErrMissingOptions, Options: []string{"constraints"},
			Message: `The options "constraints" must be set for constraint "` + class + `".`}
	}
	var options any
	if !isConstraintList(constraints) {
		options = constraints
	} else {
		c.props.Set("constraints", constraints)
	}
	if err := constructComposite(c, options, args.Value("groups"), args.Value("payload"), nil); err != nil {
		return err
	}
	for _, n := range extra {
		if v := args.Value(n); v != nil {
			c.Set(n, v)
		}
	}
	return nil
}

// constructExistence is Existence::__construct().
func constructExistence(c *Constraint, args *phparray.Array) error {
	constraints := args.Value("constraints")
	if !isConstraintList(constraints) {
		return constructComposite(c, constraints, args.Value("groups"), args.Value("payload"), nil)
	}
	c.props.Set("constraints", constraints)
	return constructComposite(c, nil, args.Value("groups"), args.Value("payload"), nil)
}

// isFieldsOption is Collection::isFieldsOption().
func isFieldsOption(options any) bool {
	a, ok := options.(*phparray.Array)
	if !ok {
		return false
	}
	for _, f := range a.Values() {
		if _, ok := f.(*Constraint); ok {
			return true
		}
		if f == nil {
			continue
		}
		fa, ok := f.(*phparray.Array)
		if !ok {
			return false
		}
		if fa.Len() > 0 {
			if _, ok := fa.Value(int64(0)).(*Constraint); !ok {
				return false
			}
		}
	}
	return true
}

// initializeCollectionFields is Collection::initializeNestedConstraints(): every field
// that is not Optional or Required is wrapped in Required.
func initializeCollectionFields(c *Constraint) error {
	fields, _ := c.Get("fields").(*phparray.Array)
	if fields == nil {
		return nil
	}
	fields = fields.Copy()
	for _, name := range fields.Keys() {
		field := fields.Value(name)
		if fa, ok := field.(*phparray.Array); ok && fa.Len() == 1 {
			field = fa.Value(int64(0))
			fields.Set(name, field)
		}
		if fc, ok := field.(*Constraint); ok && (fc.IsA(ClassOptional) || fc.IsA(ClassRequired)) {
			continue
		}
		var groups any
		if c.GroupsSet() {
			groups = append([]string(nil), c.groups...)
		}
		req, err := newConstraint(c.manager, ClassRequired, field, groups)
		if err != nil {
			return err
		}
		fields.Set(name, req)
	}
	c.props.Set("fields", fields)
	return nil
}

func init() {
	RegisterConstraintClass(ConstraintClass{
		Name: ClassComposite, Parent: ClassConstraintBase,
		Params: []string{"options", "groups", "payload"}, NamedArguments: true,
		Construct: func(c *Constraint, args *phparray.Array) error {
			return constructComposite(c, args.Value("options"), args.Value("groups"), args.Value("payload"), nil)
		},
	})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassAtLeastOneOf, Parent: ClassComposite,
		Props: phparray.Of(
			"constraints", phparray.New(),
			"message", "This value should satisfy at least one of the following constraints:",
			"messageCollection", "Each element of this collection should satisfy its own set of constraints.",
			"includeInternalMessages", true,
		),
		Params:          []string{"constraints", "groups", "payload", "message", "messageCollection", "includeInternalMessages"},
		NamedArguments:  true,
		DefaultOption:   "constraints",
		RequiredOptions: []string{"constraints"},
		CompositeOption: "constraints",
		ErrorNames:      map[string]string{AtLeastOneOfError: "AT_LEAST_ONE_OF_ERROR"},
		Construct: func(c *Constraint, args *phparray.Array) error {
			return constructConstraintsComposite(c, args, ClassAtLeastOneOf, "message", "messageCollection", "includeInternalMessages")
		},
	})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassSequentially, Parent: ClassComposite,
		Props:           phparray.Of("constraints", phparray.New()),
		Params:          []string{"constraints", "groups", "payload"},
		NamedArguments:  true,
		DefaultOption:   "constraints",
		RequiredOptions: []string{"constraints"},
		CompositeOption: "constraints",
		Targets:         []string{ClassConstraint, PropertyConstraint},
		Construct: func(c *Constraint, args *phparray.Array) error {
			return constructConstraintsComposite(c, args, ClassSequentially)
		},
	})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassExistence, Parent: ClassComposite,
		Props:           phparray.Of("constraints", phparray.New()),
		Params:          []string{"constraints", "groups", "payload"},
		NamedArguments:  true,
		DefaultOption:   "constraints",
		CompositeOption: "constraints",
		Construct:       constructExistence,
	})
	RegisterConstraintClass(ConstraintClass{Name: ClassRequired, Parent: ClassExistence})
	RegisterConstraintClass(ConstraintClass{Name: ClassOptional, Parent: ClassExistence})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassCollection, Parent: ClassComposite,
		Props: phparray.Of(
			"fields", phparray.New(),
			"allowExtraFields", false,
			"allowMissingFields", false,
			"extraFieldsMessage", "This field was not expected.",
			"missingFieldsMessage", "This field is missing.",
		),
		Params:          []string{"fields", "groups", "payload", "allowExtraFields", "allowMissingFields", "extraFieldsMessage", "missingFieldsMessage"},
		NamedArguments:  true,
		RequiredOptions: []string{"fields"},
		CompositeOption: "fields",
		ErrorNames:      map[string]string{CollectionMissingFieldError: "MISSING_FIELD_ERROR", CollectionNoSuchFieldError: "NO_SUCH_FIELD_ERROR"},
		Construct: func(c *Constraint, args *phparray.Array) error {
			fields := args.Value("fields")
			if fields == nil {
				return &Error{Kind: ErrMissingOptions, Options: []string{"fields"},
					Message: `The options "fields" must be set for constraint "` + ClassCollection + `".`}
			}
			var options any
			if isFieldsOption(fields) {
				c.props.Set("fields", fields)
			} else {
				options = fields
			}
			if err := constructComposite(c, options, args.Value("groups"), args.Value("payload"), initializeCollectionFields); err != nil {
				return err
			}
			for _, n := range []string{"allowExtraFields", "allowMissingFields", "extraFieldsMessage", "missingFieldsMessage"} {
				if v := args.Value(n); v != nil {
					c.Set(n, v)
				}
			}
			return nil
		},
	})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassUuid, Parent: ClassConstraintBase,
		Props: phparray.Of(
			"message", "This is not a valid UUID.",
			"strict", true,
			"versions", phparray.List(int64(1), int64(2), int64(3), int64(4), int64(5), int64(6), int64(7), int64(8)),
			"normalizer", nil,
		),
		Params:         []string{"options", "message", "versions", "strict", "normalizer", "groups", "payload"},
		NamedArguments: true,
		ErrorNames: map[string]string{
			UuidTooShortError: "TOO_SHORT_ERROR", UuidTooLongError: "TOO_LONG_ERROR",
			UuidInvalidCharactersError: "INVALID_CHARACTERS_ERROR", UuidInvalidHyphenPlacementError: "INVALID_HYPHEN_PLACEMENT_ERROR",
			UuidInvalidVersionError: "INVALID_VERSION_ERROR", UuidInvalidTimeBasedVersionError: "INVALID_TIME_BASED_VERSION_ERROR",
			UuidInvalidVariantError: "INVALID_VARIANT_ERROR",
		},
		Construct: func(c *Constraint, args *phparray.Array) error {
			if err := c.ConstructBase(args.Value("options"), args.Value("groups"), args.Value("payload")); err != nil {
				return err
			}
			for _, n := range []string{"message", "strict", "normalizer"} {
				if v := args.Value(n); v != nil {
					c.Set(n, v)
				}
			}
			if v := args.Value("versions"); v != nil {
				if _, ok := v.(*phparray.Array); !ok {
					v = phparray.List(v)
				}
				c.Set("versions", v)
			}
			return nil
		},
	})

	RegisterValidator(ClassAtLeastOneOf+"Validator", func(Container) (ConstraintValidatorInterface, error) { return &AtLeastOneOfValidator{}, nil })
	RegisterValidator(ClassSequentially+"Validator", func(Container) (ConstraintValidatorInterface, error) { return &SequentiallyValidator{}, nil })
	RegisterValidator(ClassCollection+"Validator", func(Container) (ConstraintValidatorInterface, error) { return &CollectionValidator{}, nil })
	RegisterValidator(ClassUuid+"Validator", func(Container) (ConstraintValidatorInterface, error) { return &UuidValidator{}, nil })
}

// Cloner is `clone $context` for execution contexts that support it (*ExecutionContext).
type Cloner interface {
	CloneContext() ExecutionContextInterface
}

// CloneContext is `clone $this->context`.
func (c *ExecutionContext) CloneContext() ExecutionContextInterface { return c.Clone() }

// AtLeastOneOfValidator is Symfony's AtLeastOneOfValidator.
type AtLeastOneOfValidator struct{ ConstraintValidator }

// Validate is validate().
func (v *AtLeastOneOfValidator) Validate(value any, c *Constraint) error {
	if err := unexpectedConstraint(c, ClassAtLeastOneOf); err != nil {
		return err
	}
	cloner, ok := v.Context.(Cloner)
	if !ok {
		return Errorf(ErrLogic, "the execution context cannot be cloned")
	}
	validator := v.Context.Validator()
	// Build a first violation to have the base message of the constraint translated.
	baseMessageContext := cloner.CloneContext()
	baseMessageContext.BuildViolation(c.Get("message"), nil).AddViolation()
	baseViolations := baseMessageContext.Violations()
	messages := []string{MessageString(baseViolations.At(baseViolations.Count() - 1).Message())}

	for key, item := range c.NestedConstraints() {
		inGroup := false
		for _, g := range item.Groups() {
			inGroup = inGroup || g == v.Context.Group()
		}
		if !inGroup {
			continue
		}
		executionContext := cloner.CloneContext()
		executionContext.SetNode(value, v.Context.Object(), v.Context.Metadata(), v.Context.PropertyPath(""))
		contextual, err := validator.InContext(executionContext).Validate(value, item, v.Context.Group(), true)
		if err != nil {
			return err
		}
		violations := contextual.Violations()
		if v.Context.Violations().Count() == violations.Count() {
			return nil
		}
		if phparray.ToBool(c.Get("includeInternalMessages")) {
			message := " [" + phparray.ScalarString(int64(key+1)) + "] "
			if item.IsA(ClassAll) || item.IsA(ClassCollection) {
				message += MessageString(c.Get("messageCollection"))
			} else {
				message += MessageString(violations.At(violations.Count() - 1).Message())
			}
			messages = append(messages, message)
		}
	}
	v.Context.BuildViolation(strings.Join(messages, ""), nil).
		SetCode(AtLeastOneOfError).
		AddViolation()
	return nil
}

// SequentiallyValidator is Symfony's SequentiallyValidator: the nested constraints are
// validated in order until one adds a violation.
type SequentiallyValidator struct{ ConstraintValidator }

// Validate is validate().
func (v *SequentiallyValidator) Validate(value any, c *Constraint) error {
	if err := unexpectedConstraint(c, ClassSequentially); err != nil {
		return err
	}
	validator := v.Context.Validator().InContext(v.Context)
	originalCount := validator.Violations().Count()
	for _, nested := range c.NestedConstraints() {
		result, err := validator.Validate(value, nested, nil, true)
		if err != nil {
			return err
		}
		if originalCount != result.Violations().Count() {
			break
		}
	}
	return nil
}

// ArrayAccess is the part of \ArrayAccess (with \Traversable) CollectionValidator uses:
// the keys that exist and the value at a key.
type ArrayAccess interface {
	OffsetExists(key any) bool
	OffsetGet(key any) any
	// Items is the traversal: key => value.
	Items() *phparray.Array
}

// ArrayIterator is PHP's \ArrayIterator over an array.
type ArrayIterator struct{ items *phparray.Array }

// NewArrayIterator is `new \ArrayIterator($array)`.
func NewArrayIterator(items *phparray.Array) *ArrayIterator { return &ArrayIterator{items: items} }

// OffsetExists is offsetExists().
func (it *ArrayIterator) OffsetExists(key any) bool { return it.items.Has(key) }

// OffsetGet is offsetGet().
func (it *ArrayIterator) OffsetGet(key any) any { return it.items.Value(key) }

// Items returns the array.
func (it *ArrayIterator) Items() *phparray.Array { return it.items }

// Count is count().
func (it *ArrayIterator) Count() int { return it.items.Len() }

// CollectionValidator is Symfony's CollectionValidator.
type CollectionValidator struct{ ConstraintValidator }

// Validate is validate().
func (v *CollectionValidator) Validate(value any, c *Constraint) error {
	if err := unexpectedConstraint(c, ClassCollection); err != nil {
		return err
	}
	return v.ValidateCollection(value, c)
}

// ValidateCollection is the body of validate() after the constraint check, for
// subclasses (MappingCollectionConstraintValidator).
func (v *CollectionValidator) ValidateCollection(value any, c *Constraint) error {
	if value == nil {
		return nil
	}
	arr, isArray := value.(*phparray.Array)
	access, isAccess := value.(ArrayAccess)
	if !isArray && !isAccess {
		return UnexpectedValueError(value, "array|(Traversable&ArrayAccess)")
	}
	context := v.Context
	fields, _ := c.Get("fields").(*phparray.Array)
	for name, f := range fields.All() {
		field := f.(*Constraint)
		exists := (isArray && arr.Has(name)) || (isAccess && access.OffsetExists(name))
		if exists {
			nested := field.NestedConstraints()
			if len(nested) > 0 {
				var fieldValue any
				if isArray {
					fieldValue = arr.Value(name)
				} else {
					fieldValue = access.OffsetGet(name)
				}
				if _, err := context.Validator().InContext(context).AtPath("["+phparray.ScalarString(name)+"]").Validate(fieldValue, nested, nil, true); err != nil {
					return err
				}
			}
		} else if !field.IsA(ClassOptional) && !phparray.ToBool(c.Get("allowMissingFields")) {
			context.BuildViolation(c.Get("missingFieldsMessage"), nil).
				AtPath("["+phparray.ScalarString(name)+"]").
				SetParameter("{{ field }}", FormatValue(name, 0)).
				SetInvalidValue(nil).
				SetCode(CollectionMissingFieldError).
				AddViolation()
		}
	}
	if !phparray.ToBool(c.Get("allowExtraFields")) {
		items := arr
		if !isArray {
			items = access.Items()
		}
		for name, fieldValue := range items.All() {
			if fields.Value(name) == nil {
				context.BuildViolation(c.Get("extraFieldsMessage"), nil).
					AtPath("["+phparray.ScalarString(name)+"]").
					SetParameter("{{ field }}", FormatValue(name, 0)).
					SetInvalidValue(fieldValue).
					SetCode(CollectionNoSuchFieldError).
					AddViolation()
			}
		}
	}
	return nil
}

// UuidValidator is Symfony's UuidValidator.
type UuidValidator struct{ ConstraintValidator }

// Validate is validate().
func (v *UuidValidator) Validate(value any, c *Constraint) error {
	if err := unexpectedConstraint(c, ClassUuid); err != nil {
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
	if phparray.ToBool(c.Get("strict")) {
		v.validateStrict(s, c)
		return nil
	}
	v.validateLoose(s, c)
	return nil
}

func (v *UuidValidator) violation(value string, c *Constraint, code string) {
	v.Context.BuildViolation(c.Get("message"), nil).
		SetParameter("{{ value }}", FormatValue(value, 0)).
		SetCode(code).
		AddViolation()
}

func isXDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func (v *UuidValidator) validateLoose(value string, c *Constraint) {
	trimmed := strings.Trim(value, "[]{}")
	h, l := uuidLooseFirstHyphenPosition, uuidLooseMaxLength
	i := 0
	for ; i < l; i++ {
		if i >= len(trimmed) {
			v.violation(value, c, UuidTooShortError)
			return
		}
		if trimmed[i] == '-' {
			if i != h {
				v.violation(value, c, UuidInvalidHyphenPlacementError)
				return
			}
			h += 5
			continue
		}
		if i == h {
			h += 4
			l--
		}
		if !isXDigit(trimmed[i]) {
			v.violation(value, c, UuidInvalidCharactersError)
			return
		}
	}
	if i < len(trimmed) {
		v.violation(value, c, UuidTooLongError)
	}
}

func (v *UuidValidator) validateStrict(value string, c *Constraint) {
	h := uuidStrictFirstHyphenPosition
	i := 0
	for ; i < uuidStrictLength; i++ {
		if i >= len(value) {
			v.violation(value, c, UuidTooShortError)
			return
		}
		if value[i] == '-' {
			if i != h {
				v.violation(value, c, UuidInvalidHyphenPlacementError)
				return
			}
			if h < uuidStrictLastHyphenPosition {
				h += 5
			}
			continue
		}
		if !isXDigit(value[i]) {
			v.violation(value, c, UuidInvalidCharactersError)
			return
		}
		if i == h {
			v.violation(value, c, UuidInvalidHyphenPlacementError)
			return
		}
	}
	if i < len(value) {
		v.violation(value, c, UuidTooLongError)
	}
	versions, _ := c.Get("versions").(*phparray.Array)
	inVersions := false
	for _, ver := range versions.Values() {
		inVersions = inVersions || phparray.LooseEqual(string(value[uuidStrictVersionPosition]), ver)
	}
	if !inVersions {
		code := UuidInvalidVersionError
		if versions.Identical(phparray.List(int64(1), int64(6), int64(7))) {
			code = UuidInvalidTimeBasedVersionError
		}
		v.violation(value, c, code)
	}
	if hexNibble(value[uuidStrictVariantPosition])&12 != 8 {
		v.violation(value, c, UuidInvalidVariantError)
	}
}

// hexNibble is hexdec() of one character (0 for a character that is not a hex digit).
func hexNibble(b byte) int {
	switch {
	case b >= '0' && b <= '9':
		return int(b - '0')
	case b >= 'a' && b <= 'f':
		return int(b-'a') + 10
	case b >= 'A' && b <= 'F':
		return int(b-'A') + 10
	}
	return 0
}

// StaticCallable is a PHP static method callable by name ("Class::method", or the array
// [class, method]) that YAML-defined constraints refer to: Callback and Choice callbacks.
// The value is a Go function of a type the calling validator accepts (CallbackFunc,
// ChoicesCallback, ContextChoicesCallback …).
var (
	staticCallableMu sync.RWMutex
	staticCallables  = map[string]any{}
)

// RegisterStaticCallable records the Go counterpart of the PHP static method
// class::method.
func RegisterStaticCallable(class, method string, fn any) {
	staticCallableMu.Lock()
	defer staticCallableMu.Unlock()
	staticCallables[normalizeClass(class)+"::"+method] = fn
}

// LookupStaticCallable resolves a PHP callable value (a "Class::method" string or a
// [class, method] array) to its registered Go function; nil when it is not registered.
func LookupStaticCallable(callable any) any {
	var key string
	switch x := callable.(type) {
	case string:
		class, method, ok := strings.Cut(x, "::")
		if !ok {
			return nil
		}
		key = normalizeClass(class) + "::" + method
	case *phparray.Array:
		if x.Len() != 2 {
			return nil
		}
		class, ok1 := x.Value(int64(0)).(string)
		method, ok2 := x.Value(int64(1)).(string)
		if !ok1 || !ok2 {
			return nil
		}
		key = normalizeClass(class) + "::" + method
	default:
		return nil
	}
	staticCallableMu.RLock()
	defer staticCallableMu.RUnlock()
	return staticCallables[key]
}

// ContainerChoicesCallback is a Choice callback that reads services from the container
// (PHP's static callbacks call \Drupal::service()).
type ContainerChoicesCallback func(services Container) (*phparray.Array, error)

// ContextChoicesCallback is a Choice callback that reads services through the execution
// context (PHP's static callbacks take them from \Drupal).
type ContextChoicesCallback func(context ExecutionContextInterface) (*phparray.Array, error)
