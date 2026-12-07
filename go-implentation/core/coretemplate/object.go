package coretemplate

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig/php"
)

// Method is one public method of a PHP class as templates call it. Fn receives the template's arguments; it
// panics with a *php.Error for a PHP exception.
type Method struct {
	Name string
	Fn   func(args []any) any
}

// ArrayAccess is PHP's \ArrayAccess as Twig uses it: offsetExists, then offsetGet.
type ArrayAccess interface {
	OffsetExists(offset any) bool
	OffsetGet(offset any) any
}

// methodCache is the method name cache CoreExtension::getAttribute builds for a class: each method by its name and
// lower-case name, and a getter, isser or hasser also by the name without its prefix, unless an earlier method
// took that name.
type methodCache map[string]*Method

func newMethodCache(methods []Method) methodCache {
	c := methodCache{}
	for i := range methods {
		m := &methods[i]
		c[m.Name] = m
		lc := strings.ToLower(m.Name)
		c[lc] = m
		var name, lcName string
		switch {
		case strings.HasPrefix(lc, "get"):
			name, lcName = m.Name[3:], lc[3:]
		case strings.HasPrefix(lc, "is"):
			name, lcName = m.Name[2:], lc[2:]
		case strings.HasPrefix(lc, "has"):
			name, lcName = m.Name[3:], lc[3:]
		default:
			continue
		}
		if name != "" {
			if _, ok := c[name]; !ok {
				c[name] = m
			}
			if _, ok := c[lcName]; !ok {
				c[lcName] = m
			}
		}
	}
	return c
}

// twigAttribute is CoreExtension::getAttribute for an object with the given ArrayAccess (or nil) and methods: the
// twig.AttributeObject contract. A typ "array" access reads offsets only; "method" calls methods only; "any" tries
// the offset first.
func twigAttribute(o ArrayAccess, methods methodCache, item string, args []any, typ string, isDefinedTest bool) (any, bool) {
	if typ != "method" && o != nil && o.OffsetExists(item) {
		if isDefinedTest {
			return true, true
		}
		return o.OffsetGet(item), true
	}
	if typ == "array" {
		return nil, false
	}
	m, ok := methods[item]
	if !ok {
		m, ok = methods[strings.ToLower(item)]
	}
	if !ok {
		return nil, false
	}
	if isDefinedTest {
		return true, true
	}
	return m.Fn(args), true
}

// arg returns args[i], or def when the call gave fewer arguments.
func arg(args []any, i int, def any) any {
	if i < len(args) {
		return args[i]
	}
	return def
}

// requireArgs raises PHP's ArgumentCountError when a method gets fewer than n arguments.
func requireArgs(class, method string, args []any, n int) {
	if len(args) < n {
		panic(php.Throw("ArgumentCountError", "Too few arguments to function %s::%s(), %d passed and at least %d expected", class, method, len(args), n))
	}
}

// ObjectAttribute is CoreExtension::getAttribute() for a Go value standing for a PHP object:
// o's offsets (nil when it is not ArrayAccess) and methods, as twig.AttributeObject's
// Attribute() returns them.
func ObjectAttribute(o ArrayAccess, methods []Method, item string, args []any, typ string, isDefinedTest bool) (any, bool) {
	return twigAttribute(o, newMethodCache(methods), item, args, typ, isDefinedTest)
}

// resolveMember is the member CoreExtension::getAttribute resolves object.item to, for
// twig.MemberResolver: an offset (a property for the sandbox) or the method's declared
// name.
func resolveMember(o ArrayAccess, methods methodCache, item, typ string) (name string, isMethod, ok bool) {
	if typ != "method" && o != nil && o.OffsetExists(item) {
		return item, false, true
	}
	m, found := methods[item]
	if !found {
		m, found = methods[strings.ToLower(item)]
	}
	if !found {
		return "", false, false
	}
	return m.Name, true, true
}

// ObjectMember is twig.MemberResolver's ResolveMember() for a Go value standing for a PHP
// object, with ObjectAttribute's offsets and methods.
func ObjectMember(o ArrayAccess, methods []Method, item, typ string) (name string, isMethod, ok bool) {
	return resolveMember(o, newMethodCache(methods), item, typ)
}

// InstanceOf is implemented by Go values standing for PHP objects whose class has parents
// or interfaces: $obj instanceof $class. A type embedding one inherits its answer, as a PHP
// subclass does.
type InstanceOf interface {
	InstanceOf(class string) bool
}

// IsInstanceOf is $obj instanceof $class: InstanceOf when obj implements it, else its
// class name (php.Object) compared case-insensitively, as PHP compares class names.
func IsInstanceOf(obj any, class string) bool {
	class = strings.TrimPrefix(class, `\`)
	if i, ok := obj.(InstanceOf); ok && i.InstanceOf(class) {
		return true
	}
	if o, ok := obj.(php.Object); ok {
		return strings.EqualFold(o.ClassName(), class)
	}
	return false
}
