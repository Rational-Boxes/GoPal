// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Http/CacheableExceptionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package corehttp_test

import (
	"errors"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/corehttp"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// CacheableExceptionTest_testCacheableHttpException ports:
//
//	public function testCacheableHttpException(): void {
//	  $exception = new CacheableHttpException((new CacheableMetadata())->setCacheContexts(['route']), 500, 'test message', NULL, ['X-Drupal-Exception' => 'Test'], 123);
//	  $this->assertSame(['route'], $exception->getCacheContexts());
//	  $this->assertSame(500, $exception->getStatusCode());
//	  $this->assertSame('test message', $exception->getMessage());
//	  $this->assertSame(['X-Drupal-Exception' => 'Test'], $exception->getHeaders());
//	  $this->assertSame(123, $exception->getCode());
//	}
func CacheableExceptionTest_testCacheableHttpException(t *testing.T) {
	exception := corehttp.NewCacheableHTTPException(cache.NewCacheableMetadata().SetCacheContexts([]string{"route"}), 500, "test message", nil, phparray.Of("X-Drupal-Exception", "Test"), 123)
	assert.Equal(t, []string{"route"}, exception.CacheContexts())
	assert.Same(t, 500, exception.StatusCode())
	assert.Same(t, "test message", exception.Error())
	assert.Same(t, phparray.Of("X-Drupal-Exception", "Test"), exception.Headers)
	assert.Same(t, 123, exception.Code)
}

// CacheableExceptionTest_testExceptions ports:
//
//	#[DataProvider('providerTestExceptions')]
//	public function testExceptions($status_code, $class, $argument = NULL, $expected_headers = []): void {
//	  $cacheable_metadata = (new CacheableMetadata())->setCacheContexts(['route']);
//	  $message = "$class test message";
//	  $previous = new class('Error of PHP 7+') extends \Error {};
//	  if ($argument) {
//	    $exception = new $class($cacheable_metadata, $argument, $message, $previous, 123);
//	  }
//	  else {
//	    $exception = new $class($cacheable_metadata, $message, $previous, 123);
//	  }
//	  $this->assertSame(['route'], $exception->getCacheContexts());
//	  $this->assertSame($message, $exception->getMessage());
//	  $this->assertSame($status_code, $exception->getStatusCode());
//	  $this->assertSame($expected_headers, $exception->getHeaders());
//	  $this->assertSame($previous, $exception->getPrevious());
//	  $this->assertSame(123, $exception->getCode());
//	}
func CacheableExceptionTest_testExceptions(t *testing.T, a testkit.Args) {
	statusCode, class := int(a.Int(0)), a.Str(1)
	var argument any = a.Get(2, nil)
	expectedHeaders := testkit.ToArray(a.Get(3, testkit.List{}))
	cacheableMetadata := cache.NewCacheableMetadata().SetCacheContexts([]string{"route"})
	message := class + " test message"
	previous := errors.New("Error of PHP 7+")
	// adapt: `new $class(...)` becomes the constructor registered for the class name.
	var exception *corehttp.CacheableHTTPError
	if phparray.ToBool(testkit.Array(argument)) {
		ctor, ok := argumentConstructors[class]
		if !assert.True(t, ok, class) {
			return
		}
		exception = ctor(cacheableMetadata, argument, message, previous, 123)
	} else {
		ctor, ok := plainConstructors[class]
		if !assert.True(t, ok, class) {
			return
		}
		exception = ctor(cacheableMetadata, message, previous, 123)
	}
	assert.Equal(t, []string{"route"}, exception.CacheContexts())
	assert.Same(t, message, exception.Error())
	assert.Same(t, statusCode, exception.StatusCode())
	assert.Same(t, expectedHeaders, exception.Headers)
	assert.True(t, errors.Unwrap(exception) == previous)
	assert.Same(t, 123, exception.Code)
}

const ns = `Drupal\Core\Http\Exception\`

type plainCtor func(cacheability any, message string, previous error, code int) *corehttp.CacheableHTTPError
type argumentCtor func(cacheability any, argument any, message string, previous error, code int) *corehttp.CacheableHTTPError

// plainConstructors are the classes whose constructor takes no extra argument.
var plainConstructors = map[string]plainCtor{
	ns + "CacheableBadRequestHttpException":           corehttp.NewCacheableBadRequest,
	ns + "CacheableAccessDeniedHttpException":         corehttp.NewCacheableAccessDenied,
	ns + "CacheableNotFoundHttpException":             corehttp.NewCacheableNotFound,
	ns + "CacheableNotAcceptableHttpException":        corehttp.NewCacheableNotAcceptable,
	ns + "CacheableConflictHttpException":             corehttp.NewCacheableConflict,
	ns + "CacheableGoneHttpException":                 corehttp.NewCacheableGone,
	ns + "CacheableLengthRequiredHttpException":       corehttp.NewCacheableLengthRequired,
	ns + "CacheablePreconditionFailedHttpException":   corehttp.NewCacheablePreconditionFailed,
	ns + "CacheableUnsupportedMediaTypeHttpException": corehttp.NewCacheableUnsupportedMediaType,
	ns + "CacheableUnprocessableEntityHttpException":  corehttp.NewCacheableUnprocessableEntity,
	ns + "CacheablePreconditionRequiredHttpException": corehttp.NewCacheablePreconditionRequired,
}

// argumentConstructors are the classes whose constructor takes a challenge, an allow list
// or a retry-after value.
var argumentConstructors = map[string]argumentCtor{
	ns + "CacheableUnauthorizedHttpException": func(c any, arg any, m string, p error, code int) *corehttp.CacheableHTTPError {
		return corehttp.NewCacheableUnauthorized(c, testkit.ToStr(arg), m, p, code)
	},
	ns + "CacheableMethodNotAllowedHttpException": func(c any, arg any, m string, p error, code int) *corehttp.CacheableHTTPError {
		return corehttp.NewCacheableMethodNotAllowed(c, testkit.ToStrings(arg), m, p, code)
	},
	ns + "CacheableTooManyRequestsHttpException":    corehttp.NewCacheableTooManyRequests,
	ns + "CacheableServiceUnavailableHttpException": corehttp.NewCacheableServiceUnavailable,
}
