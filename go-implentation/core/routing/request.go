package routing

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// The request attributes routing sets (RouteObjectInterface's constants and the raw
// variables).
const (
	RouteNameAttribute    = "_route"
	RouteObjectAttribute  = "_route_object"
	RawVariablesAttribute = "_raw_variables"
	// AccessResultAttribute is AccessAwareRouterInterface::ACCESS_RESULT.
	AccessResultAttribute = "_access_result"
)

// Request is the part of Symfony's Request that routing uses: the method, path, query, headers
// and the attributes routing reads and writes. Attributes hold PHP values: _route is a
// string, _route_object a *Route and _raw_variables a *phparray.Array (the InputBag's all()).
//
// Gopal handles *http.Request; RequestFromHTTP wraps one.
type Request struct {
	// Method is REQUEST_METHOD ("" is GET).
	Method string
	// Scheme, Host and Port are the request's (getScheme(), getHost(), getPort()).
	Scheme string
	Host   string
	Port   int
	// BaseURL is getBaseUrl() (the front controller's directory; "" in Gopal).
	BaseURL string
	// PathInfo is getPathInfo(): the raw path, starting with a slash.
	PathInfo string
	// QueryString is the raw QUERY_STRING.
	QueryString string
	// Query is $request->query, Post is $request->request, Attributes is $request->attributes.
	Query      *phparray.Array
	Post       *phparray.Array
	Attributes *phparray.Array
	// Headers are $request->headers.
	Headers http.Header
	// HTTP is the request this one wraps, or nil.
	HTTP *http.Request

	format     *string
	acceptable []string
}

// NewRequest is new Request(): no query, post data, attributes or headers.
func NewRequest() *Request {
	return &Request{Method: "GET", Scheme: "http", PathInfo: "/", Query: phparray.New(), Post: phparray.New(),
		Attributes: phparray.New(), Headers: http.Header{}}
}

// ErrBadRequest is Symfony's BadRequestException (an invalid URI given to Request::create()).
var ErrBadRequest = errors.New("BadRequestException")

// CreateRequest is Request::create($uri, $method, $parameters): a request as a browser at
// localhost would send it. parameters (may be nil) is the query for GET-like methods and the
// body for POST, PUT, DELETE and PATCH.
func CreateRequest(uri, method string, parameters *phparray.Array) (*Request, error) {
	if method == "" {
		method = "GET"
	}
	method = strings.ToUpper(method)
	r := NewRequest()
	r.Method = method
	r.Host, r.Port = "localhost", 80
	r.Headers.Set("Host", "localhost")
	r.Headers.Set("User-Agent", "Symfony")
	r.Headers.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	r.Headers.Set("Accept-Language", "en-us,en;q=0.5")
	r.Headers.Set("Accept-Charset", "ISO-8859-1,utf-8;q=0.7,*;q=0.7")

	if i := strings.IndexAny(uri, ":/?#"); i > 0 && uri[i] == ':' {
		const schemeChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789+-."
		valid := true
		for j := 0; j < i; j++ {
			if !strings.ContainsRune(schemeChars, rune(uri[j])) {
				valid = false
			}
		}
		if !valid || !isAlphaByte(uri[0]) {
			return nil, fmt.Errorf("%w: Invalid URI: Scheme is malformed.", ErrBadRequest)
		}
	}
	parseable := uri
	if !strings.ContainsAny(uri, "?#") {
		parseable = uri + "#"
	}
	components, ok := utility.ParseURLPHP(parseable)
	if !ok {
		return nil, fmt.Errorf("%w: Invalid URI.", ErrBadRequest)
	}
	if components.HasHost && components.Host != "" && strings.ContainsAny(components.Host, " /\\") {
		return nil, fmt.Errorf("%w: Invalid URI: Host is malformed.", ErrBadRequest)
	}
	if i := strings.IndexByte(uri, '\\'); i >= 0 && i < strcspn(uri, "?#") {
		return nil, fmt.Errorf("%w: Invalid URI: A URI cannot contain a backslash.", ErrBadRequest)
	}
	if strings.ContainsAny(uri, "\r\n\t") {
		return nil, fmt.Errorf("%w: Invalid URI: A URI cannot contain CR/LF/TAB characters.", ErrBadRequest)
	}
	if uri != "" && (uri[0] <= 32 || uri[len(uri)-1] <= 32) {
		return nil, fmt.Errorf("%w: Invalid URI: A URI must not start nor end with ASCII control characters or spaces.", ErrBadRequest)
	}
	if components.HasHost {
		r.Host = components.Host
		r.Headers.Set("Host", components.Host)
	}
	if components.HasScheme {
		if components.Scheme == "https" {
			r.Scheme, r.Port = "https", 443
		} else {
			r.Scheme, r.Port = "http", 80
		}
	}
	if components.HasPort {
		r.Port = components.Port
		r.Headers.Set("Host", r.Headers.Get("Host")+":"+strconv.Itoa(components.Port))
	}
	path := components.Path
	if path == "" {
		path = "/"
	} else if !components.HasScheme && !components.HasHost && path[0] != '/' {
		first := path
		if i := strings.IndexByte(first, '/'); i >= 0 {
			first = first[:i]
		}
		if strings.Contains(first, ":") {
			return nil, fmt.Errorf("%w: Invalid URI: Path is malformed.", ErrBadRequest)
		}
	}
	query := phparray.New()
	switch method {
	case "POST", "PUT", "DELETE", "QUERY":
		r.Headers.Set("Content-Type", "application/x-www-form-urlencoded")
		fallthrough
	case "PATCH":
		if parameters != nil {
			r.Post = parameters.Copy()
		}
	default:
		if parameters != nil {
			query = parameters.Copy()
		}
	}
	queryString := ""
	if components.HasQuery {
		qs := utility.ParseStr(utility.DecodeEntities(components.Query))
		if query.Len() > 0 {
			for k, v := range query.All() {
				qs.Set(k, v)
			}
			query = qs
			queryString = httpBuildQuery(query)
		} else {
			query = qs
			queryString = components.Query
		}
	} else if query.Len() > 0 {
		queryString = httpBuildQuery(query)
	}
	r.Query = query
	r.QueryString = queryString
	// preparePathInfo(): the REQUEST_URI without its query string, with a leading slash.
	if path[0] != '/' {
		path = "/" + path
	}
	r.PathInfo = path
	return r, nil
}

// httpBuildQuery is http_build_query($query, ”, '&') (RFC 1738: spaces become +).
func httpBuildQuery(query *phparray.Array) string {
	return phparray.BuildQuery(query, phparray.RFC1738)
}

func isAlphaByte(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func strcspn(s, chars string) int {
	if i := strings.IndexAny(s, chars); i >= 0 {
		return i
	}
	return len(s)
}

// RequestFromHTTP wraps r. The attributes start empty.
func RequestFromHTTP(r *http.Request) *Request {
	req := NewRequest()
	req.HTTP = r
	req.Method = r.Method
	if r.TLS != nil {
		req.Scheme, req.Port = "https", 443
	} else {
		req.Port = 80
	}
	c := RequestContextFromRequest(r)
	req.Host = c.Host
	if req.Scheme == "https" {
		req.Port = c.HTTPSPort
	} else {
		req.Port = c.HTTPPort
	}
	req.PathInfo = r.URL.EscapedPath()
	if req.PathInfo == "" {
		req.PathInfo = "/"
	}
	req.QueryString = r.URL.RawQuery
	req.Query = utility.ParseStr(r.URL.RawQuery)
	req.Headers = r.Header.Clone()
	if req.Headers == nil {
		req.Headers = http.Header{}
	}
	if r.Host != "" {
		req.Headers.Set("Host", r.Host)
	}
	return req
}

// GetMethod is getMethod(): a POST may be overridden by the X-HTTP-Method-Override header.
func (r *Request) GetMethod() string {
	m := strings.ToUpper(r.Method)
	if m == "" {
		m = "GET"
	}
	if m == "POST" {
		if o := r.Header("X-HTTP-Method-Override"); o != "" {
			return strings.ToUpper(o)
		}
	}
	return m
}

// IsMethod is isMethod().
func (r *Request) IsMethod(method string) bool { return r.GetMethod() == strings.ToUpper(method) }

// IsMethodSafe is isMethodSafe().
func (r *Request) IsMethodSafe() bool {
	return slices.Contains([]string{"GET", "HEAD", "OPTIONS", "TRACE", "QUERY"}, r.GetMethod())
}

// Header is $request->headers->get($name): the first value, or "". Names are matched as
// Symfony's HeaderBag does (case-insensitively, "_" as "-").
func (r *Request) Header(name string) string {
	return r.Headers.Get(strings.ReplaceAll(name, "_", "-"))
}

// GetPathInfo is getPathInfo().
func (r *Request) GetPathInfo() string {
	if r.PathInfo == "" {
		return "/"
	}
	return r.PathInfo
}

// GetQueryString is getQueryString(): the normalized query string, or "".
func (r *Request) GetQueryString() string { return phparray.NormalizeQueryString(r.QueryString) }

// GetHTTPHost is getHttpHost(): the host, with the port when it is not the scheme's default.
func (r *Request) GetHTTPHost() string {
	scheme := r.GetScheme()
	if r.Port == 0 || (scheme == "http" && r.Port == 80) || (scheme == "https" && r.Port == 443) {
		return r.Host
	}
	return r.Host + ":" + strconv.Itoa(r.Port)
}

// GetScheme is getScheme().
func (r *Request) GetScheme() string {
	if r.Scheme == "" {
		return "http"
	}
	return r.Scheme
}

// GetSchemeAndHTTPHost is getSchemeAndHttpHost().
func (r *Request) GetSchemeAndHTTPHost() string { return r.GetScheme() + "://" + r.GetHTTPHost() }

// GetURI is getUri().
func (r *Request) GetURI() string {
	qs := r.GetQueryString()
	if qs != "" {
		qs = "?" + qs
	}
	return r.GetSchemeAndHTTPHost() + r.BaseURL + r.GetPathInfo() + qs
}

// SetRequestFormat is setRequestFormat($format).
func (r *Request) SetRequestFormat(format string) { r.format = &format }

// UnsetRequestFormat is setRequestFormat(NULL).
func (r *Request) UnsetRequestFormat() { r.format = nil }

// RequestFormat is getRequestFormat(NULL): the format set with SetRequestFormat, else the
// _format attribute; ok is false when there is neither.
func (r *Request) RequestFormat() (format string, ok bool) {
	if r.format == nil {
		if v, has := r.Attributes.Get("_format"); has && v != nil {
			s := phparray.ScalarString(v)
			r.format = &s
		}
	}
	if r.format == nil {
		return "", false
	}
	return *r.format, true
}

// GetRequestFormat is getRequestFormat($default).
func (r *Request) GetRequestFormat(def string) string {
	if f, ok := r.RequestFormat(); ok {
		return f
	}
	return def
}

// formats are Request::initializeFormats().
var formats = []struct {
	format string
	mimes  []string
}{
	{"html", []string{"text/html", "application/xhtml+xml"}},
	{"txt", []string{"text/plain"}},
	{"js", []string{"application/javascript", "application/x-javascript", "text/javascript"}},
	{"css", []string{"text/css"}},
	{"json", []string{"application/json", "application/x-json"}},
	{"jsonld", []string{"application/ld+json"}},
	{"xml", []string{"text/xml", "application/xml", "application/x-xml"}},
	{"rdf", []string{"application/rdf+xml"}},
	{"atom", []string{"application/atom+xml"}},
	{"rss", []string{"application/rss+xml"}},
	{"form", []string{"application/x-www-form-urlencoded", "multipart/form-data"}},
	{"soap", []string{"application/soap+xml"}},
	{"problem", []string{"application/problem+json"}},
	{"hal", []string{"application/hal+json", "application/hal+xml"}},
	{"jsonapi", []string{"application/vnd.api+json"}},
	{"yaml", []string{"text/yaml", "application/x-yaml"}},
	{"wbxml", []string{"application/vnd.wap.wbxml"}},
	{"pdf", []string{"application/pdf"}},
	{"csv", []string{"text/csv"}},
}

// structuredSuffixFormats are Request::STRUCTURED_SUFFIX_FORMATS.
var structuredSuffixFormats = map[string]string{
	"json": "json", "xml": "xml", "xhtml": "html", "cbor": "cbor", "zip": "zip", "ber": "asn1",
	"der": "asn1", "tlv": "tlv", "wbxml": "xml", "yaml": "yaml",
}

// GetMimeType is getMimeType(): "" when the format is unknown.
func (r *Request) GetMimeType(format string) string {
	for _, f := range formats {
		if f.format == format {
			return f.mimes[0]
		}
	}
	return ""
}

// GetFormat is getFormat($mimeType): "" when no format has the MIME type.
func (r *Request) GetFormat(mimeType string) string {
	canonical := ""
	if i := strings.IndexByte(mimeType, ';'); mimeType != "" && i >= 0 {
		canonical = strings.TrimSpace(mimeType[:i])
	}
	exact, canon := "", ""
	for _, f := range formats {
		if slices.Contains(f.mimes, mimeType) {
			exact = f.format
		}
		if canonical != "" && slices.Contains(f.mimes, canonical) {
			canon = f.format
		}
	}
	if exact != "" {
		return exact
	}
	if canon != "" {
		return canon
	}
	if canonical == "" {
		canonical = mimeType
	}
	if strings.HasPrefix(canonical, "application/") && strings.Contains(canonical, "+") {
		suffix := canonical[strings.LastIndexByte(canonical, '+')+1:]
		return structuredSuffixFormats[suffix]
	}
	return ""
}

// GetContentTypeFormat is getContentTypeFormat().
func (r *Request) GetContentTypeFormat() string { return r.GetFormat(r.Header("Content-Type")) }

// GetAcceptableContentTypes is getAcceptableContentTypes(): the Accept header's values,
// highest quality first.
func (r *Request) GetAcceptableContentTypes() []string {
	if r.acceptable != nil {
		return r.acceptable
	}
	type item struct {
		value   string
		quality float64
		index   int
	}
	var items []item
	keys := map[string]int{}
	for i, part := range strings.Split(r.Header("Accept"), ",") {
		params := strings.Split(part, ";")
		value := strings.TrimSpace(params[0])
		if value == "" {
			continue
		}
		q := 1.0
		var attrs []string
		for _, p := range params[1:] {
			name, v, _ := strings.Cut(strings.TrimSpace(p), "=")
			name, v = strings.TrimSpace(name), strings.Trim(strings.TrimSpace(v), `"`)
			if name == "q" {
				if f, err := strconv.ParseFloat(v, 64); err == nil {
					q = f
				}
				continue
			}
			if v == "" {
				attrs = append(attrs, name)
			} else {
				attrs = append(attrs, name+"="+v)
			}
		}
		sort.Strings(attrs)
		key := value
		if len(attrs) > 0 {
			key += ";" + strings.Join(attrs, ";")
		}
		if j, ok := keys[key]; ok {
			items[j] = item{key, q, i}
			continue
		}
		keys[key] = len(items)
		items = append(items, item{key, q, i})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].quality != items[j].quality {
			return items[i].quality > items[j].quality
		}
		return items[i].index < items[j].index
	})
	r.acceptable = []string{}
	for _, it := range items {
		r.acceptable = append(r.acceptable, it.value)
	}
	return r.acceptable
}

// RequestStack is Symfony's RequestStack.
type RequestStack struct {
	requests []*Request
}

// NewRequestStack is new RequestStack().
func NewRequestStack() *RequestStack { return &RequestStack{} }

// Push is push().
func (s *RequestStack) Push(r *Request) { s.requests = append(s.requests, r) }

// Pop is pop(): the current request, removed; nil when the stack is empty.
func (s *RequestStack) Pop() *Request {
	if len(s.requests) == 0 {
		return nil
	}
	r := s.requests[len(s.requests)-1]
	s.requests = s.requests[:len(s.requests)-1]
	return r
}

// CurrentRequest is getCurrentRequest(), or nil.
func (s *RequestStack) CurrentRequest() *Request {
	if len(s.requests) == 0 {
		return nil
	}
	return s.requests[len(s.requests)-1]
}

// MainRequest is getMainRequest(), or nil.
func (s *RequestStack) MainRequest() *Request {
	if len(s.requests) == 0 {
		return nil
	}
	return s.requests[0]
}

// ParentRequest is getParentRequest(), or nil.
func (s *RequestStack) ParentRequest() *Request {
	if len(s.requests) < 2 {
		return nil
	}
	return s.requests[len(s.requests)-2]
}

// HTTPException is Symfony's HttpException: an error with an HTTP status code and headers.
type HTTPException struct {
	Status  int
	Message string
	Headers map[string]string
}

func (e *HTTPException) Error() string {
	if e.Message == "" {
		return http.StatusText(e.Status)
	}
	return e.Message
}

// StatusCode is getStatusCode().
func (e *HTTPException) StatusCode() int { return e.Status }

// Is matches the sentinels below: an exception is ErrNotAcceptable when its status is 406.
func (e *HTTPException) Is(target error) bool {
	t, ok := target.(*HTTPException)
	return ok && t.Message == "" && t.Status == e.Status
}

// The HttpException subclasses routing throws; match them with errors.Is.
var (
	// ErrAccessDenied is AccessDeniedHttpException.
	ErrAccessDenied = &HTTPException{Status: http.StatusForbidden}
	// ErrNotAcceptable is NotAcceptableHttpException.
	ErrNotAcceptable = &HTTPException{Status: http.StatusNotAcceptable}
	// ErrUnsupportedMediaType is UnsupportedMediaTypeHttpException.
	ErrUnsupportedMediaType = &HTTPException{Status: http.StatusUnsupportedMediaType}
)
