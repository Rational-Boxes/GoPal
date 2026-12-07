package constraint

import (
	"net"
	"reflect"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// Class names of the constraints config schema uses.
const (
	ClassAtLeastOneOfConstraint                   = ns + `AtLeastOneOfConstraint`
	ClassSequentiallyConstraint                   = ns + `SequentiallyConstraint`
	ClassMappingCollectionConstraint              = ns + `MappingCollectionConstraint`
	ClassRequiredConstraint                       = ns + `RequiredConstraint`
	ClassOptionalConstraint                       = ns + `OptionalConstraint`
	ClassUuidConstraint                           = ns + `UuidConstraint`
	ClassUriHostConstraint                        = ns + `UriHostConstraint`
	ClassFullyValidatableConstraint               = schema.ClassFullyValidatableConstraint
	ClassStringEqualsConcatenatedValuesConstraint = ns + `StringEqualsConcatenatedValuesConstraint`
	ClassValidKeysConstraint                      = ns + `ValidKeysConstraint`
)

// namedConstruct is a #[HasNamedArguments] constructor that passes options, groups and
// payload to the parent and sets the promoted properties that were given.
func namedConstruct(promoted ...string) func(*validation.Constraint, *phparray.Array) error {
	return func(c *validation.Constraint, args *phparray.Array) error {
		if err := c.ConstructBase(args.Value("options"), args.Value("groups"), args.Value("payload")); err != nil {
			return err
		}
		for _, n := range promoted {
			if v, ok := args.Get(n); ok && v != nil {
				c.Set(n, v)
			}
		}
		return nil
	}
}

func init() {
	reg := validation.RegisterConstraintClass
	composite := []string{validation.InterfaceCompositeConstraint}
	reg(validation.ConstraintClass{
		Name: ClassAtLeastOneOfConstraint, Parent: validation.ClassAtLeastOneOf, Interfaces: composite,
		ValidatedBy: validation.ClassAtLeastOneOf + "Validator", CompositeOption: "constraints",
	})
	reg(validation.ConstraintClass{
		Name: ClassSequentiallyConstraint, Parent: validation.ClassSequentially, Interfaces: composite,
		ValidatedBy: validation.ClassSequentially + "Validator", CompositeOption: "constraints",
	})
	reg(validation.ConstraintClass{
		Name: ClassMappingCollectionConstraint, Parent: validation.ClassCollection, Interfaces: composite,
		CompositeOption: "fields",
	})
	reg(validation.ConstraintClass{
		Name: ClassRequiredConstraint, Parent: validation.ClassRequired, Interfaces: composite,
		NamedArguments: true, CompositeOption: "constraints",
	})
	reg(validation.ConstraintClass{
		Name: ClassOptionalConstraint, Parent: validation.ClassOptional, Interfaces: composite,
		NamedArguments: true, CompositeOption: "constraints",
	})
	reg(validation.ConstraintClass{
		Name: ClassUuidConstraint, Parent: validation.ClassUuid, ValidatedBy: validation.ClassUuid + "Validator",
	})
	reg(validation.ConstraintClass{
		Name: ClassUriHostConstraint, Parent: validation.ClassConstraintBase,
		Props:          phparray.Of("message", "This value should conform to RFC 3986 URI host component."),
		Params:         []string{"options", "message", "groups", "payload"},
		NamedArguments: true,
		Construct:      namedConstruct("message"),
	})
	reg(validation.ConstraintClass{Name: ClassFullyValidatableConstraint, Parent: validation.ClassConstraintBase})
	reg(validation.ConstraintClass{
		Name: ClassStringEqualsConcatenatedValuesConstraint, Parent: validation.ClassConstraintBase,
		Props: phparray.Of(
			"separator", nil, "values", nil, "reservedCharacters", phparray.New(),
			"reservedCharactersSubstitute", nil,
			"message", "Expected '@expected_string', not '@value'. Format: '@expected_format'.",
		),
		Params:          []string{"options", "separator", "values", "reservedCharacters", "reservedCharactersSubstitute", "message", "groups", "payload"},
		NamedArguments:  true,
		RequiredOptions: []string{"separator", "values"},
		Construct:       namedConstruct("separator", "values", "reservedCharacters", "reservedCharactersSubstitute", "message"),
	})
	reg(validation.ConstraintClass{
		Name: ClassValidKeysConstraint, Parent: validation.ClassConstraintBase,
		Props: phparray.Of(
			"allowedKeys", nil,
			"invalidKeyMessage", "'@key' is not a supported key.",
			"dynamicInvalidKeyMessage", "'@key' is an unknown key because @dynamic_type_property_path is @dynamic_type_property_value (see config schema type @resolved_dynamic_type).",
			"missingRequiredKeyMessage", "'@key' is a required key.",
			"dynamicMissingRequiredKeyMessage", "'@key' is a required key because @dynamic_type_property_path is @dynamic_type_property_value (see config schema type @resolved_dynamic_type).",
			"indexedArrayMessage", "Numerically indexed arrays are not allowed.",
		),
		Params:          []string{"options", "allowedKeys", "invalidKeyMessage", "dynamicInvalidKeyMessage", "missingRequiredKeyMessage", "dynamicMissingRequiredKeyMessage", "indexedArrayMessage", "groups", "payload"},
		NamedArguments:  true,
		DefaultOption:   "allowedKeys",
		RequiredOptions: []string{"allowedKeys"},
		Construct:       namedConstruct("allowedKeys", "invalidKeyMessage", "dynamicInvalidKeyMessage", "missingRequiredKeyMessage", "dynamicMissingRequiredKeyMessage", "indexedArrayMessage"),
	})

	plugin := func(id, label, class string, typ any) {
		validation.RegisterConstraintPlugin(Namespace, id, label, class, typ)
	}
	plugin("AtLeastOneOf", "At least one of", ClassAtLeastOneOfConstraint, nil)
	plugin("Sequentially", "Sequentially validate multiple constraints", ClassSequentiallyConstraint, nil)
	plugin("MappingCollection", "Validate mapping as a Collection", ClassMappingCollectionConstraint, nil)
	plugin("Required", "Mark a field as required in a Collection constraint", ClassRequiredConstraint, nil)
	plugin("Optional", "Mark a field as optional in a Collection constraint", ClassOptionalConstraint, nil)
	plugin("Uuid", "Universally Unique Identifier", ClassUuidConstraint, nil)
	plugin("UriHost", "URI host", ClassUriHostConstraint, nil)
	plugin("FullyValidatable", "Whether this config schema type is fully validatable", ClassFullyValidatableConstraint, nil)
	plugin("StringEqualsConcatenatedValues", "String consists of specific values.", ClassStringEqualsConcatenatedValuesConstraint, nil)
	plugin("ValidKeys", "Valid mapping keys", ClassValidKeysConstraint, phparray.List("mapping"))

	v := validation.RegisterValidator
	v(ClassMappingCollectionConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &MappingCollectionConstraintValidator{}, nil
	})
	v(ClassUriHostConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &UriHostConstraintValidator{}, nil
	})
	v(ClassFullyValidatableConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &FullyValidatableConstraintValidator{}, nil
	})
	v(ClassStringEqualsConcatenatedValuesConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &StringEqualsConcatenatedValuesConstraintValidator{}, nil
	})
	v(ClassValidKeysConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &ValidKeysConstraintValidator{}, nil
	})
}

// MappingCollectionConstraintValidator is MappingCollectionConstraintValidator: the
// Collection validator over the elements of the Mapping being validated.
type MappingCollectionConstraintValidator struct{ validation.CollectionValidator }

// Validate is validate().
func (v *MappingCollectionConstraintValidator) Validate(value any, c *validation.Constraint) error {
	if !c.IsA(ClassMappingCollectionConstraint) {
		return validation.UnexpectedTypeError(c, validation.ClassCollection)
	}
	if value == nil {
		return nil
	}
	mapping, ok := v.Context.Object().(*schema.Mapping)
	if !ok {
		return validation.UnexpectedTypeError(v.Context.Object(), schema.ClassMapping)
	}
	elements, err := mapping.Iterator()
	if err != nil {
		return err
	}
	return v.ValidateCollection(validation.NewArrayIterator(elements), c)
}

// UriHostConstraintValidator is UriHostConstraintValidator.
type UriHostConstraintValidator struct{ validation.ConstraintValidator }

// Validate is validate().
func (v *UriHostConstraintValidator) Validate(value any, c *validation.Constraint) error {
	if value == nil || value == "" {
		return nil
	}
	s, ok := value.(string)
	if !ok {
		return validation.UnexpectedTypeError(value, "string")
	}
	if !uriHostIsValid(s) {
		v.Context.AddViolation(c.Get("message"), nil)
	}
	return nil
}

// uriHostIsValid is isValid(): a hostname (filter_var FILTER_VALIDATE_DOMAIN with
// FILTER_FLAG_HOSTNAME) or a bracketed IPv6 address.
func uriHostIsValid(value string) bool {
	if validateHostname(value) {
		return true
	}
	if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") && len(value) >= 2 {
		address := value[1 : len(value)-1]
		if ip := net.ParseIP(address); ip != nil && strings.Contains(address, ":") {
			return true
		}
	}
	return false
}

func isAlnum(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// validateHostname is PHP's _php_filter_validate_domain() with FILTER_FLAG_HOSTNAME.
func validateHostname(domain string) bool {
	e := len(domain)
	if e > 0 && domain[e-1] == '.' {
		e--
	}
	if e > 253 {
		return false
	}
	at := func(i int) byte {
		if i < len(domain) {
			return domain[i]
		}
		return 0
	}
	if at(0) == '.' || !isAlnum(at(0)) {
		return false
	}
	label := 1
	for s := 0; s < e; s++ {
		if domain[s] == '.' {
			if at(s+1) == '.' || !isAlnum(at(s-1)) || !isAlnum(at(s+1)) {
				return false
			}
			label = 1
		} else {
			if label > 63 || (domain[s] != '-' && !isAlnum(domain[s])) {
				return false
			}
			label++
		}
	}
	return true
}

// FullyValidatableConstraintValidator is FullyValidatableConstraintValidator: the
// constraint is a marker, it never adds violations.
type FullyValidatableConstraintValidator struct{ validation.ConstraintValidator }

// Validate is validate().
func (v *FullyValidatableConstraintValidator) Validate(any, *validation.Constraint) error {
	return nil
}

// StringEqualsConcatenatedValuesConstraintValidator is
// StringEqualsConcatenatedValuesConstraintValidator.
type StringEqualsConcatenatedValuesConstraintValidator struct{ validation.ConstraintValidator }

// Validate is validate().
func (v *StringEqualsConcatenatedValuesConstraintValidator) Validate(value any, c *validation.Constraint) error {
	s, ok := value.(string)
	if !ok {
		return validation.UnexpectedTypeError(value, "string")
	}
	if !c.IsA(ClassStringEqualsConcatenatedValuesConstraint) {
		return validation.UnexpectedTypeError(c, ClassStringEqualsConcatenatedValuesConstraint)
	}
	var values []string
	if a, ok := c.Get("values").(*phparray.Array); ok {
		for _, x := range a.Values() {
			values = append(values, phparray.ScalarString(x))
		}
	}
	resolved := make([]string, len(values))
	for i, expression := range values {
		r, err := schema.ResolveExpression(expression, v.Context.Object())
		if err != nil {
			return err
		}
		resolved[i] = r
	}
	resolvedSet := map[string]bool{}
	for _, r := range resolved {
		resolvedSet[r] = true
	}
	var missing []string
	for _, x := range values {
		if resolvedSet[x] {
			missing = append(missing, x)
		}
	}
	if len(missing) > 0 {
		v.Context.BuildViolation("This validation constraint is configured to inspect the properties %properties, but some do not exist: %missing_properties.", nil).
			SetParameter("%properties", strings.Join(values, ", ")).
			SetParameter("%missing_properties", strings.Join(missing, ", ")).
			AddViolation()
		return nil
	}
	expected := append([]string(nil), resolved...)
	reserved, _ := c.Get("reservedCharacters").(*phparray.Array)
	substitute := c.Get("reservedCharactersSubstitute")
	if reserved != nil && reserved.Len() > 0 && phparray.ToBool(substitute) {
		sub := phparray.ScalarString(substitute)
		for i := range expected {
			for _, r := range reserved.Values() {
				expected[i] = strings.ReplaceAll(expected[i], phparray.ScalarString(r), sub)
			}
		}
	}
	separator := phparray.ScalarString(c.Get("separator"))
	expectedString := strings.Join(expected, separator)
	if expectedString != s {
		format := make([]string, len(values))
		for i, x := range values {
			format[i] = "<" + x + ">"
		}
		v.Context.AddViolation(c.Get("message"), phparray.Of(
			"@value", s,
			"@expected_string", expectedString,
			"@expected_format", strings.Join(format, separator),
		))
	}
	return nil
}

// ValidKeysConstraintValidator is ValidKeysConstraintValidator.
type ValidKeysConstraintValidator struct{ validation.ConstraintValidator }

// allowedKeys is ValidKeysConstraint::getAllowedKeys().
func allowedKeys(c *validation.Constraint, mapping *schema.Mapping) ([]string, error) {
	resolvedType := mapping.DataDefinition().DataType()
	valid := mapping.ValidKeys()
	switch allowed := c.Get("allowedKeys").(type) {
	case *phparray.Array:
		validSet := map[string]bool{}
		for _, k := range valid {
			validSet[k] = true
		}
		allowedSet := map[string]bool{}
		var all []string
		notSubset := false
		for _, k := range allowed.Values() {
			s := phparray.ScalarString(k)
			all = append(all, s)
			allowedSet[s] = true
			notSubset = notSubset || !validSet[s]
		}
		if notSubset {
			return nil, validation.Errorf(validation.ErrInvalidArgument, "The type '%s' explicitly specifies the allowed keys (%s), but they are not a subset of the statically defined mapping keys in the schema (%s).", resolvedType, strings.Join(all, ", "), strings.Join(valid, ", "))
		}
		var out []string
		for _, k := range valid {
			if allowedSet[k] {
				out = append(out, k)
			}
		}
		return out, nil
	case string:
		if allowed == "<infer>" {
			return valid, nil
		}
		return nil, validation.Errorf(validation.ErrInvalidArgument, "'%s' is not a valid set of allowed keys.", allowed)
	}
	return nil, validation.Errorf(validation.ErrInvalidArgument, "'%s' is not a valid set of allowed keys.", phparray.ScalarString(c.Get("allowedKeys")))
}

func stringSet(keys []string) map[string]bool {
	out := make(map[string]bool, len(keys))
	for _, k := range keys {
		out[k] = true
	}
	return out
}

// hasFullyValidatable reports whether data has the FullyValidatable constraint.
func hasFullyValidatable(data typeddata.TypedDataInterface) (bool, error) {
	constraints, err := data.Constraints()
	if err != nil {
		return false, err
	}
	for _, c := range constraints {
		if c.IsA(ClassFullyValidatableConstraint) {
			return true, nil
		}
	}
	return false, nil
}

// Validate is validate().
func (v *ValidKeysConstraintValidator) Validate(value any, c *validation.Constraint) error {
	arr, ok := value.(*phparray.Array)
	if !ok {
		if value == nil {
			return nil
		}
		return validation.UnexpectedTypeError(value, "array")
	}
	if arr.Len() > 0 && arr.IsList() {
		v.Context.AddViolation(c.Get("indexedArrayMessage"), nil)
		return nil
	}
	mapping, ok := v.Context.Object().(*schema.Mapping)
	if !ok {
		return validation.Errorf(validation.ErrLogic, "assert($mapping instanceof Mapping) failed")
	}
	resolvedType := mapping.DataDefinition().DataType()
	valid, err := allowedKeys(c, mapping)
	if err != nil {
		return err
	}
	dynamic, err := mapping.DynamicallyValidKeys()
	if err != nil {
		return err
	}
	var allDynamic []string
	for _, keys := range dynamic.Values() {
		for _, k := range keys.(*phparray.Array).Values() {
			allDynamic = append(allDynamic, phparray.ScalarString(k))
		}
	}
	validSet, dynamicSet := stringSet(valid), stringSet(allDynamic)
	var keys []string
	for _, k := range arr.Keys() {
		keys = append(keys, phparray.ScalarString(k))
	}
	for i, key := range keys {
		if validSet[key] || dynamicSet[key] {
			continue
		}
		v.Context.BuildViolation(c.Get("invalidKeyMessage"), nil).
			SetParameter("@key", key).
			AtPath(key).
			SetInvalidValue(arr.Keys()[i]).
			AddViolation()
	}
	if len(allDynamic) > 0 {
		var resolvedKeys []string
		if r, ok := dynamic.Value(resolvedType).(*phparray.Array); ok {
			for _, k := range r.Values() {
				resolvedKeys = append(resolvedKeys, phparray.ScalarString(k))
			}
		}
		resolvedSet := stringSet(resolvedKeys)
		for _, key := range keys {
			if dynamicSet[key] && !resolvedSet[key] {
				params, err := dynamicMessageParameters(mapping)
				if err != nil {
					return err
				}
				params = mergeParams(phparray.Of("@key", key), params)
				v.Context.AddViolation(c.Get("dynamicInvalidKeyMessage"), params)
			}
		}
	}
	root := mapping.Root()
	rootType := root.DataDefinition().DataType()
	optedIn, err := hasFullyValidatable(root)
	if err != nil || !optedIn {
		return err
	}
	staticRoot, err := schema.StaticTypeRoot(mapping)
	if err != nil {
		return err
	}
	if rootType != staticRoot.DataDefinition().DataType() {
		optedIn, err = hasFullyValidatable(staticRoot)
		if err != nil || !optedIn {
			return err
		}
	}
	allowed, err := allowedKeys(c, mapping)
	if err != nil {
		return err
	}
	allowedSet := stringSet(allowed)
	keySet := stringSet(keys)
	var required []string
	for _, k := range mapping.RequiredKeys() {
		if allowedSet[k] {
			required = append(required, k)
		}
	}
	for _, k := range required {
		if !dynamicSet[k] && !keySet[k] {
			v.Context.AddViolation(c.Get("missingRequiredKeyMessage"), phparray.Of("@key", k))
		}
	}
	for _, k := range required {
		if dynamicSet[k] && !keySet[k] {
			params, err := dynamicMessageParameters(mapping)
			if err != nil {
				return err
			}
			v.Context.AddViolation(c.Get("dynamicMissingRequiredKeyMessage"), mergeParams(phparray.Of("@key", k), params))
		}
	}
	return nil
}

// mergeParams is $a + $b.
func mergeParams(a, b *phparray.Array) *phparray.Array {
	out := a.Copy()
	for k, v := range b.All() {
		if !out.Has(k) {
			out.Set(k, v)
		}
	}
	return out
}

var dynamicExpression = func(s string) (string, bool) {
	start := strings.Index(s, "[")
	if start < 0 {
		return "", false
	}
	end := strings.Index(s[start:], "]")
	if end < 0 {
		return "", false
	}
	return s[start+1 : start+end], true
}

// dynamicMessageParameters is getDynamicMessageParameters().
func dynamicMessageParameters(mapping *schema.Mapping) (*phparray.Array, error) {
	definition := mapping.DataDefinition().ToArray()
	parentDef := mapping.Parent().DataDefinition()
	var unresolved string
	switch d := parentDef.(type) {
	case *typeddata.MapDataDefinition:
		m, _ := d.ToArray().Value("mapping").(*phparray.Array)
		if kd, ok := m.Value(mapping.Name()).(*phparray.Array); ok {
			unresolved = phparray.ScalarString(kd.Value("type"))
		}
	case *schema.SequenceDataDefinition:
		if sd, ok := d.ToArray().Value("sequence").(*phparray.Array); ok {
			unresolved = phparray.ScalarString(sd.Value("type"))
		}
	default:
		return nil, validation.Errorf(validation.ErrLogic, "Invalid config schema detected.")
	}
	params := phparray.Of(
		"@unresolved_dynamic_type", unresolved,
		"@resolved_dynamic_type", definition.Value("type"),
	)
	config, ok := mapping.Root().(*schema.Mapping)
	if !ok {
		return nil, validation.Errorf(validation.ErrLogic, "assert($config instanceof Mapping) failed")
	}
	configName := phparray.ScalarString(config.Name())
	path := strings.TrimPrefix(mapping.PropertyPath(), configName+".")
	expression, _ := dynamicExpression(unresolved)
	instructions := strings.Split(expression, ".")
	parts := strings.Split(path, ".")
	if len(instructions) == 1 && instructions[0] == "%key" {
		key := parts[len(parts)-1]
		parts[len(parts)-1] = "%key"
		params.Set("@dynamic_type_property_path", strings.Join(parts, "."))
		params.Set("@dynamic_type_property_value", key)
		return params, nil
	}
	for _, instruction := range instructions {
		if instruction == "%parent" {
			if len(parts) > 0 {
				parts = parts[:len(parts)-1]
			}
		} else {
			parts = append(parts, instruction)
		}
	}
	resolvedPath := strings.Join(parts, ".")
	params.Set("@dynamic_type_property_path", resolvedPath)
	element, err := config.Get(resolvedPath)
	if err != nil {
		return nil, err
	}
	val := element.Value()
	if b, ok := val.(bool); ok {
		if b {
			val = int64(1)
		} else {
			val = int64(0)
		}
	}
	params.Set("@dynamic_type_property_value", val)
	return params, nil
}

// ClassClassResolverConstraint is ClassResolverConstraint.
const ClassClassResolverConstraint = ns + `ClassResolverConstraint`

func init() {
	validation.RegisterConstraintClass(validation.ConstraintClass{
		Name: ClassClassResolverConstraint, Parent: validation.ClassConstraintBase,
		Props: phparray.Of(
			"classOrService", nil, "method", nil,
			"message", "Calling '@method' method with value '@value' on '@classOrService' evaluated as invalid.",
		),
		Params:          []string{"options", "classOrService", "method", "message", "groups", "payload"},
		NamedArguments:  true,
		RequiredOptions: []string{"classOrService", "method"},
		Construct:       namedConstruct("classOrService", "method", "message"),
	})
	validation.RegisterConstraintPlugin(Namespace, "ClassResolver", "Call a method on a service", ClassClassResolverConstraint, false)
	validation.RegisterValidator(ClassClassResolverConstraint+"Validator", func(c validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &ClassResolverConstraintValidator{container: c}, nil
	})
}

// ClassResolverConstraintValidator is ClassResolverConstraintValidator. The service comes
// from the container by ID; the method is called by its Go name (the PHP name with an
// upper-case first letter), with the value, and must return true.
type ClassResolverConstraintValidator struct {
	validation.ConstraintValidator
	container validation.Container
}

// Validate is validate().
func (v *ClassResolverConstraintValidator) Validate(value any, c *validation.Constraint) error {
	if !c.IsA(ClassClassResolverConstraint) {
		return validation.UnexpectedTypeError(c, ClassClassResolverConstraint)
	}
	id := phparray.ScalarString(c.Get("classOrService"))
	method := phparray.ScalarString(c.Get("method"))
	var service any
	if v.container != nil {
		service = v.container.Service(id)
	}
	m := reflect.ValueOf(service)
	if service != nil && method != "" {
		m = m.MethodByName(strings.ToUpper(method[:1]) + method[1:])
	}
	if service == nil || !m.IsValid() || m.Type().NumIn() != 1 || m.Type().NumOut() < 1 {
		return validation.Errorf(validation.ErrInvalidArgument, `The method "%s" does not exist on the service "%s".`, method, id)
	}
	arg := reflect.ValueOf(value)
	if value == nil {
		arg = reflect.Zero(m.Type().In(0))
	}
	if !arg.Type().AssignableTo(m.Type().In(0)) {
		if !arg.Type().ConvertibleTo(m.Type().In(0)) {
			return validation.Errorf(validation.ErrInvalidArgument, "the method %s of %s cannot take a %T", method, id, value)
		}
		arg = arg.Convert(m.Type().In(0))
	}
	result := m.Call([]reflect.Value{arg})[0]
	if !(result.Kind() == reflect.Bool && result.Bool()) {
		v.Context.BuildViolation(c.Get("message"), nil).
			SetParameter("@classOrService", id).
			SetParameter("@method", method).
			SetParameter("@value", value).
			AddViolation()
	}
	return nil
}
