package session

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"regexp"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// SessionConfiguration is Drupal\Core\Session\SessionConfiguration: the session ini
// settings of a request (cookie name, domain and secure flag).
type SessionConfiguration struct {
	options *phparray.Array
	// BasePath is the request's base path (Symfony's getBasePath()), part of the generated
	// session name. Gopal serves a site from the root, so it is "" unless set.
	BasePath string
	// ValidTestUA is drupal_valid_test_ua(): the simpletest prefix of a test request, or "".
	// Nil means no test request.
	ValidTestUA func(r *http.Request) string
}

// NewSessionConfiguration is __construct(): options are the session.storage.options of
// services.yml (session ini settings), with name_suffix defaulting to "".
func NewSessionConfiguration(options *phparray.Array) *SessionConfiguration {
	o := phparray.New()
	if options != nil {
		o = options.Copy()
	}
	// $options + ['name_suffix' => '']
	if !o.Has("name_suffix") {
		o.Set("name_suffix", "")
	}
	return &SessionConfiguration{options: o}
}

// HasSession is hasSession(): whether the request carries a session cookie.
func (c *SessionConfiguration) HasSession(r *http.Request) bool {
	_, err := r.Cookie(c.Name(r))
	return err == nil
}

// Options is getOptions(): the configured options plus cookie_domain, cookie_secure and
// name computed for the request.
func (c *SessionConfiguration) Options(r *http.Request) *phparray.Array {
	options := c.options.Copy()
	options.Set("cookie_domain", c.cookieDomain(r))
	options.Set("cookie_secure", IsSecure(r))
	options.Set("name", c.Name(r))
	return options
}

// Name is getName(): the session cookie name, "SSESS" on HTTPS and "SESS" otherwise,
// followed by the unprefixed name.
func (c *SessionConfiguration) Name(r *http.Request) string {
	prefix := "SESS"
	if IsSecure(r) {
		prefix = "SSESS"
	}
	return prefix + c.unprefixedName(r)
}

var coreSuffix = regexp.MustCompile(`/core$`)

func (c *SessionConfiguration) unprefixedName(r *http.Request) string {
	var sessionName string
	testPrefix := ""
	if c.ValidTestUA != nil {
		testPrefix = c.ValidTestUA(r)
	}
	switch {
	case testPrefix != "":
		sessionName = testPrefix
	case c.options.Value("cookie_domain") != nil:
		// If the user specifies the cookie domain, also use it for session name.
		sessionName = phparray.ScalarString(c.options.Value("cookie_domain"))
	default:
		// Otherwise use $base_url as session name, without the protocol to use the same
		// session identifiers across HTTP and HTTPS.
		sessionName = Host(r) + c.BasePath + phparray.ScalarString(c.options.Value("name_suffix"))
		// Replace "core" out of session_name so core scripts redirect properly.
		sessionName = coreSuffix.ReplaceAllString(sessionName, "")
	}
	sum := sha256.Sum256([]byte(sessionName))
	return hex.EncodeToString(sum[:])[:32]
}

// cookieDomain is getCookieDomain(), or "" when that returns NULL.
func (c *SessionConfiguration) cookieDomain(r *http.Request) string {
	var cookieDomain string
	if v := c.options.Value("cookie_domain"); v != nil {
		cookieDomain = phparray.ScalarString(v)
	} else {
		// To maximize compatibility and normalize the behavior across user agents, the
		// cookie domain should start with a dot.
		cookieDomain = "." + Host(r)
	}
	// Cookies for domains without an embedded dot will be rejected by user agents, and IP
	// addresses may not be used in the domain attribute of a Set-Cookie header.
	if len(strings.Split(cookieDomain, ".")) > 2 && !phparray.IsNumeric(strings.ReplaceAll(cookieDomain, ".", "")) {
		return cookieDomain
	}
	return ""
}

var portSuffix = regexp.MustCompile(`:\d+$`)

// Host is Symfony's Request::getHost(): the Host header without its port, lowercased (an
// IPv6 address keeps its brackets). Trusted host patterns are checked elsewhere.
func Host(r *http.Request) string {
	host := r.Host
	if host == "" && r.URL != nil {
		host = r.URL.Host
	}
	host = strings.ToLower(portSuffix.ReplaceAllString(strings.TrimSpace(host), ""))
	return host
}

// IsSecure is Symfony's Request::isSecure() without trusted proxies: whether the request
// came over HTTPS.
func IsSecure(r *http.Request) bool {
	return r.TLS != nil || (r.URL != nil && r.URL.Scheme == "https")
}
