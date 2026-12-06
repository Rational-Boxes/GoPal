// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/ConfigFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ConfigFactoryTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->storage = $this->createMock('Drupal\Core\Config\StorageInterface');
//	  $this->eventDispatcher = $this->createMock('Symfony\Contracts\EventDispatcher\EventDispatcherInterface');
//	  $this->typedConfig = $this->createMock('\Drupal\Core\Config\TypedConfigManagerInterface');
//	  $this->configFactory = new ConfigFactory($this->storage, $this->eventDispatcher, $this->typedConfig);
//
//	  $this->cacheTagsInvalidator = $this->createMock('Drupal\Core\Cache\CacheTagsInvalidatorInterface');
//
//	  $container = new ContainerBuilder();
//	  $container->set('cache_tags.invalidator', $this->cacheTagsInvalidator);
//	  \Drupal::setContainer($container);
//	}
func ConfigFactoryTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// ConfigFactoryTest_testRename ports:
//
//	public function testRename(): void {
//	  $old = new Config($this->randomMachineName(), $this->storage, $this->eventDispatcher, $this->typedConfig);
//	  $new = new Config($this->randomMachineName(), $this->storage, $this->eventDispatcher, $this->typedConfig);
//
//	  $this->storage->expects($this->exactly(2))
//	    ->method('readMultiple')
//	    ->willReturnMap([
//	      [[$old->getName()], $old->getRawData()],
//	      [[$new->getName()], $new->getRawData()],
//	    ]);
//
//	  $this->cacheTagsInvalidator->expects($this->once())
//	    ->method('invalidateTags')
//	    ->with($old->getCacheTags());
//
//	  $this->storage->expects($this->once())
//	    ->method('rename')
//	    ->with($old->getName(), $new->getName());
//
//	  $this->configFactory->rename($old->getName(), $new->getName());
//	}
func ConfigFactoryTest_testRename(t *testing.T) {
	testkit.TODO(t)
}
