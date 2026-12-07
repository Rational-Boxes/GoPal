// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/ConfigFormBaseTraitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// configFactoryStub is getConfigFactoryStub(): get() returns ImmutableConfig objects and
// getEditable() editable Config objects.
type configFactoryStub struct{}

func (configFactoryStub) Get(ctx context.Context, name string) (*config.Config, error) {
	return config.NewImmutableConfig(name, config.Deps{}), nil
}

func (configFactoryStub) GetEditable(ctx context.Context, name string) (*config.Config, error) {
	return config.NewConfig(name, config.Deps{}), nil
}

// configuredTrait is ConfiguredTrait: a class using ConfigFormBaseTrait with a public
// $configFactory.
type configuredTrait struct {
	form.ConfigFormBaseTrait
}

// ConfigFormBaseTraitTest_testConfig ports:
//
//	public function testConfig(): void {
//
//	  $trait = $this->createPartialMock(ConfiguredTrait::class, ['getEditableConfigNames']);
//	  // Set up some configuration in a mocked config factory.
//	  $trait->configFactory = $this->getConfigFactoryStub([
//	    'editable.config' => [],
//	    'immutable.config' => [],
//	  ]);
//
//	  $trait->expects($this->any())
//	    ->method('getEditableConfigNames')
//	    ->willReturn(['editable.config']);
//
//	  $config_method = new \ReflectionMethod($trait, 'config');
//
//	  // Ensure that configuration that is expected to be mutable is.
//	  $result = $config_method->invoke($trait, 'editable.config');
//	  $this->assertInstanceOf('\Drupal\Core\Config\Config', $result);
//	  $this->assertNotInstanceOf('\Drupal\Core\Config\ImmutableConfig', $result);
//
//	  // Ensure that configuration that is expected to be immutable is.
//	  $result = $config_method->invoke($trait, 'immutable.config');
//	  $this->assertInstanceOf('\Drupal\Core\Config\ImmutableConfig', $result);
//	}
func ConfigFormBaseTraitTest_testConfig(t *testing.T) {
	trait := &configuredTrait{}
	// Set up some configuration in a mocked config factory.
	trait.ConfigFactory = configFactoryStub{}

	trait.EditableConfigNames = func() []string { return []string{"editable.config"} }

	// adapt: the protected config() is exported as Config(); ReflectionMethod is not needed.
	ctx := context.Background()

	// Ensure that configuration that is expected to be mutable is.
	result, err := trait.Config(ctx, "editable.config")
	assert.NoError(t, err)
	assert.True(t, result != nil, "a Config")
	assert.False(t, result.IsImmutable(), "not an ImmutableConfig")

	// Ensure that configuration that is expected to be immutable is.
	result, err = trait.Config(ctx, "immutable.config")
	assert.NoError(t, err)
	assert.True(t, result != nil && result.IsImmutable(), "an ImmutableConfig")
}

// ConfigFormBaseTraitTest_testConfigFactoryException ports:
//
//	public function testConfigFactoryException(): void {
//	  $testObject = new ConfiguredTrait();
//
//	  // There is no config factory available this should result in an exception.
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('No config factory available for ConfigFormBaseTrait');
//	  $config_method = new \ReflectionMethod($testObject, 'config');
//	  $config_method->invoke($testObject, 'editable.config');
//	}
func ConfigFormBaseTraitTest_testConfigFactoryException(t *testing.T) {
	testObject := &configuredTrait{}

	// There is no config factory available this should result in an exception.
	_, err := testObject.Config(context.Background(), "editable.config")
	assert.ErrorIs(t, err, form.ErrLogic)
	assert.ErrorContains(t, err, "No config factory available for ConfigFormBaseTrait")
}

// ConfigFormBaseTraitTest_testConfigFactoryExceptionInvalidProperty ports:
//
//	public function testConfigFactoryExceptionInvalidProperty(): void {
//	  $testObject = new ConfiguredTrait();
//
//	  // There is no config factory available this should result in an exception.
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('No config factory available for ConfigFormBaseTrait');
//	  $config_method = new \ReflectionMethod($testObject, 'config');
//	  $config_method->invoke($testObject, 'editable.config');
//	}
func ConfigFormBaseTraitTest_testConfigFactoryExceptionInvalidProperty(t *testing.T) {
	testObject := &configuredTrait{}

	// There is no config factory available this should result in an exception.
	_, err := testObject.Config(context.Background(), "editable.config")
	assert.ErrorIs(t, err, form.ErrLogic)
	assert.ErrorContains(t, err, "No config factory available for ConfigFormBaseTrait")
}
