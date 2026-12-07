package routing

import (
	"context"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Filter is Drupal\Core\Routing\FilterInterface: it narrows the candidate routes for a
// request, and fails when none is left. It may change and return collection.
type Filter interface {
	Filter(ctx context.Context, collection *RouteCollection, request *Request) (*RouteCollection, error)
}

// splitFormats is array_filter(explode('|', $value)).
func splitFormats(value string) []string {
	var out []string
	for _, f := range strings.Split(value, "|") {
		if f != "" && f != "0" {
			out = append(out, f)
		}
	}
	return out
}

// MethodFilter is Drupal\Core\Routing\MethodFilter: routes that do not allow the request's
// method are removed.
type MethodFilter struct{}

// Filter is filter().
func (MethodFilter) Filter(_ context.Context, collection *RouteCollection, request *Request) (*RouteCollection, error) {
	method := request.GetMethod()
	var allSupported []string
	for name, route := range collection.All() {
		supported := slices.Clone(route.Methods)
		// A route not restricted to specific methods allows any method. If this is the case,
		// we'll also have at least one route left in the collection, hence we don't need to
		// calculate the set of all supported methods.
		if len(supported) == 0 {
			continue
		}
		// If the GET method is allowed we also need to allow the HEAD method since HEAD is a
		// GET method that doesn't return the body.
		if slices.Contains(supported, "GET") {
			supported = append(supported, "HEAD")
		}
		if !slices.Contains(supported, method) {
			allSupported = append(allSupported, supported...)
			collection.Remove(name)
		}
	}
	if collection.Count() > 0 {
		return collection, nil
	}
	return nil, &MethodNotAllowedError{Allowed: unique(allSupported)}
}

func unique(values []string) []string {
	var out []string
	for _, v := range values {
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// RequestFormatRouteFilter is Drupal\Core\Routing\RequestFormatRouteFilter: routes that do
// not support the request's format are removed; routes without a _format requirement go
// last.
type RequestFormatRouteFilter struct{}

// Filter is filter(). The 406 error's Link header lists the URLs of the available formats;
// it needs the unrouted URL assembler of the Services in ctx (without one it is left out).
func (RequestFormatRouteFilter) Filter(ctx context.Context, collection *RouteCollection, request *Request) (*RouteCollection, error) {
	// Determine the request format.
	defaultFormat := defaultFormat(collection)
	// If the request does not specify a format then use the default.
	format, ok := request.RequestFormat()
	if !ok {
		format = defaultFormat
		request.SetRequestFormat(defaultFormat)
	}
	result := NewRouteCollection()
	var without []string
	for name, route := range collection.All() {
		f, has := route.Requirement("_format")
		if !has {
			without = append(without, name)
			continue
		}
		// If the route has no _format specification, we move it to the end. If it does, then
		// no match means the route is removed entirely.
		if supported := splitFormats(f); len(supported) > 0 && slices.Contains(supported, format) {
			result.Add(name, route)
		}
	}
	for _, name := range without {
		result.Add(name, collection.Get(name))
	}
	if result.Count() > 0 {
		return result, nil
	}
	// We do not return ErrNotFound here because we don't want to return a 404 status code,
	// but rather a 406.
	available := availableFormats(collection)
	notAcceptable := &HTTPException{Status: ErrNotAcceptable.Status,
		Message: "No route found for the specified format. Supported formats: " + strings.Join(available, ", ") + "."}
	if len(available) > 0 && ServicesFrom(ctx).UnroutedURLAssembler != nil {
		var links []string
		for _, f := range available {
			u, err := FromURI(ctx, request.GetURI(), phparray.Of("query", phparray.Of("_format", f)))
			if err != nil {
				return nil, err
			}
			generated, err := u.ToGeneratedURL(ctx)
			if err != nil {
				return nil, err
			}
			links = append(links, "<"+generated.GeneratedURL()+`>; rel="alternate"; type="`+request.GetMimeType(f)+`"`)
		}
		notAcceptable.Headers = map[string]string{"Link": strings.Join(links, ", ")}
	}
	return nil, notAcceptable
}

// defaultFormat is getDefaultFormat(): 'html' unless ALL routes require the same format.
func defaultFormat(collection *RouteCollection) string {
	if formats := availableFormats(collection); len(formats) == 1 {
		return formats[0]
	}
	return "html"
}

// availableFormats is getAvailableFormats(). Routes without a '_format' requirement are
// assumed to require HTML.
func availableFormats(collection *RouteCollection) []string {
	var all []string
	for _, route := range collection.All() {
		if f, ok := route.Requirement("_format"); ok {
			all = append(all, strings.Split(f, "|")...)
		} else {
			all = append(all, "html")
		}
	}
	return unique(slices.DeleteFunc(all, func(s string) bool { return s == "" || s == "0" }))
}

// ContentTypeHeaderMatcher is Drupal\Core\Routing\ContentTypeHeaderMatcher: on requests that
// carry content, routes whose _content_type_format does not allow the Content-Type are
// removed, and routes without one go last.
type ContentTypeHeaderMatcher struct{}

// Filter is filter().
func (ContentTypeHeaderMatcher) Filter(_ context.Context, collection *RouteCollection, request *Request) (*RouteCollection, error) {
	// The Content-type header does not make sense on GET or DELETE requests, because they do
	// not carry any content. Nothing to filter in this case. Same for all other safe methods.
	if request.IsMethodSafe() || request.IsMethod("DELETE") {
		return collection, nil
	}
	format := request.GetContentTypeFormat()
	for name, route := range collection.All() {
		f, _ := route.Requirement("_content_type_format")
		supported := splitFormats(f)
		if len(supported) == 0 {
			// No restriction on the route, so we move the route to the end of the collection
			// by re-adding it. That way generic routes sink down in the list and exact
			// matching routes stay on top.
			collection.Add(name, route)
		} else if !slices.Contains(supported, format) {
			collection.Remove(name)
		}
	}
	if collection.Count() > 0 {
		return collection, nil
	}
	// We do not return ErrNotFound here because we don't want to return a 404 status code,
	// but rather a 415.
	if request.Header("Content-Type") == "" {
		return nil, &HTTPException{Status: ErrUnsupportedMediaType.Status, Message: `No "Content-Type" request header specified`}
	}
	return nil, &HTTPException{Status: ErrUnsupportedMediaType.Status, Message: `No route found that matches "Content-Type: ` + request.Header("Content-Type") + `"`}
}
