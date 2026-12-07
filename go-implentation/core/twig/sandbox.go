// This file is part of the Go port of Twig.
//
// (c) Fabien Potencier
//
// For the full copyright and license information, please view the LICENSE
// file that was distributed with this source code.

package twig

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig/php"
)

// SecurityPolicy is Twig\Sandbox\SecurityPolicyInterface. The checks return a *Error of a security kind
// (NewSecurityError) to refuse; any other error is raised as it is.
//
// Only the object checks are enforced so far: CheckMethodAllowed and CheckPropertyAllowed from getAttribute, and
// CheckMethodAllowed(obj, "__toString") when a printed value is an object. CheckSecurity (the tags, filters,
// functions and tests a template uses) is not called yet.
type SecurityPolicy interface {
	CheckSecurity(tags, filters, functions, tests []string) error
	CheckMethodAllowed(obj any, method string) error
	CheckPropertyAllowed(obj any, property string) error
}

// MemberResolver can be implemented by an AttributeObject so a sandbox policy sees the member that object.item
// resolves to, as CoreExtension::getAttribute finds it: name is the method name as declared (isMethod true) or
// the property name (isMethod false); ok is false when the object has no such item. typ is "any" or "method".
// Without it the policy is given item itself as the method name.
type MemberResolver interface {
	ResolveMember(item, typ string) (name string, isMethod, ok bool)
}

// SetSandbox is addExtension(new SandboxExtension($policy, TRUE)): every template is sandboxed with policy.
// A nil policy removes the sandbox. Call it before rendering.
func (env *Environment) SetSandbox(policy SecurityPolicy) { env.sandbox = policy }

// NewSecurityError returns a Twig\Sandbox\SecurityError (kind SecurityErrorKind) or one of its subclasses
// (SecurityNotAllowedMethodErrorKind, SecurityNotAllowedPropertyErrorKind, …) for a SecurityPolicy to return.
func NewSecurityError(kind ErrorKind, msg string) *Error {
	return &Error{Kind: kind, Raw: msg, Line: -1, Column: -1}
}

// IsSecurityError reports whether e is a Twig\Sandbox\SecurityError (or a subclass).
func (e *Error) IsSecurityError() bool {
	switch e.Kind {
	case SecurityErrorKind, SecurityNotAllowedMethodErrorKind, SecurityNotAllowedPropertyErrorKind:
		return true
	}
	return false
}

// sandboxErr raises a policy's refusal, completed with the template line as SecurityChecker does for the
// not-allowed errors.
func sandboxErr(err error, kind ErrorKind, lineno int, src *Source) {
	if e, ok := err.(*Error); ok && e.Kind == kind {
		if e.Source == nil {
			e.Source = src
		}
		e.Line = lineno
	}
	panic(err)
}

// sandboxMember is the member getAttribute checks with the policy: the declared method (or property) name of
// object.item.
func sandboxMember(object any, item, typ string) (name string, isMethod, ok bool) {
	lower := strings.ToLower(item)
	switch o := object.(type) {
	case MemberResolver:
		return o.ResolveMember(item, typ)
	case php.Markup:
		for _, m := range []string{"count", "__toString", "jsonSerialize"} {
			if strings.ToLower(m) == lower {
				return m, true, true
			}
		}
		return "", false, false
	case *Closure:
		if lower == "__invoke" {
			return "__invoke", true, true
		}
		return "", false, false
	case *php.DateTime:
		if typ != methodCall {
			switch item {
			case "date", "timezone", "timezone_type":
				return item, false, true
			}
		}
		for _, cand := range []string{lower, "get" + lower, "is" + lower, "has" + lower} {
			if m, ok := dateTimeMethods[cand]; ok {
				return m.name, true, true
			}
		}
		return "", false, false
	case *php.DateTimeZone:
		if lower == "name" || lower == "getname" {
			return "getName", true, true
		}
		return "", false, false
	}
	return item, true, true
}

// isBuiltinObject reports whether sandboxMember knows object's members without MemberResolver.
func isBuiltinObject(object any) bool {
	switch object.(type) {
	case php.Markup, *Closure, *php.DateTime, *php.DateTimeZone:
		return true
	}
	return false
}

// checkSandboxedAttribute runs the sandbox checks of CoreExtension::getAttribute on an object. It returns
// (result, true) when the access ends there (a defined test refused by the policy).
//
// propertyDenied is set when the policy already refused item as a property (an \ArrayAccess offset); typ is
// then "method".
func (r *renderer) checkSandboxedAttribute(object any, item string, typ string, isDefinedTest bool, lineno int, src *Source, propertyDenied bool) (any, bool) {
	policy := r.env.sandbox
	var propertyErr error
	if propertyDenied {
		propertyErr = policy.CheckPropertyAllowed(object, item)
	} else if typ != methodCall {
		if err := policy.CheckPropertyAllowed(object, item); err != nil {
			if e, ok := err.(*Error); !ok || e.Kind != SecurityNotAllowedPropertyErrorKind {
				panic(err)
			}
			propertyErr = err
		}
	}
	name, isMethod, found := sandboxMember(object, item, typ)
	if _, resolves := object.(MemberResolver); !resolves && !isBuiltinObject(object) && typ != methodCall && propertyErr == nil {
		// An application object that does not resolve its members: an allowed property read is taken as
		// one, as Twig reads properties before methods.
		return nil, false
	}
	if !found {
		if propertyErr != nil && !isDefinedTest {
			sandboxErr(propertyErr, SecurityNotAllowedPropertyErrorKind, lineno, src)
		}
		return nil, false
	}
	if !isMethod {
		if propertyErr != nil {
			if isDefinedTest {
				return false, true
			}
			sandboxErr(propertyErr, SecurityNotAllowedPropertyErrorKind, lineno, src)
		}
		return nil, false
	}
	if err := policy.CheckMethodAllowed(object, name); err != nil {
		if e, ok := err.(*Error); ok && e.Kind == SecurityNotAllowedMethodErrorKind {
			if isDefinedTest {
				return false, true
			}
			if propertyErr != nil {
				sandboxErr(propertyErr, SecurityNotAllowedPropertyErrorKind, lineno, src)
			}
			sandboxErr(err, SecurityNotAllowedMethodErrorKind, lineno, src)
		}
		panic(err)
	}
	return nil, false
}

// ensureToStringAllowed is SecurityChecker::ensureToStringAllowed for a printed value: an object with a string
// conversion needs __toString to be allowed; arrays are checked element by element.
func (r *renderer) ensureToStringAllowed(v any, lineno int, src *Source) {
	switch x := v.(type) {
	case *php.Array:
		for _, e := range x.Values() {
			if truthy(e) {
				r.ensureToStringAllowed(e, lineno, src)
			}
		}
	case php.StringConverter:
		if err := r.env.sandbox.CheckMethodAllowed(v, "__toString"); err != nil {
			sandboxErr(err, SecurityNotAllowedMethodErrorKind, lineno, src)
		}
	}
}
