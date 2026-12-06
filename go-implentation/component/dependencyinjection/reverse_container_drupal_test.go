// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/DependencyInjection/ReverseContainerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package dependencyinjection_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ReverseContainerTest_testGetId ports:
//
//	public function testGetId(): void {
//	  $container = new ContainerBuilder();
//	  $service = new \stdClass();
//	  $container->set('bar', $service);
//
//	  $reverse_container = new ReverseContainer($container);
//
//	  $this->assertSame('bar', $reverse_container->getId($service));
//	  $non_service = new \stdClass();
//	  $this->assertNull($reverse_container->getId($non_service));
//	  $this->assertSame('service_container', $reverse_container->getId($container));
//	}
func ReverseContainerTest_testGetId(t *testing.T) {
	testkit.TODO(t)
}

// ReverseContainerTest_testRecordContainer ports:
//
//	public function testRecordContainer(): void {
//	  $container = new ContainerBuilder();
//	  $service = new \stdClass();
//	  $container->set('bar', $service);
//
//	  $reverse_container = new ReverseContainer($container);
//	  $reverse_container->recordContainer();
//
//	  $container = new ContainerBuilder();
//	  $reverse_container = new ReverseContainer($container);
//
//	  // New container does not have a bar service.
//	  $this->assertNull($reverse_container->getId($service));
//
//	  // Add the bar service to make the lookup based on the old object work as
//	  // expected.
//	  $container->set('bar', new \stdClass());
//	  $this->assertSame('bar', $reverse_container->getId($service));
//	}
func ReverseContainerTest_testRecordContainer(t *testing.T) {
	testkit.TODO(t)
}
