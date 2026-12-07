// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/TrustedRedirectResponseTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TrustedRedirectResponseTest_testSetTargetUrlWithInternalUrl ports:
//
//	public function testSetTargetUrlWithInternalUrl(): void {
//	  $redirect_response = new TrustedRedirectResponse('/example');
//	  $redirect_response->setTargetUrl('/example2');
//
//	  $this->assertEquals('/example2', $redirect_response->getTargetUrl());
//	}
func TrustedRedirectResponseTest_testSetTargetUrlWithInternalUrl(t *testing.T) {
	redirectResponse := routing.NewTrustedRedirectResponse("/example", 0)
	assert.NoError(t, redirectResponse.SetTargetURL(context.Background(), "/example2"))

	assert.Equal(t, "/example2", redirectResponse.TargetURL())
}

// TrustedRedirectResponseTest_testSetTargetUrlWithUntrustedUrl ports:
//
//	public function testSetTargetUrlWithUntrustedUrl(): void {
//	  $request_context = new RequestContext();
//	  $request_context->setCompleteBaseUrl('https://www.drupal.org');
//	  $container = new ContainerBuilder();
//	  $container->set('router.request_context', $request_context);
//	  \Drupal::setContainer($container);
//
//	  $redirect_response = new TrustedRedirectResponse('/example');
//
//	  $this->expectException(\InvalidArgumentException::class);
//	  $redirect_response->setTargetUrl('http://evil-url.com/example');
//	}
func TrustedRedirectResponseTest_testSetTargetUrlWithUntrustedUrl(t *testing.T) {
	requestContext := routing.NewRequestContext()
	requestContext.CompleteBaseURL = "https://www.drupal.org"
	// adapt: the container becomes the Services in the context.
	ctx := routing.WithServices(context.Background(), &routing.Services{RequestContext: requestContext})

	redirectResponse := routing.NewTrustedRedirectResponse("/example", 0)

	err := redirectResponse.SetTargetURL(ctx, "http://evil-url.com/example")
	assert.ErrorIs(t, err, routing.ErrInvalidArgument)
}

// TrustedRedirectResponseTest_testSetTargetUrlWithTrustedUrl ports:
//
//	public function testSetTargetUrlWithTrustedUrl(): void {
//	  $redirect_response = new TrustedRedirectResponse('/example');
//
//	  $redirect_response->setTrustedTargetUrl('http://good-external-url.com/example');
//	  $this->assertEquals('http://good-external-url.com/example', $redirect_response->getTargetUrl());
//	}
func TrustedRedirectResponseTest_testSetTargetUrlWithTrustedUrl(t *testing.T) {
	redirectResponse := routing.NewTrustedRedirectResponse("/example", 0)

	assert.NoError(t, redirectResponse.SetTrustedTargetURL(context.Background(), "http://good-external-url.com/example"))
	assert.Equal(t, "http://good-external-url.com/example", redirectResponse.TargetURL())
}

// TrustedRedirectResponseTest_testCreateFromRedirectResponse ports:
//
//	#[DataProvider('providerCreateFromRedirectResponse')]
//	public function testCreateFromRedirectResponse($redirect_response): void {
//	  $trusted_redirect_response = TrustedRedirectResponse::createFromRedirectResponse($redirect_response);
//
//	  // The trusted redirect response is always a CacheableResponseInterface
//	  // instance.
//	  $this->assertInstanceOf(CacheableResponseInterface::class, $trusted_redirect_response);
//
//	  // But it is only actually cacheable (non-zero max-age) if the redirect
//	  // response passed to TrustedRedirectResponse::createFromRedirectResponse()
//	  // is itself cacheable.
//	  $expected_cacheability = ($redirect_response instanceof CacheableResponseInterface) ? $redirect_response->getCacheableMetadata() : (new CacheableMetadata())->setCacheMaxAge(0);
//	  $this->assertEquals($expected_cacheability, $trusted_redirect_response->getCacheableMetadata());
//	}
func TrustedRedirectResponseTest_testCreateFromRedirectResponse(t *testing.T, a testkit.Args) {
	redirectResponse := trrRedirect(a.Get(0, nil).(testkit.New))
	trustedRedirectResponse := routing.TrustedRedirectFromRedirect(redirectResponse)

	// The trusted redirect response is always a CacheableResponseInterface instance.
	var _ routing.CacheableResponse = trustedRedirectResponse

	// But it is only actually cacheable (non-zero max-age) if the redirect response passed
	// to TrustedRedirectResponse::createFromRedirectResponse() is itself cacheable.
	var expected *cache.CacheableMetadata
	if c, ok := redirectResponse.(routing.CacheableResponse); ok {
		expected = c.CacheableMetadata()
	} else {
		expected = cache.NewCacheableMetadata().SetCacheMaxAge(0)
	}
	got := trustedRedirectResponse.CacheableMetadata()
	assert.Equal(t, expected.CacheContexts(), got.CacheContexts())
	assert.Equal(t, expected.CacheTags(), got.CacheTags())
	assert.Equal(t, expected.CacheMaxAge(), got.CacheMaxAge())
}

// trrResponse is Symfony's RedirectResponse.
type trrResponse struct{ url string }

func (r *trrResponse) TargetURL() string { return r.url }
func (r *trrResponse) StatusCode() int   { return 302 }

// trrCacheableResponse is Drupal\Core\Cache\CacheableRedirectResponse.
type trrCacheableResponse struct {
	trrResponse
	cacheability *cache.CacheableMetadata
}

func (r *trrCacheableResponse) CacheableMetadata() *cache.CacheableMetadata { return r.cacheability }

// trrRedirect builds a providerCreateFromRedirectResponse() response, applying its calls
// (addCacheableDependency() of a CacheableMetadata with addCacheTags()/setCacheMaxAge()).
func trrRedirect(n testkit.New) routing.Redirect {
	if n.Class == `Symfony\Component\HttpFoundation\RedirectResponse` {
		return &trrResponse{url: n.Args.Str(0)}
	}
	r := &trrCacheableResponse{trrResponse: trrResponse{url: n.Args.Str(0)}, cacheability: cache.NewCacheableMetadata()}
	for _, call := range n.Calls {
		dep := call.Args.Get(0, nil).(testkit.New)
		metadata := cache.NewCacheableMetadata()
		for _, c := range dep.Calls {
			switch c.Method {
			case "addCacheTags":
				metadata.AddCacheTags(c.Args.Strings(0))
			case "setCacheMaxAge":
				metadata.SetCacheMaxAge(int(c.Args.Int(0)))
			}
		}
		r.cacheability.AddCacheableDependency(metadata)
	}
	return r
}
