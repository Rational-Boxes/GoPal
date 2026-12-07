package corehttp

import (
	"crypto/tls"
	"net/http"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// UserAgent is ClientFactory's default User-Agent. Guzzle's own part
// (Utils::defaultUserAgent()) becomes Go's HTTP client name.
const UserAgent = "Drupal/" + sdk.DrupalVersion + " (+https://www.drupal.org/) Go-http-client/1.1"

// Client is the http_client service: a net/http client built from Guzzle-style options,
// which getConfig() reads back.
type Client struct {
	*http.Client
	config *phparray.Array
}

// Config is getConfig($option): the option, or nil.
func (c *Client) Config(option string) any { return c.config.Value(option) }

// ClientFactory is ClientFactory: it builds HTTP clients with Drupal's defaults, merged
// with the http_client_config setting and the caller's options.
type ClientFactory struct {
	// Settings are the site's settings (Settings::get('http_client_config')); nil means none.
	Settings *site.Settings
	// Transport is the handler stack: the base round tripper (nil: a clone of
	// http.DefaultTransport without proxy settings).
	Transport http.RoundTripper
}

// FromOptions is fromOptions(). The options Go honours are verify, timeout, headers and
// proxy.http/https (an empty proxy means none: environment proxies are never used).
func (f *ClientFactory) FromOptions(config *phparray.Array) *Client {
	if config == nil {
		config = phparray.New()
	}
	defaults := phparray.Of(
		// Security consideration: we must not use the certificate authority file shipped
		// with the client; the operating system's is used.
		"verify", true,
		"timeout", int64(30),
		"headers", phparray.Of("User-Agent", UserAgent),
		// Security consideration: prevent the client from using environment variables to
		// configure the outbound proxy.
		"proxy", phparray.Of("http", nil, "https", nil, "no", phparray.New()),
	)
	settings := phparray.New()
	if f.Settings != nil {
		if s, ok := f.Settings.Get("http_client_config", nil).(*phparray.Array); ok {
			settings = s
		}
	}
	merged := utility.MergeDeep(defaults, settings, config)
	return &Client{Client: buildClient(merged, f.Transport), config: merged}
}

func buildClient(config *phparray.Array, base http.RoundTripper) *http.Client {
	var transport http.RoundTripper
	if base != nil {
		transport = base
	} else {
		t := http.DefaultTransport.(*http.Transport).Clone()
		t.Proxy = nil
		if !phparray.ToBool(config.Value("verify")) {
			t.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // the verify option, as Guzzle has it
		}
		transport = t
	}
	headers := http.Header{}
	if h, ok := config.Value("headers").(*phparray.Array); ok {
		for k, v := range h.All() {
			headers.Set(phparray.ScalarString(k), phparray.ScalarString(v))
		}
	}
	timeout := time.Duration(0)
	if v := config.Value("timeout"); v != nil {
		if n, ok := v.(float64); ok {
			timeout = time.Duration(n * float64(time.Second))
		} else {
			timeout = time.Duration(phparray.ToInt(v)) * time.Second
		}
	}
	return &http.Client{Transport: headerTransport{base: transport, headers: headers}, Timeout: timeout}
}

// headerTransport adds the client's default headers to requests that do not set them.
type headerTransport struct {
	base    http.RoundTripper
	headers http.Header
}

func (t headerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if len(t.headers) > 0 {
		r = r.Clone(r.Context())
		for k, v := range t.headers {
			if r.Header.Get(k) == "" {
				r.Header[k] = v
			}
		}
	}
	return t.base.RoundTrip(r)
}

// TrustedHostsRequestFactory is TrustedHostsRequestFactory: it gives requests made without a
// host (or with "localhost", for a site that is not localhost) the site's host, so they pass
// the trusted host patterns.
type TrustedHostsRequestFactory struct {
	Host string
}

// CreateRequest is createRequest() for a Go request: r's Host is set when empty, or
// "localhost" while the factory's host is not.
func (f TrustedHostsRequestFactory) CreateRequest(r *http.Request) *http.Request {
	if r.Host == "" || (r.Host == "localhost" && f.Host != "localhost") {
		r.Host = f.Host
	}
	return r
}
