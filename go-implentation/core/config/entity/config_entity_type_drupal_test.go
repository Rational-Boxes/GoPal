// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Entity/ConfigEntityTypeTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ConfigEntityTypeTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->typedConfigManager = $this->createMock(TypedConfigManagerInterface::class);
//	  $container = new ContainerBuilder();
//	  $container->set('config.typed', $this->typedConfigManager);
//	  \Drupal::setContainer($container);
//	}
func ConfigEntityTypeTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityTypeTest_testConfigPrefixLengthExceeds ports:
//
//	public function testConfigPrefixLengthExceeds(): void {
//	  // A provider length of 24 and config_prefix length of 59 (+1 for the .)
//	  // results in a config length of 84, which is too long.
//	  $definition = [
//	    'provider' => $this->randomMachineName(24),
//	    'config_prefix' => $this->randomMachineName(59),
//	  ];
//	  $config_entity = $this->setUpConfigEntityType($definition);
//	  $this->expectException('\Drupal\Core\Config\ConfigPrefixLengthException');
//	  $this->expectExceptionMessage("The configuration file name prefix {$definition['provider']}.{$definition['config_prefix']} exceeds the maximum character limit of " . ConfigEntityType::PREFIX_LENGTH);
//	  $this->assertEmpty($config_entity->getConfigPrefix());
//	}
func ConfigEntityTypeTest_testConfigPrefixLengthExceeds(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityTypeTest_testConfigPrefixLengthValid ports:
//
//	public function testConfigPrefixLengthValid(): void {
//	  // A provider length of 24 and config_prefix length of 58 (+1 for the .)
//	  // results in a config length of 83, which is right at the limit.
//	  $definition = [
//	    'provider' => $this->randomMachineName(24),
//	    'config_prefix' => $this->randomMachineName(58),
//	  ];
//	  $config_entity = $this->setUpConfigEntityType($definition);
//	  $expected_prefix = $definition['provider'] . '.' . $definition['config_prefix'];
//	  $this->assertEquals($expected_prefix, $config_entity->getConfigPrefix());
//	}
func ConfigEntityTypeTest_testConfigPrefixLengthValid(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityTypeTest_testConstruct ports:
//
//	public function testConstruct(): void {
//	  $config_entity = new ConfigEntityType([
//	    'id' => 'example_config_entity_type',
//	  ]);
//	  $this->assertEquals('Drupal\Core\Config\Entity\ConfigEntityStorage', $config_entity->getStorageClass());
//	}
func ConfigEntityTypeTest_testConstruct(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityTypeTest_testConstructBadStorage ports:
//
//	public function testConstructBadStorage(): void {
//	  $this->expectException(ConfigEntityStorageClassException::class);
//	  $this->expectExceptionMessage('\Drupal\Core\Entity\KeyValueStore\KeyValueEntityStorage is not \Drupal\Core\Config\Entity\ConfigEntityStorage or it does not extend it');
//	  new ConfigEntityType([
//	    'id' => 'example_config_entity_type',
//	    'handlers' => ['storage' => '\Drupal\Core\Entity\KeyValueStore\KeyValueEntityStorage'],
//	  ]);
//	}
func ConfigEntityTypeTest_testConstructBadStorage(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityTypeTest_testSetStorageClass ports:
//
//	public function testSetStorageClass(): void {
//	  $config_entity = $this->setUpConfigEntityType([]);
//	  $this->expectException(ConfigEntityStorageClassException::class);
//	  $this->expectExceptionMessage('\Drupal\Core\Entity\KeyValueStore\KeyValueEntityStorage is not \Drupal\Core\Config\Entity\ConfigEntityStorage or it does not extend it');
//	  $config_entity->setStorageClass('\Drupal\Core\Entity\KeyValueStore\KeyValueEntityStorage');
//	}
func ConfigEntityTypeTest_testSetStorageClass(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityTypeTest_testGetConfigPrefix ports:
//
//	#[DataProvider('providerTestGetConfigPrefix')]
//	public function testGetConfigPrefix($definition, $expected): void {
//	  $entity_type = $this->setUpConfigEntityType($definition);
//	  $this->assertSame($expected, $entity_type->getConfigPrefix());
//	}
func ConfigEntityTypeTest_testGetConfigPrefix(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ConfigEntityTypeTest_testGetPropertiesToExport ports:
//
//	#[DataProvider('providerGetPropertiesToExport')]
//	public function testGetPropertiesToExport($definition, $expected): void {
//	  $entity_type = $this->setUpConfigEntityType($definition);
//	  $properties_to_export = $entity_type->getPropertiesToExport();
//	  $this->assertSame($expected, $properties_to_export);
//
//	  // Ensure the method is idempotent.
//	  $properties_to_export = $entity_type->getPropertiesToExport();
//	  $this->assertSame($expected, $properties_to_export);
//	}
func ConfigEntityTypeTest_testGetPropertiesToExport(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ConfigEntityTypeTest_testGetPropertiesToExportNoFallback ports:
//
//	public function testGetPropertiesToExportNoFallback(): void {
//	  $config_entity_type = new ConfigEntityType([
//	    'id' => 'example_config_entity_type',
//	  ]);
//	  $this->assertNull($config_entity_type->getPropertiesToExport());
//	}
func ConfigEntityTypeTest_testGetPropertiesToExportNoFallback(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityTypeTest_testHasIntegerId ports:
//
//	public function testHasIntegerId(): void {
//	  $config_entity_type = new ConfigEntityType([
//	    'id' => 'example_config_entity_type',
//	  ]);
//	  $this->assertFalse($config_entity_type->hasIntegerId());
//	}
func ConfigEntityTypeTest_testHasIntegerId(t *testing.T) {
	testkit.TODO(t)
}
