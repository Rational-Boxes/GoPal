package security

import (
	"fmt"
	"log/slog"
	"strings"
)

// TrustedCallbackInterface is the name of Drupal\Core\Security\TrustedCallbackInterface.
const TrustedCallbackInterface = `Drupal\Core\Security\TrustedCallbackInterface`

// ErrorType is TrustedCallbackInterface's error type constants.
type ErrorType int

const (
	// ThrowException is THROW_EXCEPTION: an untrusted callback is an error.
	ThrowException ErrorType = iota
	// TriggerWarning is TRIGGER_WARNING (deprecated in Drupal).
	TriggerWarning
	// TriggerSilencedDeprecation is TRIGGER_SILENCED_DEPRECATION: an untrusted callback is
	// reported as a deprecation and still called.
	TriggerSilencedDeprecation
)

// UntrustedCallbackError is UntrustedCallbackException.
type UntrustedCallbackError struct{ Message string }

func (e *UntrustedCallbackError) Error() string { return e.Message }

// Method is a PHP method that a callback can name: Go code standing for it.
type Method func(args ...any) (any, error)

// Class describes a PHP class for trusted-callback checks, which PHP makes with reflection.
type Class struct {
	// Name is the fully qualified class name without a leading backslash.
	Name string
	// Interfaces are the interfaces the class implements (is_subclass_of() for interfaces);
	// TrustedCallbackInterface among them makes TrustedCallbacks count.
	Interfaces []string
	// TrustedCallbacks is the static trustedCallbacks() list.
	TrustedCallbacks []string
	// Attributed are the methods marked #[TrustedCallback].
	Attributed []string
	// Methods are the class's methods; "__invoke" makes its objects invokable.
	Methods map[string]Method
}

func (c *Class) implements(iface string) bool {
	iface = strings.TrimPrefix(iface, `\`)
	for _, i := range c.Interfaces {
		if strings.TrimPrefix(i, `\`) == iface {
			return true
		}
	}
	return false
}

// Object is an instance of a class (PHP's `new Class()` in a callable).
type Object struct{ Class string }

// ArrayCallback is PHP's [$object_or_classname, 'method'] callable: Target is an Object or a
// class name.
type ArrayCallback struct {
	Target any
	Method string
}

// Classes is the set of classes callbacks may name, keyed by class name (no leading
// backslash). PHP finds classes by autoloading; Go code registers them.
type Classes map[string]*Class

func (cs Classes) class(name string) *Class {
	return cs[strings.TrimPrefix(name, `\`)]
}

// DoTrustedCallback is DoTrustedCallbackTrait::doTrustedCallback(): callback runs only when
// it is a Go function (PHP's closure), or a method that its class trusts (an extra trusted
// interface, TrustedCallbackInterface::trustedCallbacks() or the #[TrustedCallback]
// attribute). Otherwise message, with %s replaced by the callback's description, is an
// UntrustedCallbackError, or for TriggerSilencedDeprecation goes to deprecation (nil:
// slog.Debug) and the callback is called.
//
// callback is a Method or func(...any) (any, error), a "Class::method" string, an ArrayCallback or an
// Object (an invokable object).
func DoTrustedCallback(classes Classes, callback any, args []any, message string, errorType ErrorType, extraTrustedInterface string, deprecation func(string)) (any, error) {
	var objectOrClassname any = callback
	methodName := ""
	hasMethod := false
	switch cb := callback.(type) {
	case ArrayCallback:
		objectOrClassname, methodName, hasMethod = cb.Target, cb.Method, true
	case string:
		if i := strings.Index(cb, "::"); i >= 0 {
			objectOrClassname, methodName, hasMethod = cb[:i], cb[i+2:], true
		}
	}

	safe := false
	var class *Class
	if hasMethod {
		switch t := objectOrClassname.(type) {
		case Object:
			class = classes.class(t.Class)
		case string:
			class = classes.class(t)
		}
		if class == nil {
			return nil, fmt.Errorf("class %v does not exist", objectOrClassname)
		}
		if extraTrustedInterface != "" && class.implements(extraTrustedInterface) {
			safe = true
		} else if class.implements(TrustedCallbackInterface) {
			safe = contains(class.TrustedCallbacks, methodName)
		}
		if !safe {
			// new \ReflectionMethod() throws for a missing method.
			if _, ok := class.Methods[methodName]; !ok {
				return nil, fmt.Errorf("method %s::%s() does not exist", class.Name, methodName)
			}
			safe = contains(class.Attributed, methodName)
		}
	} else if asFunc(callback) != nil {
		safe = true
	}

	if !safe {
		var description string
		switch d := objectOrClassname.(type) {
		case Object:
			description = strings.TrimPrefix(d.Class, `\`)
		case string:
			description = d
		default:
			description = fmt.Sprint(d)
		}
		if hasMethod {
			description += "::" + methodName
		}
		msg := strings.Replace(message, "%s", description, 1)
		if errorType != TriggerSilencedDeprecation {
			return nil, &UntrustedCallbackError{msg}
		}
		if deprecation != nil {
			deprecation(msg)
		} else {
			slog.Debug(msg)
		}
	}

	if fn := asFunc(callback); fn != nil {
		return fn(args...)
	}
	switch cb := callback.(type) {
	case Object:
		if c := classes.class(cb.Class); c != nil {
			if m, ok := c.Methods["__invoke"]; ok {
				return m(args...)
			}
		}
		return nil, fmt.Errorf("%s is not callable", cb.Class)
	}
	if class != nil {
		return class.Methods[methodName](args...)
	}
	return nil, fmt.Errorf("%v is not callable", callback)
}

// asFunc is the callback as a Go function (PHP's \Closure), or nil.
func asFunc(callback any) Method {
	switch fn := callback.(type) {
	case Method:
		return fn
	case func(...any) (any, error):
		return fn
	}
	return nil
}
