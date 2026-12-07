package site

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/enhancer"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/paramconverter"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// This file is the container wiring of route parameter conversion: the paramconverter
// services (paramconverter.entity, the only one with an entity type Gopal stores: user),
// paramconverter_manager, route_enhancer.param_conversion (ParamConversionEnhancer) and the
// route options EntityResolverManager adds when the router is rebuilt.
//
// The converter reaches entity_type.manager and entity.repository (entity.go) through
// entityTypeManager and entityRepository, which give them the converters' interfaces.

// paramConverterEntity is the paramconverter.entity service ID.
const paramConverterEntity = "paramconverter.entity"

// buildParamConversion is paramconverter_manager with its converters, its
// setRouteParameterConverters() over the routes, and the enhancer.
func (s *Site) buildParamConversion() {
	types := entityTypeManager{e: s.entities}
	repository := entityRepository{e: s.entities}
	manager := paramconverter.NewParamConverterManager(paramconverter.NewServiceLocator(
		paramconverter.Factory{ID: paramConverterEntity, New: func() paramconverter.ParamConverter {
			return paramconverter.NewEntityConverter(types, repository)
		}},
	))
	routes := s.Router.RoutesByNames(nil)
	for _, route := range routes.All() {
		setEntityRouteOptions(route, types)
	}
	manager.SetRouteParameterConverters(routes)
	s.paramConverters = manager
	s.paramConversion = enhancer.NewParamConversionEnhancer(manager)
}

// controllerEntityParameters stands for EntityResolverManager::setParametersFromReflection():
// the entity-typed arguments of the ported modules' controllers (UserInterface $user), which
// PHP finds by reflection.
var controllerEntityParameters = map[string]map[string]string{
	`Drupal\user\Controller\UserController::confirmCancel`: {"user": "user"},
}

// setEntityRouteOptions is EntityResolverManager::setRouteOptions(): the parameters option
// of a route whose controller takes entities, or whose _entity_view/_entity_form names an
// entity type that is a path parameter.
func setEntityRouteOptions(route *routing.Route, types entityTypeManager) {
	if params, ok := controllerEntityParameters[strings.TrimPrefix(route.Default("_controller"), `\`)]; ok {
		definitions := routeParameters(route)
		for name, entityType := range params {
			if !strings.Contains(route.GetPath(), "{"+name+"}") {
				continue
			}
			d := parameterDefinition(definitions, name)
			if !d.Has("type") {
				d.Set("type", "entity:"+entityType)
			}
		}
		if definitions.Len() > 0 {
			route.SetOption("parameters", definitions)
		}
		return
	}
	setParametersFromEntityInformation(route, types)
}

// setParametersFromEntityInformation is setParametersFromEntityInformation().
func setParametersFromEntityInformation(route *routing.Route, types entityTypeManager) {
	var entityType string
	if v := route.Default("_entity_view"); v != "" {
		entityType, _, _ = strings.Cut(v, ".")
	} else if f := route.Default("_entity_form"); f != "" {
		entityType, _, _ = strings.Cut(f, ".")
	}
	// Do not add parameter information if the route does not declare a parameter in the
	// first place. This is the case for add forms, for example.
	if entityType == "" || !types.HasDefinition(entityType) || !strings.Contains(route.GetPath(), "{"+entityType+"}") {
		return
	}
	definitions := routeParameters(route)
	// First try to figure out whether there is already a parameter upcasting the same
	// entity type already.
	for _, info := range definitions.Values() {
		i, _ := info.(*phparray.Array)
		if t := phparray.ScalarString(i.Value("type")); strings.HasPrefix(t, "entity:") && strings.TrimPrefix(t, "entity:") == entityType {
			return
		}
	}
	d := parameterDefinition(definitions, entityType)
	if !d.Has("type") {
		d.Set("type", "entity:"+entityType)
	}
	route.SetOption("parameters", definitions)
}

// routeParameters is a copy of the route's parameters option ($route->getOption('parameters') ?: []).
func routeParameters(route *routing.Route) *phparray.Array {
	if p, ok := route.Option("parameters").(*phparray.Array); ok {
		return p.Copy()
	}
	return phparray.New()
}

// parameterDefinition is $parameter_definitions[$name], created when missing.
func parameterDefinition(definitions *phparray.Array, name string) *phparray.Array {
	d, ok := definitions.Value(name).(*phparray.Array)
	if !ok {
		d = phparray.New()
	} else {
		d = d.Copy()
	}
	definitions.Set(name, d)
	return d
}

// entityTypeManager is entity_type.manager as the converters see it.
type entityTypeManager struct{ e *entityServices }

// HasDefinition is hasDefinition().
func (m entityTypeManager) HasDefinition(entityTypeID string) bool {
	if m.e == nil {
		for _, et := range hostEntityTypes() {
			if et.ID() == entityTypeID {
				return true
			}
		}
		return false
	}
	return m.e.Types.HasDefinition(entityTypeID)
}

// Storage is getStorage().
func (m entityTypeManager) Storage(entityTypeID string) (paramconverter.EntityStorage, error) {
	if m.e == nil {
		return nil, fmt.Errorf(`%w: "%s"`, errUnknownEntityType, entityTypeID)
	}
	storage, err := m.e.Types.Storage(entityTypeID)
	if err != nil {
		return nil, err
	}
	r, ok := storage.(interface {
		LoadRevision(ctx context.Context, revisionID any) (entity.EntityInterface, error)
	})
	if !ok {
		return nil, fmt.Errorf(`site: the "%s" storage cannot load revisions`, entityTypeID)
	}
	return revisionLoader{r.LoadRevision}, nil
}

type revisionLoader struct {
	load func(ctx context.Context, revisionID any) (entity.EntityInterface, error)
}

// LoadRevision is loadRevision(): nil is NULL.
func (l revisionLoader) LoadRevision(ctx context.Context, revisionID any) (any, error) {
	e, err := l.load(ctx, revisionID)
	if err != nil || e == nil {
		return nil, err
	}
	return e, nil
}

// entityRepository is entity.repository as the converters see it.
type entityRepository struct{ e *entityServices }

// errUnknownEntityType is PluginNotFoundException for an entity type Gopal does not have.
var errUnknownEntityType = errors.New("site: unknown entity type")

func (r entityRepository) repository() *entity.EntityRepository {
	repo, _ := r.e.Services.Extra["entity.repository"].(*entity.EntityRepository)
	return repo
}

// Canonical is getCanonical(): the loaded entity, or nil.
func (r entityRepository) Canonical(ctx context.Context, entityTypeID string, entityID any, contexts *phparray.Array) (any, error) {
	if r.e == nil {
		return nil, nil
	}
	e, err := r.repository().Canonical(ctx, entityTypeID, entityID, contexts)
	if err != nil || e == nil {
		// A nil entity must be a nil interface: NULL.
		return nil, err
	}
	return e, nil
}

// Active is getActive().
func (r entityRepository) Active(ctx context.Context, entityTypeID string, entityID any) (any, error) {
	if r.e == nil {
		return nil, nil
	}
	e, err := r.repository().Active(ctx, entityTypeID, entityID, nil)
	if err != nil || e == nil {
		return nil, err
	}
	return e, nil
}

// TranslationFromContext is getTranslationFromContext().
func (r entityRepository) TranslationFromContext(_ context.Context, e paramconverter.Entity, contexts *phparray.Array) (any, error) {
	ent, ok := e.(entity.EntityInterface)
	if !ok || r.e == nil {
		return e, nil
	}
	t, err := r.repository().TranslationFromContext(ent, "", contexts)
	if err != nil || t == nil {
		return nil, err
	}
	return t, nil
}

// accessParamConverter is paramconverter_manager as the access manager uses it:
// ParamNotConvertedException also matches access.ErrParamNotConverted.
type accessParamConverter struct{ manager paramconverter.Manager }

// Convert is convert().
func (a accessParamConverter) Convert(ctx context.Context, defaults *phparray.Array) (*phparray.Array, error) {
	converted, err := a.manager.Convert(ctx, defaults)
	if errors.Is(err, paramconverter.ErrParamNotConverted) {
		return nil, fmt.Errorf("%w: %w", access.ErrParamNotConverted, err)
	}
	return converted, err
}
