// Ported from Drupal 11.4.14 core/modules/field/tests/src/Kernel/FieldTypePluginManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/field/fieldtest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FieldTypePluginManagerTest_testDefaultSettings ports:
//
//	public function testDefaultSettings(): void {
//	  $field_type_manager = \Drupal::service('plugin.manager.field.field_type');
//	  foreach (['test_field', 'shape', 'hidden_test_field'] as $type) {
//	    $definition = $field_type_manager->getDefinition($type);
//	    $this->assertSame($field_type_manager->getDefaultStorageSettings($type), $definition['class']::defaultStorageSettings(), "$type storage settings were returned");
//	    $this->assertSame($field_type_manager->getDefaultFieldSettings($type), $definition['class']::defaultFieldSettings(), "$type field settings were returned");
//	  }
//	}
func FieldTypePluginManagerTest_testDefaultSettings(t *testing.T) {
	m := k.FieldTypes
	for _, typ := range []string{"test_field", "shape", "hidden_test_field"} {
		def := must(m.Definition(typ, true))
		class := field.LookupClass(phparray.ScalarString(def.Value("class")))
		assert.Equal(t, class.DefaultStorageSettings(), m.DefaultStorageSettings(typ), typ+" storage settings were returned")
		assert.Equal(t, class.DefaultFieldSettings(), m.DefaultFieldSettings(typ), typ+" field settings were returned")
	}
}

// FieldTypePluginManagerTest_testCreateInstance ports:
//
//	public function testCreateInstance(): void {
//	  /** @var \Drupal\Core\Field\FieldTypePluginManagerInterface $field_type_manager */
//	  $field_type_manager = \Drupal::service('plugin.manager.field.field_type');
//	  foreach (['test_field', 'shape', 'hidden_test_field'] as $type) {
//	    $definition = $field_type_manager->getDefinition($type);
//
//	    $class = $definition['class'];
//	    $field_name = 'field_' . $type;
//
//	    $field_definition = BaseFieldDefinition::create($type);
//
//	    $configuration = [
//	      'field_definition' => $field_definition,
//	      'name' => $field_name,
//	      'parent' => NULL,
//	    ];
//
//	    $instance = $field_type_manager->createInstance($type, $configuration);
//
//	    $this->assertInstanceOf($class, $instance);
//	    $this->assertEquals($field_name, $instance->getName(), "Instance name is $field_name");
//	  }
//	}
func FieldTypePluginManagerTest_testCreateInstance(t *testing.T) {
	m := k.FieldTypes
	for _, typ := range []string{"test_field", "shape", "hidden_test_field"} {
		fieldName := "field_" + typ
		d := field.CreateBaseFieldDefinition(m, typ)
		instance := must(m.CreateInstance(typ, d, fieldName, nil))
		assertItemClass(t, typ, instance)
		assert.Equal(t, any(fieldName), instance.Name(), "Instance name is "+fieldName)
	}
}

// FieldTypePluginManagerTest_testCreateInstanceWithConfig ports:
//
//	public function testCreateInstanceWithConfig(): void {
//	  /** @var \Drupal\Core\Field\FieldTypePluginManagerInterface $field_type_manager */
//	  $field_type_manager = \Drupal::service('plugin.manager.field.field_type');
//	  $type = 'test_field';
//	  $definition = $field_type_manager->getDefinition($type);
//
//	  $class = $definition['class'];
//	  $field_name = 'field_' . $type;
//
//	  $field_definition = BaseFieldDefinition::create($type)
//	    ->setLabel('Jenny')
//	    ->setDefaultValue(8675309);
//
//	  $configuration = [
//	    'field_definition' => $field_definition,
//	    'name' => $field_name,
//	    'parent' => NULL,
//	  ];
//
//	  $entity = EntityTest::create();
//
//	  $instance = $field_type_manager->createInstance($type, $configuration);
//
//	  $this->assertInstanceOf($class, $instance);
//	  $this->assertEquals($field_name, $instance->getName(), "Instance name is $field_name");
//	  $this->assertEquals('Jenny', $instance->getFieldDefinition()->getLabel(), 'Instance label is Jenny');
//	  $this->assertEquals([['value' => 8675309]], $instance->getFieldDefinition()->getDefaultValue($entity), 'Instance default_value is 8675309');
//	}
func FieldTypePluginManagerTest_testCreateInstanceWithConfig(t *testing.T) {
	m := k.FieldTypes
	typ := "test_field"
	fieldName := "field_" + typ
	d := field.CreateBaseFieldDefinition(m, typ).SetLabel("Jenny").SetDefaultValue(int64(8675309))
	e := k.Create("entity_test", phparray.New())
	instance := must(m.CreateInstance(typ, d, fieldName, nil))
	assertItemClass(t, typ, instance)
	assert.Equal(t, any(fieldName), instance.Name(), "Instance name is "+fieldName)
	item := instance.(field.FieldItemInterface)
	assert.Equal(t, any("Jenny"), item.FieldDefinition().Label(), "Instance label is Jenny")
	assert.Equal(t, phparray.PrintR(phparray.List(phparray.Of("value", int64(8675309)))),
		phparray.PrintR(must(item.FieldDefinition().DefaultValue(e))), "Instance default_value is 8675309")
}

// FieldTypePluginManagerTest_testMainProperty ports:
//
//	public function testMainProperty(): void {
//	  // Let's enable all Drupal modules in Drupal core, so we test any field
//	  // type plugin.
//	  $this->enableAllCoreModules();
//
//	  /** @var \Drupal\Core\Field\FieldTypePluginManagerInterface $field_type_manager */
//	  $field_type_manager = \Drupal::service('plugin.manager.field.field_type');
//	  foreach ($field_type_manager->getDefinitions() as $plugin_id => $definition) {
//	    $class = $definition['class'];
//	    $property = $class::mainPropertyName();
//	    if ($property === NULL) {
//	      continue;
//	    }
//	    $storage_definition = BaseFieldDefinition::create($plugin_id);
//	    $property_definitions = $class::propertyDefinitions($storage_definition);
//	    $properties = implode(', ', array_keys($property_definitions));
//	    if (!empty($property_definitions)) {
//	      $message = sprintf("%s property %s found in %s", $plugin_id, $property, $properties);
//	      $this->assertArrayHasKey($property, $class::propertyDefinitions($storage_definition), $message);
//	    }
//	  }
//	}
func FieldTypePluginManagerTest_testMainProperty(t *testing.T) {
	// adapt: enableAllCoreModules() has no Gopal counterpart (modules are compiled in);
	// every field type the kernel discovers (the core ones, entity_test's and field_test's)
	// is checked.
	m := k.FieldTypes
	for id, d := range m.Definitions().All() {
		def := d.(*phparray.Array)
		class := field.LookupClass(phparray.ScalarString(def.Value("class")))
		if class == nil || class.MainPropertyName == nil {
			continue
		}
		property := class.MainPropertyName()
		if property == "" {
			continue
		}
		pluginID := phparray.ScalarString(id)
		storage := field.CreateBaseFieldDefinition(m, pluginID)
		props := class.PropertyDefinitions(storage)
		if props != nil && props.Len() > 0 {
			assert.True(t, props.Has(property), fmt.Sprintf("%s property %s found in %v", pluginID, property, props.Keys()))
		}
	}
}

// FieldTypePluginManagerTest_testUiDefinitionsPerEntityType ports:
//
//	public function testUiDefinitionsPerEntityType(): void {
//	  /** @var \Drupal\Core\Field\FieldTypePluginManagerInterface $field_type_manager */
//	  $field_type_manager = \Drupal::service('plugin.manager.field.field_type');
//	  $definitions = $field_type_manager->getEntityTypeUiDefinitions('node');
//	  $this->assertEquals('Boolean (overridden by alter)', (string) $definitions['boolean']['label']);
//	  $definitions = $field_type_manager->getEntityTypeUiDefinitions('entity_test');
//	  $this->assertEquals('Boolean', (string) $definitions['boolean']['label']);
//	}
func FieldTypePluginManagerTest_testUiDefinitionsPerEntityType(t *testing.T) {
	m := k.FieldTypes
	definitions := must(m.EntityTypeUIDefinitions(k.Ctx, "node"))
	assert.Equal(t, "Boolean (overridden by alter)", phparray.ScalarString(definitions.Value("boolean").(*phparray.Array).Value("label")))
	definitions = must(m.EntityTypeUIDefinitions(k.Ctx, "entity_test"))
	assert.Equal(t, "Boolean", phparray.ScalarString(definitions.Value("boolean").(*phparray.Array).Value("label")))
}

// assertItemClass is assertInstanceOf($definition['class'], $instance).
func assertItemClass(t *testing.T, typ string, instance any) {
	t.Helper()
	var ok bool
	switch typ {
	case "test_field":
		_, ok = instance.(*fieldtest.TestItem)
	case "hidden_test_field":
		_, ok = instance.(*fieldtest.HiddenTestItem)
	case "shape":
		_, ok = instance.(*fieldtest.ShapeItem)
	}
	assert.True(t, ok, fmt.Sprintf("%s instance is %T", typ, instance))
}
