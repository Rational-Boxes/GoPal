package validation

import (
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// MetadataInterface is Symfony's MetadataInterface, as typed data metadata implements it.
type MetadataInterface interface {
	// FindConstraints is findConstraints($group).
	FindConstraints(group string) ([]*Constraint, error)
	// Constraints is getConstraints().
	Constraints() ([]*Constraint, error)
}

// PropertyMetadataInterface is the getPropertyName() part of Symfony's
// PropertyMetadataInterface.
type PropertyMetadataInterface interface {
	MetadataInterface
	PropertyName() string
}

// ValidatorInterface is Symfony's ValidatorInterface (with the metadata factory methods
// RecursiveValidator implements). Values are PHP values; groups nil is NULL.
type ValidatorInterface interface {
	// Validate is validate($value, $constraints, $groups). constraints is nil, a
	// *Constraint or a []*Constraint.
	Validate(value any, constraints any, groups any) (*ConstraintViolationList, error)
	ValidateProperty(object any, propertyName string, groups any) (*ConstraintViolationList, error)
	ValidatePropertyValue(objectOrClass any, propertyName string, value any, groups any) (*ConstraintViolationList, error)
	StartContext(root any) ContextualValidatorInterface
	InContext(context ExecutionContextInterface) ContextualValidatorInterface
	// MetadataFor is getMetadataFor().
	MetadataFor(value any) (MetadataInterface, error)
	HasMetadataFor(value any) bool
}

// ContextualValidatorInterface is Drupal's ContextualValidatorInterface: validation
// within an execution context. isRootCall is validate()'s fourth argument.
type ContextualValidatorInterface interface {
	AtPath(path string) ContextualValidatorInterface
	Validate(value any, constraints any, groups any, isRootCall bool) (ContextualValidatorInterface, error)
	ValidateProperty(object any, propertyName string, groups any) (ContextualValidatorInterface, error)
	ValidatePropertyValue(object any, propertyName string, value any, groups any) (ContextualValidatorInterface, error)
	Violations() *ConstraintViolationList
}

// ExecutionContextInterface is Symfony's ExecutionContextInterface.
type ExecutionContextInterface interface {
	// AddViolation is addViolation(): message is a string or translatable markup.
	AddViolation(message any, params *phparray.Array)
	BuildViolation(message any, params *phparray.Array) ConstraintViolationBuilderInterface
	Violations() *ConstraintViolationList
	Validator() ValidatorInterface
	Root() any
	Value() any
	// Object is getObject(): nil is NULL.
	Object() any
	Metadata() MetadataInterface
	Group() string
	ClassName() string
	PropertyName() string
	PropertyPath(subPath string) string
	SetNode(value any, object any, metadata MetadataInterface, propertyPath string)
	SetConstraint(constraint *Constraint)
	SetGroup(group string)
	MarkConstraintAsValidated(cacheKey, constraintHash string)
	IsConstraintValidated(cacheKey, constraintHash string) bool
	MarkGroupAsValidated(cacheKey, groupHash string)
	IsGroupValidated(cacheKey, groupHash string) bool
}

// ConstraintGetter is ExecutionContext::getConstraint(), which Drupal's context adds to
// Symfony's interface.
type ConstraintGetter interface {
	Constraint() *Constraint
}

// ExecutionContext is Drupal\Core\Validation\ExecutionContext.
type ExecutionContext struct {
	validator         ValidatorInterface
	root              any
	translator        TranslatorInterface
	translationDomain string

	violations           *ConstraintViolationList
	value                any
	object               any
	propertyPath         string
	metadata             MetadataInterface
	group                string
	constraint           *Constraint
	validatedObjects     map[string]map[string]bool
	validatedConstraints map[string]bool
}

var (
	_ ExecutionContextInterface = (*ExecutionContext)(nil)
	_ ConstraintGetter          = (*ExecutionContext)(nil)
)

// NewExecutionContext is `new ExecutionContext($validator, $root, $translator,
// $translationDomain)`.
func NewExecutionContext(validator ValidatorInterface, root any, translator TranslatorInterface, translationDomain string) *ExecutionContext {
	return &ExecutionContext{
		validator: validator, root: root, translator: translator, translationDomain: translationDomain,
		violations:           NewConstraintViolationList(),
		validatedObjects:     map[string]map[string]bool{},
		validatedConstraints: map[string]bool{},
	}
}

// SetNode is setNode().
func (c *ExecutionContext) SetNode(value any, object any, metadata MetadataInterface, propertyPath string) {
	c.value, c.object, c.metadata, c.propertyPath = value, object, metadata, propertyPath
}

// SetConstraint is setConstraint().
func (c *ExecutionContext) SetConstraint(constraint *Constraint) { c.constraint = constraint }

// AddViolation is addViolation().
func (c *ExecutionContext) AddViolation(message any, params *phparray.Array) {
	if params == nil {
		params = phparray.New()
	}
	c.violations.Add(NewConstraintViolation(c.translator.Trans(message, params, c.translationDomain, ""), message, params, c.root, c.propertyPath, c.value, nil, "", c.constraint, nil))
}

// BuildViolation is buildViolation().
func (c *ExecutionContext) BuildViolation(message any, params *phparray.Array) ConstraintViolationBuilderInterface {
	if params == nil {
		params = phparray.New()
	}
	return NewConstraintViolationBuilder(c.violations, c.constraint, message, params, c.root, c.propertyPath, c.value, c.translator, c.translationDomain)
}

// Violations is getViolations().
func (c *ExecutionContext) Violations() *ConstraintViolationList { return c.violations }

// Validator is getValidator().
func (c *ExecutionContext) Validator() ValidatorInterface { return c.validator }

// Root is getRoot().
func (c *ExecutionContext) Root() any { return c.root }

// Value is getValue().
func (c *ExecutionContext) Value() any { return c.value }

// Object is getObject().
func (c *ExecutionContext) Object() any { return c.object }

// Metadata is getMetadata().
func (c *ExecutionContext) Metadata() MetadataInterface { return c.metadata }

// Group is getGroup(): always the default group.
func (c *ExecutionContext) Group() string { return DefaultGroup }

// SetGroup is setGroup().
func (c *ExecutionContext) SetGroup(group string) { c.group = group }

// ClassName is getClassName(): get_class($this->object), the Go type name in Gopal.
func (c *ExecutionContext) ClassName() string {
	if c.object == nil {
		return ""
	}
	return fmt.Sprintf("%T", c.object)
}

// PropertyName is getPropertyName().
func (c *ExecutionContext) PropertyName() string {
	if m, ok := c.metadata.(PropertyMetadataInterface); ok {
		return m.PropertyName()
	}
	return ""
}

// PropertyPath is getPropertyPath($subPath).
func (c *ExecutionContext) PropertyPath(subPath string) string {
	return AppendPropertyPath(c.propertyPath, subPath)
}

// MarkConstraintAsValidated is markConstraintAsValidated().
func (c *ExecutionContext) MarkConstraintAsValidated(cacheKey, constraintHash string) {
	c.validatedConstraints[cacheKey+":"+constraintHash] = true
}

// IsConstraintValidated is isConstraintValidated().
func (c *ExecutionContext) IsConstraintValidated(cacheKey, constraintHash string) bool {
	return c.validatedConstraints[cacheKey+":"+constraintHash]
}

// MarkGroupAsValidated is markGroupAsValidated().
func (c *ExecutionContext) MarkGroupAsValidated(cacheKey, groupHash string) {
	if c.validatedObjects[cacheKey] == nil {
		c.validatedObjects[cacheKey] = map[string]bool{}
	}
	c.validatedObjects[cacheKey][groupHash] = true
}

// IsGroupValidated is isGroupValidated().
func (c *ExecutionContext) IsGroupValidated(cacheKey, groupHash string) bool {
	return c.validatedObjects[cacheKey][groupHash]
}

// Constraint is getConstraint().
func (c *ExecutionContext) Constraint() *Constraint { return c.constraint }

// Clone is `clone $context`: the violations are copied.
func (c *ExecutionContext) Clone() *ExecutionContext {
	n := *c
	n.violations = c.violations.Clone()
	// PHP copies the arrays of validated objects and constraints with the object.
	n.validatedObjects = make(map[string]map[string]bool, len(c.validatedObjects))
	for k, groups := range c.validatedObjects {
		cp := make(map[string]bool, len(groups))
		for g, v := range groups {
			cp[g] = v
		}
		n.validatedObjects[k] = cp
	}
	n.validatedConstraints = make(map[string]bool, len(c.validatedConstraints))
	for k, v := range c.validatedConstraints {
		n.validatedConstraints[k] = v
	}
	return &n
}

// ExecutionContextFactory is Drupal\Core\Validation\ExecutionContextFactory.
type ExecutionContextFactory struct {
	Translator        TranslatorInterface
	TranslationDomain string
}

// NewExecutionContextFactory is `new ExecutionContextFactory($translator)`.
func NewExecutionContextFactory(translator TranslatorInterface) *ExecutionContextFactory {
	return &ExecutionContextFactory{Translator: translator}
}

// CreateContext is createContext().
func (f *ExecutionContextFactory) CreateContext(validator ValidatorInterface, root any) ExecutionContextInterface {
	return NewExecutionContext(validator, root, f.Translator, f.TranslationDomain)
}

// AppendPropertyPath is Symfony's PropertyPath::append().
func AppendPropertyPath(basePath, subPath string) string {
	if subPath != "" {
		if subPath[0] == '[' {
			return basePath + subPath
		}
		if basePath != "" {
			return basePath + "." + subPath
		}
		return subPath
	}
	return basePath
}

// ConstraintViolationBuilderInterface is Symfony's ConstraintViolationBuilderInterface.
type ConstraintViolationBuilderInterface interface {
	AtPath(path string) ConstraintViolationBuilderInterface
	SetParameter(key string, value any) ConstraintViolationBuilderInterface
	SetParameters(parameters *phparray.Array) ConstraintViolationBuilderInterface
	SetTranslationDomain(domain string) ConstraintViolationBuilderInterface
	SetInvalidValue(value any) ConstraintViolationBuilderInterface
	SetPlural(number int) ConstraintViolationBuilderInterface
	SetCode(code string) ConstraintViolationBuilderInterface
	SetCause(cause any) ConstraintViolationBuilderInterface
	DisableTranslation() ConstraintViolationBuilderInterface
	AddViolation()
}

// ConstraintViolationBuilder is Drupal\Core\Validation\ConstraintViolationBuilder.
type ConstraintViolationBuilder struct {
	violations         *ConstraintViolationList
	constraint         *Constraint
	message            any
	parameters         *phparray.Array
	root               any
	propertyPath       string
	invalidValue       any
	translator         TranslatorInterface
	translationDomain  string
	translationDisable bool
	plural             *int
	code               string
	cause              any
}

var _ ConstraintViolationBuilderInterface = (*ConstraintViolationBuilder)(nil)

// NewConstraintViolationBuilder is `new ConstraintViolationBuilder(...)`.
func NewConstraintViolationBuilder(violations *ConstraintViolationList, constraint *Constraint, message any, parameters *phparray.Array, root any, propertyPath string, invalidValue any, translator TranslatorInterface, translationDomain string) *ConstraintViolationBuilder {
	return &ConstraintViolationBuilder{
		violations: violations, constraint: constraint, message: message, parameters: parameters.Copy(),
		root: root, propertyPath: propertyPath, invalidValue: invalidValue, translator: translator,
		translationDomain: translationDomain,
	}
}

// AtPath is atPath().
func (b *ConstraintViolationBuilder) AtPath(path string) ConstraintViolationBuilderInterface {
	b.propertyPath = AppendPropertyPath(b.propertyPath, path)
	return b
}

// SetParameter is setParameter().
func (b *ConstraintViolationBuilder) SetParameter(key string, value any) ConstraintViolationBuilderInterface {
	b.parameters.Set(key, value)
	return b
}

// SetParameters is setParameters().
func (b *ConstraintViolationBuilder) SetParameters(parameters *phparray.Array) ConstraintViolationBuilderInterface {
	b.parameters = parameters.Copy()
	return b
}

// SetTranslationDomain is setTranslationDomain().
func (b *ConstraintViolationBuilder) SetTranslationDomain(domain string) ConstraintViolationBuilderInterface {
	b.translationDomain = domain
	return b
}

// SetInvalidValue is setInvalidValue().
func (b *ConstraintViolationBuilder) SetInvalidValue(value any) ConstraintViolationBuilderInterface {
	b.invalidValue = value
	return b
}

// SetPlural is setPlural().
func (b *ConstraintViolationBuilder) SetPlural(number int) ConstraintViolationBuilderInterface {
	b.plural = &number
	return b
}

// SetCode is setCode().
func (b *ConstraintViolationBuilder) SetCode(code string) ConstraintViolationBuilderInterface {
	b.code = code
	return b
}

// SetCause is setCause().
func (b *ConstraintViolationBuilder) SetCause(cause any) ConstraintViolationBuilderInterface {
	b.cause = cause
	return b
}

// DisableTranslation is disableTranslation(). Drupal's addViolation() still passes the
// message through the translator (the domain FALSE is ignored by DrupalTranslator).
func (b *ConstraintViolationBuilder) DisableTranslation() ConstraintViolationBuilderInterface {
	b.translationDisable = true
	return b
}

// AddViolation is addViolation(): the message is translated, as a plural when one is set
// and the translator can, and the violation is added to the list.
func (b *ConstraintViolationBuilder) AddViolation() {
	var translated any
	if b.plural == nil {
		translated = b.translator.Trans(b.message, b.parameters, b.translationDomain, "")
	} else {
		var err error = Errorf(ErrInvalidArgument, "no transChoice()")
		if pt, ok := b.translator.(PluralTranslator); ok {
			translated, err = pt.TransChoice(b.message, *b.plural, b.parameters, b.translationDomain, "")
		}
		if err != nil {
			translated = b.translator.Trans(b.message, b.parameters, b.translationDomain, "")
		}
	}
	b.violations.Add(NewConstraintViolation(translated, b.message, b.parameters, b.root, b.propertyPath, b.invalidValue, b.plural, b.code, b.constraint, b.cause))
}
