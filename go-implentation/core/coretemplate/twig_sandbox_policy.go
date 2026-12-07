package coretemplate

import (
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig/php"
)

// SettingsGetter is Settings::get().
type SettingsGetter interface {
	Get(name string, def any) any
}

// TwigAllowed is implemented by Go values standing for PHP objects with methods marked
// #[TwigAllowed] (Drupal\Core\Template\Attribute\TwigAllowed): it reports whether method
// has the attribute.
type TwigAllowed interface {
	TwigAllowed(method string) bool
}

// TwigSandboxPolicy is Drupal\Core\Template\TwigSandboxPolicy: the default policy for
// method calls on objects in templates. It is twig.SecurityPolicy.
type TwigSandboxPolicy struct {
	allowedMethods  map[string]bool
	allowedPrefixes []string
	allowedClasses  []string
}

var _ twig.SecurityPolicy = (*TwigSandboxPolicy)(nil)

// NewTwigSandboxPolicy is new TwigSandboxPolicy(), with the twig_sandbox_* overrides of
// settings (nil: none).
func NewTwigSandboxPolicy(settings SettingsGetter) *TwigSandboxPolicy {
	allowedClasses := settingsStrings(settings, "twig_sandbox_allowed_classes", []string{
		// Allow any operations on the Attribute object as it is intended to be
		// changed from a Twig template, for example calling addClass().
		AttributeClass,
		// The CVA class's only public method is meant to be called by templates.
		`Twig\Extra\Html\Cva`,
	})
	allowedMethods := map[string]bool{}
	for _, m := range MethodsAllowedOnAllObjects(settings) {
		allowedMethods[m] = true
	}
	return &TwigSandboxPolicy{
		allowedMethods:  allowedMethods,
		allowedPrefixes: settingsStrings(settings, "twig_sandbox_allowed_prefixes", []string{"get", "has", "is"}),
		allowedClasses:  allowedClasses,
	}
}

// MethodsAllowedOnAllObjects is getMethodsAllowedOnAllObjects().
func MethodsAllowedOnAllObjects(settings SettingsGetter) []string {
	return settingsStrings(settings, "twig_sandbox_allowed_methods", []string{
		// Only allow idempotent methods.
		"id",
		"label",
		"bundle",
		"get",
		"__toString",
		"toString",
	})
}

func settingsStrings(settings SettingsGetter, name string, def []string) []string {
	if settings == nil {
		return def
	}
	v := settings.Get(name, nil)
	if v == nil {
		return def
	}
	var out []string
	if a, ok := v.(*phparray.Array); ok {
		for _, x := range a.Values() {
			out = append(out, phparray.ScalarString(x))
		}
	}
	return out
}

// CheckSecurity is checkSecurity(): Drupal allows all tags, filters, functions and tests.
func (p *TwigSandboxPolicy) CheckSecurity(tags, filters, functions, tests []string) error {
	return nil
}

// CheckPropertyAllowed is checkPropertyAllowed(): all properties are allowed.
func (p *TwigSandboxPolicy) CheckPropertyAllowed(obj any, property string) error { return nil }

// CheckMethodAllowed is checkMethodAllowed(): methods of the allowed classes, the allowed
// methods, methods starting with an allowed prefix and #[TwigAllowed] methods; anything else
// is a SecurityError.
func (p *TwigSandboxPolicy) CheckMethodAllowed(obj any, method string) error {
	for _, class := range p.allowedClasses {
		if IsInstanceOf(obj, class) {
			return nil
		}
	}

	// Return quickly for an exact match of the method name.
	if p.allowedMethods[method] {
		return nil
	}

	// If the method name starts with an allowed prefix, allow it.
	for _, prefix := range p.allowedPrefixes {
		if strings.HasPrefix(method, prefix) {
			return nil
		}
	}

	// Allow the method if it has a TwigAllowed attribute.
	if a, ok := obj.(TwigAllowed); ok && a.TwigAllowed(method) {
		return nil
	}

	// Drupal throws the base SecurityError, not a SecurityNotAllowedMethodError, so Twig
	// raises it as it is (also from an "is defined" test).
	return twig.NewSecurityError(twig.SecurityErrorKind, fmt.Sprintf(`Calling "%s" method on a "%s" object is not allowed.`, method, className(obj)))
}

// className is get_class($obj).
func className(obj any) string {
	if o, ok := obj.(php.Object); ok {
		return o.ClassName()
	}
	return php.TypeName(obj)
}
