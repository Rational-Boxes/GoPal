package routing

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// ErrRouteNotFound is RouteNotFoundException.
var ErrRouteNotFound = errors.New("routing: route not found")

// ErrMissingMandatoryParameters is MissingMandatoryParametersException.
var ErrMissingMandatoryParameters = errors.New("routing: missing mandatory parameters")

// ErrInvalidParameter is InvalidParameterException.
var ErrInvalidParameter = errors.New("routing: invalid parameter")

// RouteProvider is the part of RouteProviderInterface the URL generator uses:
// getRouteByName(), nil when there is no such route. *Router is one.
type RouteProvider interface {
	Route(name string) *Route
}

// URLGenerator is Drupal\Core\Routing\UrlGenerator: routes to URLs through the outbound route
// processors (which may change the parameters) and path processors (path aliases and the
// like), with cacheability collected in a GeneratedURL.
//
// UrlHelper::setAllowedProtocols() is not called: Gopal keeps the allowed protocols per site.
type URLGenerator struct {
	Provider       RouteProvider
	PathProcessor  OutboundPathProcessor
	RouteProcessor OutboundRouteProcessor

	context *RequestContext
}

var _ render.URLGenerator = (*URLGenerator)(nil)

// NewURLGenerator is new UrlGenerator(): the route provider and the outbound path and route
// processors (either may be nil, which processes nothing).
func NewURLGenerator(provider RouteProvider, pathProcessor OutboundPathProcessor, routeProcessor OutboundRouteProcessor) *URLGenerator {
	return &URLGenerator{Provider: provider, PathProcessor: pathProcessor, RouteProcessor: routeProcessor}
}

// SetContext is setContext(). Without one, each call uses the context of the request in ctx
// (a Gopal generator serves many requests).
func (g *URLGenerator) SetContext(c *RequestContext) { g.context = c }

// Context is getContext().
func (g *URLGenerator) Context(ctx context.Context) *RequestContext {
	if g.context != nil {
		return g.context
	}
	return RequestContextFromRequest(currentRequest(ctx))
}

// currentRequest is $this->requestStack->getCurrentRequest().
func currentRequest(ctx context.Context) *http.Request {
	if r := sdk.FromContext(ctx); r != nil {
		return r.HTTP
	}
	return nil
}

// PathFromRoute is getPathFromRoute().
func (g *URLGenerator) PathFromRoute(ctx context.Context, name string, parameters *phparray.Array) (string, error) {
	route, err := g.route(name)
	if err != nil {
		return "", err
	}
	parameters = copyOrNew(parameters)
	g.processRoute(ctx, name, route, parameters, nil)
	path, err := g.internalPathFromRoute(ctx, name, route, parameters, phparray.New())
	if err != nil {
		return "", err
	}
	// Router-based paths may have a querystring on them but Drupal paths may not have one.
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	return strings.Trim(path, "/"), nil
}

// token is one of a compiled route's tokens: "text" with its text, or "variable" with the
// separator before it, its requirement and its name.
type token struct {
	kind, prefix, regex, name string
}

// separators are RouteCompiler::SEPARATORS.
const separators = "/,;.:-_~+*=@|"

var variablePattern = regexp.MustCompile(`\{(!)?([\w\x80-\xFF]+)\}`)

// tokens is $route->compile()->getTokens(): Symfony's RouteCompiler tokens, from the end of
// the path to its start.
func (r *Route) tokens() []token {
	pattern := r.Path
	if pattern == "" || pattern[0] != '/' {
		pattern = "/" + strings.TrimLeft(pattern, "/")
	}
	var tokens []token
	pos := 0
	for _, m := range variablePattern.FindAllStringSubmatchIndex(pattern, -1) {
		name := pattern[m[4]:m[5]]
		precedingText := pattern[pos:m[0]]
		pos = m[1]
		precedingChar := ""
		if precedingText != "" {
			precedingChar = precedingText[len(precedingText)-1:]
		}
		isSeparator := precedingChar != "" && strings.Contains(separators, precedingChar)
		switch {
		case isSeparator && len(precedingText) > 1:
			tokens = append(tokens, token{kind: "text", prefix: precedingText[:len(precedingText)-1]})
		case !isSeparator && precedingText != "":
			tokens = append(tokens, token{kind: "text", prefix: precedingText})
		}
		regex, ok := r.Requirement(name)
		if ok {
			regex = sanitizeRequirement(regex)
		} else {
			defaultSeparator := "/"
			if isSeparator {
				defaultSeparator = precedingChar
			}
			nextSeparator := findNextSeparator(pattern[pos:])
			extra := ""
			if defaultSeparator != nextSeparator && nextSeparator != "" {
				extra = quoteClass(nextSeparator)
			}
			// Symfony makes this class possessive ([^/]++); RE2 has no possessive
			// quantifiers, and anchored they match the same strings.
			regex = "[^" + quoteClass(defaultSeparator) + extra + "]+"
		}
		prefix := ""
		if isSeparator {
			prefix = precedingChar
		}
		tokens = append(tokens, token{kind: "variable", prefix: prefix, regex: regex, name: name})
	}
	if pos < len(pattern) {
		tokens = append(tokens, token{kind: "text", prefix: pattern[pos:]})
	}
	for i, j := 0, len(tokens)-1; i < j; i, j = i+1, j-1 {
		tokens[i], tokens[j] = tokens[j], tokens[i]
	}
	return tokens
}

// findNextSeparator is RouteCompiler::findNextSeparator().
func findNextSeparator(pattern string) string {
	pattern = variablePattern.ReplaceAllString(pattern, "")
	if pattern == "" {
		return ""
	}
	if strings.Contains(separators, pattern[:1]) {
		return pattern[:1]
	}
	return ""
}

// quoteClass escapes a separator for a character class.
func quoteClass(s string) string {
	if s == "" || strings.ContainsAny(s[:1], "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789") {
		return s
	}
	return `\` + s
}

// sanitizeRequirement is Route::sanitizeRequirement(): the anchors removed.
func sanitizeRequirement(regex string) string {
	if strings.HasPrefix(regex, "^") {
		regex = regex[1:]
	} else if strings.HasPrefix(regex, `\A`) {
		regex = regex[2:]
	}
	if strings.HasSuffix(regex, "$") {
		regex = regex[:len(regex)-1]
	} else if strings.HasSuffix(regex, `\z`) {
		regex = regex[:len(regex)-2]
	}
	return regex
}

// internalPathFromRoute is getInternalPathFromRoute() and doGenerate(): the route's path with
// its parameters; parameters that are neither path variables nor defaults are added to
// queryParams (PHP's &$query_params).
func (g *URLGenerator) internalPathFromRoute(ctx context.Context, name string, route *Route, parameters, queryParams *phparray.Array) (string, error) {
	tokens := route.tokens()
	variables := map[string]bool{}
	var order []string
	for _, t := range tokens {
		if t.kind == "variable" {
			variables[t.name] = true
		}
	}
	for i := len(tokens) - 1; i >= 0; i-- {
		if tokens[i].kind == "variable" {
			order = append(order, tokens[i].name)
		}
	}
	defaults := route.Defaults
	if defaults == nil {
		defaults = phparray.New()
	}
	merged := defaults.Copy()
	if params := g.Context(ctx).Parameters; params != nil {
		for k, v := range params.All() {
			merged.Set(k, v)
		}
	}
	for k, v := range parameters.All() {
		merged.Set(k, v)
	}
	// All params must be given.
	var missing []string
	for _, v := range order {
		if !merged.Has(v) {
			missing = append(missing, v)
		}
	}
	if len(missing) > 0 {
		return "", fmt.Errorf("%w: some mandatory parameters are missing (%q) to generate a URL for route %q", ErrMissingMandatoryParameters, strings.Join(missing, `", "`), name)
	}
	url := ""
	optional := true
	for _, t := range tokens {
		if t.kind != "variable" {
			// Static text.
			url = t.prefix + url
			optional = false
			continue
		}
		value := merged.Value(t.name)
		def, hasDefault := defaults.Get(t.name)
		if !optional || !hasDefault || (value != nil && paramString(value) != paramString(def)) {
			// Check requirement.
			re, err := regexp.Compile("^" + t.regex + "$")
			if err != nil || !re.MatchString(paramString(value)) {
				return "", fmt.Errorf(`%w: Parameter "%s" for route "%s" must match "%s" ("%s" given) to generate a corresponding URL.`, ErrInvalidParameter, t.name, name, t.regex, paramString(value))
			}
			url = t.prefix + paramString(value) + url
			optional = false
		}
	}
	if url == "" {
		url = "/"
	}
	// Add extra parameters to the query parameters.
	for k, v := range parameters.All() {
		if ks, ok := k.(string); ok && variables[ks] {
			continue
		}
		if defaults.Has(k) || queryParams.Has(k) {
			continue
		}
		queryParams.Set(k, v)
	}
	return url, nil
}

// Generate is generate(): absolute is the reference type (TRUE or ABSOLUTE_URL).
func (g *URLGenerator) Generate(ctx context.Context, name string, parameters *phparray.Array, absolute bool) (string, error) {
	return g.GenerateFromRoute(ctx, name, parameters, phparray.Of("absolute", absolute))
}

// GenerateFromRoute is generateFromRoute().
func (g *URLGenerator) GenerateFromRoute(ctx context.Context, name string, parameters, options *phparray.Array) (string, error) {
	return g.generateFromRoute(ctx, name, parameters, options, nil)
}

// GenerateFromRouteCollect is generateFromRoute(..., TRUE).
func (g *URLGenerator) GenerateFromRouteCollect(ctx context.Context, name string, parameters, options *phparray.Array) (*render.GeneratedURL, error) {
	generatedURL := render.NewGeneratedURL()
	url, err := g.generateFromRoute(ctx, name, parameters, options, generatedURL)
	if err != nil {
		return nil, err
	}
	return generatedURL.SetGeneratedURL(url), nil
}

// generateFromRoute is generateFromRoute(); generatedURL is nil unless metadata is collected.
func (g *URLGenerator) generateFromRoute(ctx context.Context, name string, parameters, options *phparray.Array, generatedURL *render.GeneratedURL) (string, error) {
	parameters = copyOrNew(parameters)
	options = copyOrNew(options)
	var metadata *render.BubbleableMetadata
	if generatedURL != nil {
		metadata = generatedURL.BubbleableMetadata
	}
	if !options.Has("prefix") {
		options.Set("prefix", "")
	}
	if _, ok := options.Value("query").(*phparray.Array); !ok {
		options.Set("query", phparray.New())
	}
	route, err := g.route(name)
	if err != nil {
		return "", err
	}

	// Generate a relative URL having no path, just query string and fragment.
	if phparray.ToBool(route.Option("_no_path")) {
		return queryString(options) + fragmentString(options), nil
	}

	if defaults, ok := route.Option("default_url_options").(*phparray.Array); ok {
		union(options, defaults)
	}
	union(options, phparray.Of("prefix", "", "path_processing", true))

	g.processRoute(ctx, name, route, parameters, metadata)
	path, err := g.internalPathFromRoute(ctx, name, route, parameters, options.Value("query").(*phparray.Array))
	if err != nil {
		return "", err
	}
	// Outbound path processors might need the route information for the path, e.g. to get
	// the path pattern.
	options.Set("route", route)
	options.Set("route_name", name)
	options.Set("route_parameters", parameters)
	if phparray.ToBool(options.Value("path_processing")) {
		path = g.processPath(ctx, path, options, metadata)
	}
	// Ensure the resulting path has at most one leading slash, to prevent it becoming an
	// external URL without a protocol like //example.com.
	if strings.HasPrefix(path, "//") {
		path = "/" + strings.TrimLeft(path, "/")
	}
	path = strings.ReplaceAll(rawURLEncode(path), "%2F", "/")
	// The path segments "." and ".." are interpreted as relative reference when resolving a
	// URI, so they are encoded.
	if strings.Contains(path, "/.") {
		segments := strings.Split(path, "/")
		for i, segment := range segments {
			switch segment {
			case ".":
				segments[i] = "%2E"
			case "..":
				segments[i] = "%2E%2E"
			}
		}
		path = strings.Join(segments, "/")
	}
	if prefix := options.Value("prefix"); phparray.ToBool(prefix) {
		path = strings.TrimLeft(path, "/")
		p := phparray.ScalarString(prefix)
		if path == "" {
			p = strings.TrimRight(p, "/")
		}
		path = "/" + strings.ReplaceAll(rawURLEncode(p), "%2F", "/") + path
	}

	query, fragment := queryString(options), fragmentString(options)

	// The base_url might be rewritten from the language rewrite in domain mode.
	if baseURL, ok := options.Get("base_url"); ok && baseURL != nil {
		base := phparray.ScalarString(baseURL)
		switch options.Value("https") {
		case true:
			base = strings.ReplaceAll(base, "http://", "https://")
		case false:
			base = strings.ReplaceAll(base, "https://", "http://")
		}
		return base + path + query + fragment, nil
	}

	c := g.Context(ctx)
	baseURL := c.BaseURL
	absolute := phparray.ToBool(options.Value("absolute"))
	host := c.Host
	if !absolute || host == "" {
		return baseURL + path + query + fragment, nil
	}

	// Prepare an absolute URL by getting the correct scheme, host and port from the request
	// context.
	scheme := c.Scheme
	if https, ok := options.Get("https"); ok && https != nil {
		scheme = "http"
		if phparray.ToBool(https) {
			scheme = "https"
		}
	}
	if len(route.Schemes) > 0 && route.Schemes[0] != "" && scheme != route.Schemes[0] {
		scheme = route.Schemes[0]
	}
	port := ""
	if scheme == "http" && c.HTTPPort != 80 {
		port = fmt.Sprintf(":%d", c.HTTPPort)
	} else if scheme == "https" && c.HTTPSPort != 443 {
		port = fmt.Sprintf(":%d", c.HTTPSPort)
	}
	if metadata != nil {
		metadata.AddCacheContexts([]string{"url.site"})
	}
	return scheme + "://" + host + port + baseURL + path + query + fragment, nil
}

// queryString is the "?query" part, or "".
func queryString(options *phparray.Array) string {
	if q, ok := options.Value("query").(*phparray.Array); ok && q.Len() > 0 {
		return "?" + utility.BuildQuery(q, "")
	}
	return ""
}

// fragmentString is the "#fragment" part, or "".
func fragmentString(options *phparray.Array) string {
	if f, ok := options.Get("fragment"); ok && f != nil {
		if fragment := strings.TrimSpace(phparray.ScalarString(f)); fragment != "" {
			return "#" + fragment
		}
	}
	return ""
}

// processPath is processPath().
func (g *URLGenerator) processPath(ctx context.Context, path string, options *phparray.Array, metadata *render.BubbleableMetadata) string {
	actualPath := path
	if path != "/" {
		actualPath = strings.TrimRight(path, "/")
	}
	if g.PathProcessor == nil {
		return actualPath
	}
	return g.PathProcessor.ProcessOutbound(ctx, actualPath, options, currentRequest(ctx), metadata)
}

// processRoute is processRoute().
func (g *URLGenerator) processRoute(ctx context.Context, name string, route *Route, parameters *phparray.Array, metadata *render.BubbleableMetadata) {
	if g.RouteProcessor != nil {
		g.RouteProcessor.ProcessOutbound(ctx, name, route, parameters, metadata)
	}
}

// route is getRoute(): a clone of the provider's route.
func (g *URLGenerator) route(name string) (*Route, error) {
	r := g.Provider.Route(name)
	if r == nil {
		return nil, fmt.Errorf("%w: route %q does not exist", ErrRouteNotFound, name)
	}
	clone := *r
	clone.Defaults, clone.Requirements, clone.Options = copyOrNew(r.Defaults), copyOrNew(r.Requirements), copyOrNew(r.Options)
	return &clone, nil
}

// union is PHP's $a += $b.
func union(a, b *phparray.Array) {
	for k, v := range b.All() {
		if !a.Has(k) {
			a.Set(k, v)
		}
	}
}

func copyOrNew(a *phparray.Array) *phparray.Array {
	if a == nil {
		return phparray.New()
	}
	return a.Copy()
}

// rawURLEncode is rawurlencode(): every byte but [A-Za-z0-9_.~-] percent-encoded in upper case.
func rawURLEncode(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '.' || c == '~' || c == '-' {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}
