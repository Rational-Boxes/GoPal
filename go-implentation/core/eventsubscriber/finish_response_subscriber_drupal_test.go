// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/EventSubscriber/FinishResponseSubscriberTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package eventsubscriber_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/httpfoundation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/eventsubscriber"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// nullRequestPolicy and nullResponsePolicy are the mocked policies: check() returns NULL.
type nullRequestPolicy struct{}

func (nullRequestPolicy) Check(*routing.Request) (string, error) { return "", nil }

type nullResponsePolicy struct{}

func (nullResponsePolicy) Check(*httpfoundation.Response, *routing.Request) (string, error) {
	return "", nil
}

// fixedContexts is the mocked cache contexts manager: optimizeTokens() returns its list.
type fixedContexts []string

func (f fixedContexts) OptimizeTokens(context.Context, []string) ([]string, error) { return f, nil }

// finishResponseFixture holds the setUp() mocks.
var finishResponseFixture struct {
	contexts eventsubscriber.CacheContextsOptimizer
}

// newFinishResponseSubscriber is new FinishResponseSubscriber(...) with the mocks: the
// language manager returns "en", the policies return NULL, and getConfigFactoryStub() has
// no cache.page.max_age.
func newFinishResponseSubscriber(debug bool) *eventsubscriber.FinishResponseSubscriber {
	return &eventsubscriber.FinishResponseSubscriber{
		CurrentLanguage:          func(context.Context) string { return "en" },
		RequestPolicy:            nullRequestPolicy{},
		ResponsePolicy:           nullResponsePolicy{},
		CacheContexts:            finishResponseFixture.contexts,
		RequestTime:              time.Now,
		DebugCacheabilityHeaders: debug,
	}
}

// FinishResponseSubscriberTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->kernel = $this->createMock(HttpKernelInterface::class);
//	  $this->languageManager = $this->createMock(LanguageManagerInterface::class);
//	  $this->requestPolicy = $this->createMock(RequestPolicyInterface::class);
//	  $this->responsePolicy = $this->createMock(ResponsePolicyInterface::class);
//	  $this->cacheContextsManager = $this->createMock(CacheContextsManager::class);
//	  $this->time = $this->createMock(TimeInterface::class);
//	}
func FinishResponseSubscriberTest_setUp(t *testing.T) {
	// adapt: the mocks are the fakes above; the cache contexts manager returns no tokens
	// until a test sets optimizeTokens().
	finishResponseFixture.contexts = fixedContexts(nil)
}

// FinishResponseSubscriberTest_testDefaultHeaders ports:
//
//	public function testDefaultHeaders(): void {
//	  $finishSubscriber = new FinishResponseSubscriber(
//	    $this->languageManager,
//	    $this->getConfigFactoryStub(),
//	    $this->requestPolicy,
//	    $this->responsePolicy,
//	    $this->cacheContextsManager,
//	    $this->time,
//	    FALSE
//	  );
//
//	  $this->languageManager->method('getCurrentLanguage')
//	    ->willReturn(new Language(['id' => 'en']));
//
//	  $request = $this->createMock(Request::class);
//	  $response = $this->createMock(Response::class);
//	  $response->headers = new ResponseHeaderBag();
//	  $event = new ResponseEvent($this->kernel, $request, HttpKernelInterface::MAIN_REQUEST, $response);
//
//	  $finishSubscriber->onRespond($event);
//
//	  $this->assertEquals(['en'], $response->headers->all('Content-language'));
//	  $this->assertEquals(['nosniff'], $response->headers->all('X-Content-Type-Options'));
//	  $this->assertEquals(['SAMEORIGIN'], $response->headers->all('X-Frame-Options'));
//	}
func FinishResponseSubscriberTest_testDefaultHeaders(t *testing.T) {
	finishSubscriber := newFinishResponseSubscriber(false)

	request := routing.NewRequest()
	response := httpfoundation.NewResponse("", 200)
	event := eventsubscriber.NewResponseEvent(request, true, response)

	assert.NoError(t, finishSubscriber.OnRespond(context.Background(), event))

	assert.Equal(t, []string{"en"}, response.Headers.All("Content-language"))
	assert.Equal(t, []string{"nosniff"}, response.Headers.All("X-Content-Type-Options"))
	assert.Equal(t, []string{"SAMEORIGIN"}, response.Headers.All("X-Frame-Options"))
}

// FinishResponseSubscriberTest_testExistingHeaders ports:
//
//	public function testExistingHeaders(): void {
//	  $finishSubscriber = new FinishResponseSubscriber(
//	    $this->languageManager,
//	    $this->getConfigFactoryStub(),
//	    $this->requestPolicy,
//	    $this->responsePolicy,
//	    $this->cacheContextsManager,
//	    $this->time,
//	    FALSE
//	  );
//
//	  $this->languageManager->method('getCurrentLanguage')
//	    ->willReturn(new Language(['id' => 'en']));
//
//	  $request = $this->createMock(Request::class);
//	  $response = $this->createMock(Response::class);
//	  $response->headers = new ResponseHeaderBag();
//	  $event = new ResponseEvent($this->kernel, $request, HttpKernelInterface::MAIN_REQUEST, $response);
//
//	  $response->headers->set('X-Content-Type-Options', 'foo');
//	  $response->headers->set('X-Frame-Options', 'DENY');
//
//	  $finishSubscriber->onRespond($event);
//
//	  $this->assertEquals(['en'], $response->headers->all('Content-language'));
//	  // 'X-Content-Type-Options' will be unconditionally set by core.
//	  $this->assertEquals(['nosniff'], $response->headers->all('X-Content-Type-Options'));
//	  $this->assertEquals(['DENY'], $response->headers->all('X-Frame-Options'));
//	}
func FinishResponseSubscriberTest_testExistingHeaders(t *testing.T) {
	finishSubscriber := newFinishResponseSubscriber(false)

	request := routing.NewRequest()
	response := httpfoundation.NewResponse("", 200)
	event := eventsubscriber.NewResponseEvent(request, true, response)

	response.Headers.Set("X-Content-Type-Options", "foo")
	response.Headers.Set("X-Frame-Options", "DENY")

	assert.NoError(t, finishSubscriber.OnRespond(context.Background(), event))

	assert.Equal(t, []string{"en"}, response.Headers.All("Content-language"))
	// 'X-Content-Type-Options' will be unconditionally set by core.
	assert.Equal(t, []string{"nosniff"}, response.Headers.All("X-Content-Type-Options"))
	assert.Equal(t, []string{"DENY"}, response.Headers.All("X-Frame-Options"))
}

// FinishResponseSubscriberTest_testDebugHeaders ports:
//
//	public function testDebugHeaders(): void {
//	  $finishSubscriber = new FinishResponseSubscriber(
//	    $this->languageManager,
//	    $this->getConfigFactoryStub(),
//	    $this->requestPolicy,
//	    $this->responsePolicy,
//	    $this->cacheContextsManager,
//	    $this->time,
//	    TRUE
//	  );
//
//	  $this->languageManager->method('getCurrentLanguage')
//	    ->willReturn(new Language(['id' => 'en']));
//
//	  $this->cacheContextsManager->method('optimizeTokens')
//	    ->willReturn(['context1', 'context2']);
//
//	  $request = $this->createStub(Request::class);
//	  $response = $this->createStub(CacheableResponse::class);
//	  $response->headers = new ResponseHeaderBag();
//
//	  // Set cache tags, context, max-age.
//	  $cacheData = (new CacheableMetadata())
//	    ->setCacheTags(['tag1', 'tag2'])
//	    ->setCacheContexts(['context1', 'context2'])
//	    ->setCacheMaxAge(123);
//	  $response->method('getCacheableMetadata')
//	    ->willReturn($cacheData);
//
//	  $event = new ResponseEvent($this->kernel, $request, HttpKernelInterface::MAIN_REQUEST, $response);
//	  $finishSubscriber->onRespond($event);
//
//	  // Check that X-Drupal-Cache-Tags is in the response header.
//	  $this->assertSame(['tag1 tag2'], $response->headers->all('X-Drupal-Cache-Tags'));
//	  $this->assertSame(['context1 context2'], $response->headers->all('X-Drupal-Cache-Contexts'));
//	  $this->assertSame(['123'], $response->headers->all('X-Drupal-Cache-Max-Age'));
//	}
func FinishResponseSubscriberTest_testDebugHeaders(t *testing.T) {
	finishResponseFixture.contexts = fixedContexts{"context1", "context2"}
	finishSubscriber := newFinishResponseSubscriber(true)

	request := routing.NewRequest()
	// adapt: a real CacheableResponse instead of a stub returning the metadata.
	response := cache.NewCacheableResponse("", 200)

	// Set cache tags, context, max-age.
	response.CacheableMetadata().
		SetCacheTags([]string{"tag1", "tag2"}).
		SetCacheContexts([]string{"context1", "context2"}).
		SetCacheMaxAge(123)

	event := eventsubscriber.NewResponseEvent(request, true, response)
	assert.NoError(t, finishSubscriber.OnRespond(context.Background(), event))

	// Check that X-Drupal-Cache-Tags is in the response header.
	assert.Equal(t, []string{"tag1 tag2"}, response.Headers.All("X-Drupal-Cache-Tags"))
	assert.Equal(t, []string{"context1 context2"}, response.Headers.All("X-Drupal-Cache-Contexts"))
	assert.Equal(t, []string{"123"}, response.Headers.All("X-Drupal-Cache-Max-Age"))
}

// FinishResponseSubscriberTest_testDebugCacheTagAndCacheContextsHeadersLength ports:
//
//	public function testDebugCacheTagAndCacheContextsHeadersLength(): void {
//	  $finishSubscriber = new FinishResponseSubscriber(
//	    $this->languageManager,
//	    $this->getConfigFactoryStub(),
//	    $this->requestPolicy,
//	    $this->responsePolicy,
//	    $this->cacheContextsManager,
//	    $this->time,
//	    TRUE
//	  );
//
//	  $this->languageManager->method('getCurrentLanguage')
//	    ->willReturn(new Language(['id' => 'en']));
//
//	  $request = $this->createStub(Request::class);
//	  $response = $this->createStub(CacheableResponse::class);
//	  $response->headers = new ResponseHeaderBag();
//
//	  // Create multiple cache tags that add up to more than 8k bytes. Each tag is
//	  // 15 bytes. The tags imploded together will have a space between
//	  // each value, so the total length is 8015.
//	  for ($i = 0; $i < 501; $i++) {
//	    $tags[] = 'cache-tag:' . str_pad("$i", 5, '0', STR_PAD_LEFT);
//	  }
//
//	  // For contexts, create multiple values that add up to more than 16k. Each
//	  // context is 19 bytes. The contexts imploded together will have a space
//	  // between each value, so the total length is 16019.
//	  for ($i = 0; $i < 801; $i++) {
//	    $contexts[] = 'cache-context:' . str_pad("$i", 5, '0', STR_PAD_LEFT);
//	  }
//
//	  $this->cacheContextsManager->method('optimizeTokens')
//	    ->willReturn($contexts);
//
//	  $cacheData = (new CacheableMetadata())
//	    ->setCacheTags($tags);
//
//	  $response->method('getCacheableMetadata')
//	    ->willReturn($cacheData);
//
//	  $event = new ResponseEvent($this->kernel, $request, HttpKernelInterface::MAIN_REQUEST, $response);
//	  $finishSubscriber->onRespond($event);
//
//	  // Check that X-Drupal-Cache-Tags has been split into two lines.
//	  $headers = (string) $response->headers;
//	  $this->assertEquals(2, substr_count($headers, 'X-Drupal-Cache-Tags: '));
//	  // Check that X-Drupal-Cache-Contexts has been split into three lines.
//	  $this->assertEquals(3, substr_count($headers, 'X-Drupal-Cache-Contexts: '));
//	}
func FinishResponseSubscriberTest_testDebugCacheTagAndCacheContextsHeadersLength(t *testing.T) {
	// Create multiple cache tags that add up to more than 8k bytes. Each tag is 15 bytes.
	// The tags imploded together will have a space between each value, so the total
	// length is 8015.
	var tags []string
	for i := 0; i < 501; i++ {
		tags = append(tags, fmt.Sprintf("cache-tag:%05d", i))
	}

	// For contexts, create multiple values that add up to more than 16k. Each context is
	// 19 bytes. The contexts imploded together will have a space between each value, so
	// the total length is 16019.
	var contexts []string
	for i := 0; i < 801; i++ {
		contexts = append(contexts, fmt.Sprintf("cache-context:%05d", i))
	}

	finishResponseFixture.contexts = fixedContexts(contexts)
	finishSubscriber := newFinishResponseSubscriber(true)

	request := routing.NewRequest()
	response := cache.NewCacheableResponse("", 200)
	response.CacheableMetadata().SetCacheTags(tags)

	event := eventsubscriber.NewResponseEvent(request, true, response)
	assert.NoError(t, finishSubscriber.OnRespond(context.Background(), event))

	// Check that X-Drupal-Cache-Tags has been split into two lines.
	headers := response.Headers.String()
	assert.Equal(t, 2, strings.Count(headers, "X-Drupal-Cache-Tags: "))
	// Check that X-Drupal-Cache-Contexts has been split into three lines.
	assert.Equal(t, 3, strings.Count(headers, "X-Drupal-Cache-Contexts: "))
}
