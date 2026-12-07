package typeddata

import (
	"fmt"
	"reflect"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// This file is Drupal\Core\TypedData\Validation: the validator Drupal uses for typed
// data in place of Symfony's.

// TypedDataMetadata is TypedDataMetadata: the constraints of a data object.
type TypedDataMetadata struct {
	typedData TypedDataInterface
}

var _ validation.MetadataInterface = (*TypedDataMetadata)(nil)

// NewTypedDataMetadata is `new TypedDataMetadata($typed_data)`.
func NewTypedDataMetadata(data TypedDataInterface) *TypedDataMetadata {
	return &TypedDataMetadata{typedData: data}
}

// FindConstraints is findConstraints(): every constraint, whatever the group.
func (m *TypedDataMetadata) FindConstraints(string) ([]*validation.Constraint, error) {
	return m.Constraints()
}

// Constraints is getConstraints().
func (m *TypedDataMetadata) Constraints() ([]*validation.Constraint, error) {
	return m.typedData.Constraints()
}

// EntityAdapterMarker is implemented by the entity adapter (EntityAdapter lives in
// core/entity, which imports this package): validation does not recurse into an entity
// validated against given constraints.
type EntityAdapterMarker interface {
	IsEntityAdapter()
}

// RecursiveValidator is RecursiveValidator.
type RecursiveValidator struct {
	contextFactory             *validation.ExecutionContextFactory
	constraintValidatorFactory validation.ConstraintValidatorFactoryInterface
	typedDataManager           TypedDataManagerInterface
}

var _ validation.ValidatorInterface = (*RecursiveValidator)(nil)

// NewRecursiveValidator is `new RecursiveValidator($context_factory, $validator_factory,
// $typed_data_manager)`.
func NewRecursiveValidator(contextFactory *validation.ExecutionContextFactory, validatorFactory validation.ConstraintValidatorFactoryInterface, m TypedDataManagerInterface) *RecursiveValidator {
	return &RecursiveValidator{contextFactory: contextFactory, constraintValidatorFactory: validatorFactory, typedDataManager: m}
}

// StartContext is startContext().
func (v *RecursiveValidator) StartContext(root any) validation.ContextualValidatorInterface {
	return NewRecursiveContextualValidator(v.contextFactory.CreateContext(v, root), v, v.constraintValidatorFactory, v.typedDataManager)
}

// InContext is inContext().
func (v *RecursiveValidator) InContext(context validation.ExecutionContextInterface) validation.ContextualValidatorInterface {
	return NewRecursiveContextualValidator(context, v, v.constraintValidatorFactory, v.typedDataManager)
}

// MetadataFor is getMetadataFor().
func (v *RecursiveValidator) MetadataFor(value any) (validation.MetadataInterface, error) {
	data, ok := value.(TypedDataInterface)
	if !ok {
		return nil, Errorf(ErrInvalidArgument, "The passed value must be a typed data object.")
	}
	return NewTypedDataMetadata(data), nil
}

// HasMetadataFor is hasMetadataFor().
func (v *RecursiveValidator) HasMetadataFor(value any) bool {
	_, ok := value.(TypedDataInterface)
	return ok
}

// Validate is validate().
func (v *RecursiveValidator) Validate(value any, constraints any, groups any) (*validation.ConstraintViolationList, error) {
	c, err := v.StartContext(value).Validate(value, constraints, groups, true)
	if err != nil {
		return nil, err
	}
	return c.Violations(), nil
}

// ValidateProperty is validateProperty().
func (v *RecursiveValidator) ValidateProperty(object any, propertyName string, groups any) (*validation.ConstraintViolationList, error) {
	c, err := v.StartContext(object).ValidateProperty(object, propertyName, groups)
	if err != nil {
		return nil, err
	}
	return c.Violations(), nil
}

// ValidatePropertyValue is validatePropertyValue().
func (v *RecursiveValidator) ValidatePropertyValue(objectOrClass any, propertyName string, value any, groups any) (*validation.ConstraintViolationList, error) {
	if _, ok := objectOrClass.(string); ok || objectOrClass == nil {
		return nil, Errorf(ErrLogic, "Typed data validation does not support passing the class name only.")
	}
	c, err := v.StartContext(objectOrClass).ValidatePropertyValue(objectOrClass, propertyName, value, groups)
	if err != nil {
		return nil, err
	}
	return c.Violations(), nil
}

// RecursiveContextualValidator is RecursiveContextualValidator: it validates a typed
// data tree, its constraints first and then its children.
type RecursiveContextualValidator struct {
	context                    validation.ExecutionContextInterface
	metadataFactory            *RecursiveValidator
	constraintValidatorFactory validation.ConstraintValidatorFactoryInterface
	typedDataManager           TypedDataManagerInterface
}

var _ validation.ContextualValidatorInterface = (*RecursiveContextualValidator)(nil)

// NewRecursiveContextualValidator is `new RecursiveContextualValidator(...)`.
func NewRecursiveContextualValidator(context validation.ExecutionContextInterface, metadataFactory *RecursiveValidator, validatorFactory validation.ConstraintValidatorFactoryInterface, m TypedDataManagerInterface) *RecursiveContextualValidator {
	return &RecursiveContextualValidator{context: context, metadataFactory: metadataFactory, constraintValidatorFactory: validatorFactory, typedDataManager: m}
}

// AtPath is atPath(): not used by Drupal, a no-op.
func (v *RecursiveContextualValidator) AtPath(string) validation.ContextualValidatorInterface {
	return v
}

func (v *RecursiveContextualValidator) currentConstraint() *validation.Constraint {
	if g, ok := v.context.(validation.ConstraintGetter); ok {
		return g.Constraint()
	}
	return nil
}

func isComposite(c *validation.Constraint) bool {
	return c != nil && c.IsA(validation.ClassComposite)
}

// constraintList turns validate()'s $constraints (nil, one constraint, or a list) into a
// list; nil stays nil (no constraints given).
func constraintList(constraints any) ([]*validation.Constraint, bool, error) {
	switch c := constraints.(type) {
	case nil:
		return nil, false, nil
	case *validation.Constraint:
		return []*validation.Constraint{c}, true, nil
	case []*validation.Constraint:
		return c, true, nil
	}
	return nil, false, Errorf(ErrInvalidArgument, "constraints must be a constraint or a list of constraints, %T given", constraints)
}

// Validate is validate($data, $constraints, $groups, $is_root_call).
func (v *RecursiveContextualValidator) Validate(value any, constraints any, groups any, isRootCall bool) (validation.ContextualValidatorInterface, error) {
	if groups != nil && groups != validation.DefaultGroup {
		return nil, Errorf(ErrLogic, "Passing custom groups is not supported.")
	}
	if isComposite(v.currentConstraint()) {
		isRootCall = false
	}
	// Convert to typed data if it matches the context object's value.
	data, ok := value.(TypedDataInterface)
	if !ok {
		contextObject, isData := v.context.Object().(TypedDataInterface)
		if isData && identicalValues(value, contextObject.Value()) {
			data = contextObject
		} else {
			return nil, Errorf(ErrInvalidArgument, "The passed value must be a typed data object.")
		}
	}
	list, given, err := constraintList(constraints)
	if err != nil {
		return nil, err
	}
	if err := v.validateNode(data, list, given, isRootCall); err != nil {
		return nil, err
	}
	return v, nil
}

// identicalValues is PHP's === for the values validate() compares: scalars by value,
// arrays and objects by identity.
func identicalValues(a, b any) bool {
	if x, ok := a.(*phparray.Array); ok {
		return x.Identical(b)
	}
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	ta, tb := reflect.TypeOf(a), reflect.TypeOf(b)
	if ta != tb || !ta.Comparable() {
		return false
	}
	return a == b
}

// cacheKey is spl_object_hash().
func cacheKey(obj any) string { return fmt.Sprintf("%p", obj) }

// validateNode is validateNode(): the data's constraints (or the given ones), then its
// children.
func (v *RecursiveContextualValidator) validateNode(data TypedDataInterface, constraints []*validation.Constraint, constraintsGiven bool, isRootCall bool) error {
	previousValue := v.context.Value()
	previousObject := v.context.Object()
	previousMetadata := v.context.Metadata()
	previousPath := v.context.PropertyPath("")
	previousConstraint := v.currentConstraint()

	metadata, err := v.metadataFactory.MetadataFor(data)
	if err != nil {
		return err
	}
	key := cacheKey(data)
	var propertyPath string
	switch {
	case isRootCall:
		propertyPath = ""
	case isComposite(previousConstraint):
		propertyPath = previousPath
	default:
		propertyPath = validation.AppendPropertyPath(previousPath, nameString(data.Name()))
	}

	// Prefer the typed data manager stored by the data.
	m := data.TypedDataManager()
	if m == nil {
		m = v.typedDataManager
	}
	// Pass the canonical representation of the data as validated value to constraint
	// validators, such that they do not have to care about typed data.
	value := m.CanonicalRepresentation(data)
	v.context.SetNode(value, data, metadata, propertyPath)

	if constraintsGiven || !v.context.IsGroupValidated(key, validation.DefaultGroup) {
		if !constraintsGiven {
			v.context.MarkGroupAsValidated(key, validation.DefaultGroup)
			if constraints, err = metadata.FindConstraints(validation.DefaultGroup); err != nil {
				return err
			}
		}
		if err := v.validateConstraints(value, key, constraints); err != nil {
			return err
		}
	}

	if isRootCall || !constraintsGiven {
		var traversable TraversableTypedDataInterface
		empty := true
		switch d := data.(type) {
		case ListInterface:
			traversable, empty = d, d.IsEmpty()
		case ComplexDataInterface:
			traversable, empty = d, d.IsEmpty()
		}
		_, isEntity := data.(EntityAdapterMarker)
		if traversable != nil && !empty && !(isEntity && constraintsGiven) {
			children, err := traversable.Iterator()
			if err != nil {
				return err
			}
			for _, child := range children.Values() {
				if err := v.validateNode(child.(TypedDataInterface), nil, false, false); err != nil {
					return err
				}
			}
		}
	}

	v.context.SetNode(previousValue, previousObject, previousMetadata, previousPath)
	if previousConstraint != nil {
		v.context.SetConstraint(previousConstraint)
	}
	return nil
}

// validateConstraints is validateConstraints().
func (v *RecursiveContextualValidator) validateConstraints(value any, key string, constraints []*validation.Constraint) error {
	for _, constraint := range constraints {
		// Prevent duplicate validation of constraints, in the case that constraints belong
		// to multiple validated groups.
		hash := cacheKey(constraint)
		if v.context.IsConstraintValidated(key, hash) {
			continue
		}
		v.context.MarkConstraintAsValidated(key, hash)
		v.context.SetConstraint(constraint)

		validator, err := v.constraintValidatorFactory.GetInstance(constraint)
		if err != nil {
			return err
		}
		validator.Initialize(v.context)
		if err := validator.Validate(value, constraint); err != nil {
			return err
		}
	}
	return nil
}

// Violations is getViolations().
func (v *RecursiveContextualValidator) Violations() *validation.ConstraintViolationList {
	return v.context.Violations()
}

// propertyContainer checks validateProperty()'s object.
func propertyContainer(object any) (TypedDataInterface, error) {
	if object == nil {
		return nil, Errorf(ErrInvalidArgument, "Passing class name is not supported.")
	}
	if _, ok := object.(string); ok {
		return nil, Errorf(ErrInvalidArgument, "Passing class name is not supported.")
	}
	data, ok := object.(TypedDataInterface)
	if !ok {
		return nil, Errorf(ErrInvalidArgument, "The passed in object has to be typed data.")
	}
	_, isList := data.(ListInterface)
	_, isComplex := data.(ComplexDataInterface)
	if !isList && !isComplex {
		return nil, Errorf(ErrInvalidArgument, "Passed data does not contain properties.")
	}
	return data, nil
}

// getProperty is $object->get($property_name) for lists and complex data.
func getProperty(data TypedDataInterface, propertyName string) (TypedDataInterface, error) {
	switch d := data.(type) {
	case ComplexDataInterface:
		return d.Get(propertyName)
	case ListInterface:
		var i int
		if _, err := fmt.Sscan(propertyName, &i); err != nil {
			return nil, Errorf(ErrInvalidArgument, "Unable to get a value with a non-numeric delta in a list.")
		}
		return d.Get(i)
	}
	return nil, Errorf(ErrInvalidArgument, "Passed data does not contain properties.")
}

// ValidateProperty is validateProperty().
func (v *RecursiveContextualValidator) ValidateProperty(object any, propertyName string, groups any) (validation.ContextualValidatorInterface, error) {
	if groups != nil {
		return nil, Errorf(ErrLogic, "Passing custom groups is not supported.")
	}
	data, err := propertyContainer(object)
	if err != nil {
		return nil, err
	}
	property, err := getProperty(data, propertyName)
	if err != nil {
		return nil, err
	}
	if err := v.validateNode(property, nil, false, true); err != nil {
		return nil, err
	}
	return v, nil
}

// ValidatePropertyValue is validatePropertyValue().
func (v *RecursiveContextualValidator) ValidatePropertyValue(object any, propertyName string, value any, groups any) (validation.ContextualValidatorInterface, error) {
	data, err := propertyContainer(object)
	if err != nil {
		return nil, err
	}
	property, err := getProperty(data, propertyName)
	if err != nil {
		return nil, err
	}
	metadata, err := v.metadataFactory.MetadataFor(property)
	if err != nil {
		return nil, err
	}
	constraints, err := metadata.FindConstraints(validation.DefaultGroup)
	if err != nil {
		return nil, err
	}
	return v.Validate(value, constraints, groups, true)
}

// TypedDataFromContext is TypedDataAwareValidatorTrait::getTypedData(): the context's
// object, which must be typed data.
func TypedDataFromContext(context validation.ExecutionContextInterface) (TypedDataInterface, error) {
	data, ok := context.Object().(TypedDataInterface)
	if !ok || data == nil {
		return nil, Errorf(ErrLogic, "There is no Typed Data object available.")
	}
	return data, nil
}
