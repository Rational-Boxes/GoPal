package validation

import (
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// ConstraintValidatorInterface is Symfony's ConstraintValidatorInterface. Validate returns
// the exceptions PHP's validate() throws.
type ConstraintValidatorInterface interface {
	Initialize(context ExecutionContextInterface)
	Validate(value any, constraint *Constraint) error
}

// Formatting flags of ConstraintValidator::formatValue().
const (
	PrettyDate     = 1
	ObjectToString = 2
)

// ConstraintValidator is Symfony's abstract ConstraintValidator, embedded by validators.
type ConstraintValidator struct {
	Context ExecutionContextInterface
}

// Initialize is initialize().
func (v *ConstraintValidator) Initialize(context ExecutionContextInterface) { v.Context = context }

// FormatValue is formatValue(). Dates are not formatted specially in Gopal: Go code
// passes time.Time rarely, and it is printed with "Y-m-d H:i:s".
func FormatValue(value any, format int) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case bool:
		if v {
			return "true"
		}
		return "false"
	case string:
		return `"` + v + `"`
	case *phparray.Array:
		return "array"
	case int, int64:
		return phparray.ScalarString(v)
	case float64:
		if math.IsNaN(v) {
			return "NAN"
		}
		return phparray.ScalarString(v)
	case fmt.Stringer:
		if format&ObjectToString != 0 {
			return v.String()
		}
		return "object"
	}
	return "object"
}

// FormatValues is formatValues().
func FormatValues(values *phparray.Array, format int) string {
	parts := make([]string, 0, values.Len())
	for _, v := range values.Values() {
		parts = append(parts, FormatValue(v, format))
	}
	return strings.Join(parts, ", ")
}

// DebugType is get_debug_type() for PHP values in Go.
func DebugType(value any) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case bool:
		return "bool"
	case int, int64:
		return "int"
	case float64:
		return "float"
	case string:
		return "string"
	case *phparray.Array:
		return "array"
	case interface{ Class() string }:
		return v.Class()
	}
	return fmt.Sprintf("%T", value)
}

// Container is the service container a constraint validator or a container-aware
// constraint is created from (ContainerInjectionInterface::create()).
type Container interface {
	Service(id string) any
}

// ServiceMap is a Container over a map of services.
type ServiceMap map[string]any

// Service returns a service by ID, or nil.
func (m ServiceMap) Service(id string) any { return m[id] }

// ValidatorFactoryFunc creates a validator instance (the class's create($container) or
// constructor).
type ValidatorFactoryFunc func(container Container) (ConstraintValidatorInterface, error)

var (
	validatorMu      sync.RWMutex
	validatorClasses = map[string]ValidatorFactoryFunc{}
)

// RegisterValidator records a constraint validator class by name.
func RegisterValidator(class string, factory ValidatorFactoryFunc) {
	validatorMu.Lock()
	defer validatorMu.Unlock()
	validatorClasses[normalizeClass(class)] = factory
}

// LookupValidator returns the factory of a registered validator class, or nil.
func LookupValidator(class string) ValidatorFactoryFunc {
	validatorMu.RLock()
	defer validatorMu.RUnlock()
	return validatorClasses[normalizeClass(class)]
}

// ConstraintValidatorFactoryInterface is Symfony's ConstraintValidatorFactoryInterface.
type ConstraintValidatorFactoryInterface interface {
	GetInstance(constraint *Constraint) (ConstraintValidatorInterface, error)
}

// ConstraintValidatorFactory is Drupal\Core\Validation\ConstraintValidatorFactory: every
// call creates a new validator of the constraint's validatedBy() class (the class resolver's
// getInstanceFromDefinition()), so a recursive validation never shares a validator's
// context. Container is what container-injected validators are created from.
type ConstraintValidatorFactory struct {
	Container Container
}

// NewConstraintValidatorFactory is `new ConstraintValidatorFactory($class_resolver)`.
func NewConstraintValidatorFactory(container Container) *ConstraintValidatorFactory {
	return &ConstraintValidatorFactory{Container: container}
}

// GetInstance is getInstance().
func (f *ConstraintValidatorFactory) GetInstance(constraint *Constraint) (ConstraintValidatorInterface, error) {
	class := constraint.ValidatedBy()
	factory := LookupValidator(class)
	if factory == nil {
		return nil, Errorf(ErrInvalidArgument, `Class "%s" does not exist.`, normalizeClass(class))
	}
	container := f.Container
	if container == nil {
		container = ServiceMap{}
	}
	return factory(container)
}
