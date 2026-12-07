// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Config/ConfigSchemaTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/configtest"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ConfigSchemaTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->installConfig(['system', 'image', 'config_schema_test']);
//	}
func ConfigSchemaTest_setUp(t *testing.T) {
	setUpKernel(t, []string{"system", "image", "config_test", "config_schema_test"})
	installConfig(t, "system", "image", "config_schema_test")
}

// ConfigSchemaTest_testSchemaMapping ports:
//
//	public function testSchemaMapping(): void {
//	  // Nonexistent configuration key will have Undefined as metadata.
//	  $this->assertFalse(\Drupal::service('config.typed')->hasConfigSchema('config_schema_test.no_such_key'));
//	  $definition = \Drupal::service('config.typed')->getDefinition('config_schema_test.no_such_key');
//	  $expected = [];
//	  $expected['label'] = 'Undefined';
//	  $expected['class'] = Undefined::class;
//	  $expected['type'] = 'undefined';
//	  $expected['definition_class'] = '\Drupal\Core\TypedData\DataDefinition';
//	  $expected['unwrap_for_canonical_representation'] = TRUE;
//	  $this->assertEquals($expected, $definition, 'Retrieved the right metadata for nonexistent configuration.');
//
//	  // Configuration file without schema will return Undefined as well.
//	  $this->assertFalse(\Drupal::service('config.typed')->hasConfigSchema('config_schema_test.no_schema'));
//	  $definition = \Drupal::service('config.typed')->getDefinition('config_schema_test.no_schema');
//	  $this->assertEquals($expected, $definition, 'Retrieved the right metadata for configuration with no schema.');
//
//	  // Configuration file with only some schema.
//	  $this->assertTrue(\Drupal::service('config.typed')->hasConfigSchema('config_schema_test.some_schema'));
//	  $definition = \Drupal::service('config.typed')->getDefinition('config_schema_test.some_schema');
//	  $expected = [];
//	  $expected['label'] = 'Schema test data';
//	  $expected['class'] = Mapping::class;
//	  $expected['mapping']['langcode']['type'] = 'langcode';
//	  $expected['mapping']['langcode']['requiredKey'] = FALSE;
//	  $expected['mapping']['_core']['type'] = '_core_config_info';
//	  $expected['mapping']['_core']['requiredKey'] = FALSE;
//	  $expected['mapping']['test_item'] = ['label' => 'Test item'];
//	  $expected['mapping']['test_list'] = ['label' => 'Test list'];
//	  $expected['type'] = 'config_schema_test.some_schema';
//	  $expected['definition_class'] = '\Drupal\Core\TypedData\MapDataDefinition';
//	  $expected['unwrap_for_canonical_representation'] = TRUE;
//	  $expected['constraints'] = [
//	    'ValidKeys' => ['allowedKeys' => '<infer>'],
//	    'LangcodeRequiredIfTranslatableValues' => NULL,
//	  ];
//	  $this->assertEquals($expected, $definition, 'Retrieved the right metadata for configuration with only some schema.');
//
//	  // Check type detection on elements with undefined types.
//	  $config = \Drupal::service('config.typed')->get('config_schema_test.some_schema');
//	  $definition = $config->get('test_item')->getDataDefinition()->toArray();
//	  $expected = [];
//	  $expected['label'] = 'Test item';
//	  $expected['class'] = Undefined::class;
//	  $expected['type'] = 'undefined';
//	  $expected['definition_class'] = '\Drupal\Core\TypedData\DataDefinition';
//	  $expected['unwrap_for_canonical_representation'] = TRUE;
//	  $expected['requiredKey'] = TRUE;
//	  $this->assertEquals($expected, $definition, 'Automatic type detected for a scalar is undefined.');
//	  $definition = $config->get('test_list')->getDataDefinition()->toArray();
//	  $expected = [];
//	  $expected['label'] = 'Test list';
//	  $expected['class'] = Undefined::class;
//	  $expected['type'] = 'undefined';
//	  $expected['definition_class'] = '\Drupal\Core\TypedData\DataDefinition';
//	  $expected['unwrap_for_canonical_representation'] = TRUE;
//	  $expected['requiredKey'] = TRUE;
//	  $this->assertEquals($expected, $definition, 'Automatic type detected for a list is undefined.');
//	  $definition = $config->get('test_no_schema')->getDataDefinition()->toArray();
//	  $expected = [];
//	  $expected['label'] = 'Undefined';
//	  $expected['class'] = Undefined::class;
//	  $expected['type'] = 'undefined';
//	  $expected['definition_class'] = '\Drupal\Core\TypedData\DataDefinition';
//	  $expected['unwrap_for_canonical_representation'] = TRUE;
//	  $this->assertEquals($expected, $definition, 'Automatic type detected for an undefined integer is undefined.');
//
//	  // Simple case, straight metadata.
//	  $definition = \Drupal::service('config.typed')->getDefinition('system.maintenance');
//	  $expected = [];
//	  $expected['label'] = 'Maintenance mode';
//	  $expected['class'] = Mapping::class;
//	  $expected['mapping']['message'] = [
//	    'label' => 'Message to display when in maintenance mode',
//	    'type' => 'text',
//	  ];
//	  $expected['mapping']['langcode'] = [
//	    'type' => 'langcode',
//	  ];
//	  $expected['mapping']['langcode']['requiredKey'] = FALSE;
//	  $expected['mapping']['_core']['type'] = '_core_config_info';
//	  $expected['mapping']['_core']['requiredKey'] = FALSE;
//	  $expected['type'] = 'system.maintenance';
//	  $expected['definition_class'] = '\Drupal\Core\TypedData\MapDataDefinition';
//	  $expected['unwrap_for_canonical_representation'] = TRUE;
//	  $expected['constraints'] = [
//	    'ValidKeys' => ['allowedKeys' => '<infer>'],
//	    'FullyValidatable' => NULL,
//	    'LangcodeRequiredIfTranslatableValues' => NULL,
//	  ];
//	  $this->assertEquals($expected, $definition, 'Retrieved the right metadata for system.maintenance');
//
//	  // Mixed schema with ignore elements.
//	  $definition = \Drupal::service('config.typed')->getDefinition('config_schema_test.ignore');
//	  $expected = [];
//	  $expected['label'] = 'Ignore test';
//	  $expected['class'] = Mapping::class;
//	  $expected['definition_class'] = '\Drupal\Core\TypedData\MapDataDefinition';
//	  $expected['mapping']['langcode'] = [
//	    'type' => 'langcode',
//	  ];
//	  $expected['mapping']['langcode']['requiredKey'] = FALSE;
//	  $expected['mapping']['_core']['type'] = '_core_config_info';
//	  $expected['mapping']['_core']['requiredKey'] = FALSE;
//	  $expected['mapping']['label'] = [
//	    'label' => 'Label',
//	    'type' => 'label',
//	  ];
//	  $expected['mapping']['irrelevant'] = [
//	    'label' => 'Irrelevant',
//	    'type' => 'ignore',
//	  ];
//	  $expected['mapping']['indescribable'] = [
//	    'label' => 'Indescribable',
//	    'type' => 'ignore',
//	  ];
//	  $expected['mapping']['weight'] = [
//	    'label' => 'Weight',
//	    'type' => 'weight',
//	  ];
//	  $expected['type'] = 'config_schema_test.ignore';
//	  $expected['unwrap_for_canonical_representation'] = TRUE;
//	  $expected['constraints'] = [
//	    'ValidKeys' => ['allowedKeys' => '<infer>'],
//	    'LangcodeRequiredIfTranslatableValues' => NULL,
//	  ];
//
//	  $this->assertEquals($expected, $definition);
//
//	  // The ignore elements themselves.
//	  $definition = \Drupal::service('config.typed')->get('config_schema_test.ignore')->get('irrelevant')->getDataDefinition()->toArray();
//	  $expected = [];
//	  $expected['type'] = 'ignore';
//	  $expected['label'] = 'Irrelevant';
//	  $expected['class'] = Ignore::class;
//	  $expected['definition_class'] = '\Drupal\Core\TypedData\DataDefinition';
//	  $expected['unwrap_for_canonical_representation'] = TRUE;
//	  $expected['requiredKey'] = TRUE;
//	  $this->assertEquals($expected, $definition);
//	  $definition = \Drupal::service('config.typed')->get('config_schema_test.ignore')->get('indescribable')->getDataDefinition()->toArray();
//	  $expected['label'] = 'Indescribable';
//	  $this->assertEquals($expected, $definition);
//
//	  // More complex case, generic type. Metadata for image style.
//	  $definition = \Drupal::service('config.typed')->getDefinition('image.style.large');
//	  $expected = [];
//	  $expected['label'] = 'Image style';
//	  $expected['class'] = Mapping::class;
//	  $expected['definition_class'] = '\Drupal\Core\TypedData\MapDataDefinition';
//	  $expected['unwrap_for_canonical_representation'] = TRUE;
//	  $expected['mapping']['name']['type'] = 'machine_name';
//	  $expected['mapping']['uuid']['type'] = 'uuid';
//	  $expected['mapping']['uuid']['label'] = 'UUID';
//	  $expected['mapping']['langcode']['type'] = 'langcode';
//	  $expected['mapping']['status']['type'] = 'boolean';
//	  $expected['mapping']['status']['label'] = 'Status';
//	  $expected['mapping']['dependencies']['type'] = 'config_dependencies';
//	  $expected['mapping']['dependencies']['label'] = 'Dependencies';
//	  $expected['mapping']['label']['type'] = 'required_label';
//	  $expected['mapping']['label']['label'] = 'Label';
//	  $expected['mapping']['effects']['type'] = 'sequence';
//	  $expected['mapping']['effects']['sequence']['type'] = 'mapping';
//	  $expected['mapping']['effects']['sequence']['mapping']['id']['type'] = 'string';
//	  $expected['mapping']['effects']['sequence']['mapping']['id']['constraints'] = [
//	    'PluginExists' => [
//	      'manager' => 'plugin.manager.image.effect',
//	      'interface' => ImageEffectInterface::class,
//	    ],
//	  ];
//	  $expected['mapping']['effects']['sequence']['mapping']['data']['type'] = 'image.effect.[%parent.id]';
//	  $expected['mapping']['effects']['sequence']['mapping']['weight']['type'] = 'weight';
//	  $expected['mapping']['effects']['sequence']['mapping']['uuid']['type'] = 'uuid';
//	  $expected['mapping']['third_party_settings']['type'] = 'sequence';
//	  $expected['mapping']['third_party_settings']['label'] = 'Third party settings';
//	  $expected['mapping']['third_party_settings']['sequence']['type'] = '[%parent.%parent.%type].third_party.[%key]';
//	  $expected['mapping']['third_party_settings']['requiredKey'] = FALSE;
//	  $expected['mapping']['_core']['type'] = '_core_config_info';
//	  $expected['mapping']['_core']['requiredKey'] = FALSE;
//	  $expected['type'] = 'image.style.*';
//	  $expected['constraints'] = [
//	    'ValidKeys' => ['allowedKeys' => '<infer>'],
//	    'FullyValidatable' => NULL,
//	  ];
//
//	  $this->assertEquals($expected, $definition);
//
//	  // More complex, type based on a complex one.
//	  $definition = \Drupal::service('config.typed')->getDefinition('image.effect.image_scale');
//	  // This should be the schema for image.effect.image_scale.
//	  $expected = [];
//	  $expected['label'] = 'Image scale';
//	  $expected['class'] = Mapping::class;
//	  $expected['definition_class'] = '\Drupal\Core\TypedData\MapDataDefinition';
//	  $expected['unwrap_for_canonical_representation'] = TRUE;
//	  $expected['mapping']['width']['type'] = 'integer';
//	  $expected['mapping']['width']['label'] = 'Width';
//	  $expected['mapping']['width']['nullable'] = TRUE;
//	  $expected['mapping']['width']['constraints'] = ['NotBlank' => ['allowNull' => TRUE]];
//	  $expected['mapping']['height']['type'] = 'integer';
//	  $expected['mapping']['height']['label'] = 'Height';
//	  $expected['mapping']['height']['nullable'] = TRUE;
//	  $expected['mapping']['height']['constraints'] = ['NotBlank' => ['allowNull' => TRUE]];
//	  $expected['mapping']['upscale']['type'] = 'boolean';
//	  $expected['mapping']['upscale']['label'] = 'Upscale';
//	  $expected['type'] = 'image.effect.image_scale';
//	  $expected['constraints'] = [
//	    'ValidKeys' => ['allowedKeys' => '<infer>'],
//	    'FullyValidatable' => NULL,
//	  ];
//
//	  $this->assertEquals($expected, $definition, 'Retrieved the right metadata for image.effect.image_scale');
//
//	  // Most complex case, get metadata for actual configuration element.
//	  $effects = \Drupal::service('config.typed')->get('image.style.medium')->get('effects');
//	  $definition = $effects->get('bddf0d06-42f9-4c75-a700-a33cafa25ea0')->get('data')->getDataDefinition()->toArray();
//	  // This should be the schema for image.effect.image_scale, reuse previous
//	  // one.
//	  $expected['type'] = 'image.effect.image_scale';
//	  $expected['mapping']['width']['requiredKey'] = TRUE;
//	  $expected['mapping']['height']['requiredKey'] = TRUE;
//	  $expected['mapping']['upscale']['requiredKey'] = TRUE;
//	  $expected['requiredKey'] = TRUE;
//	  $expected['required'] = TRUE;
//
//	  $this->assertEquals($expected, $definition, 'Retrieved the right metadata for the first effect of image.style.medium');
//
//	  $test = \Drupal::service('config.typed')->get('config_test.dynamic.third_party')->get('third_party_settings.config_schema_test');
//	  $definition = $test->getDataDefinition()->toArray();
//	  $expected = [];
//	  $expected['type'] = 'config_test.dynamic.*.third_party.config_schema_test';
//	  $expected['label'] = 'Mapping';
//	  $expected['class'] = Mapping::class;
//	  $expected['definition_class'] = '\Drupal\Core\TypedData\MapDataDefinition';
//	  $expected['unwrap_for_canonical_representation'] = TRUE;
//	  $expected['mapping'] = [
//	    'integer' => ['type' => 'integer', 'requiredKey' => TRUE],
//	    'string' => ['type' => 'string', 'requiredKey' => TRUE],
//	  ];
//	  $expected['constraints'] = ['ValidKeys' => ['allowedKeys' => '<infer>']];
//	  $this->assertEquals($expected, $definition, 'Retrieved the right metadata for config_test.dynamic.third_party:third_party_settings.config_schema_test');
//
//	  // More complex, several level deep test.
//	  $definition = \Drupal::service('config.typed')->getDefinition('config_schema_test.some_schema.some_module.section_one.subsection');
//	  // This should be the schema of
//	  // config_schema_test.some_schema.some_module.*.*.
//	  $expected = [];
//	  $expected['label'] = 'Schema multiple filesystem marker test';
//	  $expected['class'] = Mapping::class;
//	  $expected['mapping']['langcode']['type'] = 'langcode';
//	  $expected['mapping']['langcode']['requiredKey'] = FALSE;
//	  $expected['mapping']['_core']['type'] = '_core_config_info';
//	  $expected['mapping']['_core']['requiredKey'] = FALSE;
//	  $expected['mapping']['test_id']['type'] = 'string';
//	  $expected['mapping']['test_id']['label'] = 'ID';
//	  $expected['mapping']['test_description']['type'] = 'text';
//	  $expected['mapping']['test_description']['label'] = 'Description';
//	  $expected['type'] = 'config_schema_test.some_schema.some_module.*.*';
//	  $expected['definition_class'] = '\Drupal\Core\TypedData\MapDataDefinition';
//	  $expected['unwrap_for_canonical_representation'] = TRUE;
//	  $expected['constraints'] = [
//	    'ValidKeys' => ['allowedKeys' => '<infer>'],
//	    'LangcodeRequiredIfTranslatableValues' => NULL,
//	  ];
//
//	  $this->assertEquals($expected, $definition, 'Retrieved the right metadata for config_schema_test.some_schema.some_module.section_one.subsection');
//
//	  $definition = \Drupal::service('config.typed')->getDefinition('config_schema_test.some_schema.some_module.section_two.subsection');
//	  // The other file should have the same schema.
//	  $this->assertEquals($expected, $definition, 'Retrieved the right metadata for config_schema_test.some_schema.some_module.section_two.subsection');
//	}
func ConfigSchemaTest_testSchemaMapping(t *testing.T) {
	m := kernel.TypedConfig
	// Nonexistent configuration key will have Undefined as metadata.
	assert.False(t, m.HasConfigSchema("config_schema_test.no_such_key"))
	definition := m.Definition("config_schema_test.no_such_key")
	undefined := yamlArray(t, `
label: Undefined
class: 'Drupal\Core\Config\Schema\Undefined'
type: undefined
definition_class: '\Drupal\Core\TypedData\DataDefinition'
unwrap_for_canonical_representation: true
`)
	assertPHPEquals(t, undefined, definition, "Retrieved the right metadata for nonexistent configuration.")

	// Configuration file without schema will return Undefined as well.
	assert.False(t, m.HasConfigSchema("config_schema_test.no_schema"))
	definition = m.Definition("config_schema_test.no_schema")
	assertPHPEquals(t, undefined, definition, "Retrieved the right metadata for configuration with no schema.")

	// Configuration file with only some schema.
	assert.True(t, m.HasConfigSchema("config_schema_test.some_schema"))
	definition = m.Definition("config_schema_test.some_schema")
	assertPHPEquals(t, yamlArray(t, `
label: 'Schema test data'
class: 'Drupal\Core\Config\Schema\Mapping'
mapping:
  langcode: {type: langcode, requiredKey: false}
  _core: {type: _core_config_info, requiredKey: false}
  test_item: {label: 'Test item'}
  test_list: {label: 'Test list'}
type: config_schema_test.some_schema
definition_class: '\Drupal\Core\TypedData\MapDataDefinition'
unwrap_for_canonical_representation: true
constraints:
  ValidKeys: {allowedKeys: '<infer>'}
  LangcodeRequiredIfTranslatableValues: ~
`), definition, "Retrieved the right metadata for configuration with only some schema.")

	// Check type detection on elements with undefined types.
	config := typedConfigGet(t, "config_schema_test.some_schema")
	undefinedItem := func(label string) *phparray.Array {
		return yamlArray(t, `
label: '`+label+`'
class: 'Drupal\Core\Config\Schema\Undefined'
type: undefined
definition_class: '\Drupal\Core\TypedData\DataDefinition'
unwrap_for_canonical_representation: true
requiredKey: true
`)
	}
	assertPHPEquals(t, undefinedItem("Test item"), definitionArray(element(t, config, "test_item")), "Automatic type detected for a scalar is undefined.")
	assertPHPEquals(t, undefinedItem("Test list"), definitionArray(element(t, config, "test_list")), "Automatic type detected for a list is undefined.")
	assertPHPEquals(t, undefined, definitionArray(element(t, config, "test_no_schema")), "Automatic type detected for an undefined integer is undefined.")

	// Simple case, straight metadata.
	definition = m.Definition("system.maintenance")
	assertPHPEquals(t, yamlArray(t, `
label: 'Maintenance mode'
class: 'Drupal\Core\Config\Schema\Mapping'
mapping:
  message: {label: 'Message to display when in maintenance mode', type: text}
  langcode: {type: langcode, requiredKey: false}
  _core: {type: _core_config_info, requiredKey: false}
type: system.maintenance
definition_class: '\Drupal\Core\TypedData\MapDataDefinition'
unwrap_for_canonical_representation: true
constraints:
  ValidKeys: {allowedKeys: '<infer>'}
  FullyValidatable: ~
  LangcodeRequiredIfTranslatableValues: ~
`), definition, "Retrieved the right metadata for system.maintenance")

	// Mixed schema with ignore elements.
	definition = m.Definition("config_schema_test.ignore")
	assertPHPEquals(t, yamlArray(t, `
label: 'Ignore test'
class: 'Drupal\Core\Config\Schema\Mapping'
definition_class: '\Drupal\Core\TypedData\MapDataDefinition'
mapping:
  langcode: {type: langcode, requiredKey: false}
  _core: {type: _core_config_info, requiredKey: false}
  label: {label: Label, type: label}
  irrelevant: {label: Irrelevant, type: ignore}
  indescribable: {label: Indescribable, type: ignore}
  weight: {label: Weight, type: weight}
type: config_schema_test.ignore
unwrap_for_canonical_representation: true
constraints:
  ValidKeys: {allowedKeys: '<infer>'}
  LangcodeRequiredIfTranslatableValues: ~
`), definition)

	// The ignore elements themselves.
	ignore := func(label string) *phparray.Array {
		return yamlArray(t, `
type: ignore
label: `+label+`
class: 'Drupal\Core\Config\Schema\Ignore'
definition_class: '\Drupal\Core\TypedData\DataDefinition'
unwrap_for_canonical_representation: true
requiredKey: true
`)
	}
	assertPHPEquals(t, ignore("Irrelevant"), definitionArray(element(t, typedConfigGet(t, "config_schema_test.ignore"), "irrelevant")))
	assertPHPEquals(t, ignore("Indescribable"), definitionArray(element(t, typedConfigGet(t, "config_schema_test.ignore"), "indescribable")))

	// More complex case, generic type. Metadata for image style.
	definition = m.Definition("image.style.large")
	assertPHPEquals(t, yamlArray(t, `
label: 'Image style'
class: 'Drupal\Core\Config\Schema\Mapping'
definition_class: '\Drupal\Core\TypedData\MapDataDefinition'
unwrap_for_canonical_representation: true
mapping:
  name: {type: machine_name}
  uuid: {type: uuid, label: UUID}
  langcode: {type: langcode}
  status: {type: boolean, label: Status}
  dependencies: {type: config_dependencies, label: Dependencies}
  label: {type: required_label, label: Label}
  effects:
    type: sequence
    sequence:
      type: mapping
      mapping:
        id:
          type: string
          constraints:
            PluginExists: {manager: plugin.manager.image.effect, interface: 'Drupal\image\ImageEffectInterface'}
        data: {type: 'image.effect.[%parent.id]'}
        weight: {type: weight}
        uuid: {type: uuid}
  third_party_settings:
    type: sequence
    label: 'Third party settings'
    sequence: {type: '[%parent.%parent.%type].third_party.[%key]'}
    requiredKey: false
  _core: {type: _core_config_info, requiredKey: false}
type: image.style.*
constraints:
  ValidKeys: {allowedKeys: '<infer>'}
  FullyValidatable: ~
`), definition)

	// More complex, type based on a complex one.
	definition = m.Definition("image.effect.image_scale")
	// This should be the schema for image.effect.image_scale.
	expected := yamlArray(t, `
label: 'Image scale'
class: 'Drupal\Core\Config\Schema\Mapping'
definition_class: '\Drupal\Core\TypedData\MapDataDefinition'
unwrap_for_canonical_representation: true
mapping:
  width: {type: integer, label: Width, nullable: true, constraints: {NotBlank: {allowNull: true}}}
  height: {type: integer, label: Height, nullable: true, constraints: {NotBlank: {allowNull: true}}}
  upscale: {type: boolean, label: Upscale}
type: image.effect.image_scale
constraints:
  ValidKeys: {allowedKeys: '<infer>'}
  FullyValidatable: ~
`)
	assertPHPEquals(t, expected, definition, "Retrieved the right metadata for image.effect.image_scale")

	// Most complex case, get metadata for actual configuration element.
	effects := element(t, typedConfigGet(t, "image.style.medium"), "effects")
	definition = definitionArray(get(t, get(t, effects, "bddf0d06-42f9-4c75-a700-a33cafa25ea0"), "data"))
	// This should be the schema for image.effect.image_scale, reuse previous
	// one.
	expected.Set("type", "image.effect.image_scale")
	for _, k := range []string{"width", "height", "upscale"} {
		expected.Value("mapping").(*phparray.Array).Value(k).(*phparray.Array).Set("requiredKey", true)
	}
	expected.Set("requiredKey", true)
	expected.Set("required", true)
	assertPHPEquals(t, expected, definition, "Retrieved the right metadata for the first effect of image.style.medium")

	test := element(t, typedConfigGet(t, "config_test.dynamic.third_party"), "third_party_settings.config_schema_test")
	assertPHPEquals(t, yamlArray(t, `
type: config_test.dynamic.*.third_party.config_schema_test
label: Mapping
class: 'Drupal\Core\Config\Schema\Mapping'
definition_class: '\Drupal\Core\TypedData\MapDataDefinition'
unwrap_for_canonical_representation: true
mapping:
  integer: {type: integer, requiredKey: true}
  string: {type: string, requiredKey: true}
constraints:
  ValidKeys: {allowedKeys: '<infer>'}
`), definitionArray(test), "Retrieved the right metadata for config_test.dynamic.third_party:third_party_settings.config_schema_test")

	// More complex, several level deep test.
	definition = m.Definition("config_schema_test.some_schema.some_module.section_one.subsection")
	// This should be the schema of
	// config_schema_test.some_schema.some_module.*.*.
	expected = yamlArray(t, `
label: 'Schema multiple filesystem marker test'
class: 'Drupal\Core\Config\Schema\Mapping'
mapping:
  langcode: {type: langcode, requiredKey: false}
  _core: {type: _core_config_info, requiredKey: false}
  test_id: {type: string, label: ID}
  test_description: {type: text, label: Description}
type: config_schema_test.some_schema.some_module.*.*
definition_class: '\Drupal\Core\TypedData\MapDataDefinition'
unwrap_for_canonical_representation: true
constraints:
  ValidKeys: {allowedKeys: '<infer>'}
  LangcodeRequiredIfTranslatableValues: ~
`)
	assertPHPEquals(t, expected, definition, "Retrieved the right metadata for config_schema_test.some_schema.some_module.section_one.subsection")

	definition = m.Definition("config_schema_test.some_schema.some_module.section_two.subsection")
	// The other file should have the same schema.
	assertPHPEquals(t, expected, definition, "Retrieved the right metadata for config_schema_test.some_schema.some_module.section_two.subsection")
}

// ConfigSchemaTest_testSchemaMappingWithParents ports:
//
//	public function testSchemaMappingWithParents(): void {
//	  $config_data = \Drupal::service('config.typed')->get('config_schema_test.some_schema.with_parents');
//
//	  // Test fetching parent one level up.
//	  $entry = $config_data->get('one_level');
//	  $definition = $entry->get('test_item')->getDataDefinition()->toArray();
//	  $expected = [
//	    'type' => 'config_schema_test.some_schema.with_parents.key_1',
//	    'label' => 'Test item nested one level',
//	    'class' => StringData::class,
//	    'definition_class' => '\Drupal\Core\TypedData\DataDefinition',
//	    'unwrap_for_canonical_representation' => TRUE,
//	    'requiredKey' => TRUE,
//	  ];
//	  $this->assertEquals($expected, $definition);
//
//	  // Test fetching parent two levels up.
//	  $entry = $config_data->get('two_levels');
//	  $definition = $entry->get('wrapper')->get('test_item')->getDataDefinition()->toArray();
//	  $expected = [
//	    'type' => 'config_schema_test.some_schema.with_parents.key_2',
//	    'label' => 'Test item nested two levels',
//	    'class' => StringData::class,
//	    'definition_class' => '\Drupal\Core\TypedData\DataDefinition',
//	    'unwrap_for_canonical_representation' => TRUE,
//	    'requiredKey' => TRUE,
//	  ];
//	  $this->assertEquals($expected, $definition);
//
//	  // Test fetching parent three levels up.
//	  $entry = $config_data->get('three_levels');
//	  $definition = $entry->get('wrapper_1')->get('wrapper_2')->get('test_item')->getDataDefinition()->toArray();
//	  $expected = [
//	    'type' => 'config_schema_test.some_schema.with_parents.key_3',
//	    'label' => 'Test item nested three levels',
//	    'class' => StringData::class,
//	    'definition_class' => '\Drupal\Core\TypedData\DataDefinition',
//	    'unwrap_for_canonical_representation' => TRUE,
//	    'requiredKey' => TRUE,
//	  ];
//	  $this->assertEquals($expected, $definition);
//	}
func ConfigSchemaTest_testSchemaMappingWithParents(t *testing.T) {
	configData := typedConfigGet(t, "config_schema_test.some_schema.with_parents")
	expected := func(key, label string) *phparray.Array {
		return yamlArray(t, `
type: config_schema_test.some_schema.with_parents.`+key+`
label: '`+label+`'
class: 'Drupal\Core\TypedData\Plugin\DataType\StringData'
definition_class: '\Drupal\Core\TypedData\DataDefinition'
unwrap_for_canonical_representation: true
requiredKey: true
`)
	}

	// Test fetching parent one level up.
	entry := element(t, configData, "one_level")
	assertPHPEquals(t, expected("key_1", "Test item nested one level"), definitionArray(get(t, entry, "test_item")))

	// Test fetching parent two levels up.
	entry = element(t, configData, "two_levels")
	assertPHPEquals(t, expected("key_2", "Test item nested two levels"), definitionArray(get(t, get(t, entry, "wrapper"), "test_item")))

	// Test fetching parent three levels up.
	entry = element(t, configData, "three_levels")
	assertPHPEquals(t, expected("key_3", "Test item nested three levels"), definitionArray(get(t, get(t, get(t, entry, "wrapper_1"), "wrapper_2"), "test_item")))
}

// ConfigSchemaTest_testSchemaData ports:
//
//	public function testSchemaData(): void {
//	  // Try a simple property.
//	  $meta = \Drupal::service('config.typed')->get('system.site');
//	  $property = $meta->get('page')->get('front');
//	  $this->assertInstanceOf(StringInterface::class, $property);
//	  $this->assertEquals('/user/login', $property->getValue(), 'Got the right value for page.front data.');
//	  $definition = $property->getDataDefinition();
//	  $this->assertEmpty($definition['translatable'], 'Got the right translatability setting for page.front data.');
//
//	  // Check nested array of properties.
//	  $list = $meta->get('page')->getElements();
//	  $this->assertCount(3, $list, 'Got a list with the right number of properties for site page data');
//	  $this->assertArrayHasKey('front', $list);
//	  $this->assertArrayHasKey('403', $list);
//	  $this->assertArrayHasKey('404', $list);
//	  $this->assertEquals('/user/login', $list['front']->getValue(), 'Got the right value for page.front data from the list.');
//
//	  // And test some TypedConfigInterface methods.
//	  $properties = $list;
//	  $this->assertCount(3, $properties, 'Got the right number of properties for site page.');
//	  $this->assertSame($list['front'], $properties['front']);
//	  $values = $meta->get('page')->toArray();
//	  $this->assertCount(3, $values, 'Got the right number of property values for site page.');
//	  $this->assertSame($values['front'], '/user/login');
//
//	  // Now let's try something more complex, with nested objects.
//	  $wrapper = \Drupal::service('config.typed')->get('image.style.large');
//	  $effects = $wrapper->get('effects');
//	  $this->assertCount(2, $effects->toArray(), 'Got an array with effects for image.style.large data');
//	  foreach ($effects->toArray() as $uuid => $definition) {
//	    $effect = $effects->get($uuid)->getElements();
//	    if ($definition['id'] == 'image_scale') {
//	      $this->assertFalse($effect['data']->isEmpty(), 'Got data for the image scale effect from metadata.');
//	      $this->assertSame('image_scale', $effect['id']->getValue(), 'Got data for the image scale effect from metadata.');
//	      $this->assertInstanceOf(IntegerInterface::class, $effect['data']->get('width'));
//	      $this->assertEquals(480, $effect['data']->get('width')->getValue(), 'Got the right value for the scale effect width.');
//	    }
//	    if ($definition['id'] == 'image_convert') {
//	      $this->assertFalse($effect['data']->isEmpty(), 'Got data for the image convert effect from metadata.');
//	      $this->assertSame('image_convert', $effect['id']->getValue(), 'Got data for the image convert effect from metadata.');
//	      $this->assertSame('webp', $effect['data']->get('extension')->getValue(), 'Got the right value for the convert effect extension.');
//	    }
//	  }
//	}
func ConfigSchemaTest_testSchemaData(t *testing.T) {
	// Try a simple property.
	meta := typedConfigGet(t, "system.site")
	property := get(t, element(t, meta, "page"), "front")
	_, isString := property.(typeddata.StringInterface)
	assert.True(t, isString)
	assertPHPEquals(t, "/user/login", property.Value(), "Got the right value for page.front data.")
	definition := property.DataDefinition().(interface{ Get(string) any })
	assert.False(t, phparray.ToBool(definition.Get("translatable")), "Got the right translatability setting for page.front data.")

	// Check nested array of properties.
	list := elementsOf(t, element(t, meta, "page"))
	assert.Equal(t, 3, list.Len(), "Got a list with the right number of properties for site page data")
	assert.True(t, list.Has("front"))
	assert.True(t, list.Has("403"))
	assert.True(t, list.Has("404"))
	assertPHPEquals(t, "/user/login", list.Value("front").(typeddata.TypedDataInterface).Value(), "Got the right value for page.front data from the list.")

	// And test some TypedConfigInterface methods.
	properties := list
	assert.Equal(t, 3, properties.Len(), "Got the right number of properties for site page.")
	assert.Same(t, list.Value("front"), properties.Value("front"))
	values, err := element(t, meta, "page").(schema.TypedConfigInterface).ToArray()
	assert.NoError(t, err)
	assert.Equal(t, 3, values.Len(), "Got the right number of property values for site page.")
	assert.Same(t, values.Value("front"), "/user/login")

	// Now let's try something more complex, with nested objects.
	wrapper := typedConfigGet(t, "image.style.large")
	effects := element(t, wrapper, "effects").(schema.TypedConfigInterface)
	effectsArray, err := effects.ToArray()
	assert.NoError(t, err)
	assert.Equal(t, 2, effectsArray.Len(), "Got an array with effects for image.style.large data")
	for uuid, d := range effectsArray.All() {
		effectDefinition := d.(*phparray.Array)
		effect := elementsOf(t, get(t, effects, phparray.ScalarString(uuid)))
		data := effect.Value("data").(schema.TypedConfigInterface)
		switch effectDefinition.Value("id") {
		case "image_scale":
			assert.False(t, data.IsEmpty(), "Got data for the image scale effect from metadata.")
			assert.Same(t, "image_scale", effect.Value("id").(typeddata.TypedDataInterface).Value(), "Got data for the image scale effect from metadata.")
			width := get(t, data, "width")
			_, isInt := width.(typeddata.IntegerInterface)
			assert.True(t, isInt)
			assertPHPEquals(t, int64(480), width.Value(), "Got the right value for the scale effect width.")
		case "image_convert":
			assert.False(t, data.IsEmpty(), "Got data for the image convert effect from metadata.")
			assert.Same(t, "image_convert", effect.Value("id").(typeddata.TypedDataInterface).Value(), "Got data for the image convert effect from metadata.")
			assert.Same(t, "webp", get(t, data, "extension").Value(), "Got the right value for the convert effect extension.")
		}
	}
}

// ConfigSchemaTest_testConfigSaveWithSchema ports:
//
//	public function testConfigSaveWithSchema(): void {
//	  $untyped_values = [
//	    // Test a custom type.
//	    'config_schema_test_integer' => '1',
//	    'config_schema_test_integer_empty_string' => '',
//	    'integer' => '100',
//	    'null_integer' => '',
//	    'float' => '3.14',
//	    'null_float' => '',
//	    'string' => 1,
//	    'null_string' => NULL,
//	    'empty_string' => '',
//	    'boolean' => 1,
//	    // If the config schema doesn't have a type it shouldn't be casted.
//	    'no_type' => 1,
//	    'mapping' => [
//	      'string' => 1,
//	    ],
//	    'sequence' => [1, 0, 1],
//	    // Not in schema and therefore should be left untouched.
//	    'not_present_in_schema' => TRUE,
//	  ];
//
//	  $untyped_to_typed = $untyped_values;
//
//	  $typed_values = [
//	    'config_schema_test_integer' => 1,
//	    'config_schema_test_integer_empty_string' => NULL,
//	    'integer' => 100,
//	    'null_integer' => NULL,
//	    'float' => 3.14,
//	    'null_float' => NULL,
//	    'string' => '1',
//	    'null_string' => NULL,
//	    'empty_string' => '',
//	    'boolean' => TRUE,
//	    'no_type' => 1,
//	    'mapping' => [
//	      'string' => '1',
//	    ],
//	    'sequence' => [TRUE, FALSE, TRUE],
//	    'not_present_in_schema' => TRUE,
//	  ];
//
//	  // Save config which has a schema that enforces types.
//	  $config_object = $this->config('config_schema_test.schema_data_types');
//	  $config_object
//	    ->setData($untyped_to_typed)
//	    ->save();
//	  // Ensure the schemaWrapper property is reset after saving to prevent a
//	  // memory leak.
//	  $this->assertNull((new \ReflectionObject($config_object))->getProperty('schemaWrapper')->getValue($config_object));
//	  $this->assertSame($typed_values, $this->config('config_schema_test.schema_data_types')->get());
//
//	  // Save config which does not have a schema that enforces types.
//	  $this->config('config_schema_test.no_schema_data_types')
//	    ->setData($untyped_values)
//	    ->save();
//	  $this->assertSame($untyped_values, $this->config('config_schema_test.no_schema_data_types')->get());
//
//	  // Ensure that configuration objects with keys marked as ignored are not
//	  // changed when saved. The 'config_schema_test.ignore' will have been saved
//	  // during the installation of configuration in the setUp method.
//	  $extension_path = __DIR__ . '/../../../../../modules/config/tests/config_schema_test/';
//	  $install_storage = new FileStorage($extension_path . InstallStorage::CONFIG_INSTALL_DIRECTORY);
//	  $original_data = $install_storage->read('config_schema_test.ignore');
//	  $installed_data = $this->config('config_schema_test.ignore')->get();
//	  unset($installed_data['_core']);
//	  $this->assertSame($original_data, $installed_data);
//	}
func ConfigSchemaTest_testConfigSaveWithSchema(t *testing.T) {
	untypedValues := func() *phparray.Array {
		return phparray.Of(
			// Test a custom type.
			"config_schema_test_integer", "1",
			"config_schema_test_integer_empty_string", "",
			"integer", "100",
			"null_integer", "",
			"float", "3.14",
			"null_float", "",
			"string", int64(1),
			"null_string", nil,
			"empty_string", "",
			"boolean", int64(1),
			// If the config schema doesn't have a type it shouldn't be casted.
			"no_type", int64(1),
			"mapping", phparray.Of("string", int64(1)),
			"sequence", phparray.List(int64(1), int64(0), int64(1)),
			// Not in schema and therefore should be left untouched.
			"not_present_in_schema", true,
		)
	}
	typedValues := phparray.Of(
		"config_schema_test_integer", int64(1),
		"config_schema_test_integer_empty_string", nil,
		"integer", int64(100),
		"null_integer", nil,
		"float", 3.14,
		"null_float", nil,
		"string", "1",
		"null_string", nil,
		"empty_string", "",
		"boolean", true,
		"no_type", int64(1),
		"mapping", phparray.Of("string", "1"),
		"sequence", phparray.List(true, false, true),
		"not_present_in_schema", true,
	)

	// Save config which has a schema that enforces types.
	assert.NoError(t, setDataAndSave(t, "config_schema_test.schema_data_types", untypedValues()))
	// adapt: Gopal's Config keeps no schemaWrapper property, so there is nothing to
	// check for the memory leak the PHP assertion guards against.
	assertPHPSame(t, typedValues, configData("config_schema_test.schema_data_types"))

	// Save config which does not have a schema that enforces types.
	assert.NoError(t, setDataAndSave(t, "config_schema_test.no_schema_data_types", untypedValues()))
	assertPHPSame(t, untypedValues(), configData("config_schema_test.no_schema_data_types"))

	// Ensure that configuration objects with keys marked as ignored are not
	// changed when saved. The 'config_schema_test.ignore' will have been saved
	// during the installation of configuration in the setUp method.
	raw, err := os.ReadFile(filepath.Join(configtest.ModuleDir(t, "config_schema_test"), "config", "install", "config_schema_test.ignore.yml"))
	assert.NoError(t, err)
	originalData := yamlArray(t, string(raw))
	installedData := configData("config_schema_test.ignore").Copy()
	installedData.Delete("_core")
	assertPHPSame(t, originalData, installedData)
}

// ConfigSchemaTest_testConfigSaveMappingSort ports:
//
//	public function testConfigSaveMappingSort(): void {
//	  // Top level map sorting.
//	  $data = [
//	    'foo' => '1',
//	    'bar' => '2',
//	  ];
//	  // Save config which has a schema that enforces types.
//	  $this->config('config_schema_test.schema_mapping_sort')
//	    ->setData($data)
//	    ->save();
//	  $this->assertSame(['bar' => '2', 'foo' => '1'], $this->config('config_schema_test.schema_mapping_sort')->get());
//	  $this->config('config_schema_test.schema_mapping_sort')->set('map', ['sub_bar' => '2', 'sub_foo' => '1'])->save();
//	  $this->assertSame(['sub_foo' => '1', 'sub_bar' => '2'], $this->config('config_schema_test.schema_mapping_sort')->get('map'));
//	}
func ConfigSchemaTest_testConfigSaveMappingSort(t *testing.T) {
	const name = "config_schema_test.schema_mapping_sort"
	// Top level map sorting.
	data := phparray.Of("foo", "1", "bar", "2")
	// Save config which has a schema that enforces types.
	assert.NoError(t, setDataAndSave(t, name, data))
	assertPHPSame(t, phparray.Of("bar", "2", "foo", "1"), configData(name))
	configSet(t, name, "map", phparray.Of("sub_bar", "2", "sub_foo", "1"))
	assert.NoError(t, configSave(t, name))
	assertPHPSame(t, phparray.Of("sub_foo", "1", "sub_bar", "2"), kernel.Config(name).Get("map"))
}

// ConfigSchemaTest_testConfigSaveWithSequenceSorting ports:
//
//	public function testConfigSaveWithSequenceSorting(): void {
//	  $data = [
//	    'keyed_sort' => [
//	      'b' => '1',
//	      'a' => '2',
//	    ],
//	    'no_sort' => [
//	      'b' => '2',
//	      'a' => '1',
//	    ],
//	  ];
//	  // Save config which has a schema that enforces sorting.
//	  $this->config('config_schema_test.schema_sequence_sort')
//	    ->setData($data)
//	    ->save();
//	  $this->assertSame(['a' => '2', 'b' => '1'], $this->config('config_schema_test.schema_sequence_sort')->get('keyed_sort'));
//	  $this->assertSame(['b' => '2', 'a' => '1'], $this->config('config_schema_test.schema_sequence_sort')->get('no_sort'));
//
//	  $data = [
//	    'value_sort' => ['b', 'a'],
//	    'no_sort' => ['b', 'a'],
//	  ];
//	  // Save config which has a schema that enforces sorting.
//	  $this->config('config_schema_test.schema_sequence_sort')
//	    ->setData($data)
//	    ->save();
//
//	  $this->assertSame(['a', 'b'], $this->config('config_schema_test.schema_sequence_sort')->get('value_sort'));
//	  $this->assertSame(['b', 'a'], $this->config('config_schema_test.schema_sequence_sort')->get('no_sort'));
//
//	  // Value sort does not preserve keys - this is intentional.
//	  $data = [
//	    'value_sort' => [1 => 'b', 2 => 'a'],
//	    'no_sort' => [1 => 'b', 2 => 'a'],
//	  ];
//	  // Save config which has a schema that enforces sorting.
//	  $this->config('config_schema_test.schema_sequence_sort')
//	    ->setData($data)
//	    ->save();
//
//	  $this->assertSame(['a', 'b'], $this->config('config_schema_test.schema_sequence_sort')->get('value_sort'));
//	  $this->assertSame([1 => 'b', 2 => 'a'], $this->config('config_schema_test.schema_sequence_sort')->get('no_sort'));
//
//	  // Test sorts do not destroy complex values.
//	  $data = [
//	    'complex_sort_value' => [['foo' => 'b', 'bar' => 'b'] , ['foo' => 'a', 'bar' => 'a']],
//	    'complex_sort_key' => ['b' => ['foo' => '1', 'bar' => '1'] , 'a' => ['foo' => '2', 'bar' => '2']],
//	  ];
//	  $this->config('config_schema_test.schema_sequence_sort')
//	    ->setData($data)
//	    ->save();
//	  $this->assertSame([['foo' => 'a', 'bar' => 'a'], ['foo' => 'b', 'bar' => 'b']], $this->config('config_schema_test.schema_sequence_sort')->get('complex_sort_value'));
//	  $this->assertSame(['a' => ['foo' => '2', 'bar' => '2'], 'b' => ['foo' => '1', 'bar' => '1']], $this->config('config_schema_test.schema_sequence_sort')->get('complex_sort_key'));
//
//	  // Swap the previous test scenario around.
//	  $data = [
//	    'complex_sort_value' => ['b' => ['foo' => '1', 'bar' => '1'] , 'a' => ['foo' => '2', 'bar' => '2']],
//	    'complex_sort_key' => [['foo' => 'b', 'bar' => 'b'] , ['foo' => 'a', 'bar' => 'a']],
//	  ];
//	  $this->config('config_schema_test.schema_sequence_sort')
//	    ->setData($data)
//	    ->save();
//	  $this->assertSame([['foo' => '1', 'bar' => '1'], ['foo' => '2', 'bar' => '2']], $this->config('config_schema_test.schema_sequence_sort')->get('complex_sort_value'));
//	  $this->assertSame([['foo' => 'b', 'bar' => 'b'], ['foo' => 'a', 'bar' => 'a']], $this->config('config_schema_test.schema_sequence_sort')->get('complex_sort_key'));
//
//	}
func ConfigSchemaTest_testConfigSaveWithSequenceSorting(t *testing.T) {
	const name = "config_schema_test.schema_sequence_sort"
	getKey := func(key string) any { return kernel.Config(name).Get(key) }
	m := func(pairs ...any) *phparray.Array { return phparray.Of(pairs...) }
	l := func(values ...any) *phparray.Array { return phparray.List(values...) }

	data := m(
		"keyed_sort", m("b", "1", "a", "2"),
		"no_sort", m("b", "2", "a", "1"),
	)
	// Save config which has a schema that enforces sorting.
	assert.NoError(t, setDataAndSave(t, name, data))
	assertPHPSame(t, m("a", "2", "b", "1"), getKey("keyed_sort"))
	assertPHPSame(t, m("b", "2", "a", "1"), getKey("no_sort"))

	data = m(
		"value_sort", l("b", "a"),
		"no_sort", l("b", "a"),
	)
	// Save config which has a schema that enforces sorting.
	assert.NoError(t, setDataAndSave(t, name, data))

	assertPHPSame(t, l("a", "b"), getKey("value_sort"))
	assertPHPSame(t, l("b", "a"), getKey("no_sort"))

	// Value sort does not preserve keys - this is intentional.
	data = m(
		"value_sort", m(int64(1), "b", int64(2), "a"),
		"no_sort", m(int64(1), "b", int64(2), "a"),
	)
	// Save config which has a schema that enforces sorting.
	assert.NoError(t, setDataAndSave(t, name, data))

	assertPHPSame(t, l("a", "b"), getKey("value_sort"))
	assertPHPSame(t, m(int64(1), "b", int64(2), "a"), getKey("no_sort"))

	// Test sorts do not destroy complex values.
	data = m(
		"complex_sort_value", l(m("foo", "b", "bar", "b"), m("foo", "a", "bar", "a")),
		"complex_sort_key", m("b", m("foo", "1", "bar", "1"), "a", m("foo", "2", "bar", "2")),
	)
	assert.NoError(t, setDataAndSave(t, name, data))
	assertPHPSame(t, l(m("foo", "a", "bar", "a"), m("foo", "b", "bar", "b")), getKey("complex_sort_value"))
	assertPHPSame(t, m("a", m("foo", "2", "bar", "2"), "b", m("foo", "1", "bar", "1")), getKey("complex_sort_key"))

	// Swap the previous test scenario around.
	data = m(
		"complex_sort_value", m("b", m("foo", "1", "bar", "1"), "a", m("foo", "2", "bar", "2")),
		"complex_sort_key", l(m("foo", "b", "bar", "b"), m("foo", "a", "bar", "a")),
	)
	assert.NoError(t, setDataAndSave(t, name, data))
	assertPHPSame(t, l(m("foo", "1", "bar", "1"), m("foo", "2", "bar", "2")), getKey("complex_sort_value"))
	assertPHPSame(t, l(m("foo", "b", "bar", "b"), m("foo", "a", "bar", "a")), getKey("complex_sort_key"))
}

// ConfigSchemaTest_testSchemaFallback ports:
//
//	public function testSchemaFallback(): void {
//	  $definition = \Drupal::service('config.typed')->getDefinition('config_schema_test.wildcard_fallback.something');
//	  // This should be the schema of config_schema_test.wildcard_fallback.*.
//	  $expected = [];
//	  $expected['label'] = 'Schema wildcard fallback test';
//	  $expected['class'] = Mapping::class;
//	  $expected['definition_class'] = '\Drupal\Core\TypedData\MapDataDefinition';
//	  $expected['unwrap_for_canonical_representation'] = TRUE;
//	  $expected['mapping']['langcode']['type'] = 'langcode';
//	  $expected['mapping']['langcode']['requiredKey'] = FALSE;
//	  $expected['mapping']['_core']['type'] = '_core_config_info';
//	  $expected['mapping']['_core']['requiredKey'] = FALSE;
//	  $expected['mapping']['test_id']['type'] = 'string';
//	  $expected['mapping']['test_id']['label'] = 'ID';
//	  $expected['mapping']['test_description']['type'] = 'text';
//	  $expected['mapping']['test_description']['label'] = 'Description';
//	  $expected['type'] = 'config_schema_test.wildcard_fallback.*';
//	  $expected['constraints'] = [
//	    'ValidKeys' => ['allowedKeys' => '<infer>'],
//	    'LangcodeRequiredIfTranslatableValues' => NULL,
//	  ];
//
//	  $this->assertEquals($expected, $definition, 'Retrieved the right metadata for config_schema_test.wildcard_fallback.something');
//
//	  $definition2 = \Drupal::service('config.typed')->getDefinition('config_schema_test.wildcard_fallback.something.something');
//	  // This should be the schema of config_schema_test.wildcard_fallback.* as
//	  // well.
//	  $this->assertSame($definition, $definition2);
//	}
func ConfigSchemaTest_testSchemaFallback(t *testing.T) {
	definition := kernel.TypedConfig.Definition("config_schema_test.wildcard_fallback.something")
	// This should be the schema of config_schema_test.wildcard_fallback.*.
	assertPHPEquals(t, yamlArray(t, `
label: 'Schema wildcard fallback test'
class: 'Drupal\Core\Config\Schema\Mapping'
definition_class: '\Drupal\Core\TypedData\MapDataDefinition'
unwrap_for_canonical_representation: true
mapping:
  langcode: {type: langcode, requiredKey: false}
  _core: {type: _core_config_info, requiredKey: false}
  test_id: {type: string, label: ID}
  test_description: {type: text, label: Description}
type: config_schema_test.wildcard_fallback.*
constraints:
  ValidKeys: {allowedKeys: '<infer>'}
  LangcodeRequiredIfTranslatableValues: ~
`), definition, "Retrieved the right metadata for config_schema_test.wildcard_fallback.something")

	definition2 := kernel.TypedConfig.Definition("config_schema_test.wildcard_fallback.something.something")
	// This should be the schema of config_schema_test.wildcard_fallback.* as
	// well.
	assertPHPSame(t, definition, definition2)
}

// ConfigSchemaTest_testColonsInSchemaTypeDetermination ports:
//
//	public function testColonsInSchemaTypeDetermination(): void {
//	  $tests = \Drupal::service('config.typed')->get('config_schema_test.plugin_types')->get('tests')->getElements();
//	  $definition = $tests[0]->getDataDefinition()->toArray();
//	  $this->assertEquals('test.plugin_types.boolean', $definition['type']);
//
//	  $definition = $tests[1]->getDataDefinition()->toArray();
//	  $this->assertEquals('test.plugin_types.boolean:*', $definition['type']);
//
//	  $definition = $tests[2]->getDataDefinition()->toArray();
//	  $this->assertEquals('test.plugin_types.*', $definition['type']);
//
//	  $definition = $tests[3]->getDataDefinition()->toArray();
//	  $this->assertEquals('test.plugin_types.*', $definition['type']);
//
//	  $tests = \Drupal::service('config.typed')->get('config_schema_test.plugin_types')->get('test_with_parents')->getElements();
//	  $definition = $tests[0]->get('settings')->getDataDefinition()->toArray();
//	  $this->assertEquals('test_with_parents.plugin_types.boolean', $definition['type']);
//
//	  $definition = $tests[1]->get('settings')->getDataDefinition()->toArray();
//	  $this->assertEquals('test_with_parents.plugin_types.boolean:*', $definition['type']);
//
//	  $definition = $tests[2]->get('settings')->getDataDefinition()->toArray();
//	  $this->assertEquals('test_with_parents.plugin_types.*', $definition['type']);
//
//	  $definition = $tests[3]->get('settings')->getDataDefinition()->toArray();
//	  $this->assertEquals('test_with_parents.plugin_types.*', $definition['type']);
//	}
func ConfigSchemaTest_testColonsInSchemaTypeDetermination(t *testing.T) {
	typeOf := func(e any) any { return definitionArray(e.(typeddata.TypedDataInterface)).Value("type") }
	tests := elementsOf(t, element(t, typedConfigGet(t, "config_schema_test.plugin_types"), "tests"))
	assertPHPEquals(t, "test.plugin_types.boolean", typeOf(tests.Value(int64(0))))
	assertPHPEquals(t, "test.plugin_types.boolean:*", typeOf(tests.Value(int64(1))))
	assertPHPEquals(t, "test.plugin_types.*", typeOf(tests.Value(int64(2))))
	assertPHPEquals(t, "test.plugin_types.*", typeOf(tests.Value(int64(3))))

	tests = elementsOf(t, element(t, typedConfigGet(t, "config_schema_test.plugin_types"), "test_with_parents"))
	settings := func(i int64) any { return get(t, tests.Value(i).(typeddata.TypedDataInterface), "settings") }
	assertPHPEquals(t, "test_with_parents.plugin_types.boolean", typeOf(settings(0)))
	assertPHPEquals(t, "test_with_parents.plugin_types.boolean:*", typeOf(settings(1)))
	assertPHPEquals(t, "test_with_parents.plugin_types.*", typeOf(settings(2)))
	assertPHPEquals(t, "test_with_parents.plugin_types.*", typeOf(settings(3)))
}

// ConfigSchemaTest_testConfigSchemaInfoAlter ports:
//
//	public function testConfigSchemaInfoAlter(): void {
//	  /** @var \Drupal\Core\Config\TypedConfigManagerInterface $typed_config */
//	  $typed_config = \Drupal::service('config.typed');
//	  $typed_config->clearCachedDefinitions();
//
//	  // Ensure that keys can not be added or removed by
//	  // hook_config_schema_info_alter().
//	  \Drupal::state()->set('config_schema_test_exception_remove', TRUE);
//	  try {
//	    $typed_config->getDefinitions();
//	    $this->fail('Expected ConfigSchemaAlterException thrown.');
//	  }
//	  catch (ConfigSchemaAlterException $e) {
//	    $this->assertEquals('Invoking hook_config_schema_info_alter() has removed (config_schema_test.hook) schema definitions', $e->getMessage());
//	  }
//
//	  \Drupal::state()->set('config_schema_test_exception_add', TRUE);
//	  try {
//	    $typed_config->getDefinitions();
//	    $this->fail('Expected ConfigSchemaAlterException thrown.');
//	  }
//	  catch (ConfigSchemaAlterException $e) {
//	    $this->assertEquals('Invoking hook_config_schema_info_alter() has added (config_schema_test.hook_added_definition) and removed (config_schema_test.hook) schema definitions', $e->getMessage());
//	  }
//
//	  \Drupal::state()->set('config_schema_test_exception_remove', FALSE);
//	  try {
//	    $typed_config->getDefinitions();
//	    $this->fail('Expected ConfigSchemaAlterException thrown.');
//	  }
//	  catch (ConfigSchemaAlterException $e) {
//	    $this->assertEquals('Invoking hook_config_schema_info_alter() has added (config_schema_test.hook_added_definition) schema definitions', $e->getMessage());
//	  }
//
//	  // Tests that hook_config_schema_info_alter() can add additional metadata to
//	  // existing configuration schema.
//	  \Drupal::state()->set('config_schema_test_exception_add', FALSE);
//	  $definitions = $typed_config->getDefinitions();
//	  $this->assertEquals('new schema info', $definitions['config_schema_test.hook']['additional_metadata']);
//	}
func ConfigSchemaTest_testConfigSchemaInfoAlter(t *testing.T) {
	typedConfig := kernel.TypedConfig
	typedConfig.ClearCachedDefinitions()

	// Ensure that keys can not be added or removed by
	// hook_config_schema_info_alter().
	kernel.State["config_schema_test_exception_remove"] = true
	_, err := typedConfig.DefinitionsOrError()
	assert.ErrorIs(t, err, schema.ErrConfigSchemaAlter)
	assert.ErrorContains(t, err, "Invoking hook_config_schema_info_alter() has removed (config_schema_test.hook) schema definitions")

	kernel.State["config_schema_test_exception_add"] = true
	_, err = typedConfig.DefinitionsOrError()
	assert.ErrorIs(t, err, schema.ErrConfigSchemaAlter)
	assert.ErrorContains(t, err, "Invoking hook_config_schema_info_alter() has added (config_schema_test.hook_added_definition) and removed (config_schema_test.hook) schema definitions")

	kernel.State["config_schema_test_exception_remove"] = false
	_, err = typedConfig.DefinitionsOrError()
	assert.ErrorIs(t, err, schema.ErrConfigSchemaAlter)
	assert.ErrorContains(t, err, "Invoking hook_config_schema_info_alter() has added (config_schema_test.hook_added_definition) schema definitions")

	// Tests that hook_config_schema_info_alter() can add additional metadata to
	// existing configuration schema.
	kernel.State["config_schema_test_exception_add"] = false
	definitions, err := typedConfig.DefinitionsOrError()
	assert.NoError(t, err)
	assertPHPEquals(t, "new schema info", definitions.Value("config_schema_test.hook").(*phparray.Array).Value("additional_metadata"))
}

// ConfigSchemaTest_testConfigSaveWithWrappingSchema ports:
//
//	public function testConfigSaveWithWrappingSchema(): void {
//	  $untyped_values = [
//	    'tests' => [
//	      [
//	        'wrapper_value' => 'foo',
//	        'plugin_id' => 'wrapper:foo',
//	        'internal_value' => 100,
//	      ],
//	    ],
//	  ];
//
//	  $typed_values = [
//	    'tests' => [
//	      [
//	        'plugin_id' => 'wrapper:foo',
//	        'internal_value' => '100',
//	        'wrapper_value' => 'foo',
//	      ],
//	    ],
//	  ];
//
//	  // Save config which has a schema that enforces types.
//	  \Drupal::configFactory()->getEditable('wrapping.config_schema_test.plugin_types')
//	    ->setData($untyped_values)
//	    ->save();
//	  $this->assertSame($typed_values, \Drupal::config('wrapping.config_schema_test.plugin_types')->get());
//	}
func ConfigSchemaTest_testConfigSaveWithWrappingSchema(t *testing.T) {
	untypedValues := phparray.Of("tests", phparray.List(phparray.Of(
		"wrapper_value", "foo",
		"plugin_id", "wrapper:foo",
		"internal_value", int64(100),
	)))
	typedValues := phparray.Of("tests", phparray.List(phparray.Of(
		"plugin_id", "wrapper:foo",
		"internal_value", "100",
		"wrapper_value", "foo",
	)))

	// Save config which has a schema that enforces types.
	assert.NoError(t, setDataAndSave(t, "wrapping.config_schema_test.plugin_types", untypedValues))
	assertPHPSame(t, typedValues, configData("wrapping.config_schema_test.plugin_types"))
}

// ConfigSchemaTest_testConfigSaveWithWrappingSchemaDoubleBrackets ports:
//
//	public function testConfigSaveWithWrappingSchemaDoubleBrackets(): void {
//	  $untyped_values = [
//	    'tests' => [
//	      [
//	        'wrapper_value' => 'foo',
//	        'foo' => 'turtle',
//	        'bar' => 'horse',
//	        // Converted to a string by 'test.double_brackets.turtle.horse'
//	        // schema.
//	        'another_key' => '100',
//	      ],
//	    ],
//	  ];
//
//	  $typed_values = [
//	    'tests' => [
//	      [
//	        'another_key' => 100,
//	        'foo' => 'turtle',
//	        'bar' => 'horse',
//	        'wrapper_value' => 'foo',
//	      ],
//	    ],
//	  ];
//
//	  // Save config which has a schema that enforces types.
//	  \Drupal::configFactory()->getEditable('wrapping.config_schema_test.double_brackets')
//	    ->setData($untyped_values)
//	    ->save();
//	  // TRICKY: https://www.drupal.org/project/drupal/issues/2663410 introduced a
//	  // bug that made TypedConfigManager sensitive to cache pollution. Saving
//	  // config triggers validation, which in turn triggers that cache pollution
//	  // bug. This is a work-around.
//	  // @todo Remove in https://www.drupal.org/project/drupal/issues/3400181
//	  \Drupal::service('config.typed')->clearCachedDefinitions();
//	  $this->assertSame($typed_values, \Drupal::config('wrapping.config_schema_test.double_brackets')->get());
//
//	  $tests = \Drupal::service('config.typed')->get('wrapping.config_schema_test.double_brackets')->get('tests')->getElements();
//	  $definition = $tests[0]->getDataDefinition()->toArray();
//	  $this->assertEquals('wrapping.test.double_brackets.*||test.double_brackets.turtle.horse', $definition['type']);
//
//	  $untyped_values = [
//	    'tests' => [
//	      [
//	        'wrapper_value' => 'foo',
//	        'foo' => 'cat',
//	        'bar' => 'dog',
//	        // Converted to a string by 'test.double_brackets.cat.dog' schema.
//	        'another_key' => 100,
//	      ],
//	    ],
//	  ];
//
//	  $typed_values = [
//	    'tests' => [
//	      [
//	        'another_key' => '100',
//	        'foo' => 'cat',
//	        'bar' => 'dog',
//	        'wrapper_value' => 'foo',
//	      ],
//	    ],
//	  ];
//
//	  // Save config which has a schema that enforces types.
//	  \Drupal::configFactory()->getEditable('wrapping.config_schema_test.double_brackets')
//	    ->setData($untyped_values)
//	    ->save();
//	  $this->assertSame($typed_values, \Drupal::config('wrapping.config_schema_test.double_brackets')->get());
//
//	  $tests = \Drupal::service('config.typed')->get('wrapping.config_schema_test.double_brackets')->get('tests')->getElements();
//	  $definition = $tests[0]->getDataDefinition()->toArray();
//	  $this->assertEquals('wrapping.test.double_brackets.*||test.double_brackets.cat.dog', $definition['type']);
//
//	  // Combine everything in a single save.
//	  $typed_values = [
//	    'tests' => [
//	      [
//	        'another_key' => 100,
//	        'foo' => 'cat',
//	        'bar' => 'dog',
//	        'wrapper_value' => 'foo',
//	      ],
//	      [
//	        'another_key' => '100',
//	        'foo' => 'turtle',
//	        'bar' => 'horse',
//	        'wrapper_value' => 'foo',
//	      ],
//	    ],
//	  ];
//	  \Drupal::configFactory()->getEditable('wrapping.config_schema_test.double_brackets')
//	    ->setData($typed_values)
//	    ->save();
//	  $tests = \Drupal::service('config.typed')->get('wrapping.config_schema_test.double_brackets')->get('tests')->getElements();
//	  $definition = $tests[0]->getDataDefinition()->toArray();
//	  $this->assertEquals('wrapping.test.double_brackets.*||test.double_brackets.cat.dog', $definition['type']);
//	  $definition = $tests[1]->getDataDefinition()->toArray();
//	  $this->assertEquals('wrapping.test.double_brackets.*||test.double_brackets.turtle.horse', $definition['type']);
//
//	  $typed_values = [
//	    'tests' => [
//	      [
//	        'id' => 'cat:persian.dog',
//	        'foo' => 'cat',
//	        'bar' => 'dog',
//	        'breed' => 'persian',
//	      ],
//	    ],
//	  ];
//
//	  \Drupal::configFactory()->getEditable('wrapping.config_schema_test.other_double_brackets')
//	    ->setData($typed_values)
//	    ->save();
//	  $tests = \Drupal::service('config.typed')->get('wrapping.config_schema_test.other_double_brackets')->get('tests')->getElements();
//	  $definition = $tests[0]->getDataDefinition()->toArray();
//	  // Check that definition type is a merge of the expected types.
//	  $this->assertEquals('wrapping.test.other_double_brackets.*||test.double_brackets.cat:*.*', $definition['type']);
//	  // Check that breed was inherited from parent definition.
//	  $this->assertEquals([
//	    'type' => 'string',
//	    'requiredKey' => TRUE,
//	  ], $definition['mapping']['breed']);
//	}
func ConfigSchemaTest_testConfigSaveWithWrappingSchemaDoubleBrackets(t *testing.T) {
	const name = "wrapping.config_schema_test.double_brackets"
	m := func(pairs ...any) *phparray.Array { return phparray.Of(pairs...) }
	l := func(values ...any) *phparray.Array { return phparray.List(values...) }
	testType := func(configName string, i int64) any {
		tests := elementsOf(t, element(t, typedConfigGet(t, configName), "tests"))
		return definitionArray(tests.Value(i).(typeddata.TypedDataInterface)).Value("type")
	}

	untypedValues := m("tests", l(m(
		"wrapper_value", "foo",
		"foo", "turtle",
		"bar", "horse",
		// Converted to a string by 'test.double_brackets.turtle.horse'
		// schema.
		"another_key", "100",
	)))
	typedValues := m("tests", l(m(
		"another_key", int64(100),
		"foo", "turtle",
		"bar", "horse",
		"wrapper_value", "foo",
	)))

	// Save config which has a schema that enforces types.
	assert.NoError(t, setDataAndSave(t, name, untypedValues))
	// TRICKY: https://www.drupal.org/project/drupal/issues/2663410 introduced a
	// bug that made TypedConfigManager sensitive to cache pollution. Saving
	// config triggers validation, which in turn triggers that cache pollution
	// bug. This is a work-around.
	// @todo Remove in https://www.drupal.org/project/drupal/issues/3400181
	kernel.TypedConfig.ClearCachedDefinitions()
	assertPHPSame(t, typedValues, configData(name))
	assertPHPEquals(t, "wrapping.test.double_brackets.*||test.double_brackets.turtle.horse", testType(name, 0))

	untypedValues = m("tests", l(m(
		"wrapper_value", "foo",
		"foo", "cat",
		"bar", "dog",
		// Converted to a string by 'test.double_brackets.cat.dog' schema.
		"another_key", int64(100),
	)))
	typedValues = m("tests", l(m(
		"another_key", "100",
		"foo", "cat",
		"bar", "dog",
		"wrapper_value", "foo",
	)))

	// Save config which has a schema that enforces types.
	assert.NoError(t, setDataAndSave(t, name, untypedValues))
	assertPHPSame(t, typedValues, configData(name))
	assertPHPEquals(t, "wrapping.test.double_brackets.*||test.double_brackets.cat.dog", testType(name, 0))

	// Combine everything in a single save.
	typedValues = m("tests", l(
		m("another_key", int64(100), "foo", "cat", "bar", "dog", "wrapper_value", "foo"),
		m("another_key", "100", "foo", "turtle", "bar", "horse", "wrapper_value", "foo"),
	))
	assert.NoError(t, setDataAndSave(t, name, typedValues))
	assertPHPEquals(t, "wrapping.test.double_brackets.*||test.double_brackets.cat.dog", testType(name, 0))
	assertPHPEquals(t, "wrapping.test.double_brackets.*||test.double_brackets.turtle.horse", testType(name, 1))

	typedValues = m("tests", l(m(
		"id", "cat:persian.dog",
		"foo", "cat",
		"bar", "dog",
		"breed", "persian",
	)))
	const other = "wrapping.config_schema_test.other_double_brackets"
	assert.NoError(t, setDataAndSave(t, other, typedValues))
	tests := elementsOf(t, element(t, typedConfigGet(t, other), "tests"))
	definition := definitionArray(tests.Value(int64(0)).(typeddata.TypedDataInterface))
	// Check that definition type is a merge of the expected types.
	assertPHPEquals(t, "wrapping.test.other_double_brackets.*||test.double_brackets.cat:*.*", definition.Value("type"))
	// Check that breed was inherited from parent definition.
	assertPHPEquals(t, m("type", "string", "requiredKey", true), definition.Value("mapping").(*phparray.Array).Value("breed"))
}

// ConfigSchemaTest_testLangcodeRequiredIfTranslatableValuesConstraintError ports:
//
//	public function testLangcodeRequiredIfTranslatableValuesConstraintError(): void {
//	  $config = \Drupal::configFactory()->getEditable('config_test.foo');
//
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('The LangcodeRequiredIfTranslatableValues constraint is applied to \'config_test.foo::broken_langcode_required\'. This constraint can only operate on the root object being validated.');
//
//	  $config
//	    ->set('broken_langcode_required.foo', 'bar')
//	    ->save();
//	}
func ConfigSchemaTest_testLangcodeRequiredIfTranslatableValuesConstraintError(t *testing.T) {
	config := kernel.Config("config_test.foo")
	assert.NoError(t, config.Set("broken_langcode_required.foo", "bar"))
	err := config.Save(t.Context())
	assert.ErrorIs(t, err, validation.ErrLogic)
	assert.ErrorContains(t, err, "The LangcodeRequiredIfTranslatableValues constraint is applied to 'config_test.foo::broken_langcode_required'. This constraint can only operate on the root object being validated.")
}
