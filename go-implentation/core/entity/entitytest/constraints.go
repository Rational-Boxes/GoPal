package entitytest

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// Namespace is the entity_test module's namespace.
const Namespace = `Drupal\entity_test`

// ClassTestValidatedReferenceConstraint is entity_test's TestValidatedReferenceConstraint.
const ClassTestValidatedReferenceConstraint = Namespace + `\Plugin\Validation\Constraint\TestValidatedReferenceConstraint`

// TestValidatedReferenceConstraintValidator is TestValidatedReferenceConstraintValidator:
// a violation is added for every referenced entity that does not validate.
type TestValidatedReferenceConstraintValidator struct {
	validation.ConstraintValidator
}

// Validate is validate().
func (v *TestValidatedReferenceConstraintValidator) Validate(items any, c *validation.Constraint) error {
	list, ok := items.(interface {
		Items() []typeddata.TypedDataInterface
	})
	if !ok || items == nil {
		return nil
	}
	for _, item := range list.Items() {
		p, ok := item.(interface{ Property(name string) any })
		if !ok {
			continue
		}
		e, ok := p.Property("entity").(interface {
			Validate() (*entity.EntityConstraintViolationList, error)
		})
		if !ok {
			continue
		}
		violations, err := e.Validate()
		if err != nil {
			return err
		}
		if violations.Count() > 0 {
			// Add the reason for the validation failure to the current context.
			v.Context.BuildViolation(c.Get("message"), nil).AddViolation()
		}
	}
	return nil
}

func init() {
	validation.RegisterConstraintClass(validation.ConstraintClass{
		Name: ClassTestValidatedReferenceConstraint, Parent: validation.ClassConstraintBase,
		Props:          phparray.Of("message", "Invalid referenced entity."),
		Params:         []string{"options", "message", "groups", "payload"},
		NamedArguments: true,
	})
	validation.RegisterConstraintPlugin(Namespace, "TestValidatedReferenceConstraint", "Test validated reference constraint.", ClassTestValidatedReferenceConstraint, nil)
	validation.RegisterValidator(ClassTestValidatedReferenceConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &TestValidatedReferenceConstraintValidator{}, nil
	})
}
