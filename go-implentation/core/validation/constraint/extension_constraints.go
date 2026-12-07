package constraint

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// ExtensionNamespace is the namespace ExtensionExists and ExtensionName are registered for
// (PHP: Drupal\Core\Extension\Plugin\Validation\Constraint).
const ExtensionNamespace = `Drupal\Core\Extension`

// Extension constraint classes.
const (
	ClassExtensionExistsConstraint = `Drupal\Core\Extension\Plugin\Validation\Constraint\ExtensionExistsConstraint`
	ClassExtensionNameConstraint   = `Drupal\Core\Extension\Plugin\Validation\Constraint\ExtensionNameConstraint`
	// ExtensionPHPFunctionPattern is ExtensionDiscovery::PHP_FUNCTION_PATTERN.
	ExtensionPHPFunctionPattern = `/^[a-zA-Z_\x80-\xff][a-zA-Z0-9_\x80-\xff]*$/`
)

// ModuleHandler is the part of ModuleHandlerInterface ExtensionExists uses (the
// module_handler service).
type ModuleHandler interface {
	ModuleExists(name string) bool
}

// ThemeHandler is the part of ThemeHandlerInterface ExtensionExists uses (the
// theme_handler service).
type ThemeHandler interface {
	ThemeExists(name string) bool
}

func init() {
	validation.RegisterConstraintClass(validation.ConstraintClass{
		Name: ClassExtensionExistsConstraint, Parent: validation.ClassConstraintBase,
		Props: phparray.Of(
			"type", nil,
			"moduleMessage", "Module '@name' is not installed.",
			"themeMessage", "Theme '@name' is not installed.",
		),
		Params:          []string{"options", "type", "moduleMessage", "themeMessage", "groups", "payload"},
		NamedArguments:  true,
		DefaultOption:   "type",
		RequiredOptions: []string{"type"},
		Construct:       namedConstruct("type", "moduleMessage", "themeMessage"),
	})
	validation.RegisterConstraintClass(validation.ConstraintClass{
		Name: ClassExtensionNameConstraint, Parent: validation.ClassRegex, ValidatedBy: ClassSymfonyRegexValidator,
		Props:          phparray.Of("message", "This value is not a valid extension name."),
		Params:         []string{"pattern", "message", "htmlPattern", "match", "normalizer", "groups", "payload", "options"},
		NamedArguments: true,
		Construct: func(c *validation.Constraint, args *phparray.Array) error {
			// Always use the regular expression that ExtensionDiscovery uses to find
			// valid extensions.
			args = args.Copy()
			args.Set("pattern", ExtensionPHPFunctionPattern)
			if args.Value("message") == nil {
				args.Set("message", "This value is not a valid extension name.")
			}
			return validation.CallConstruct(validation.ClassRegex, c, args)
		},
	})
	validation.RegisterConstraintPlugin(ExtensionNamespace, "ExtensionExists", "Extension exists", ClassExtensionExistsConstraint, nil)
	validation.RegisterConstraintPlugin(ExtensionNamespace, "ExtensionName", "Valid extension name", ClassExtensionNameConstraint, nil)
	validation.RegisterValidator(ClassExtensionExistsConstraint+"Validator", func(c validation.Container) (validation.ConstraintValidatorInterface, error) {
		v := &ExtensionExistsConstraintValidator{}
		if c != nil {
			v.ModuleHandler, _ = c.Service("module_handler").(ModuleHandler)
			v.ThemeHandler, _ = c.Service("theme_handler").(ThemeHandler)
		}
		return v, nil
	})
}

// ExtensionExistsConstraintValidator is ExtensionExistsConstraintValidator.
type ExtensionExistsConstraintValidator struct {
	validation.ConstraintValidator
	ModuleHandler ModuleHandler
	ThemeHandler  ThemeHandler
}

// Validate is validate().
func (v *ExtensionExistsConstraintValidator) Validate(extensionName any, c *validation.Constraint) error {
	variables := phparray.Of("@name", extensionName)
	switch typ := c.Get("type"); typ {
	case "module":
		// This constraint may be used to validate nullable (optional) values.
		if extensionName == nil {
			return nil
		}
		// Some plugins are shipped in `core/lib`, which corresponds to the
		// special `core` extension name.
		if extensionName == "core" {
			return nil
		}
		name, _ := extensionName.(string)
		if v.ModuleHandler == nil || !v.ModuleHandler.ModuleExists(name) {
			v.Context.AddViolation(c.Get("moduleMessage"), variables)
		}
	case "theme":
		// This constraint may be used to validate nullable (optional) values.
		if extensionName == nil {
			return nil
		}
		name, _ := extensionName.(string)
		if v.ThemeHandler == nil || !v.ThemeHandler.ThemeExists(name) {
			v.Context.AddViolation(c.Get("themeMessage"), variables)
		}
	default:
		return validation.Errorf(validation.ErrInvalidArgument, "Unknown extension type: '%s'", phparray.ScalarString(typ))
	}
	return nil
}
