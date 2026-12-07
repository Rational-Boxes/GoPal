package enhancer

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/paramconverter"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// ParamConversionEnhancer is Drupal\Core\Routing\Enhancer\ParamConversionEnhancer: it keeps
// the raw route parameters in _raw_variables and converts the parameters.
type ParamConversionEnhancer struct {
	paramConverterManager paramconverter.Manager
}

var _ routing.Enhancer = (*ParamConversionEnhancer)(nil)

// NewParamConversionEnhancer is new ParamConversionEnhancer($param_converter_manager).
func NewParamConversionEnhancer(m paramconverter.Manager) *ParamConversionEnhancer {
	return &ParamConversionEnhancer{paramConverterManager: m}
}

// Enhance is enhance(): the conversion runs once per request.
func (e *ParamConversionEnhancer) Enhance(ctx context.Context, defaults *phparray.Array, request *routing.Request) (*phparray.Array, error) {
	if defaults.Value(routing.RawVariablesAttribute) != nil {
		return defaults, nil
	}
	defaults = defaults.Copy()
	raw, err := copyRawVariables(defaults)
	if err != nil {
		return nil, err
	}
	defaults.Set(routing.RawVariablesAttribute, raw)
	return e.paramConverterManager.Convert(ctx, defaults)
}

// copyRawVariables is copyRawVariables(): the route's variables and the defaults not
// starting with "_", copied (an InputBag's all()).
func copyRawVariables(defaults *phparray.Array) (*phparray.Array, error) {
	route, _ := defaults.Value(routing.RouteObjectAttribute).(*routing.Route)
	raw := phparray.New()
	if route == nil {
		return raw, nil
	}
	compiled, err := route.Compile()
	if err != nil {
		return nil, err
	}
	variables := map[string]bool{}
	for _, v := range compiled.GetVariables() {
		variables[v] = true
	}
	// adapt: PHP copies by value to break references between defaults; Go has no references
	// inside arrays, so copying the values is enough.
	for k, v := range defaults.All() {
		if variables[phparray.ScalarString(k)] {
			raw.Set(k, v)
		}
	}
	// Route defaults that do not start with a leading "_" are also parameters, even if they
	// are not included in path or host patterns.
	for k, v := range route.GetDefaults().All() {
		if raw.Value(k) == nil && !strings.HasPrefix(phparray.ScalarString(k), "_") {
			raw.Set(k, v)
		}
	}
	return raw, nil
}

// OnException is onException(): a parameter that could not be converted is a 404.
func (e *ParamConversionEnhancer) OnException(err error) error {
	var p *paramconverter.ParamNotConvertedError
	if errors.As(err, &p) {
		return &routing.HTTPException{Status: http.StatusNotFound, Message: p.Message}
	}
	return err
}

// EntityRevisionRouteEnhancer is Drupal\Core\Routing\Enhancer\EntityRevisionRouteEnhancer:
// for a route with an entity_revision parameter, _entity_revision is that parameter.
type EntityRevisionRouteEnhancer struct{}

var _ routing.Enhancer = EntityRevisionRouteEnhancer{}

// applies is applies(): whether there is any entity revision parameter.
func (EntityRevisionRouteEnhancer) applies(route *routing.Route) bool {
	parameters, _ := route.Option("parameters").(*phparray.Array)
	for _, info := range parameters.Values() {
		if i, ok := info.(*phparray.Array); ok {
			if t, ok := i.Get("type"); ok && t != nil && strings.HasPrefix(phparray.ScalarString(t), "entity_revision:") {
				return true
			}
		}
	}
	return false
}

// Enhance is enhance().
func (e EntityRevisionRouteEnhancer) Enhance(_ context.Context, defaults *phparray.Array, _ *routing.Request) (*phparray.Array, error) {
	route, _ := defaults.Value(routing.RouteObjectAttribute).(*routing.Route)
	if route == nil || !e.applies(route) {
		return defaults, nil
	}
	parameters, _ := route.Option("parameters").(*phparray.Array)
	defaults = defaults.Copy()
	for name, details := range parameters.All() {
		d, _ := details.(*phparray.Array)
		if t := d.Value("type"); phparray.ToBool(t) && strings.Contains(phparray.ScalarString(t), "entity_revision:") {
			defaults.Set("_entity_revision", defaults.Value(name))
			break
		}
	}
	return defaults, nil
}
