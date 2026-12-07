// Package constraint is Drupal\Core\Config\Plugin\Validation\Constraint (Drupal 11.4.14):
// the validation constraints of the config system, registered for the `Drupal\Core\Config`
// namespace. Constraint managers built with that namespace find them once this package is
// imported.
//
// Ported so far: LangcodeRequiredIfTranslatableValues.
package constraint

import (
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// Namespace is the namespace these plugins are registered for.
const Namespace = `Drupal\Core\Config`

const ns = `Drupal\Core\Config\Plugin\Validation\Constraint\`

// ClassLangcodeRequiredIfTranslatableValuesConstraint is the constraint's class.
const ClassLangcodeRequiredIfTranslatableValuesConstraint = ns + `LangcodeRequiredIfTranslatableValuesConstraint`

// ConfigManager is ConfigManagerInterface::getEntityTypeIdByName(), what the validator reads
// from the config.manager service ("" is NULL).
type ConfigManager interface {
	EntityTypeIDByName(name string) string
}

// Deprecations receives the E_USER_DEPRECATED messages @trigger_error() raises (nil:
// discarded, as PHP does without an error handler).
var Deprecations func(message string)

func init() {
	validation.RegisterConstraintClass(validation.ConstraintClass{
		Name: ClassLangcodeRequiredIfTranslatableValuesConstraint, Parent: validation.ClassConstraintBase,
		Props: phparray.Of(
			"missingMessage", "The @name config object must specify a language code, because it contains translatable values.",
			"entityMessage", "The @name config object must specify a language code, because it is a configuration entity.",
			"superfluousMessage", "The @name config object does not contain any translatable values, so it should not specify a language code.",
		),
		Params:         []string{"options", "missingMessage", "entityMessage", "superfluousMessage", "groups", "payload"},
		NamedArguments: true,
		Construct: func(c *validation.Constraint, args *phparray.Array) error {
			if err := c.ConstructBase(args.Value("options"), args.Value("groups"), args.Value("payload")); err != nil {
				return err
			}
			for _, n := range []string{"missingMessage", "entityMessage", "superfluousMessage"} {
				if v := args.Value(n); v != nil {
					c.Set(n, v)
				}
			}
			return nil
		},
	})
	validation.RegisterConstraintPlugin(Namespace, "LangcodeRequiredIfTranslatableValues", "Translatable config has langcode", ClassLangcodeRequiredIfTranslatableValuesConstraint, phparray.List("config_object"))
	validation.RegisterValidator(ClassLangcodeRequiredIfTranslatableValuesConstraint+"Validator", func(c validation.Container) (validation.ConstraintValidatorInterface, error) {
		v := &LangcodeRequiredIfTranslatableValuesConstraintValidator{}
		if c != nil {
			v.configManager, _ = c.Service("config.manager").(ConfigManager)
		}
		return v, nil
	})
}

// LangcodeRequiredIfTranslatableValuesConstraintValidator is
// LangcodeRequiredIfTranslatableValuesConstraintValidator.
type LangcodeRequiredIfTranslatableValuesConstraintValidator struct {
	validation.ConstraintValidator
	configManager ConfigManager
}

// Validate is validate(). adapt: without a config.manager service no configuration is a
// config entity.
func (v *LangcodeRequiredIfTranslatableValuesConstraintValidator) Validate(value any, c *validation.Constraint) error {
	mapping, ok := v.Context.Object().(*schema.Mapping)
	if !ok {
		return validation.Errorf(validation.ErrLogic, "assert($mapping instanceof Mapping) failed")
	}
	root, _ := v.Context.Root().(*schema.Mapping)
	if root != mapping {
		rootName := ""
		if r, ok := v.Context.Root().(interface{ Name() any }); ok {
			rootName = fmt.Sprint(r.Name())
		}
		return validation.Errorf(validation.ErrLogic, "The LangcodeRequiredIfTranslatableValues constraint is applied to '%s'. This constraint can only operate on the root object being validated.", rootName+"::"+fmt.Sprint(mapping.Name()))
	}
	name := fmt.Sprint(mapping.Name())
	translatable, err := mapping.HasTranslatableElements()
	if err != nil {
		return err
	}
	isConfigEntity := v.configManager != nil && v.configManager.EntityTypeIDByName(name) != ""
	arr, _ := value.(*phparray.Array)
	hasLangcode := arr != nil && arr.Has("langcode")
	if (translatable || isConfigEntity) && !hasLangcode {
		message := c.Get("missingMessage")
		if isConfigEntity {
			message = c.Get("entityMessage")
		}
		v.Context.BuildViolation(message, nil).SetParameter("@name", name).AddViolation()
		return nil
	}
	if !translatable && hasLangcode {
		msg := strings.ReplaceAll(phparray.ScalarString(c.Get("superfluousMessage")), "@name", name)
		if Deprecations != nil {
			Deprecations(msg)
		}
	}
	return nil
}
