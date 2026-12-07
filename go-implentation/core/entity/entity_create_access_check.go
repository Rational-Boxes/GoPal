package entity

import (
	"context"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// EntityCreateAccessCheck is Drupal\Core\Entity\EntityCreateAccessCheck, the
// _entity_create_access access check ('entity_type:bundle', the bundle possibly holding
// {placeholders} for raw route parameters).
type EntityCreateAccessCheck struct {
	entityTypeManager EntityTypeManagerInterface
	// RequirementsKey is $requirementsKey.
	RequirementsKey string
}

// NewEntityCreateAccessCheck is new EntityCreateAccessCheck($entity_type_manager).
func NewEntityCreateAccessCheck(m EntityTypeManagerInterface) *EntityCreateAccessCheck {
	return &EntityCreateAccessCheck{entityTypeManager: m, RequirementsKey: "_entity_create_access"}
}

// Access is the access check service's access(), reading the route, route match and
// account from the resolved arguments.
func (c *EntityCreateAccessCheck) Access(ctx context.Context, args *access.Arguments) (access.Result, error) {
	var rm AccessRouteMatch
	if args.RouteMatch != nil {
		rm = args.RouteMatch
	}
	return c.AccessRoute(ctx, args.Route, rm, args.Account)
}

// AccessRoute is access($route, $route_match, $account).
func (c *EntityCreateAccessCheck) AccessRoute(ctx context.Context, route access.Route, routeMatch AccessRouteMatch, account sdk.Account) (access.Result, error) {
	parts := strings.Split(phparray.ScalarString(route.GetRequirements().Value(c.RequirementsKey))+":", ":")
	entityType, bundle := parts[0], parts[1]

	// The bundle argument can contain request argument placeholders like {name}, loop over
	// the raw variables and attempt to replace them in the bundle name. If a placeholder
	// does not exist, it won't get replaced.
	if phparray.ToBool(bundle) && strings.Contains(bundle, "{") {
		if routeMatch != nil && routeMatch.RawParameters() != nil {
			for name, value := range routeMatch.RawParameters().All() {
				bundle = strings.ReplaceAll(bundle, "{"+phparray.ScalarString(name)+"}", phparray.ScalarString(value))
			}
		}
		// If we were unable to replace all placeholders, deny access.
		if strings.Contains(bundle, "{") {
			return access.Neutral(fmt.Sprintf("Could not find '%s' request argument, therefore cannot check create access.", bundle)), nil
		}
	}
	h, err := c.entityTypeManager.AccessControlHandler(entityType)
	if err != nil {
		return nil, err
	}
	return h.CreateAccess(ctx, bundle, account, phparray.New())
}
