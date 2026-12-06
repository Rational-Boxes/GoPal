// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ExtensionSerializationTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ExtensionSerializationTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  vfsStream::setup('dummy_app_root');
//	  vfsStream::create([
//	    'core' => [
//	      'modules' => [
//	        'system' => [
//	          'system.info.yml' => file_get_contents($this->root . '/core/modules/system/system.info.yml'),
//	        ],
//	      ],
//	    ],
//	  ]);
//	}
func ExtensionSerializationTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// ExtensionSerializationTest_testServiceAppRouteUsage ports:
//
//	public function testServiceAppRouteUsage(): void {
//	  $container = new ContainerBuilder();
//	  // Set a dummy container app.root to test against.
//	  $container->setParameter('app.root', 'vfs://dummy_app_root');
//	  \Drupal::setContainer($container);
//	  // Instantiate an Extension object for testing unserialization.
//	  $extension = new Extension($container->getParameter('app.root'), 'module', 'core/modules/system/system.info.yml', 'system.module');
//	  $extension = unserialize(serialize($extension));
//	  $reflected_root = new \ReflectionProperty($extension, 'root');
//	  $this->assertEquals('vfs://dummy_app_root', $reflected_root->getValue($extension));
//
//	  // Change the app root and test serializing and unserializing again.
//	  $container->setParameter('app.root', 'vfs://dummy_app_root2');
//	  \Drupal::setContainer($container);
//	  $extension = unserialize(serialize($extension));
//	  $reflected_root = new \ReflectionProperty($extension, 'root');
//	  $this->assertEquals('vfs://dummy_app_root2', $reflected_root->getValue($extension));
//	}
func ExtensionSerializationTest_testServiceAppRouteUsage(t *testing.T) {
	testkit.TODO(t)
}

// ExtensionSerializationTest_testPublicProperties ports:
//
//	public function testPublicProperties(): void {
//	  $container = new ContainerBuilder();
//	  // Set a dummy container app.root to test against.
//	  $container->setParameter('app.root', 'vfs://dummy_app_root');
//	  \Drupal::setContainer($container);
//	  $extension = new Extension($container->getParameter('app.root'), 'module', 'core/modules/system/system.info.yml', 'system.module');
//	  // Assign a public property dynamically.
//	  $extension->test = 'foo';
//	  $extension = unserialize(serialize($extension));
//	  $this->assertSame('foo', $extension->test);
//	}
func ExtensionSerializationTest_testPublicProperties(t *testing.T) {
	testkit.TODO(t)
}
