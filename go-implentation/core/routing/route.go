package routing

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// The compiler classes a route's compiler_class option names. Gopal has one compiler, Drupal's
// (a superset of Symfony's); the option is kept because Drupal compares routes with it.
const (
	SymfonyRouteCompilerClass = `Symfony\Component\Routing\RouteCompiler`
	RouteCompilerClass        = `Drupal\Core\Routing\RouteCompiler`
)

// ErrInvalidArgument is PHP's \InvalidArgumentException.
var ErrInvalidArgument = errors.New("InvalidArgumentException")

// ErrUnexpectedValue is PHP's \UnexpectedValueException.
var ErrUnexpectedValue = errors.New("UnexpectedValueException")

// ErrBadMethodCall is PHP's \BadMethodCallException.
var ErrBadMethodCall = errors.New("BadMethodCallException")

// ErrLogic is PHP's \LogicException (and \DomainException) from the route compiler.
var ErrLogic = errors.New("LogicException")

// NewRoute is new Route($path) (Symfony): the path normalized to one leading slash, inline
// defaults and requirements ({name<regex>?default}) extracted, and the compiler_class option
// set. Use the setters for the constructor's other arguments.
func NewRoute(path string) *Route {
	r := &Route{Defaults: phparray.New(), Requirements: phparray.New(), Options: phparray.New()}
	r.SetPath(path)
	r.SetOptions(nil)
	return r
}

func (r *Route) init() {
	if r.Defaults == nil {
		r.Defaults = phparray.New()
	}
	if r.Requirements == nil {
		r.Requirements = phparray.New()
	}
	if r.Options == nil {
		r.Options = phparray.New()
	}
}

// GetPath is getPath().
func (r *Route) GetPath() string { return r.Path }

// SetPath is setPath().
func (r *Route) SetPath(pattern string) *Route {
	r.init()
	pattern = r.extractInlineDefaultsAndRequirements(pattern)
	// A pattern must start with a slash and must not have multiple slashes at the beginning
	// because the generated path for this route would be confused with a network path, e.g.
	// '//domain.com/path'.
	r.Path = "/" + strings.TrimLeft(strings.TrimSpace(pattern), "/")
	r.compiled = nil
	return r
}

// SetHost is setHost().
func (r *Route) SetHost(pattern string) *Route {
	r.init()
	r.Host = r.extractInlineDefaultsAndRequirements(pattern)
	r.compiled = nil
	return r
}

// SetSchemes is setSchemes(): lower-cased.
func (r *Route) SetSchemes(schemes ...string) *Route {
	r.Schemes = nil
	for _, s := range schemes {
		r.Schemes = append(r.Schemes, strings.ToLower(s))
	}
	r.compiled = nil
	return r
}

// HasScheme is hasScheme().
func (r *Route) HasScheme(scheme string) bool {
	scheme = strings.ToLower(scheme)
	for _, s := range r.Schemes {
		if s == scheme {
			return true
		}
	}
	return false
}

// SetMethods is setMethods(): upper-cased.
func (r *Route) SetMethods(methods ...string) *Route {
	r.Methods = nil
	for _, m := range methods {
		r.Methods = append(r.Methods, strings.ToUpper(m))
	}
	r.compiled = nil
	return r
}

// GetOptions is getOptions().
func (r *Route) GetOptions() *phparray.Array { r.init(); return r.Options }

// SetOptions is setOptions(): compiler_class (Symfony's compiler) and then options.
func (r *Route) SetOptions(options *phparray.Array) *Route {
	r.Options = phparray.Of("compiler_class", SymfonyRouteCompilerClass)
	return r.AddOptions(options)
}

// AddOptions is addOptions().
func (r *Route) AddOptions(options *phparray.Array) *Route {
	r.init()
	for k, v := range options.All() {
		r.Options.Set(k, v)
	}
	r.compiled = nil
	return r
}

// SetOption is setOption().
func (r *Route) SetOption(name string, value any) *Route {
	r.init()
	r.Options.Set(name, value)
	r.compiled = nil
	return r
}

// HasOption is hasOption().
func (r *Route) HasOption(name string) bool { return r.Options.Has(name) }

// GetDefaults is getDefaults().
func (r *Route) GetDefaults() *phparray.Array { r.init(); return r.Defaults }

// SetDefaults is setDefaults().
func (r *Route) SetDefaults(defaults *phparray.Array) *Route {
	r.Defaults = phparray.New()
	return r.AddDefaults(defaults)
}

// AddDefaults is addDefaults().
func (r *Route) AddDefaults(defaults *phparray.Array) *Route {
	r.init()
	localized := r.isLocalized()
	for k, v := range defaults.All() {
		if k == "_locale" && localized {
			continue
		}
		r.Defaults.Set(k, v)
	}
	r.compiled = nil
	return r
}

// GetDefault is getDefault(): nil when unset.
func (r *Route) GetDefault(name string) any { return r.Defaults.Value(name) }

// HasDefault is hasDefault().
func (r *Route) HasDefault(name string) bool { return r.Defaults.Has(name) }

// SetDefault is setDefault().
func (r *Route) SetDefault(name string, value any) *Route {
	r.init()
	if name == "_locale" && r.isLocalized() {
		return r
	}
	r.Defaults.Set(name, value)
	r.compiled = nil
	return r
}

// GetRequirements is getRequirements().
func (r *Route) GetRequirements() *phparray.Array { r.init(); return r.Requirements }

// SetRequirements is setRequirements().
func (r *Route) SetRequirements(requirements *phparray.Array) *Route {
	r.Requirements = phparray.New()
	return r.AddRequirements(requirements)
}

// AddRequirements is addRequirements(). An empty requirement is dropped (PHP throws an
// \InvalidArgumentException).
func (r *Route) AddRequirements(requirements *phparray.Array) *Route {
	r.init()
	localized := r.isLocalized()
	for k, v := range requirements.All() {
		if k == "_locale" && localized {
			continue
		}
		if regex := sanitizeRequirement(phparray.ScalarString(v)); regex != "" {
			r.Requirements.Set(k, regex)
		}
	}
	r.compiled = nil
	return r
}

// HasRequirement is hasRequirement().
func (r *Route) HasRequirement(key string) bool { return r.Requirements.Has(key) }

// SetRequirement is setRequirement(). An empty requirement is ignored (PHP throws an
// \InvalidArgumentException).
func (r *Route) SetRequirement(key, regex string) *Route {
	r.init()
	if key == "_locale" && r.isLocalized() {
		return r
	}
	if regex = sanitizeRequirement(regex); regex != "" {
		r.Requirements.Set(key, regex)
	}
	r.compiled = nil
	return r
}

// SetCondition is setCondition().
func (r *Route) SetCondition(condition string) *Route {
	r.Condition = condition
	r.compiled = nil
	return r
}

func (r *Route) isLocalized() bool {
	if !r.Defaults.Has("_locale") || r.Defaults.Value("_locale") == nil || r.Defaults.Value("_canonical_route") == nil {
		return false
	}
	req, ok := r.Requirements.Get("_locale")
	return ok && phparray.ScalarString(req) == pregQuote(phparray.ScalarString(r.Defaults.Value("_locale")))
}

var inlinePattern = regexp.MustCompile(`\{(!?)([\w\x{80}-\x{10FFFF}]+)(:([\w\x{80}-\x{10FFFF}]+)(\.[\w\x{80}-\x{10FFFF}]+)?)?(<.*?>)?(\?[^\}]*)?\}`)

// extractInlineDefaultsAndRequirements is extractInlineDefaultsAndRequirements().
func (r *Route) extractInlineDefaultsAndRequirements(pattern string) string {
	if !strings.ContainsAny(pattern, "?<:") {
		return pattern
	}
	mapping, _ := r.GetDefault("_route_mapping").(*phparray.Array)
	if mapping == nil {
		mapping = phparray.New()
	}
	pattern = inlinePattern.ReplaceAllStringFunc(pattern, func(s string) string {
		m := inlinePattern.FindStringSubmatch(s)
		if m[7] != "" {
			if m[7] == "?" {
				r.SetDefault(m[2], nil)
			} else {
				r.SetDefault(m[2], m[7][1:])
			}
		}
		if m[6] != "" {
			r.SetRequirement(m[2], m[6][1:len(m[6])-1])
		}
		if m[4] != "" {
			if m[5] != "" {
				mapping.Set(m[2], phparray.List(m[4], m[5][1:]))
			} else {
				mapping.Set(m[2], m[4])
			}
		}
		return "{" + m[1] + m[2] + "}"
	})
	if mapping.Len() > 0 {
		r.SetDefault("_route_mapping", mapping)
	}
	return pattern
}

// Clone is clone $route: the arrays copied, the compiled route dropped.
func (r *Route) Clone() *Route {
	c := *r
	c.Defaults, c.Requirements, c.Options = copyOrNew(r.Defaults), copyOrNew(r.Requirements), copyOrNew(r.Options)
	c.Methods = append([]string(nil), r.Methods...)
	c.Schemes = append([]string(nil), r.Schemes...)
	return &c
}

// Compile is compile(): the compiled route, cached until the route changes. Gopal always uses
// Drupal's RouteCompiler, whatever compiler_class says.
func (r *Route) Compile() (*CompiledRoute, error) {
	if r.compiled != nil {
		return r.compiled, nil
	}
	c, err := CompileRoute(r)
	if err != nil {
		return nil, err
	}
	r.compiled = c
	return c, nil
}

// Equal reports whether two routes are equal as PHPUnit's assertEquals() compares them: the
// same path, host, schemes, methods, defaults, requirements, options and condition. (The
// compiled route is a cache and is ignored.)
func (r *Route) Equal(other *Route) bool {
	if r == nil || other == nil {
		return r == other
	}
	return r.Path == other.Path && r.Host == other.Host && r.Condition == other.Condition &&
		strings.Join(r.Schemes, "\x00") == strings.Join(other.Schemes, "\x00") &&
		strings.Join(r.Methods, "\x00") == strings.Join(other.Methods, "\x00") &&
		phparray.LooseEqual(copyOrNew(r.Defaults), copyOrNew(other.Defaults)) &&
		phparray.LooseEqual(copyOrNew(r.Requirements), copyOrNew(other.Requirements)) &&
		phparray.LooseEqual(copyOrNew(r.Options), copyOrNew(other.Options))
}

// String describes the route for test failure messages.
func (r *Route) String() string {
	if r == nil {
		return "<nil route>"
	}
	return fmt.Sprintf("Route(%s methods=%v defaults=%s requirements=%s options=%s)", r.Path, r.Methods, r.Defaults, r.Requirements, r.Options)
}
