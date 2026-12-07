package entity

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// AccessRouteMatch is the part of RouteMatchInterface the entity access checks read
// (*access.RouteMatch implements it).
type AccessRouteMatch interface {
	Parameters() *phparray.Array
	RawParameters() *phparray.Array
}

// EntityAccessCheck is Drupal\Core\Entity\EntityAccessCheck, the _entity_access access
// check: the requirement is 'slug.operation', and when the route parameter named by the
// slug is an entity its own access() decides.
type EntityAccessCheck struct{}

// Access is the access check service's access(), reading the route, route match and
// account from the resolved arguments.
func (c EntityAccessCheck) Access(ctx context.Context, args *access.Arguments) (access.Result, error) {
	var rm AccessRouteMatch
	if args.RouteMatch != nil {
		rm = args.RouteMatch
	}
	return c.AccessRoute(ctx, args.Route, rm, args.Account)
}

// AccessRoute is access($route, $route_match, $account).
func (EntityAccessCheck) AccessRoute(ctx context.Context, route access.Route, routeMatch AccessRouteMatch, account sdk.Account) (access.Result, error) {
	// Split the entity type and the operation.
	req := phparray.ScalarString(route.GetRequirements().Value("_entity_access"))
	// adapt: PHP's explode() leaves $operation NULL (with a warning) when there is no ".".
	entityType, operation, _ := strings.Cut(req, ".")
	operation, _, _ = strings.Cut(operation, ".")
	// If $entity_type parameter is a valid entity, call its own access check.
	if routeMatch != nil {
		parameters := routeMatch.Parameters()
		if parameters != nil && parameters.Has(entityType) {
			if e, ok := parameters.Value(entityType).(EntityInterface); ok {
				return e.Access(ctx, operation, account)
			}
		}
	}
	// No opinion, so other access checks should decide if access should be allowed or not.
	return access.Neutral(), nil
}
