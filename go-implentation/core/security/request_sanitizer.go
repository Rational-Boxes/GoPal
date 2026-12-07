package security

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// RequestSanitizer's constants.
const (
	// Sanitized is RequestSanitizer::SANITIZED, the request attribute set once a request has
	// been sanitized.
	Sanitized = "_drupal_request_sanitized"
	// SanitizeInputSafeKeys is SANITIZE_INPUT_SAFE_KEYS, the settings key of the safe keys.
	SanitizeInputSafeKeys = "sanitize_input_safe_keys"
	// SanitizeLog is SANITIZE_LOG, the settings key that turns logging on.
	SanitizeLog = "sanitize_input_logging"
)

// Request is the part of Symfony's Request the sanitizer works on: the query, body and
// cookie parameter bags as PHP arrays, the request attributes, and the method.
type Request struct {
	Query      *phparray.Array
	Request    *phparray.Array
	Cookies    *phparray.Array
	Attributes *phparray.Array
	// RealMethod is the REQUEST_METHOD server value (getRealMethod()).
	RealMethod string
	// MethodOverride is the X-HTTP-Method-Override header.
	MethodOverride string
	// ServerQueryString is $_SERVER['QUERY_STRING'] (the server bag's QUERY_STRING).
	ServerQueryString string
}

// NewRequest is new Request($query, $request, [], $cookies): a GET request.
func NewRequest(query, request, cookies *phparray.Array) *Request {
	if query == nil {
		query = phparray.New()
	}
	if request == nil {
		request = phparray.New()
	}
	if cookies == nil {
		cookies = phparray.New()
	}
	return &Request{Query: query, Request: request, Cookies: cookies, Attributes: phparray.New(), RealMethod: "GET"}
}

// FromHTTP builds the sanitizer's view of r: its query string, its parsed form body (r.PostForm,
// when ParseForm has run) and its cookies, parsed as PHP parses them.
func FromHTTP(r *http.Request) *Request {
	query := phparray.ParseQuery(r.URL.RawQuery)
	body := phparray.New()
	if r.PostForm != nil {
		body = phparray.ParseQuery(r.PostForm.Encode())
	}
	cookies := phparray.New()
	for _, c := range r.Cookies() {
		cookies.Set(c.Name, c.Value)
	}
	req := NewRequest(query, body, cookies)
	req.RealMethod = strings.ToUpper(r.Method)
	req.MethodOverride = r.Header.Get("X-HTTP-Method-Override")
	req.ServerQueryString = r.URL.RawQuery
	return req
}

// Method is getMethod(): a POST request's method may be overridden by the
// X-HTTP-Method-Override header (Symfony 7.4, with no allow list and the _method parameter
// override off).
func (r *Request) Method() (string, error) {
	method := strings.ToUpper(r.RealMethod)
	if method == "" {
		method = "GET"
	}
	if method != "POST" || r.MethodOverride == "" {
		return method, nil
	}
	override := strings.ToUpper(r.MethodOverride)
	for _, c := range override {
		if c < 'A' || c > 'Z' {
			// SuspiciousOperationException.
			return method, fmt.Errorf("invalid HTTP method override")
		}
	}
	return override, nil
}

// IsMethodSafe is isMethodSafe().
func (r *Request) IsMethodSafe() bool {
	m, _ := r.Method()
	switch m {
	case "GET", "HEAD", "OPTIONS", "TRACE", "QUERY":
		return true
	}
	return false
}

// QueryString is getQueryString(): the normalized QUERY_STRING ("" for none).
func (r *Request) QueryString() string {
	return phparray.NormalizeQueryString(r.ServerQueryString)
}

// overrideGlobals is the part of overrideGlobals() the request itself observes: QUERY_STRING
// is rebuilt from the query bag. Go has no PHP superglobals.
func (r *Request) overrideGlobals() {
	r.ServerQueryString = phparray.NormalizeQueryString(phparray.BuildQuery(r.Query, phparray.RFC1738))
}

// BadRequestError is Symfony's BadRequestHttpException.
type BadRequestError struct{ Message string }

func (e *BadRequestError) Error() string { return e.Message }

// StatusCode is 400.
func (e *BadRequestError) StatusCode() int { return http.StatusBadRequest }

// Sanitize is RequestSanitizer::sanitize(): keys starting with "#" are removed from the
// query, body and cookie parameters (unless listed in safeKeys), and so is a destination
// parameter that holds such keys or points to an external URL.
//
// PHP's $log_sanitized_keys and trigger_error() become notice: when not nil, it receives
// each message PHP would trigger as an E_USER_NOTICE.
func Sanitize(request *Request, safeKeys []string, notice func(message string)) (*Request, error) {
	method, err := request.Method()
	if err != nil {
		return request, err
	}
	if method != strings.ToUpper(request.RealMethod) && request.IsMethodSafe() {
		return request, &BadRequestError{"Changing a request's method to a safe method is not supported."}
	}
	if request.Attributes == nil {
		request.Attributes = phparray.New()
	}
	if !phparray.ToBool(request.Attributes.Value(Sanitized)) {
		updateGlobals := false
		bags := []struct {
			name    string
			bag     **phparray.Array
			message string
		}{
			{"query", &request.Query, "Potentially unsafe keys removed from query string parameters (GET): %s"},
			{"request", &request.Request, "Potentially unsafe keys removed from request body parameters (POST): %s"},
			{"cookies", &request.Cookies, "Potentially unsafe keys removed from cookie parameters: %s"},
		}
		for _, b := range bags {
			if *b.bag == nil {
				*b.bag = phparray.New()
			}
			if processParameterBag(b.bag, safeKeys, notice, b.name, b.message) {
				updateGlobals = true
			}
		}
		if updateGlobals {
			request.overrideGlobals()
		}
		request.Attributes.Set(Sanitized, true)
	}
	return request, nil
}

// processParameterBag is processParameterBag().
func processParameterBag(bag **phparray.Array, safeKeys []string, notice func(string), bagName, message string) bool {
	sanitized := false
	var sanitizedKeys []string
	*bag = stripDangerousValues(*bag, safeKeys, &sanitizedKeys).(*phparray.Array)
	if len(sanitizedKeys) > 0 {
		sanitized = true
		if notice != nil {
			notice(fmt.Sprintf(message, strings.Join(sanitizedKeys, ", ")))
		}
	}
	if (*bag).Has("destination") {
		destination := phparray.ScalarString((*bag).Value("destination"))
		if dangerous := checkDestination(destination, safeKeys); len(dangerous) > 0 {
			// The destination is removed rather than sanitized because the URL
			// generator service is not available and this method is called very
			// early in the bootstrap.
			(*bag).Delete("destination")
			sanitized = true
			if notice != nil {
				notice(fmt.Sprintf("Potentially unsafe destination removed from %s parameter bag because it contained the following keys: %s", bagName, strings.Join(dangerous, ", ")))
			}
		}
		// Sanitize the destination parameter (which is often used for redirects)
		// to prevent open redirect attacks leading to other domains.
		if utility.IsExternal(destination) {
			(*bag).Delete("destination")
			sanitized = true
			if notice != nil {
				notice(fmt.Sprintf("Potentially unsafe destination removed from %s parameter bag because it points to an external URL.", bagName))
			}
		}
	}
	return sanitized
}

// checkDestination is checkDestination().
func checkDestination(destination string, safeKeys []string) []string {
	var dangerous []string
	parts := utility.ParseURL(destination)
	// If there is a query string, check its query parameters.
	if parts.Query != nil && parts.Query.Len() > 0 {
		stripDangerousValues(parts.Query, safeKeys, &dangerous)
	}
	return dangerous
}

// stripDangerousValues is stripDangerousValues(): arrays are copied, as PHP passes them by
// value.
func stripDangerousValues(input any, safeKeys []string, sanitizedKeys *[]string) any {
	a, ok := input.(*phparray.Array)
	if !ok {
		return input
	}
	out := a.Copy()
	for k, v := range a.All() {
		key, isStr := k.(string)
		if isStr && key != "" && key[0] == '#' && !contains(safeKeys, key) {
			out.Delete(k)
			*sanitizedKeys = append(*sanitizedKeys, key)
		} else {
			out.Set(k, stripDangerousValues(v, safeKeys, sanitizedKeys))
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
