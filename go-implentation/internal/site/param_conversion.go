package site

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/enhancer"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/paramconverter"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// This file is the container wiring of route parameter conversion: the paramconverter
// services (paramconverter.entity, the only one with an entity type Gopal stores: user),
// paramconverter_manager, route_enhancer.param_conversion (ParamConversionEnhancer) and the
// route options EntityResolverManager adds when the router is rebuilt.
//
// The Entity API is being ported in core/entity; until the site uses it, the converter
// reaches the user module's storage through userEntityTypeManager and userEntityRepository,
// which implement only the small interfaces the converter declares.

// paramConverterEntity is the paramconverter.entity service ID.
const paramConverterEntity = "paramconverter.entity"

// buildParamConversion is paramconverter_manager with its converters, its
// setRouteParameterConverters() over the routes, and the enhancer.
func (s *Site) buildParamConversion() {
	types := userEntityTypeManager{}
	repository := userEntityRepository{site: s}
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
func setEntityRouteOptions(route *routing.Route, types userEntityTypeManager) {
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
func setParametersFromEntityInformation(route *routing.Route, types userEntityTypeManager) {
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

// userEntityTypeManager is entity_type.manager as the converters see it: the user entity
// type, Gopal's only stored entity type.
type userEntityTypeManager struct{}

// HasDefinition is hasDefinition().
func (userEntityTypeManager) HasDefinition(entityTypeID string) bool { return entityTypeID == "user" }

// Storage is getStorage(): user has no revisions, so there is nothing to load.
func (userEntityTypeManager) Storage(entityTypeID string) (paramconverter.EntityStorage, error) {
	return nil, fmt.Errorf(`site: the "%s" entity type does not exist or has no revisions`, entityTypeID)
}

// userEntityRepository is entity.repository for the user entity type, over the user
// module's storage. Users are not translatable or revisionable: the canonical and active
// entities are the stored account.
type userEntityRepository struct{ site *Site }

// errUnknownEntityType is PluginNotFoundException for an entity type Gopal does not store.
var errUnknownEntityType = errors.New("site: unknown entity type")

// Canonical is getCanonical(): the loaded entity, or nil.
func (r userEntityRepository) Canonical(ctx context.Context, entityTypeID string, entityID any, _ *phparray.Array) (any, error) {
	return r.load(ctx, entityTypeID, entityID)
}

// Active is getActive().
func (r userEntityRepository) Active(ctx context.Context, entityTypeID string, entityID any) (any, error) {
	return r.load(ctx, entityTypeID, entityID)
}

// TranslationFromContext is getTranslationFromContext(): users have one translation.
func (r userEntityRepository) TranslationFromContext(_ context.Context, entity paramconverter.Entity, _ *phparray.Array) (any, error) {
	return entity, nil
}

// load is the user storage's load(): an ID that is not an integer is no entity
// (SqlContentEntityStorage::cleanIds()).
func (r userEntityRepository) load(ctx context.Context, entityTypeID string, entityID any) (any, error) {
	if entityTypeID != "user" {
		return nil, fmt.Errorf(`%w: "%s"`, errUnknownEntityType, entityTypeID)
	}
	if r.site.Users == nil {
		return nil, nil
	}
	uid, err := strconv.ParseInt(phparray.ScalarString(entityID), 10, 64)
	if err != nil {
		return nil, nil
	}
	account, err := r.site.Users.Load(ctx, uid)
	if err != nil || account == nil {
		// A nil *user.Account must be a nil interface: NULL.
		return nil, err
	}
	return account, nil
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
