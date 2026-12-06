// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/ImmutableConfigTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ImmutableConfigTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $storage = $this->createMock('Drupal\Core\Config\StorageInterface');
//	  $event_dispatcher = $this->createMock('Symfony\Contracts\EventDispatcher\EventDispatcherInterface');
//	  $typed_config = $this->createMock('Drupal\Core\Config\TypedConfigManagerInterface');
//	  $this->config = new ImmutableConfig('test', $storage, $event_dispatcher, $typed_config);
//	}
func ImmutableConfigTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// ImmutableConfigTest_testSet ports:
//
//	public function testSet(): void {
//	  $this->expectException(ImmutableConfigException::class);
//	  $this->expectExceptionMessage('Can not set values on immutable configuration test:name. Use \Drupal\Core\Config\ConfigFactoryInterface::getEditable() to retrieve a mutable configuration object');
//	  $this->config->set('name', 'value');
//	}
func ImmutableConfigTest_testSet(t *testing.T) {
	testkit.TODO(t)
}

// ImmutableConfigTest_testClear ports:
//
//	public function testClear(): void {
//	  $this->expectException(ImmutableConfigException::class);
//	  $this->expectExceptionMessage('Can not clear name key in immutable configuration test. Use \Drupal\Core\Config\ConfigFactoryInterface::getEditable() to retrieve a mutable configuration object');
//	  $this->config->clear('name');
//	}
func ImmutableConfigTest_testClear(t *testing.T) {
	testkit.TODO(t)
}

// ImmutableConfigTest_testSave ports:
//
//	public function testSave(): void {
//	  $this->expectException(ImmutableConfigException::class);
//	  $this->expectExceptionMessage('Can not save immutable configuration test. Use \Drupal\Core\Config\ConfigFactoryInterface::getEditable() to retrieve a mutable configuration object');
//	  $this->config->save();
//	}
func ImmutableConfigTest_testSave(t *testing.T) {
	testkit.TODO(t)
}

// ImmutableConfigTest_testDelete ports:
//
//	public function testDelete(): void {
//	  $this->expectException(ImmutableConfigException::class);
//	  $this->expectExceptionMessage('Can not delete immutable configuration test. Use \Drupal\Core\Config\ConfigFactoryInterface::getEditable() to retrieve a mutable configuration object');
//	  $this->config->delete();
//	}
func ImmutableConfigTest_testDelete(t *testing.T) {
	testkit.TODO(t)
}
