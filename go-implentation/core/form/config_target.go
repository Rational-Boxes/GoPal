package form

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// ToConfig is Drupal\Core\Form\ToConfig: special values a toConfig callable returns.
type ToConfig int

const (
	// ToConfigNoOp is ToConfig::NoOp: another toConfig callable handles this property path.
	ToConfigNoOp ToConfig = iota + 1
	// ToConfigDeleteKey is ToConfig::DeleteKey: the property path is deleted
	// (Config::clear()).
	ToConfigDeleteKey
)

// ConfigTargetFunc is a closure passed as a ConfigTarget callable. Closures cannot be
// serialized, so a form that uses one cannot be cached.
type ConfigTargetFunc func(args ...any) any

// ConfigTargetFunctions are the PHP functions a ConfigTarget callable can name ('intval'):
// named callables can be serialized.
var ConfigTargetFunctions = map[string]ConfigTargetFunc{
	"intval":  func(args ...any) any { return phparray.ToInt(args[0]) },
	"boolval": func(args ...any) any { return phparray.ToBool(args[0]) },
}

// ConfigTargetConfig is the part of Drupal\Core\Config\Config a ConfigTarget uses;
// *config.Config implements it.
type ConfigTargetConfig interface {
	Name() string
	Get(key string) any
	Set(key string, value any) error
	Clear(key string) error
}

// ConfigTarget is Drupal\Core\Form\ConfigTarget: the config property paths a form element
// (#config_target) reads its default value from and saves its value to.
type ConfigTarget struct {
	// ElementParents is the #parents of the form element (set by FromForm).
	ElementParents *phparray.Array
	// ConfigName is the name of the config object.
	ConfigName string
	// PropertyPaths are the property paths targeted.
	PropertyPaths []string
	// FromConfig and ToConfig are nil, a function name (ConfigTargetFunctions), or a
	// ConfigTargetFunc.
	FromConfig any
	ToConfig   any
}

// NewConfigTarget is new ConfigTarget($configName, $propertyPath, $fromConfig, $toConfig).
// propertyPath is a string or a list of them. Several property paths need both callables.
func NewConfigTarget(configName string, propertyPath any, fromConfig, toConfig any) (*ConfigTarget, error) {
	t := &ConfigTarget{ConfigName: configName, FromConfig: fromConfig, ToConfig: toConfig}
	var paths []string
	switch p := propertyPath.(type) {
	case string:
		paths = []string{p}
	case []string:
		paths = p
	case *phparray.Array:
		for _, v := range p.Values() {
			paths = append(paths, phparray.ScalarString(v))
		}
	}
	if _, isString := propertyPath.(string); !isString && len(paths) > 1 && (emptyCallable(fromConfig) || emptyCallable(toConfig)) {
		return nil, newException(ErrLogic, `The $fromConfig and $toConfig arguments must be passed to Drupal\Core\Form\ConfigTarget::__construct() if multiple property paths are targeted.`)
	}
	t.PropertyPaths = paths
	return t, nil
}

func emptyCallable(c any) bool {
	return c == nil || c == ""
}

// ConfigTargetFromString is ConfigTarget::fromString(): "config.name:property.path".
func ConfigTargetFromString(target string, fromConfig, toConfig any) (*ConfigTarget, error) {
	configName, propertyPath, _ := strings.Cut(target, ":")
	return NewConfigTarget(configName, propertyPath, fromConfig, toConfig)
}

// ConfigTargetFromForm is ConfigTarget::fromForm(): the config target of the form element at
// arrayParents, with its #parents.
func ConfigTargetFromForm(arrayParents *phparray.Array, form *phparray.Array) (*ConfigTarget, error) {
	value, _ := getValue(form, keyParents(arrayParents))
	element, _ := value.(*phparray.Array)
	if element == nil || element.Value("#config_target") == nil {
		return nil, newException(ErrLogic, "The form element [%s] does not have the #config_target property set", joinParents(arrayParents))
	}
	target, err := configTargetOf(element.Value("#config_target"))
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, newException(ErrLogic, "The form element [%s] #config_target property is not a string or a ConfigTarget object", joinParents(arrayParents))
	}
	// Add the element information to the config target object.
	target.ElementParents, _ = element.Value("#parents").(*phparray.Array)
	return target, nil
}

// configTargetOf is a #config_target: a ConfigTarget, from a string if need be; nil for
// other values.
func configTargetOf(v any) (*ConfigTarget, error) {
	switch t := v.(type) {
	case string:
		return ConfigTargetFromString(t, nil, nil)
	case *ConfigTarget:
		return t, nil
	}
	return nil, nil
}

// callConfigTarget calls a ConfigTarget callable.
func callConfigTarget(callable any, args ...any) any {
	switch c := callable.(type) {
	case ConfigTargetFunc:
		return c(args...)
	case func(args ...any) any:
		return c(args...)
	case string:
		if f, ok := ConfigTargetFunctions[c]; ok {
			return f(args...)
		}
	}
	return nil
}

// isClosure is `$callable instanceof \Closure`.
func isClosure(callable any) bool {
	switch callable.(type) {
	case ConfigTargetFunc, func(args ...any) any:
		return true
	}
	return false
}

// CallFromConfig is ($target->fromConfig)(...$args).
func (t *ConfigTarget) CallFromConfig(args ...any) any {
	return callConfigTarget(t.FromConfig, args...)
}

// CallToConfig is ($target->toConfig)(...$args).
func (t *ConfigTarget) CallToConfig(args ...any) any { return callConfigTarget(t.ToConfig, args...) }

func (t *ConfigTarget) isMultiTarget() bool { return len(t.PropertyPaths) > 1 }

func (t *ConfigTarget) checkConfig(config ConfigTargetConfig) error {
	if config.Name() != t.ConfigName {
		return newException(ErrInvalidArgument, "Config target is associated with %s but %s given.", t.ConfigName, config.Name())
	}
	return nil
}

// Value is getValue(): the targeted value(s) of config, through fromConfig.
func (t *ConfigTarget) Value(config ConfigTargetConfig) (any, error) {
	if err := t.checkConfig(config); err != nil {
		return nil, err
	}
	if t.isMultiTarget() {
		values := make([]any, len(t.PropertyPaths))
		for i, path := range t.PropertyPaths {
			values[i] = config.Get(path)
		}
		if !emptyCallable(t.FromConfig) {
			return t.CallFromConfig(values...), nil
		}
		return phparray.List(values...), nil
	}
	value := config.Get(t.PropertyPaths[0])
	if !emptyCallable(t.FromConfig) {
		value = t.CallFromConfig(value)
	}
	return value, nil
}

// SetValue is setValue(): sets the form value in config, through toConfig.
func (t *ConfigTarget) SetValue(config ConfigTargetConfig, value any, formState StateInterface) error {
	if err := t.checkConfig(config); err != nil {
		return err
	}
	isMultiTarget := t.isMultiTarget()
	if !emptyCallable(t.ToConfig) {
		value = t.CallToConfig(value, formState)
		if isMultiTarget {
			// With several property paths, value must be an array with every one of them.
			a, ok := value.(*phparray.Array)
			if !ok {
				return newException(ErrLogic, "The toConfig callable returned a %s, but it must be an array with a key-value pair for each of the targeted property paths.", phpGettype(value))
			}
			var keys []string
			for _, k := range a.Keys() {
				keys = append(keys, phparray.ScalarString(k))
			}
			if missing := stringsDiff(t.PropertyPaths, keys); len(missing) > 0 {
				return newException(ErrLogic, "The toConfig callable returned an array that is missing key-value pairs for the following targeted property paths: %s.", strings.Join(missing, ", "))
			}
			if unknown := stringsDiff(keys, t.PropertyPaths); len(unknown) > 0 {
				return newException(ErrLogic, "The toConfig callable returned an array that contains key-value pairs that do not match targeted property paths: %s.", strings.Join(unknown, ", "))
			}
		}
	}
	// Match the structure expected for a multi-target ConfigTarget.
	values, _ := value.(*phparray.Array)
	if !isMultiTarget {
		values = phparray.Of(t.PropertyPaths[0], value)
	}
	// Set the returned value, or if a special value (a ToConfig case) apply its action.
	for property, v := range values.All() {
		name := phparray.ScalarString(property)
		special, _ := v.(ToConfig)
		switch special {
		case ToConfigNoOp:
		case ToConfigDeleteKey:
			if err := config.Clear(name); err != nil {
				return err
			}
		default:
			if err := config.Set(name, v); err != nil {
				return err
			}
		}
	}
	return nil
}

// stringsDiff is array_diff($a, $b) on strings, in a's order.
func stringsDiff(a, b []string) []string {
	var out []string
	for _, x := range a {
		found := false
		for _, y := range b {
			if x == y {
				found = true
				break
			}
		}
		if !found {
			out = append(out, x)
		}
	}
	return out
}

// phpGettype is gettype().
func phpGettype(v any) string {
	switch v.(type) {
	case nil:
		return "NULL"
	case bool:
		return "boolean"
	case int, int64:
		return "integer"
	case float64:
		return "double"
	case string:
		return "string"
	case *phparray.Array:
		return "array"
	}
	return "object"
}
