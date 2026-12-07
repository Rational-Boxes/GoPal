// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Field/FieldTypePluginManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package field_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/translationstub"
)

// FieldTypePluginManagerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $container = new ContainerBuilder();
//	  $current_user = $this->prophesize(AccountInterface::class);
//	  $container->set('current_user', $current_user->reveal());
//	  $container->set('string_translation', $this->getStringTranslationStub());
//	  \Drupal::setContainer($container);
//
//	  $cache_backend = $this->prophesize(CacheBackendInterface::class);
//	  $this->moduleHandler = $this->prophesize(ModuleHandlerInterface::class);
//	  $this->moduleHandler->alter('field_info', Argument::any())->willReturn(NULL);
//	  $typed_data_manager = $this->prophesize(TypedDataManager::class);
//	  $this->fieldTypeCategoryManager = $this->prophesize(FieldTypeCategoryManagerInterface::class);
//
//	  $this->fieldTypeManager = new FieldTypePluginManager(new \ArrayObject(), $cache_backend->reveal(), $this->moduleHandler->reveal(), $typed_data_manager->reveal(), $this->fieldTypeCategoryManager->reveal());
//	  $this->fieldTypeManager->setStringTranslation($this->getStringTranslationStub());
//
//	  $this->discovery = $this->prophesize(DiscoveryInterface::class);
//	  $property = new \ReflectionProperty(FieldTypePluginManager::class, 'discovery');
//	  $property->setValue($this->fieldTypeManager, $this->discovery->reveal());
//	}
func FieldTypePluginManagerTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	s := &fieldTypePluginManagerTest
	// adapt: the container's current_user and string_translation are not used; the
	// cache backend is dropped (plugin managers keep definitions in memory) and the
	// typed data manager is not needed by these tests.
	s.fieldTypeCategoryManager = &ftpmCategoryManager{}
	s.fieldTypeManager = field.NewFieldTypePluginManager(nil, ftpmModuleHandler{}, nil, s.fieldTypeCategoryManager)
	s.fieldTypeManager.StringTranslation = translationstub.New()
	// adapt: the discovery is replaced through PluginManager() instead of reflection.
	s.discovery = &ftpmDiscovery{}
	s.discovery.Defs = func() *phparray.Array { return s.discovery.definitions }
	s.fieldTypeManager.PluginManager().Discovery = s.discovery
}

// FieldTypePluginManagerTest_testGetGroupedDefinitions ports:
//
//	public function testGetGroupedDefinitions(): void {
//	  $this->discovery->getDefinitions()->willReturn([
//	    'field_test' => [
//	      'category' => 'general',
//	      'label' => 'field_test',
//	      'id' => 'field_test',
//	    ],
//	    'string' => [
//	      'category' => 'text',
//	      'label' => 'Text (plain)',
//	      'id' => 'string',
//	    ],
//	    'integer' => [
//	      'category' => 'number',
//	      'label' => 'Number (integer)',
//	      'id' => 'integer',
//	    ],
//	    'float' => [
//	      'id' => 'float',
//	      'label' => 'Number (float)',
//	      'category' => 'number',
//	    ],
//	  ]);
//
//	  $this->fieldTypeCategoryManager->getDefinitions()->willReturn([
//	    'general' => [
//	      'label' => 'General',
//	      'id' => 'general',
//	    ],
//	    'number' => [
//	      'label' => 'Number 🦥',
//	      'id' => 'number',
//	    ],
//	    'text' => [
//	      'label' => 'Text 🐈',
//	      'id' => 'text',
//	    ],
//	    'empty_group' => [
//	      'label' => 'Empty 🦗',
//	      'id' => 'empty_group',
//	    ],
//	  ]);
//
//	  $grouped_definitions = $this->fieldTypeManager->getGroupedDefinitions();
//	  $this->assertEquals(['General', 'Number 🦥', 'Text 🐈'], array_keys($grouped_definitions));
//
//	  $grouped_definitions = $this->fieldTypeManager->getGroupedDefinitions(NULL, 'label', 'id');
//	  $this->assertEquals(['general', 'number', 'text'], array_keys($grouped_definitions));
//	}
func FieldTypePluginManagerTest_testGetGroupedDefinitions(t *testing.T) {
	s := &fieldTypePluginManagerTest
	s.discovery.definitions = phparray.Of(
		"field_test", phparray.Of("category", "general", "label", "field_test", "id", "field_test"),
		"string", phparray.Of("category", "text", "label", "Text (plain)", "id", "string"),
		"integer", phparray.Of("category", "number", "label", "Number (integer)", "id", "integer"),
		"float", phparray.Of("id", "float", "label", "Number (float)", "category", "number"),
	)
	s.fieldTypeCategoryManager.definitions = phparray.Of(
		"general", phparray.Of("label", "General", "id", "general"),
		"number", phparray.Of("label", "Number 🦥", "id", "number"),
		"text", phparray.Of("label", "Text 🐈", "id", "text"),
		"empty_group", phparray.Of("label", "Empty 🦗", "id", "empty_group"),
	)

	grouped, err := s.fieldTypeManager.GroupedDefinitions(nil, "", "")
	assert.NoError(t, err)
	assert.Equal(t, []any{"General", "Number 🦥", "Text 🐈"}, grouped.Keys())

	grouped, err = s.fieldTypeManager.GroupedDefinitions(nil, "label", "id")
	assert.NoError(t, err)
	assert.Equal(t, []any{"general", "number", "text"}, grouped.Keys())
}

// FieldTypePluginManagerTest_testGetGroupedDefinitionsInvalid ports:
//
//	public function testGetGroupedDefinitionsInvalid(): void {
//	  $this->discovery->getDefinitions()->willReturn([
//	    'string' => [
//	      'category' => 'text',
//	      'label' => 'Text (plain)',
//	      'id' => 'string',
//	    ],
//	  ]);
//
//	  $this->fieldTypeCategoryManager->getDefinitions()->willReturn([
//	    'general' => [
//	      'label' => 'General',
//	      'id' => 'general',
//	    ],
//	  ]);
//
//	  $zend_assertions_default = ini_get('zend.assertions');
//
//	  // Test behavior when assertions are not enabled.
//	  ini_set('zend.assertions', 0);
//	  $grouped_definitions = $this->fieldTypeManager->getGroupedDefinitions();
//	  $this->assertEquals(['General'], array_keys($grouped_definitions));
//
//	  // Test behavior when assertions are enabled.
//	  ini_set('zend.assertions', 1);
//	  $this->expectException(\AssertionError::class);
//	  try {
//	    $this->fieldTypeManager->getGroupedDefinitions();
//	  }
//	  catch (\Exception $e) {
//	    // Reset the original assert values.
//	    ini_set('zend.assertions', $zend_assertions_default);
//
//	    throw $e;
//	  }
//	}
func FieldTypePluginManagerTest_testGetGroupedDefinitionsInvalid(t *testing.T) {
	s := &fieldTypePluginManagerTest
	s.discovery.definitions = phparray.Of(
		"string", phparray.Of("category", "text", "label", "Text (plain)", "id", "string"),
	)
	s.fieldTypeCategoryManager.definitions = phparray.Of(
		"general", phparray.Of("label", "General", "id", "general"),
	)

	// Test behavior when assertions are not enabled.
	// adapt: zend.assertions is the manager's Assertions field.
	s.fieldTypeManager.Assertions = false
	grouped, err := s.fieldTypeManager.GroupedDefinitions(nil, "", "")
	assert.NoError(t, err)
	assert.Equal(t, []any{"General"}, grouped.Keys())

	// Test behavior when assertions are enabled.
	s.fieldTypeManager.Assertions = true
	_, err = s.fieldTypeManager.GroupedDefinitions(nil, "", "")
	assert.ErrorIs(t, err, utility.ErrAssertion)
}

// FieldTypePluginManagerTest_testGetGroupedDefinitionsEmpty ports:
//
//	public function testGetGroupedDefinitionsEmpty(): void {
//	  $this->fieldTypeCategoryManager->getDefinitions()->willReturn([]);
//	  $this->assertEquals([], $this->fieldTypeManager->getGroupedDefinitions([]));
//	}
func FieldTypePluginManagerTest_testGetGroupedDefinitionsEmpty(t *testing.T) {
	s := &fieldTypePluginManagerTest
	s.fieldTypeCategoryManager.definitions = phparray.New()
	grouped, err := s.fieldTypeManager.GroupedDefinitions(phparray.New(), "", "")
	assert.NoError(t, err)
	assert.Equal(t, phparray.New(), grouped)
}

// fieldTypePluginManagerTest holds the test case's properties.
var fieldTypePluginManagerTest struct {
	fieldTypeManager         *field.FieldTypePluginManager
	fieldTypeCategoryManager *ftpmCategoryManager
	discovery                *ftpmDiscovery
}

// ftpmDiscovery is the prophesized DiscoveryInterface: getDefinitions() returns
// definitions.
type ftpmDiscovery struct {
	discovery.Trait
	definitions *phparray.Array
}

// ftpmCategoryManager is the prophesized FieldTypeCategoryManagerInterface.
type ftpmCategoryManager struct{ definitions *phparray.Array }

func (m *ftpmCategoryManager) Definitions() *phparray.Array { return m.definitions }

// ftpmModuleHandler is the prophesized module handler: alter('field_info') does nothing.
type ftpmModuleHandler struct{}

func (ftpmModuleHandler) Alter(context.Context, string, any, any, any) error { return nil }
