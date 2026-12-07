// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Logger/LoggerChannelFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package logger_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// LoggerChannelFactoryTest_testGet ports:
//
//	public function testGet(): void {
//	  $factory = new LoggerChannelFactory(
//	    $this->createMock(RequestStack::class),
//	    $this->createMock(AccountInterface::class),
//	  );
//
//	  // Ensure that when called with the same argument, always the same instance
//	  // will be returned.
//	  $this->assertSame($factory->get('test'), $factory->get('test'));
//	}
func LoggerChannelFactoryTest_testGet(t *testing.T) {
	// adapt: the request stack is the request scope in the context passed to Log().
	factory := logger.NewChannelFactory(fakeAccount{})
	// Ensure that when called with the same argument, always the same instance
	// will be returned.
	assert.True(t, factory.Get("test") == factory.Get("test"))
}
