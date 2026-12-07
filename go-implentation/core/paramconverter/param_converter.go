package paramconverter

import (
	"context"
	"errors"
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// ParamConverter is Drupal\Core\ParamConverter\ParamConverterInterface.
type ParamConverter interface {
	// Convert is convert($value, $definition, $name, $defaults): the converted value, or nil
	// when the value could not be converted.
	Convert(ctx context.Context, value any, definition *phparray.Array, name string, defaults *phparray.Array) (any, error)
	// Applies is applies($definition, $name, $route).
	Applies(definition *phparray.Array, name string, route *routing.Route) bool
}

// Manager is Drupal\Core\ParamConverter\ParamConverterManagerInterface.
type Manager interface {
	// SetRouteParameterConverters is setRouteParameterConverters().
	SetRouteParameterConverters(routes *routing.RouteCollection)
	// Converter is getConverter().
	Converter(name string) (ParamConverter, error)
	// Convert is convert($defaults): defaults with their parameters converted.
	Convert(ctx context.Context, defaults *phparray.Array) (*phparray.Array, error)
}

// ErrParamNotConverted matches a *ParamNotConvertedError with errors.Is.
var ErrParamNotConverted = errors.New("ParamNotConvertedException")

// ErrInvalidArgument is PHP's \InvalidArgumentException.
var ErrInvalidArgument = errors.New("InvalidArgumentException")

// ParamNotConvertedError is Drupal\Core\ParamConverter\ParamNotConvertedException.
type ParamNotConvertedError struct {
	Message       string
	RouteName     string
	RawParameters *phparray.Array
}

func (e *ParamNotConvertedError) Error() string { return e.Message }

// Is makes errors.Is(err, ErrParamNotConverted) true.
func (e *ParamNotConvertedError) Is(target error) bool { return target == ErrParamNotConverted }

// Factory is one entry of a service locator: a converter's service ID and the function that
// instantiates it.
type Factory struct {
	ID  string
	New func() ParamConverter
}

// ServiceLocator is Symfony's ServiceLocator of the paramconverter services: converters are
// instantiated only when asked for.
type ServiceLocator struct {
	factories []Factory
}

// NewServiceLocator is new ServiceLocator([$id => $factory, …]).
func NewServiceLocator(factories ...Factory) *ServiceLocator {
	return &ServiceLocator{factories: factories}
}

// Has is has().
func (l *ServiceLocator) Has(id string) bool {
	for _, f := range l.factories {
		if f.ID == id {
			return true
		}
	}
	return false
}

// Get is get(): nil when there is no such service.
func (l *ServiceLocator) Get(id string) ParamConverter {
	for _, f := range l.factories {
		if f.ID == id {
			return f.New()
		}
	}
	return nil
}

// ParamConverterManager is Drupal\Core\ParamConverter\ParamConverterManager.
type ParamConverterManager struct {
	converters *ServiceLocator
}

var _ Manager = (*ParamConverterManager)(nil)

// NewParamConverterManager is new ParamConverterManager($converters).
func NewParamConverterManager(converters *ServiceLocator) *ParamConverterManager {
	if converters == nil {
		converters = NewServiceLocator()
	}
	return &ParamConverterManager{converters: converters}
}

// Converter is getConverter().
func (m *ParamConverterManager) Converter(name string) (ParamConverter, error) {
	if m.converters.Has(name) {
		return m.converters.Get(name), nil
	}
	return nil, fmt.Errorf("%w: No converter has been registered for %s", ErrInvalidArgument, name)
}

// SetRouteParameterConverters is setRouteParameterConverters(): each parameter without a
// converter gets the first converter that applies to it.
func (m *ParamConverterManager) SetRouteParameterConverters(routes *routing.RouteCollection) {
	for _, route := range routes.All() {
		parameters, _ := route.Option("parameters").(*phparray.Array)
		if parameters.Len() == 0 {
			// Continue with the next route if no parameters have been defined.
			continue
		}
		parameters = parameters.Copy()
		// Loop over all defined parameters and look up the right converter.
		for name, v := range parameters.All() {
			definition, _ := v.(*phparray.Array)
			if definition == nil {
				definition = phparray.New()
			}
			if c, ok := definition.Get("converter"); ok && c != nil {
				// Skip parameters that already have a manually set converter.
				continue
			}
			for _, f := range m.converters.factories {
				if f.New().Applies(definition, phparray.ScalarString(name), route) {
					definition.Set("converter", f.ID)
					break
				}
			}
			parameters.Set(name, definition)
		}
		// Override the parameters array.
		route.SetOption("parameters", parameters)
	}
}

// Convert is convert().
func (m *ParamConverterManager) Convert(ctx context.Context, defaults *phparray.Array) (*phparray.Array, error) {
	route, _ := defaults.Value(routing.RouteObjectAttribute).(*routing.Route)
	// Skip this enhancer if there are no parameter definitions.
	var parameters *phparray.Array
	if route != nil {
		parameters, _ = route.Option("parameters").(*phparray.Array)
	}
	if parameters.Len() == 0 {
		return defaults, nil
	}
	defaults = defaults.Copy()
	// Invoke the registered converter for each parameter.
	for k, v := range parameters.All() {
		name := phparray.ScalarString(k)
		if defaults.Value(k) == nil {
			// Do not try to convert anything that is already set to NULL.
			continue
		}
		definition, _ := v.(*phparray.Array)
		converterName := definition.Value("converter")
		if converterName == nil {
			// Continue if no converter has been specified.
			continue
		}
		// If a converter returns NULL it means that the parameter could not be converted.
		value := defaults.Value(k)
		converter, err := m.Converter(phparray.ScalarString(converterName))
		if err != nil {
			return nil, err
		}
		converted, err := converter.Convert(ctx, value, definition, name, defaults)
		if err != nil {
			return nil, err
		}
		defaults.Set(k, converted)
		if converted == nil {
			routeName := phparray.ScalarString(defaults.Value(routing.RouteNameAttribute))
			return nil, &ParamNotConvertedError{
				Message:       fmt.Sprintf(`The "%s" parameter was not converted for the path "%s" (route name: "%s")`, name, route.GetPath(), routeName),
				RouteName:     routeName,
				RawParameters: phparray.Of(k, value),
			}
		}
	}
	return defaults, nil
}
