// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/ImmutableConfigTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// immutableConfig is ImmutableConfigTest::$config, set by setUp().
var immutableConfig *config.Config

// useEditable is the advice every ImmutableConfigException message ends with.
const useEditable = " Use \\Drupal\\Core\\Config\\ConfigFactoryInterface::getEditable() to retrieve a mutable configuration object"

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
	testkit.UnitTestCaseSetUp(t)
	immutableConfig = config.NewImmutableConfig("test", config.Deps{
		Storage:     config.NewNullStorage(config.DefaultCollection),
		Events:      &eventDispatcher{},
		TypedConfig: noSchema{},
	})
}

// ImmutableConfigTest_testSet ports:
//
//	public function testSet(): void {
//	  $this->expectException(ImmutableConfigException::class);
//	  $this->expectExceptionMessage('Can not set values on immutable configuration test:name. Use \Drupal\Core\Config\ConfigFactoryInterface::getEditable() to retrieve a mutable configuration object');
//	  $this->config->set('name', 'value');
//	}
func ImmutableConfigTest_testSet(t *testing.T) {
	err := immutableConfig.Set("name", "value")
	assert.ErrorIs(t, err, config.ErrImmutableConfig)
	assert.ErrorContains(t, err, "Can not set values on immutable configuration test:name."+useEditable)
}

// ImmutableConfigTest_testClear ports:
//
//	public function testClear(): void {
//	  $this->expectException(ImmutableConfigException::class);
//	  $this->expectExceptionMessage('Can not clear name key in immutable configuration test. Use \Drupal\Core\Config\ConfigFactoryInterface::getEditable() to retrieve a mutable configuration object');
//	  $this->config->clear('name');
//	}
func ImmutableConfigTest_testClear(t *testing.T) {
	err := immutableConfig.Clear("name")
	assert.ErrorIs(t, err, config.ErrImmutableConfig)
	assert.ErrorContains(t, err, "Can not clear name key in immutable configuration test."+useEditable)
}

// ImmutableConfigTest_testSave ports:
//
//	public function testSave(): void {
//	  $this->expectException(ImmutableConfigException::class);
//	  $this->expectExceptionMessage('Can not save immutable configuration test. Use \Drupal\Core\Config\ConfigFactoryInterface::getEditable() to retrieve a mutable configuration object');
//	  $this->config->save();
//	}
func ImmutableConfigTest_testSave(t *testing.T) {
	err := immutableConfig.Save(context.Background())
	assert.ErrorIs(t, err, config.ErrImmutableConfig)
	assert.ErrorContains(t, err, "Can not save immutable configuration test."+useEditable)
}

// ImmutableConfigTest_testDelete ports:
//
//	public function testDelete(): void {
//	  $this->expectException(ImmutableConfigException::class);
//	  $this->expectExceptionMessage('Can not delete immutable configuration test. Use \Drupal\Core\Config\ConfigFactoryInterface::getEditable() to retrieve a mutable configuration object');
//	  $this->config->delete();
//	}
func ImmutableConfigTest_testDelete(t *testing.T) {
	err := immutableConfig.Delete(context.Background())
	assert.ErrorIs(t, err, config.ErrImmutableConfig)
	assert.ErrorContains(t, err, "Can not delete immutable configuration test."+useEditable)
}
