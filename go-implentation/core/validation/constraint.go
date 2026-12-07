package validation

import (
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// DefaultGroup is Constraint::DEFAULT_GROUP.
const DefaultGroup = "Default"

// Constraint targets: Constraint::CLASS_CONSTRAINT and PROPERTY_CONSTRAINT.
const (
	ClassConstraint    = "class"
	PropertyConstraint = "property"
)

// ClassConstraintBase is Symfony's abstract Constraint class, the root of every constraint
// class.
const ClassConstraintBase = `Symfony\Component\Validator\Constraint`

// ClassComposite is Symfony's abstract Composite constraint class.
const ClassComposite = `Symfony\Component\Validator\Constraints\Composite`

// InterfaceCompositeConstraint is Drupal\Core\Validation\CompositeConstraintInterface.
const InterfaceCompositeConstraint = `Drupal\Core\Validation\CompositeConstraintInterface`

// ConstraintClass describes a PHP constraint class: what its constructor does with its
// arguments, its public properties and the static and overridable methods validation
// calls. Nil and empty members are inherited from Parent.
type ConstraintClass struct {
	// Name is the fully qualified class name, without a leading backslash.
	Name string
	// Parent is the parent class ("" only for the Symfony Constraint root).
	Parent     string
	Interfaces []string
	// Props are the public properties the class declares or whose defaults it changes,
	// with their default values. The properties of parent classes are inherited.
	Props *phparray.Array
	// Params are the constructor's parameters, in order; nil when the class inherits its
	// parent's constructor.
	Params []string
	// Variadic is set when the constructor ends in a variadic parameter that collects
	// unknown named arguments (ComplexDataConstraint's ...$otherProperties).
	Variadic bool
	// NamedArguments is set when the constructor has #[HasNamedArguments], so the factory
	// spreads an associative configuration as named arguments.
	NamedArguments bool
	// Construct is the constructor body. It gets the constraint, whose properties hold
	// their defaults, and the arguments passed, keyed by parameter name. Nil inherits the
	// parent's constructor; the root's is ConstructDefault.
	Construct func(c *Constraint, args *phparray.Array) error
	// DefaultOption is getDefaultOption() ("" is NULL).
	DefaultOption string
	// RequiredOptions is getRequiredOptions().
	RequiredOptions []string
	// ValidatedBy is validatedBy(); "" inherits an override, and without one it is the
	// constraint's own class name plus "Validator", as in Symfony.
	ValidatedBy string
	// Targets is getTargets(); nil inherits, the root's is PropertyConstraint.
	Targets []string
	// CompositeOption is Composite::getCompositeOption() (and
	// CompositeConstraintInterface::getCompositeOptionStatic()).
	CompositeOption string
	// Create is ContainerFactoryPluginInterface::create() for constraint plugins that the
	// factory creates through the container (CountryCodeConstraint).
	Create func(container Container, configuration *phparray.Array, pluginID string, definition any) (*Constraint, error)
	// ErrorNames is the class's ERROR_NAMES (error code to name).
	ErrorNames map[string]string
}

var (
	constraintClassMu sync.RWMutex
	constraintClasses = map[string]*ConstraintClass{}
)

func normalizeClass(n string) string { return strings.TrimPrefix(n, `\`) }

// RegisterConstraintClass records a constraint class by name.
func RegisterConstraintClass(c ConstraintClass) {
	c.Name, c.Parent = normalizeClass(c.Name), normalizeClass(c.Parent)
	c.ValidatedBy = normalizeClass(c.ValidatedBy)
	for i, n := range c.Interfaces {
		c.Interfaces[i] = normalizeClass(n)
	}
	constraintClassMu.Lock()
	defer constraintClassMu.Unlock()
	constraintClasses[c.Name] = &c
}

// LookupConstraintClass returns a registered class, or nil.
func LookupConstraintClass(name string) *ConstraintClass {
	constraintClassMu.RLock()
	defer constraintClassMu.RUnlock()
	return constraintClasses[normalizeClass(name)]
}

// chain returns the class and its ancestors, the class first.
func (cl *ConstraintClass) chain() []*ConstraintClass {
	var out []*ConstraintClass
	seen := map[string]bool{}
	for c := cl; c != nil && !seen[c.Name]; c = LookupConstraintClass(c.Parent) {
		seen[c.Name] = true
		out = append(out, c)
	}
	return out
}

// IsA is is_a($class, $parent, TRUE) for a constraint class.
func ConstraintClassIsA(class, parent string) bool {
	parent = normalizeClass(parent)
	cl := LookupConstraintClass(class)
	if cl == nil {
		return false
	}
	for _, c := range cl.chain() {
		if c.Name == parent {
			return true
		}
		for _, i := range c.Interfaces {
			if i == parent {
				return true
			}
		}
	}
	return false
}

func (cl *ConstraintClass) defaults() *phparray.Array {
	chain := cl.chain()
	props := phparray.New()
	for i := len(chain) - 1; i >= 0; i-- {
		if chain[i].Props == nil {
			continue
		}
		for k, v := range chain[i].Props.All() {
			if a, ok := v.(*phparray.Array); ok {
				v = a.Copy()
			}
			props.Set(k, v)
		}
	}
	return props
}

func (cl *ConstraintClass) params() ([]string, bool) {
	for _, c := range cl.chain() {
		if c.Params != nil {
			return c.Params, c.Variadic
		}
	}
	return []string{"options", "groups", "payload"}, false
}

func (cl *ConstraintClass) namedArguments() bool {
	for _, c := range cl.chain() {
		if c.Params != nil || c.NamedArguments {
			return c.NamedArguments
		}
	}
	return false
}

func (cl *ConstraintClass) construct() func(*Constraint, *phparray.Array) error {
	for _, c := range cl.chain() {
		if c.Construct != nil {
			return c.Construct
		}
	}
	return ConstructDefault
}

func (cl *ConstraintClass) defaultOption() string {
	for _, c := range cl.chain() {
		if c.DefaultOption != "" {
			return c.DefaultOption
		}
	}
	return ""
}

func (cl *ConstraintClass) requiredOptions() ([]string, bool) {
	for _, c := range cl.chain() {
		if c.RequiredOptions != nil {
			return c.RequiredOptions, true
		}
	}
	return nil, false
}

func (cl *ConstraintClass) compositeOption() string {
	for _, c := range cl.chain() {
		if c.CompositeOption != "" {
			return c.CompositeOption
		}
	}
	return ""
}

func (cl *ConstraintClass) create() func(Container, *phparray.Array, string, any) (*Constraint, error) {
	for _, c := range cl.chain() {
		if c.Create != nil {
			return c.Create
		}
	}
	return nil
}

// Constraint is a Symfony constraint object: an instance of a registered ConstraintClass
// with its public properties. Its identity (spl_object_hash()) is its pointer.
type Constraint struct {
	class *ConstraintClass
	props *phparray.Array
	// groups is nil until set or first read (Symfony initialises it lazily).
	groups []string
	// Payload is the payload option.
	Payload any
	// manager is the validation.constraint service the constraint was created by, which
	// constructors that create nested constraints use (\Drupal::service() in PHP).
	manager ConstraintCreator
}

// ConstraintCreator is ConstraintManager::create().
type ConstraintCreator interface {
	Create(name string, options any) (*Constraint, error)
}

// Manager is the constraint manager that created c (nil for `new` outside a manager).
func (c *Constraint) Manager() ConstraintCreator { return c.manager }

// NewConstraintObject creates a constraint of a registered class with its properties at
// their defaults, without running the constructor (for constructors that build the
// object themselves).
func NewConstraintObject(class string) (*Constraint, error) {
	cl := LookupConstraintClass(class)
	if cl == nil {
		return nil, Errorf(ErrLogic, `Class "%s" not found`, normalizeClass(class))
	}
	return &Constraint{class: cl, props: cl.defaults()}, nil
}

// NewConstraint is `new $class($args...)` with positional arguments: the first goes to
// the constructor's first parameter and so on.
func NewConstraint(class string, args ...any) (*Constraint, error) {
	return newConstraint(nil, class, args...)
}

func newConstraint(manager ConstraintCreator, class string, args ...any) (*Constraint, error) {
	c, err := NewConstraintObject(class)
	if err != nil {
		return nil, err
	}
	c.manager = manager
	params, _ := c.class.params()
	named := phparray.New()
	for i, a := range args {
		if i >= len(params) {
			break
		}
		named.Set(params[i], a)
	}
	return c, c.class.construct()(c, named)
}

// NewConstraintNamed is `new $class(...$arguments)` for an associative array: each key is
// a named argument. A name the constructor does not have is PHP's "Unknown named
// parameter" error, unless the constructor is variadic.
func NewConstraintNamed(class string, arguments *phparray.Array) (*Constraint, error) {
	return newConstraintNamed(nil, class, arguments)
}

func newConstraintNamed(manager ConstraintCreator, class string, arguments *phparray.Array) (*Constraint, error) {
	c, err := NewConstraintObject(class)
	if err != nil {
		return nil, err
	}
	c.manager = manager
	params, variadic := c.class.params()
	known := map[string]bool{}
	for _, p := range params {
		known[p] = true
	}
	if !variadic && arguments != nil {
		for _, k := range arguments.Keys() {
			if !known[phparray.ScalarString(k)] {
				return nil, Errorf(ErrUnknownNamedParameter, "Unknown named parameter $%s", phparray.ScalarString(k))
			}
		}
	}
	if arguments == nil {
		arguments = phparray.New()
	}
	return c, c.class.construct()(c, arguments.Copy())
}

// CallConstruct runs the constructor of the named class (parent::__construct()) on c.
func CallConstruct(class string, c *Constraint, args *phparray.Array) error {
	cl := LookupConstraintClass(class)
	if cl == nil {
		return Errorf(ErrLogic, `Class "%s" not found`, normalizeClass(class))
	}
	if args == nil {
		args = phparray.New()
	}
	return cl.construct()(c, args)
}

// ConstructDefault is the usual constructor of a Symfony constraint: the "options",
// "groups" and "payload" arguments go to the base constructor, and every other argument
// that is not NULL sets the property of its name ($this->x = $x ?? $this->x).
func ConstructDefault(c *Constraint, args *phparray.Array) error {
	if err := c.ConstructBase(args.Value("options"), args.Value("groups"), args.Value("payload")); err != nil {
		return err
	}
	for k, v := range args.All() {
		switch name := phparray.ScalarString(k); name {
		case "options", "groups", "payload":
		default:
			if v != nil {
				c.Set(name, v)
			}
		}
	}
	return nil
}

// ConstructBase is Constraint::__construct($options, $groups, $payload).
func (c *Constraint) ConstructBase(options, groups, payload any) error {
	if options == nil && c.requiredOptionsHandledByChildConstructor() {
		if groups != nil {
			c.SetGroups(groups)
		}
		c.Payload = payload
		return nil
	}
	normalized, err := c.normalizeOptions(options)
	if err != nil {
		return err
	}
	if groups != nil {
		normalized.Set("groups", groups)
	}
	if payload == nil {
		payload = normalized.Value("payload")
	}
	normalized.Set("payload", payload)
	for k, v := range normalized.All() {
		switch name := phparray.ScalarString(k); name {
		case "groups":
			c.SetGroups(v)
		case "payload":
			c.Payload = v
		default:
			c.props.Set(name, v)
		}
	}
	return nil
}

// requiredOptionsHandledByChildConstructor is areRequiredOptionsHandledByChildConstructor().
func (c *Constraint) requiredOptionsHandledByChildConstructor() bool {
	required, overridden := c.class.requiredOptions()
	if !overridden || len(required) == 0 {
		return true
	}
	params, _ := c.class.params()
	have := map[string]bool{}
	for _, p := range params {
		have[p] = true
	}
	for _, o := range required {
		if !have[o] {
			return false
		}
	}
	return true
}

// normalizeOptions is Constraint::normalizeOptions().
func (c *Constraint) normalizeOptions(options any) (*phparray.Array, error) {
	normalized := phparray.New()
	defaultOption := c.class.defaultOption()
	var invalid []string
	required, _ := c.class.requiredOptions()
	missing := phparray.New()
	for _, o := range required {
		missing.Set(o, true)
	}
	known := func(name string) bool {
		return name == "groups" || name == "payload" || c.props.Has(name)
	}
	arr, isArray := options.(*phparray.Array)
	if isArray && arr.Value("value") != nil && !c.props.Has("value") {
		if defaultOption == "" {
			return nil, Errorf(ErrConstraintDefinition, `No default option is configured for constraint "%s".`, c.class.Name)
		}
		arr = arr.Copy()
		arr.Set(defaultOption, arr.Value("value"))
		arr.Delete("value")
		options = arr
	}
	if isArray && arr.Len() > 0 {
		if _, isString := arr.Keys()[0].(string); isString {
			for k, v := range arr.All() {
				name := phparray.ScalarString(k)
				if known(name) {
					normalized.Set(name, v)
					missing.Delete(name)
				} else {
					invalid = append(invalid, name)
				}
			}
			goto check
		}
	}
	if options != nil && !(isArray && arr.Len() == 0) {
		if defaultOption == "" {
			return nil, Errorf(ErrConstraintDefinition, `No default option is configured for constraint "%s".`, c.class.Name)
		}
		if known(defaultOption) {
			normalized.Set(defaultOption, options)
			missing.Delete(defaultOption)
		} else {
			invalid = append(invalid, defaultOption)
		}
	}
check:
	if len(invalid) > 0 {
		return nil, &Error{Kind: ErrInvalidOptions, Options: invalid,
			Message: `The options "` + strings.Join(invalid, `", "`) + `" do not exist in constraint "` + c.class.Name + `".`}
	}
	if missing.Len() > 0 {
		var names []string
		for _, k := range missing.Keys() {
			names = append(names, phparray.ScalarString(k))
		}
		return nil, &Error{Kind: ErrMissingOptions, Options: names,
			Message: `The options "` + strings.Join(names, `", "`) + `" must be set for constraint "` + c.class.Name + `".`}
	}
	return normalized, nil
}

// Class is static::class.
func (c *Constraint) Class() string { return c.class.Name }

// IsA is `$constraint instanceof $class`.
func (c *Constraint) IsA(class string) bool { return ConstraintClassIsA(c.class.Name, class) }

// Get reads a public property (`$constraint->name`); nil when it is NULL or unknown.
func (c *Constraint) Get(name string) any { return c.props.Value(name) }

// Has reports whether the constraint has the public property.
func (c *Constraint) Has(name string) bool { return c.props.Has(name) }

// Set writes a public property.
func (c *Constraint) Set(name string, value any) {
	if name == "groups" {
		c.SetGroups(value)
		return
	}
	if name == "payload" {
		c.Payload = value
		return
	}
	c.props.Set(name, value)
}

// Properties returns the public properties (not a copy).
func (c *Constraint) Properties() *phparray.Array { return c.props }

// SetGroups is `$constraint->groups = (array) $value`.
func (c *Constraint) SetGroups(value any) {
	switch v := value.(type) {
	case nil:
		c.groups = nil
	case []string:
		c.groups = append([]string(nil), v...)
	case *phparray.Array:
		c.groups = c.groups[:0:0]
		for _, g := range v.Values() {
			c.groups = append(c.groups, phparray.ScalarString(g))
		}
	default:
		c.groups = []string{phparray.ScalarString(v)}
	}
}

// Groups is `$constraint->groups`: [DefaultGroup] until set.
func (c *Constraint) Groups() []string {
	if c.groups == nil {
		c.groups = []string{DefaultGroup}
	}
	return c.groups
}

// AddImplicitGroupName is addImplicitGroupName().
func (c *Constraint) AddImplicitGroupName(group string) {
	groups := c.Groups()
	hasDefault, hasGroup := false, false
	for _, g := range groups {
		hasDefault = hasDefault || g == DefaultGroup
		hasGroup = hasGroup || g == group
	}
	if hasDefault && !hasGroup {
		c.groups = append(c.groups, group)
	}
}

// ValidatedBy is validatedBy(): the validator class name.
func (c *Constraint) ValidatedBy() string {
	for _, cl := range c.class.chain() {
		if cl.ValidatedBy != "" {
			return cl.ValidatedBy
		}
	}
	return c.class.Name + "Validator"
}

// Targets is getTargets().
func (c *Constraint) Targets() []string {
	for _, cl := range c.class.chain() {
		if cl.Targets != nil {
			return cl.Targets
		}
	}
	return []string{PropertyConstraint}
}

// DefaultOption is getDefaultOption() ("" is NULL).
func (c *Constraint) DefaultOption() string { return c.class.defaultOption() }

// RequiredOptions is getRequiredOptions().
func (c *Constraint) RequiredOptions() []string {
	r, _ := c.class.requiredOptions()
	return r
}

// CompositeOption is Composite::getCompositeOption() ("" for constraints that are not
// composite).
func (c *Constraint) CompositeOption() string { return c.class.compositeOption() }

// ErrorName is getErrorName(): the name of an error code of the class.
func (c *Constraint) ErrorName(code string) (string, error) {
	for _, cl := range c.class.chain() {
		if n, ok := cl.ErrorNames[code]; ok {
			return n, nil
		}
	}
	return "", Errorf(ErrInvalidArgument, `The error code "%s" does not exist for constraint of type "%s".`, code, c.class.Name)
}

// Clone is `clone $constraint`: properties are copied as PHP copies arrays.
func (c *Constraint) Clone() *Constraint {
	return &Constraint{class: c.class, props: c.props.Copy(), groups: append([]string(nil), c.groups...), Payload: c.Payload, manager: c.manager}
}

func init() {
	RegisterConstraintClass(ConstraintClass{
		Name:      ClassConstraintBase,
		Props:     phparray.New(),
		Construct: ConstructDefault,
		Targets:   []string{PropertyConstraint},
	})
}
