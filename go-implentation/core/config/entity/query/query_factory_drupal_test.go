// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Entity/Query/QueryFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package query_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// QueryFactoryTest_testGetKeys ports:
//
//	#[DataProvider('providerTestGetKeys')]
//	public function testGetKeys(array $expected, string $key, array $sets): void {
//	  $config = $this->getConfigObject('test');
//	  foreach ($sets as $set) {
//	    $config->set(...$set);
//	  }
//	  $config_factory = $this->createMock('Drupal\Core\Config\ConfigFactoryInterface');
//	  $key_value_factory = $this->createMock('Drupal\Core\KeyValueStore\KeyValueFactoryInterface');
//	  $config_manager = $this->createMock('Drupal\Core\Config\ConfigManagerInterface');
//	  $config_entity_type = $this->createMock('Drupal\Core\Config\Entity\ConfigEntityTypeInterface');
//	  $query_factory = new QueryFactory($config_factory, $key_value_factory, $config_manager);
//	  $method = new \ReflectionMethod($query_factory, 'getKeys');
//
//	  $actual = $method->invoke($query_factory, $config, $key, 'get', $config_entity_type);
//	  $this->assertEquals($expected, $actual);
//	}
func QueryFactoryTest_testGetKeys(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// QueryFactoryTest_testGetKeysWildCardEnd ports:
//
//	public function testGetKeysWildCardEnd(): void {
//	  $config_factory = $this->createMock('Drupal\Core\Config\ConfigFactoryInterface');
//	  $key_value_factory = $this->createMock('Drupal\Core\KeyValueStore\KeyValueFactoryInterface');
//	  $config_manager = $this->createMock('Drupal\Core\Config\ConfigManagerInterface');
//	  $config_entity_type = $this->createMock('Drupal\Core\Config\Entity\ConfigEntityTypeInterface');
//	  $config_entity_type->expects($this->atLeastOnce())
//	    ->method('id')
//	    ->willReturn('test_config_entity_type');
//	  $query_factory = new QueryFactory($config_factory, $key_value_factory, $config_manager);
//
//	  $method = new \ReflectionMethod($query_factory, 'getKeys');
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('test_config_entity_type lookup key test.* ends with a wildcard this can not be used as a lookup');
//	  $method->invoke($query_factory, $this->getConfigObject('test'), 'test.*', 'get', $config_entity_type);
//	}
func QueryFactoryTest_testGetKeysWildCardEnd(t *testing.T) {
	testkit.TODO(t)
}
