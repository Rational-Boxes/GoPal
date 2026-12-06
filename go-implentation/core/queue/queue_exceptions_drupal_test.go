// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Queue/QueueExceptionsTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package queue_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/queue"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// QueueExceptionsTest_testDelayedRequeueExceptionCallsParentConstructor ports:
//
//	public function testDelayedRequeueExceptionCallsParentConstructor(): void {
//	  $without_previous = new DelayedRequeueException(50, 'Delay the processing.');
//	  static::assertSame(50, $without_previous->getDelay());
//	  static::assertSame('Delay the processing.', $without_previous->getMessage());
//	  static::assertSame(0, $without_previous->getCode());
//	  static::assertNull($without_previous->getPrevious());
//
//	  $with_previous = new DelayedRequeueException(100, 'Increase the delay.', 200, $without_previous);
//	  static::assertSame(100, $with_previous->getDelay());
//	  static::assertSame('Increase the delay.', $with_previous->getMessage());
//	  static::assertSame(200, $with_previous->getCode());
//	  static::assertSame($without_previous, $with_previous->getPrevious());
//	}
func QueueExceptionsTest_testDelayedRequeueExceptionCallsParentConstructor(t *testing.T) {
	withoutPrevious := queue.NewDelayedRequeueError(50, "Delay the processing.", 0, nil)
	assert.Same(t, 50, withoutPrevious.Delay())
	assert.Same(t, "Delay the processing.", withoutPrevious.Error())
	assert.Same(t, 0, withoutPrevious.Code)
	assert.Nil(t, withoutPrevious.Unwrap())
	withPrevious := queue.NewDelayedRequeueError(100, "Increase the delay.", 200, withoutPrevious)
	assert.Same(t, 100, withPrevious.Delay())
	assert.Same(t, "Increase the delay.", withPrevious.Error())
	assert.Same(t, 200, withPrevious.Code)
	assert.Same(t, error(withoutPrevious), withPrevious.Unwrap())
}
