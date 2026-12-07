package constraint

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// PluginNamespace is the namespace PluginExists is registered for (PHP:
// Drupal\Core\Plugin\Plugin\Validation\Constraint).
const PluginNamespace = `Drupal\Core\Plugin`

// ClassPluginExistsConstraint is PluginExistsConstraint.
const ClassPluginExistsConstraint = `Drupal\Core\Plugin\Plugin\Validation\Constraint\PluginExistsConstraint`

// PluginManager is the part of PluginManagerInterface PluginExists uses:
// getDefinition($plugin_id, FALSE) (nil when there is none).
type PluginManager interface {
	PluginDefinition(pluginID string) any
}

// FallbackPluginManager is FallbackPluginManagerInterface::getFallbackPluginId().
type FallbackPluginManager interface {
	FallbackPluginID(pluginID string) string
}

// PluginInterfaceChecker is is_a(DefaultFactory::getPluginClass($plugin_id,
// $definition), $interface, TRUE) for the manager's plugins. adapt: Gopal plugins are not
// PHP classes; a manager that does not implement it is taken to satisfy every interface.
type PluginInterfaceChecker interface {
	PluginImplements(pluginID string, definition any, iface string) bool
}

func init() {
	validation.RegisterConstraintClass(validation.ConstraintClass{
		Name: ClassPluginExistsConstraint, Parent: validation.ClassConstraintBase,
		Interfaces: []string{containerFactoryPluginIface},
		Props: phparray.Of(
			"pluginManager", nil, "manager", nil, "interface", nil, "allowFallback", false,
			"unknownPluginMessage", "The '@plugin_id' plugin does not exist.",
			"invalidInterfaceMessage", "The '@plugin_id' plugin must implement or extend @interface.",
		),
		DefaultOption:   "manager",
		RequiredOptions: []string{"manager"},
		Create: func(container validation.Container, configuration *phparray.Array, pluginID string, definition any) (*validation.Constraint, error) {
			configuration = configuration.Copy()
			if v := configuration.Value("value"); v != nil {
				if configuration.Value("manager") == nil {
					configuration.Set("manager", v)
				}
				configuration.Delete("value")
			}
			id := configuration.Value("manager")
			if id == nil {
				return nil, &validation.Error{Kind: validation.ErrMissingOptions, Options: []string{"manager"},
					Message: `The option "manager" must be set for constraint "` + ClassPluginExistsConstraint + `".`}
			}
			manager := container.Service(phparray.ScalarString(id))
			if manager == nil {
				return nil, validation.Errorf(validation.ErrLogic, `You have requested a non-existent service "%s".`, phparray.ScalarString(id))
			}
			c, err := validation.NewConstraintObject(ClassPluginExistsConstraint)
			if err != nil {
				return nil, err
			}
			c.Set("pluginManager", manager)
			for k, v := range configuration.All() {
				c.Set(phparray.ScalarString(k), v)
			}
			return c, nil
		},
	})
	validation.RegisterConstraintPlugin(PluginNamespace, "PluginExists", "Plugin exists", ClassPluginExistsConstraint, nil)
	validation.RegisterValidator(ClassPluginExistsConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &PluginExistsConstraintValidator{}, nil
	})
}

// PluginExistsConstraintValidator is PluginExistsConstraintValidator.
type PluginExistsConstraintValidator struct{ validation.ConstraintValidator }

// Validate is validate().
func (v *PluginExistsConstraintValidator) Validate(pluginID any, c *validation.Constraint) error {
	if pluginID == nil {
		return nil
	}
	manager, ok := c.Get("pluginManager").(PluginManager)
	if !ok {
		return validation.Errorf(validation.ErrLogic, "the plugin manager of the PluginExists constraint does not list definitions")
	}
	id := phparray.ScalarString(pluginID)
	definition := manager.PluginDefinition(id)
	if fb, ok := manager.(FallbackPluginManager); ok && phparray.ToBool(c.Get("allowFallback")) {
		definition = manager.PluginDefinition(fb.FallbackPluginID(id))
	}
	if !phparray.ToBool(definition) {
		v.Context.AddViolation(c.Get("unknownPluginMessage"), phparray.Of("@plugin_id", pluginID))
		return nil
	}
	iface := phparray.ScalarString(c.Get("interface"))
	if iface == "" {
		return nil
	}
	if checker, ok := manager.(PluginInterfaceChecker); ok && !checker.PluginImplements(id, definition, iface) {
		v.Context.AddViolation(c.Get("invalidInterfaceMessage"), phparray.Of("@plugin_id", pluginID, "@interface", iface))
	}
	return nil
}
