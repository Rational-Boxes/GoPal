// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/UnsupportedRouteAttributePropertiesTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// UnsupportedRouteAttributePropertiesTest_testException ports:
//
//	#[DataProvider('providerTestException')]
//	public function testException(string $class, string $message): void {
//	  $discovery = new AttributeRouteDiscovery(new \ArrayIterator());
//	  $reflection = new \ReflectionClass($discovery);
//	  $method = $reflection->getMethod('createRouteCollection');
//	  $this->expectException(UnsupportedRouteAttributePropertyException::class);
//	  $this->expectExceptionMessage($message);
//	  $method->invoke($discovery, $class);
//	}
func UnsupportedRouteAttributePropertiesTest_testException(t *testing.T, a testkit.Args) {
	testkit.Skip(t, "PHP attribute route discovery (#[Route] on controller classes, found by reflection) has no Go counterpart: Go routes come from routing.yml and Go registrations")
}
