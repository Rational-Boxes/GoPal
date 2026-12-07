// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/EventSubscriber/CsrfExceptionSubscriberTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package eventsubscriber_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/eventsubscriber"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// CsrfExceptionSubscriberTest_testOn403WithNullRouteDoesNothing ports:
//
//	public function testOn403WithNullRouteDoesNothing(): void {
//	  $subscriber = new CsrfExceptionSubscriber();
//
//	  $request = new Request();
//	  $kernel = $this->createStub(HttpKernelInterface::class);
//	  $exception = new AccessDeniedHttpException();
//
//	  $event = new ExceptionEvent($kernel, $request, HttpKernelInterface::MAIN_REQUEST, $exception);
//
//	  $subscriber->on403($event);
//
//	  $this->assertNull($event->getResponse());
//	}
func CsrfExceptionSubscriberTest_testOn403WithNullRouteDoesNothing(t *testing.T) {
	// The subscriber has no constructor arguments; on403() returns before generating a URL.
	subscriber := eventsubscriber.CsrfExceptionSubscriber{}

	request := routing.NewRequest()
	exception := routing.ErrAccessDenied

	event := eventsubscriber.NewExceptionEvent(request, exception)

	if err := subscriber.On403(context.Background(), event); err != nil {
		t.Fatal(err)
	}

	assert.Nil(t, event.Response())
}
