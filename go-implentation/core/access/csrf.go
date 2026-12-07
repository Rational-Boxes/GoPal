package access

import (
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/site"
)

// MetadataBag is the part of Drupal\Core\Session\MetadataBag that the CSRF token generator
// uses: the session's CSRF token seed ("" when there is none).
type MetadataBag interface {
	CSRFTokenSeed() string
	SetCSRFTokenSeed(seed string)
}

// PrivateKey is Drupal\Core\PrivateKey: the site's private key (state system.private_key).
type PrivateKey interface {
	Get() string
}

// PrivateKeyString is a fixed private key.
type PrivateKeyString string

// Get returns the key.
func (k PrivateKeyString) Get() string { return string(k) }

// HashSalt is Settings::getHashSalt(); *site.Settings implements it. It returns an error
// (site.ErrMissingHashSalt) when the salt is empty.
type HashSalt interface {
	HashSalt() (string, error)
}

// ErrNoSession is returned when the generator has no session metadata for the context.
var ErrNoSession = errors.New("access: no session metadata for the CSRF token generator")

// CsrfTokenGenerator is Drupal\Core\Access\CsrfTokenGenerator: tokens are
// Crypt::hmacBase64($value, $seed . $private_key . $hash_salt), where the seed is kept in
// the session's metadata bag. The algorithm is the one session.CSRFTokenGenerator uses.
//
// PHP's generator is built per request around the session's MetadataBag; a Go generator is
// shared, so it finds the request's bag through SessionMetadata.
type CsrfTokenGenerator struct {
	PrivateKey PrivateKey
	// SessionMetadata is the request's session metadata bag.
	SessionMetadata func(ctx context.Context) MetadataBag
	Settings        HashSalt
}

var _ CSRFTokens = (*CsrfTokenGenerator)(nil)

// NewCsrfTokenGenerator is `new CsrfTokenGenerator($private_key, $session_metadata)` with
// one fixed metadata bag, plus the settings PHP reads statically.
func NewCsrfTokenGenerator(privateKey PrivateKey, sessionMetadata MetadataBag, settings HashSalt) *CsrfTokenGenerator {
	return &CsrfTokenGenerator{
		PrivateKey:      privateKey,
		SessionMetadata: func(context.Context) MetadataBag { return sessionMetadata },
		Settings:        settings,
	}
}

func (g *CsrfTokenGenerator) bag(ctx context.Context) MetadataBag {
	if g.SessionMetadata == nil {
		return nil
	}
	return g.SessionMetadata(ctx)
}

// Get is get(): the token for value, creating the session's seed if needed.
func (g *CsrfTokenGenerator) Get(ctx context.Context, value string) (string, error) {
	bag := g.bag(ctx)
	if bag == nil {
		return "", ErrNoSession
	}
	seed := bag.CSRFTokenSeed()
	if seed == "" {
		seed = utility.RandomBytesBase64(32)
		bag.SetCSRFTokenSeed(seed)
	}
	return g.computeToken(seed, value)
}

// Validate is validate(): whether token is value's token in this session. PHP's non-string
// tokens (which it rejects) cannot occur in Go.
func (g *CsrfTokenGenerator) Validate(ctx context.Context, token, value string) (bool, error) {
	bag := g.bag(ctx)
	if bag == nil {
		return false, nil
	}
	seed := bag.CSRFTokenSeed()
	if seed == "" {
		return false, nil
	}
	want, err := g.computeToken(seed, value)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare([]byte(want), []byte(token)) == 1, nil
}

func (g *CsrfTokenGenerator) computeToken(seed, value string) (string, error) {
	if g.Settings == nil {
		return "", site.ErrMissingHashSalt
	}
	salt, err := g.Settings.HashSalt()
	if err != nil {
		return "", err
	}
	key := ""
	if g.PrivateKey != nil {
		key = g.PrivateKey.Get()
	}
	return utility.HmacBase64(value, seed+key+salt), nil
}

// RouteProcessorCsrf is Drupal\Core\Access\RouteProcessorCsrf: it adds the token query
// argument to the URLs of _csrf_token routes. For HTML responses with bubbleable metadata
// the token is a placeholder replaced at the last moment (renderPlaceholderCsrfToken), so
// links stay cacheable.
type RouteProcessorCsrf struct {
	CsrfToken CSRFTokens
	// RequestFormat is the current request's getRequestFormat(); nil means "html" (Symfony's
	// default when the request has no _format attribute).
	RequestFormat func(ctx context.Context) string
}

func (p *RouteProcessorCsrf) requestFormat(ctx context.Context) string {
	if p.RequestFormat == nil {
		return "html"
	}
	return p.RequestFormat(ctx)
}

// ProcessOutbound is processOutbound(). parameters is PHP's &$parameters; bubbleableMetadata
// may be nil.
//
// PHP lets a missing hash salt throw out of URL generation; Go's outbound processors cannot
// fail, so the error is logged and the token left empty (which never validates).
func (p *RouteProcessorCsrf) ProcessOutbound(ctx context.Context, routeName string, route Route, parameters *phparray.Array, bubbleableMetadata *render.BubbleableMetadata) {
	if !route.GetRequirements().Has("_csrf_token") {
		return
	}
	path := GenerateRoutePath(route, parameters)
	// Adding this to the parameters means it will get merged into the query string when the
	// route is compiled.
	if bubbleableMetadata == nil || p.requestFormat(ctx) != "html" {
		token, err := p.CsrfToken.Get(ctx, path)
		if err != nil {
			slog.ErrorContext(ctx, "CSRF token generation failed", "route", routeName, "error", err)
		}
		parameters.Set("token", token)
		// Tokens are per session; the response carrying the URL must vary by session so it
		// isn't cached across users sharing other contexts.
		if bubbleableMetadata != nil {
			bubbleableMetadata.AddCacheContexts([]string{"session"})
		}
		return
	}
	// Generate a placeholder and a render array to replace it.
	placeholder := utility.HashBase64(path)
	placeholderRenderArray := phparray.Of(
		"#lazy_builder", phparray.List("route_processor_csrf:renderPlaceholderCsrfToken", phparray.List(path)),
	)
	// Instead of setting an actual CSRF token as the query string, we set the placeholder,
	// which will be replaced at the very last moment.
	parameters.Set("token", placeholder)
	bubbleableMetadata.AddAttachments(phparray.Of("placeholders", phparray.Of(placeholder, placeholderRenderArray)))
}

// RenderPlaceholderCsrfToken is renderPlaceholderCsrfToken(): the lazy builder that replaces
// the placeholder with the session's token.
func (p *RouteProcessorCsrf) RenderPlaceholderCsrfToken(ctx context.Context, path string) (*phparray.Array, error) {
	token, err := p.CsrfToken.Get(ctx, path)
	if err != nil {
		return nil, err
	}
	return phparray.Of(
		"#markup", token,
		// Tokens are per session.
		"#cache", phparray.Of("contexts", phparray.List("session")),
	), nil
}

// TrustedCallbacks is trustedCallbacks().
func (*RouteProcessorCsrf) TrustedCallbacks() []string {
	return []string{"renderPlaceholderCsrfToken"}
}
