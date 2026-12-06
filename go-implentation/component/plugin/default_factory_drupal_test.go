// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Plugin/DefaultFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package plugin_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// DefaultFactoryTest_testGetPluginClassWithValidArrayPluginDefinition ports:
//
//	public function testGetPluginClassWithValidArrayPluginDefinition(): void {
//	  $plugin_class = Corn::class;
//	  $class = DefaultFactory::getPluginClass('corn', ['class' => $plugin_class]);
//
//	  $this->assertEquals($plugin_class, $class);
//	}
func DefaultFactoryTest_testGetPluginClassWithValidArrayPluginDefinition(t *testing.T) {
	testkit.TODO(t)
}

// DefaultFactoryTest_testGetPluginClassWithValidObjectPluginDefinition ports:
//
//	public function testGetPluginClassWithValidObjectPluginDefinition(): void {
//	  $plugin_class = Corn::class;
//	  $plugin_definition = $this->getMockBuilder(PluginDefinitionInterface::class)->getMock();
//	  $plugin_definition->expects($this->atLeastOnce())
//	    ->method('getClass')
//	    ->willReturn($plugin_class);
//	  $class = DefaultFactory::getPluginClass('corn', $plugin_definition);
//
//	  $this->assertEquals($plugin_class, $class);
//	}
func DefaultFactoryTest_testGetPluginClassWithValidObjectPluginDefinition(t *testing.T) {
	testkit.TODO(t)
}

// DefaultFactoryTest_testGetPluginClassWithMissingClassWithArrayPluginDefinition ports:
//
//	public function testGetPluginClassWithMissingClassWithArrayPluginDefinition(): void {
//	  $this->expectException(PluginException::class);
//	  $this->expectExceptionMessage('The plugin (corn) did not specify an instance class.');
//	  DefaultFactory::getPluginClass('corn', []);
//	}
func DefaultFactoryTest_testGetPluginClassWithMissingClassWithArrayPluginDefinition(t *testing.T) {
	testkit.TODO(t)
}

// DefaultFactoryTest_testGetPluginClassWithMissingClassWithObjectPluginDefinition ports:
//
//	public function testGetPluginClassWithMissingClassWithObjectPluginDefinition(): void {
//	  $this->expectException(PluginException::class);
//	  $this->expectExceptionMessage('The plugin (corn) did not specify an instance class.');
//	  DefaultFactory::getPluginClass('corn', $this->createStub(PluginDefinitionInterface::class));
//	}
func DefaultFactoryTest_testGetPluginClassWithMissingClassWithObjectPluginDefinition(t *testing.T) {
	testkit.TODO(t)
}

// DefaultFactoryTest_testGetPluginClassWithNotExistingClassWithArrayPluginDefinition ports:
//
//	public function testGetPluginClassWithNotExistingClassWithArrayPluginDefinition(): void {
//	  $this->expectException(PluginException::class);
//	  $this->expectExceptionMessage('Plugin (carrot) instance class "Drupal\Tests\Component\Plugin\Fixtures\vegetable\Carrot" does not exist.');
//	  DefaultFactory::getPluginClass('carrot', ['class' => 'Drupal\Tests\Component\Plugin\Fixtures\vegetable\Carrot']);
//	}
func DefaultFactoryTest_testGetPluginClassWithNotExistingClassWithArrayPluginDefinition(t *testing.T) {
	testkit.TODO(t)
}

// DefaultFactoryTest_testGetPluginClassWithNotExistingClassWithObjectPluginDefinition ports:
//
//	public function testGetPluginClassWithNotExistingClassWithObjectPluginDefinition(): void {
//	  $plugin_class = 'Drupal\Tests\Component\Plugin\Fixtures\vegetable\Carrot';
//	  $plugin_definition = $this->getMockBuilder(PluginDefinitionInterface::class)->getMock();
//	  $plugin_definition->expects($this->atLeastOnce())
//	    ->method('getClass')
//	    ->willReturn($plugin_class);
//	  $this->expectException(PluginException::class);
//	  DefaultFactory::getPluginClass('carrot', $plugin_definition);
//	}
func DefaultFactoryTest_testGetPluginClassWithNotExistingClassWithObjectPluginDefinition(t *testing.T) {
	testkit.TODO(t)
}

// DefaultFactoryTest_testGetPluginClassWithInterfaceWithArrayPluginDefinition ports:
//
//	public function testGetPluginClassWithInterfaceWithArrayPluginDefinition(): void {
//	  $plugin_class = Corn::class;
//	  $class = DefaultFactory::getPluginClass('corn', ['class' => $plugin_class], VegetableInterface::class);
//
//	  $this->assertEquals($plugin_class, $class);
//	}
func DefaultFactoryTest_testGetPluginClassWithInterfaceWithArrayPluginDefinition(t *testing.T) {
	testkit.TODO(t)
}

// DefaultFactoryTest_testGetPluginClassWithInterfaceWithObjectPluginDefinition ports:
//
//	public function testGetPluginClassWithInterfaceWithObjectPluginDefinition(): void {
//	  $plugin_class = Corn::class;
//	  $plugin_definition = $this->getMockBuilder(PluginDefinitionInterface::class)->getMock();
//	  $plugin_definition->expects($this->atLeastOnce())
//	    ->method('getClass')
//	    ->willReturn($plugin_class);
//	  $class = DefaultFactory::getPluginClass('corn', $plugin_definition, VegetableInterface::class);
//
//	  $this->assertEquals($plugin_class, $class);
//	}
func DefaultFactoryTest_testGetPluginClassWithInterfaceWithObjectPluginDefinition(t *testing.T) {
	testkit.TODO(t)
}

// DefaultFactoryTest_testGetPluginClassWithInterfaceAndInvalidClassWithArrayPluginDefinition ports:
//
//	public function testGetPluginClassWithInterfaceAndInvalidClassWithArrayPluginDefinition(): void {
//	  $this->expectException(PluginException::class);
//	  $this->expectExceptionMessage('Plugin "corn" (Drupal\Tests\Component\Plugin\Fixtures\vegetable\Broccoli) must implement interface Drupal\Tests\Component\Plugin\Fixtures\vegetable\VegetableInterface.');
//	  DefaultFactory::getPluginClass('corn', ['class' => Broccoli::class], VegetableInterface::class);
//	}
func DefaultFactoryTest_testGetPluginClassWithInterfaceAndInvalidClassWithArrayPluginDefinition(t *testing.T) {
	testkit.TODO(t)
}

// DefaultFactoryTest_testGetPluginClassWithInterfaceAndInvalidClassWithObjectPluginDefinition ports:
//
//	public function testGetPluginClassWithInterfaceAndInvalidClassWithObjectPluginDefinition(): void {
//	  $plugin_class = Broccoli::class;
//	  $plugin_definition = $this->getMockBuilder(PluginDefinitionInterface::class)->getMock();
//	  $plugin_definition->expects($this->atLeastOnce())
//	    ->method('getClass')
//	    ->willReturn($plugin_class);
//	  $this->expectException(PluginException::class);
//	  DefaultFactory::getPluginClass('corn', $plugin_definition, VegetableInterface::class);
//	}
func DefaultFactoryTest_testGetPluginClassWithInterfaceAndInvalidClassWithObjectPluginDefinition(t *testing.T) {
	testkit.TODO(t)
}
