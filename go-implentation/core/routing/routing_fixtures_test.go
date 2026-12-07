package routing_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// This file ports Drupal\Tests\Core\Routing\RoutingFixtures (the parts unit tests use) and
// the test module class Drupal\accept_header_routing_test\Routing\AcceptHeaderMatcher.

// staticSampleRouteCollection is RoutingFixtures::staticSampleRouteCollection(): routes as a
// routing.yml file gives them.
func staticSampleRouteCollection() *phparray.Array {
	routes := phparray.New()
	routes.Set("route_a", phparray.Of("path", "/path/one", "methods", phparray.List("GET")))
	routes.Set("route_b", phparray.Of("path", "/path/one", "methods", phparray.List("PUT")))
	routes.Set("route_c", phparray.Of("path", "/path/two", "methods", phparray.List("GET"),
		"requirements", phparray.Of("_format", "json")))
	routes.Set("route_d", phparray.Of("path", "/path/three"))
	routes.Set("route_e", phparray.Of("path", "/path/two", "methods", phparray.List("GET", "HEAD"),
		"requirements", phparray.Of("_format", "html")))
	return routes
}

// sampleRouteCollection is RoutingFixtures::sampleRouteCollection().
func sampleRouteCollection() *routing.RouteCollection {
	collection := routing.NewRouteCollection()
	collection.Add("route_a", routing.NewRoute("path/one").SetMethods("GET"))
	collection.Add("route_b", routing.NewRoute("path/one").SetMethods("PUT"))
	collection.Add("route_c", routing.NewRoute("path/two").SetMethods("GET").SetRequirement("_format", "json"))
	collection.Add("route_d", routing.NewRoute("path/three"))
	collection.Add("route_e", routing.NewRoute("path/two").SetMethods("GET", "HEAD").SetRequirement("_format", "html"))
	return collection
}

// contentRouteCollection is RoutingFixtures::contentRouteCollection().
func contentRouteCollection() *routing.RouteCollection {
	collection := routing.NewRouteCollection()
	collection.Add("route_f", routing.NewRoute("path/three").SetMethods("POST").SetRequirement("_content_type_format", "json"))
	collection.Add("route_g", routing.NewRoute("path/three").SetMethods("PATCH").SetRequirement("_content_type_format", "xml"))
	return collection
}

// mustCreateRequest is Request::create() for URIs that are valid.
func mustCreateRequest(t *testing.T, uri, method string, parameters *phparray.Array) *routing.Request {
	t.Helper()
	r, err := routing.CreateRequest(uri, method, parameters)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// acceptHeaderMatcher is Drupal\accept_header_routing_test\Routing\AcceptHeaderMatcher, a test
// module's route filter.
type acceptHeaderMatcher struct{}

func (acceptHeaderMatcher) Filter(_ context.Context, collection *routing.RouteCollection, request *routing.Request) (*routing.RouteCollection, error) {
	// Generates a list of Symfony formats matching the acceptable MIME types.
	acceptableMimeTypes := request.GetAcceptableContentTypes()
	var acceptableFormats []string
	for _, m := range acceptableMimeTypes {
		if f := request.GetFormat(m); f != "" {
			acceptableFormats = append(acceptableFormats, f)
		}
	}
	primaryFormat := request.GetRequestFormat("html")
	for name, route := range collection.All() {
		// _format could be a |-delimited list of supported formats.
		f, _ := route.Requirement("_format")
		var supportedFormats []string
		for _, s := range strings.Split(f, "|") {
			if s != "" {
				supportedFormats = append(supportedFormats, s)
			}
		}
		switch {
		case len(supportedFormats) == 0:
			// No format restriction on the route, so it always matches. Move it to the end of
			// the collection by re-adding it.
			collection.Add(name, route)
		case slices.Contains(supportedFormats, primaryFormat):
			// Perfect match, which will get a higher priority by leaving the route on top of
			// the list.
		case slices.Contains(acceptableMimeTypes, "*/*") || slices.ContainsFunc(acceptableFormats, func(s string) bool { return slices.Contains(supportedFormats, s) }):
			// The route partially matches: move it to the end of the list.
			collection.Add(name, route)
		default:
			// Remove the route if it does not match at all.
			collection.Remove(name)
		}
	}
	if collection.Count() > 0 {
		return collection, nil
	}
	// A 406, not a 404.
	return nil, &routing.HTTPException{Status: 406, Message: "No route found for the specified formats " + strings.Join(acceptableMimeTypes, " ")}
}
