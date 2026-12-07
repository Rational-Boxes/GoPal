package validation

import (
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// ConstraintViolationInterface is Symfony's ConstraintViolationInterface.
type ConstraintViolationInterface interface {
	// Message is getMessage(): the translated message, a string or translatable markup.
	Message() any
	// MessageTemplate is getMessageTemplate().
	MessageTemplate() any
	// Parameters is getParameters().
	Parameters() *phparray.Array
	// Plural is getPlural(): nil is NULL.
	Plural() *int
	Root() any
	PropertyPath() string
	InvalidValue() any
	// Code is getCode(): "" is NULL.
	Code() string
}

// ConstraintViolation is Symfony's ConstraintViolation.
type ConstraintViolation struct {
	message         any
	messageTemplate any
	parameters      *phparray.Array
	plural          *int
	root            any
	propertyPath    string
	invalidValue    any
	constraint      *Constraint
	code            string
	cause           any
}

var _ ConstraintViolationInterface = (*ConstraintViolation)(nil)

// NewConstraintViolation is `new ConstraintViolation($message, $messageTemplate,
// $parameters, $root, $propertyPath, $invalidValue, $plural, $code, $constraint, $cause)`.
// A nil plural or an empty code is NULL.
func NewConstraintViolation(message, messageTemplate any, parameters *phparray.Array, root any, propertyPath string, invalidValue any, plural *int, code string, constraint *Constraint, cause any) *ConstraintViolation {
	if parameters == nil {
		parameters = phparray.New()
	}
	return &ConstraintViolation{
		message: message, messageTemplate: messageTemplate, parameters: parameters, root: root,
		propertyPath: propertyPath, invalidValue: invalidValue, plural: plural, code: code,
		constraint: constraint, cause: cause,
	}
}

// Message is getMessage().
func (v *ConstraintViolation) Message() any { return v.message }

// MessageTemplate is getMessageTemplate().
func (v *ConstraintViolation) MessageTemplate() any { return v.messageTemplate }

// Parameters is getParameters().
func (v *ConstraintViolation) Parameters() *phparray.Array { return v.parameters }

// Plural is getPlural().
func (v *ConstraintViolation) Plural() *int { return v.plural }

// Root is getRoot().
func (v *ConstraintViolation) Root() any { return v.root }

// PropertyPath is getPropertyPath().
func (v *ConstraintViolation) PropertyPath() string { return v.propertyPath }

// InvalidValue is getInvalidValue().
func (v *ConstraintViolation) InvalidValue() any { return v.invalidValue }

// Constraint is getConstraint(): nil is NULL.
func (v *ConstraintViolation) Constraint() *Constraint { return v.constraint }

// Code is getCode().
func (v *ConstraintViolation) Code() string { return v.code }

// Cause is getCause().
func (v *ConstraintViolation) Cause() any { return v.cause }

// String is __toString().
func (v *ConstraintViolation) String() string {
	var class string
	switch r := v.root.(type) {
	case nil:
	case *phparray.Array:
		class = "Array"
	case string, int, int64, float64, bool:
		class = phparray.ScalarString(r)
	default:
		class = "Object(" + fmt.Sprintf("%T", r) + ")"
	}
	propertyPath := v.propertyPath
	if propertyPath != "" && propertyPath[0] != '[' && class != "" {
		class += "."
	}
	code := v.code
	if code != "" {
		code = " (code " + code + ")"
	}
	return class + propertyPath + ":\n    " + MessageString(v.message) + code
}

// MessageString renders a violation message (a string or markup) as PHP's string cast does.
func MessageString(message any) string {
	switch m := message.(type) {
	case nil:
		return ""
	case string:
		return m
	case fmt.Stringer:
		return m.String()
	}
	return phparray.ScalarString(message)
}

// ConstraintViolationListInterface is Symfony's ConstraintViolationListInterface (with
// \Traversable as All() and \Countable as Count()).
type ConstraintViolationListInterface interface {
	Add(violation ConstraintViolationInterface)
	AddAll(other ConstraintViolationListInterface)
	// Get is get(): an error when there is no violation at the offset.
	Get(offset int) (ConstraintViolationInterface, error)
	Has(offset int) bool
	Set(offset int, violation ConstraintViolationInterface)
	Remove(offset int)
	Count() int
	// All is the iterator: the violations by offset, in order.
	All() *phparray.Array
	String() string
}

// ConstraintViolationList is Symfony's ConstraintViolationList. Offsets are PHP array keys:
// removing a violation does not renumber the others.
type ConstraintViolationList struct {
	violations *phparray.Array
}

var _ ConstraintViolationListInterface = (*ConstraintViolationList)(nil)

// NewConstraintViolationList is `new ConstraintViolationList($violations)`.
func NewConstraintViolationList(violations ...ConstraintViolationInterface) *ConstraintViolationList {
	l := &ConstraintViolationList{violations: phparray.New()}
	for _, v := range violations {
		l.Add(v)
	}
	return l
}

func (l *ConstraintViolationList) list() *phparray.Array {
	if l.violations == nil {
		l.violations = phparray.New()
	}
	return l.violations
}

// Add is add().
func (l *ConstraintViolationList) Add(violation ConstraintViolationInterface) {
	l.list().Append(violation)
}

// AddAll is addAll().
func (l *ConstraintViolationList) AddAll(other ConstraintViolationListInterface) {
	if other == nil {
		return
	}
	for _, v := range other.All().Values() {
		l.Add(v.(ConstraintViolationInterface))
	}
}

// Get is get().
func (l *ConstraintViolationList) Get(offset int) (ConstraintViolationInterface, error) {
	v, ok := l.list().Get(int64(offset))
	if !ok {
		return nil, Errorf(ErrInvalidArgument /* \OutOfBoundsException */, `The offset "%d" does not exist.`, offset)
	}
	return v.(ConstraintViolationInterface), nil
}

// At is get() for callers that know the offset exists: nil when it does not.
func (l *ConstraintViolationList) At(offset int) ConstraintViolationInterface {
	v, _ := l.Get(offset)
	return v
}

// Has is has().
func (l *ConstraintViolationList) Has(offset int) bool { return l.list().Has(int64(offset)) }

// Set is set().
func (l *ConstraintViolationList) Set(offset int, violation ConstraintViolationInterface) {
	l.list().Set(int64(offset), violation)
}

// Remove is remove().
func (l *ConstraintViolationList) Remove(offset int) { l.list().Delete(int64(offset)) }

// Count is count().
func (l *ConstraintViolationList) Count() int { return l.list().Len() }

// All returns the violations by offset (getIterator()).
func (l *ConstraintViolationList) All() *phparray.Array { return l.list() }

// Violations returns the violations in order.
func (l *ConstraintViolationList) Violations() []ConstraintViolationInterface {
	out := make([]ConstraintViolationInterface, 0, l.Count())
	for _, v := range l.list().Values() {
		out = append(out, v.(ConstraintViolationInterface))
	}
	return out
}

// FindByCodes is findByCodes(): a new list of the violations with one of the codes.
func (l *ConstraintViolationList) FindByCodes(codes ...string) *ConstraintViolationList {
	want := map[string]bool{}
	for _, c := range codes {
		want[c] = true
	}
	out := NewConstraintViolationList()
	for _, v := range l.Violations() {
		if want[v.Code()] {
			out.Add(v)
		}
	}
	return out
}

// String is __toString().
func (l *ConstraintViolationList) String() string {
	var b strings.Builder
	for _, v := range l.Violations() {
		b.WriteString(fmt.Sprint(v))
		b.WriteString("\n")
	}
	return b.String()
}

// Clone is `clone $list`.
func (l *ConstraintViolationList) Clone() *ConstraintViolationList {
	return &ConstraintViolationList{violations: l.list().Copy()}
}

// ReplaceAll replaces the violations with the given offsets and values (subclasses such as
// EntityConstraintViolationList filter the protected $violations array).
func (l *ConstraintViolationList) ReplaceAll(violations *phparray.Array) { l.violations = violations }
