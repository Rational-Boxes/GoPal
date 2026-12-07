package eventsubscriber

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/httpfoundation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/pagecache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// responseHeaderLineMaxLength is RESPONSE_HEADER_LINE_MAX_LENGTH: the character length
// limit for Drupal cache headers. Apache has a hardcoded limit of 8190 bytes for response
// header line length, so this value is set slightly below that.
const responseHeaderLineMaxLength = 8000

// responseHeaderCacheItemSeparator is RESPONSE_HEADER_CACHE_ITEM_SEPARATOR: the debug
// headers' values are space-separated for legibility.
const responseHeaderCacheItemSeparator = " "

// ExpiresNoCache is the date setExpiresNoCache() gives the Expires header: 19-Nov-1978
// 05:00:00 UTC.
var ExpiresNoCache = time.Date(1978, time.November, 19, 5, 0, 0, 0, time.UTC)

// CacheContextsOptimizer is the part of CacheContextsManager the debug headers use.
type CacheContextsOptimizer interface {
	OptimizeTokens(ctx context.Context, tokens []string) ([]string, error)
}

// FinishResponseSubscriber is Drupal\Core\EventSubscriber\FinishResponseSubscriber: the
// Content-language, X-Content-Type-Options, X-Frame-Options, Cache-Control and Expires
// headers of every main response, and the debug cacheability headers.
type FinishResponseSubscriber struct {
	// CurrentLanguage is $languageManager->getCurrentLanguage()->getId().
	CurrentLanguage func(ctx context.Context) string
	// MaxAge is system.performance cache.page.max_age.
	MaxAge int
	// RequestPolicy and ResponsePolicy are page_cache_request_policy and
	// page_cache_response_policy.
	RequestPolicy  pagecache.RequestPolicy
	ResponsePolicy pagecache.ResponsePolicy
	// CacheContexts is cache_contexts_manager (only used for the debug headers).
	CacheContexts CacheContextsOptimizer
	// RequestTime is $time->getRequestTime().
	RequestTime func() time.Time
	// DebugCacheabilityHeaders is the http.response.debug_cacheability_headers parameter.
	DebugCacheabilityHeaders bool
	// OmitVaryCookie is Settings::get('omit_vary_cookie').
	OmitVaryCookie bool
}

// OnAllResponds is onAllResponds(): every cacheable response, also a subrequest's, gets the
// http_response cache tag, so that every response can be invalidated (for example after
// rebuilding routes).
func (s *FinishResponseSubscriber) OnAllResponds(_ context.Context, event *ResponseEvent) error {
	if r, ok := event.Response().(cache.CacheableResponseInterface); ok {
		r.CacheableMetadata().AddCacheTags([]string{"http_response"})
	}
	return nil
}

// OnRespond is onRespond(): the headers of a successful main response.
func (s *FinishResponseSubscriber) OnRespond(ctx context.Context, event *ResponseEvent) error {
	if !event.IsMainRequest() {
		return nil
	}
	request := event.Request()
	wrapped := event.Response()
	response := wrapped.HTTPResponse()

	// Set the Content-language header.
	response.Headers.Set("Content-language", s.CurrentLanguage(ctx))

	// Prevent browsers from sniffing a response and picking a MIME type different from the
	// declared content-type, since that can lead to XSS and other vulnerabilities.
	// https://owasp.org/www-project-secure-headers
	response.Headers.Set("X-Content-Type-Options", "nosniff")
	if !response.Headers.Has("X-Frame-Options") {
		response.Headers.Set("X-Frame-Options", "SAMEORIGIN")
	}

	// If the current response isn't an implementation of the CacheableResponseInterface, we
	// assume that a Response is either explicitly not cacheable or that caching headers are
	// already set in another place.
	cacheable, ok := wrapped.(cache.CacheableResponseInterface)
	if !ok {
		if !s.isCacheControlCustomized(response) {
			s.setResponseNotCacheable(response, request)
		}
		// HTTP/1.0 proxies do not support the Vary header, so prevent any caching by
		// sending an Expires date in the past. HTTP/1.1 clients ignore the Expires header
		// if a Cache-Control: max-age directive is specified (see RFC 2616, section 14.9.3).
		if !response.Headers.Has("Expires") {
			s.setExpiresNoCache(response)
		}
		return nil
	}

	if s.DebugCacheabilityHeaders {
		// Expose the cache contexts and cache tags associated with this page in
		// X-Drupal-Cache-Contexts and X-Drupal-Cache-Tags headers respectively.
		metadata := cacheable.CacheableMetadata()
		s.addDebugCacheHeaders("X-Drupal-Cache-Tags", metadata.CacheTags(), response)
		contexts := metadata.CacheContexts()
		if s.CacheContexts != nil {
			var err error
			if contexts, err = s.CacheContexts.OptimizeTokens(ctx, contexts); err != nil {
				return err
			}
		}
		s.addDebugCacheHeaders("X-Drupal-Cache-Contexts", contexts, response)
		maxAge := strconv.Itoa(metadata.CacheMaxAge())
		switch metadata.CacheMaxAge() {
		case 0:
			maxAge = "0 (Uncacheable)"
		case -1:
			maxAge = "-1 (Permanent)"
		}
		response.Headers.Set("X-Drupal-Cache-Max-Age", maxAge)
	}

	requestResult, err := s.RequestPolicy.Check(request)
	if err != nil {
		return err
	}
	responseResult, err := s.ResponsePolicy.Check(response, request)
	if err != nil {
		return err
	}
	isCacheable := requestResult == pagecache.Allow && responseResult != pagecache.Deny

	// Add headers necessary to specify whether the response should be cached by proxies
	// and/or the browser.
	if isCacheable && s.MaxAge > 0 {
		if !s.isCacheControlCustomized(response) {
			// Only add the default Cache-Control header if the controller did not specify
			// one on the response.
			return s.setResponseCacheable(response, request)
		}
		return nil
	}
	// If either the policy forbids caching or the sites configuration does not allow to
	// add a max-age directive, then enforce a Cache-Control header declaring the response
	// as not cacheable.
	s.setResponseNotCacheable(response, request)
	return nil
}

// isCacheControlCustomized is isCacheControlCustomized(): whether the response's
// Cache-Control header was set explicitly. The header bag always has a Cache-Control
// header; it is "no-cache, private" when neither it nor ETag, Last-Modified or Expires were
// set, "private, must-revalidate" when one of those three was set but not Cache-Control.
func (s *FinishResponseSubscriber) isCacheControlCustomized(response *httpfoundation.Response) bool {
	// Symfony >= 3.2 explicitly removes the Cache-Control header for 301 redirects which do
	// not have a custom Cache-Control header. Treat those redirect responses as not
	// customized. See https://github.com/symfony/symfony/issues/17139
	if response.StatusCode() == http.StatusMovedPermanently && !response.Headers.Has("Cache-Control") {
		return false
	}
	cacheControl := response.Headers.Value("Cache-Control")
	return cacheControl != "no-cache, private" && cacheControl != "private, must-revalidate"
}

// setResponseNotCacheable is setResponseNotCacheable(): Cache-Control and Expires headers
// for a response which is not cacheable.
func (s *FinishResponseSubscriber) setResponseNotCacheable(response *httpfoundation.Response, _ *routing.Request) {
	s.setCacheControlNoCache(response)
	s.setExpiresNoCache(response)

	// There is no point in sending along headers necessary for cache revalidation, if
	// caching by proxies and browsers is denied in the first place. Therefore remove ETag,
	// Last-Modified and Vary in that case.
	response.SetEtag("", false)
	response.SetLastModified(nil)
	response.Headers.Remove("Vary")
}

// setResponseCacheable is setResponseCacheable(): Cache-Control, Expires, Last-Modified,
// ETag and Vary headers for a cacheable response.
func (s *FinishResponseSubscriber) setResponseCacheable(response *httpfoundation.Response, _ *routing.Request) error {
	// HTTP/1.0 proxies do not support the Vary header, so prevent any caching by sending an
	// Expires date in the past. HTTP/1.1 clients ignore the Expires header if a
	// Cache-Control: max-age directive is specified (see RFC 2616, section 14.9.3).
	if !response.Headers.Has("Expires") {
		s.setExpiresNoCache(response)
	}

	response.Headers.Set("Cache-Control", "public, max-age="+strconv.Itoa(s.MaxAge))

	// In order to support HTTP cache-revalidation, ensure that there is a Last-Modified and
	// an ETag header on the response.
	var timestamp int64
	if !response.Headers.Has("Last-Modified") {
		requestTime := s.RequestTime().UTC().Truncate(time.Second)
		timestamp = requestTime.Unix()
		response.SetLastModified(&requestTime)
	} else {
		lastModified, err := response.LastModified()
		if err != nil {
			return err
		}
		timestamp = lastModified.Unix()
	}
	response.SetEtag(strconv.FormatInt(timestamp, 10), false)

	// Allow HTTP proxies to cache pages for anonymous users without a session cookie. The
	// Vary header is used to indicates the set of request-header fields that fully
	// determines whether a cache is permitted to use the response to reply to a subsequent
	// request for a given URL without revalidation.
	if !response.HasVary() && !s.OmitVaryCookie {
		response.SetVary([]string{"Cookie"}, false)
	}
	return nil
}

// setCacheControlNoCache is setCacheControlNoCache(): caching disabled in the browser and
// for HTTP/1.1 proxies and clients.
func (s *FinishResponseSubscriber) setCacheControlNoCache(response *httpfoundation.Response) {
	response.Headers.Set("Cache-Control", "no-cache, must-revalidate")
}

// setExpiresNoCache is setExpiresNoCache(): caching disabled in ancient browsers and for
// HTTP/1.0 proxies and clients.
func (s *FinishResponseSubscriber) setExpiresNoCache(response *httpfoundation.Response) {
	expires := ExpiresNoCache
	response.SetExpires(&expires)
}

// addDebugCacheHeaders is addDebugCacheHeaders(): the values sorted, space-separated and
// wrapped into lines of at most RESPONSE_HEADER_LINE_MAX_LENGTH bytes, one header line each.
func (s *FinishResponseSubscriber) addDebugCacheHeaders(header string, values []string, response *httpfoundation.Response) {
	values = slices.Clone(values)
	slices.Sort(values)
	wrapped := wordwrap(strings.Join(values, responseHeaderCacheItemSeparator), responseHeaderLineMaxLength)
	response.Headers.SetValues(header, strings.Split(wrapped, "\n"), true)
}

// wordwrap is PHP's wordwrap($text, $width) (break "\n", no cut): each space where a line
// reaches width becomes a newline; a word longer than width stays whole.
func wordwrap(text string, width int) string {
	out := []byte(text)
	lastStart, lastSpace := 0, 0
	for current := 0; current < len(text); current++ {
		switch {
		case text[current] == '\n':
			lastStart, lastSpace = current+1, current+1
		case text[current] == ' ':
			if current-lastStart >= width {
				out[current] = '\n'
				lastStart = current + 1
			}
			lastSpace = current
		case current-lastStart >= width && lastStart != lastSpace:
			out[lastSpace] = '\n'
			lastStart = lastSpace + 1
		}
	}
	return string(out)
}

// Listeners are the subscriber's kernel.response listeners (getSubscribedEvents()):
// onRespond at priority 0 and onAllResponds at 16, so that it runs before onRespond.
func (s *FinishResponseSubscriber) Listeners() []ResponseListener {
	return []ResponseListener{
		{Name: "finish_response_subscriber:onRespond", Priority: 0, Listener: s.OnRespond},
		{Name: "finish_response_subscriber:onAllResponds", Priority: 16, Listener: s.OnAllResponds},
	}
}
