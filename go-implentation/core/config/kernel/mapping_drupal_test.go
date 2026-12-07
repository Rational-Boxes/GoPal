// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Config/Schema/MappingTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// MappingTest_testMappingInterpretation ports:
//
//	#[DataProvider('providerMappingInterpretation')]
//	public function testMappingInterpretation(
//	  string $config_name,
//	  ?string $property_path,
//	  array $expected_valid_keys,
//	  array $expected_optional_keys,
//	  array $expected_dynamically_valid_keys,
//	): void {
//	  // Some config needs some dependencies installed.
//	  switch ($config_name) {
//	    case 'block.block.branding':
//	      $this->enableModules(['system', 'block']);
//	      /** @var \Drupal\Core\Extension\ThemeInstallerInterface $theme_installer */
//	      $theme_installer = $this->container->get('theme_installer');
//	      $theme_installer->install(['stark']);
//	      Block::create([
//	        'id' => 'branding',
//	        'plugin' => 'system_branding_block',
//	        'theme' => 'stark',
//	        'status' => TRUE,
//	        'settings' => [
//	          'use_site_logo' => TRUE,
//	          'use_site_name' => TRUE,
//	          'use_site_slogan' => TRUE,
//	          'label_display' => '0',
//	          // This is inherited from `type: block_settings`.
//	          'context_mapping' => [],
//	        ],
//	      ])->save();
//	      break;
//
//	    case 'block.block.local_tasks':
//	      $this->enableModules(['system', 'block']);
//	      /** @var \Drupal\Core\Extension\ThemeInstallerInterface $theme_installer */
//	      $theme_installer = $this->container->get('theme_installer');
//	      $theme_installer->install(['stark']);
//	      Block::create([
//	        'id' => 'local_tasks',
//	        'plugin' => 'local_tasks_block',
//	        'theme' => 'stark',
//	        'status' => TRUE,
//	        'settings' => [
//	          'primary' => TRUE,
//	          'secondary' => FALSE,
//	          // This is inherited from `type: block_settings`.
//	          'context_mapping' => [],
//	        ],
//	      ])->save();
//	      break;
//
//	    case 'block.block.positively_powered___alternate_reality_with_fallback_type___':
//	      $this->enableModules(['config_schema_add_fallback_type_test']);
//	      $id = 'positively_powered___alternate_reality_with_fallback_type___';
//	    case 'block.block.positively_powered':
//	      $this->enableModules(['system', 'block']);
//	      /** @var \Drupal\Core\Extension\ThemeInstallerInterface $theme_installer */
//	      $theme_installer = $this->container->get('theme_installer');
//	      $theme_installer->install(['stark']);
//	      Block::create([
//	        'id' => $id ?? 'positively_powered',
//	        'plugin' => 'system_powered_by_block',
//	        'theme' => 'stark',
//	        'status' => TRUE,
//	        'settings' => [
//	          'label_display' => '0',
//	          // This is inherited from `type: block_settings`.
//	          'context_mapping' => [],
//	        ],
//	        // Avoid showing "Powered by Drupal" on 404 responses.
//	        'visibility' => [
//	          'I_CAN_CHOOSE_THIS' => [
//	            'id' => 'response_status',
//	            'negate' => FALSE,
//	            'status_codes' => [
//	              404,
//	            ],
//	          ],
//	        ],
//	      ])->save();
//	      break;
//
//	    case 'config_schema_deprecated_test.settings':
//	      $this->enableModules(['config_schema_deprecated_test']);
//	      $config = $this->config('config_schema_deprecated_test.settings');
//	      // @see \Drupal\KernelTests\Core\Config\ConfigSchemaDeprecationTest
//	      $config
//	        ->set('complex_structure_deprecated.type', 'fruits')
//	        ->set('complex_structure_deprecated.products', ['apricot', 'apple'])
//	        ->save();
//	      break;
//
//	    case 'editor.editor.funky':
//	      $this->enableModules(['filter', 'editor', 'ckeditor5']);
//	      FilterFormat::create(['format' => 'funky', 'name' => 'Funky'])->save();
//	      Editor::create([
//	        'format' => 'funky',
//	        'editor' => 'ckeditor5',
//	        'image_upload' => [
//	          'status' => FALSE,
//	        ],
//	      ])->save();
//	      break;
//
//	    case 'field.field.node.config_mapping_test.comment_config_mapping_test':
//	      $this->enableModules(['user', 'field', 'node', 'comment', 'taxonomy', 'config_mapping_test']);
//	      $this->installEntitySchema('user');
//	      $this->installEntitySchema('node');
//	      $this->assertNull(FieldConfig::load('node.config_mapping_test.comment_config_mapping_test'));
//	      $this->installConfig(['config_mapping_test']);
//	      $this->assertNotNull(FieldConfig::load('node.config_mapping_test.comment_config_mapping_test'));
//	      break;
//	  }
//
//	  /** @var \Drupal\Core\Config\TypedConfigManagerInterface $typed_config_manager */
//	  $typed_config_manager = \Drupal::service('config.typed');
//	  $mapping = $typed_config_manager->get($config_name);
//	  if ($property_path) {
//	    $mapping = $mapping->get($property_path);
//	  }
//
//	  assert($mapping instanceof Mapping);
//	  $expected_required_keys = array_values(array_diff($expected_valid_keys, $expected_optional_keys));
//	  $this->assertSame($expected_valid_keys, $mapping->getValidKeys());
//	  $this->assertSame($expected_required_keys, $mapping->getRequiredKeys());
//	  $this->assertSame($expected_dynamically_valid_keys, $mapping->getDynamicallyValidKeys());
//	  $this->assertSame($expected_optional_keys, $mapping->getOptionalKeys());
//	}
func MappingTest_testMappingInterpretation(t *testing.T, a testkit.Args) {
	configName, _ := a[0].(string)
	propertyPath, _ := a[1].(string)
	expectedValidKeys := stringList(a[2])
	if php, ok := a[2].(testkit.PHP); ok {
		// adapt: the generator could not evaluate the spread of
		// $available_block_settings_types; the list is written out as in the provider.
		expectedValidKeys = []string{"id", "label", "label_display", "provider", "context_mapping"}
		switch {
		case strings.Contains(php.Source, "block.settings.system_branding_block"):
			expectedValidKeys = append(expectedValidKeys, "use_site_logo", "use_site_name", "use_site_slogan")
		case strings.Contains(php.Source, "block.settings.local_tasks_block"):
			expectedValidKeys = append(expectedValidKeys, "primary", "secondary")
		}
	}
	expectedOptionalKeys := stringList(a[3])
	expectedDynamicallyValidKeys := testkit.Array(a[4])

	// Some config needs some dependencies installed.
	// adapt: GoPal has no Block, Editor, FilterFormat or FieldConfig entities, theme
	// installer or entity schema; the modules are enabled (so their schema is discovered)
	// and the entities' stored data, read from the reference site, is written to the
	// active storage.
	switch configName {
	case "block.block.branding", "block.block.local_tasks", "block.block.positively_powered":
		kernel.EnableModules("system", "block")
	case "block.block.positively_powered___alternate_reality_with_fallback_type___":
		kernel.EnableModules("config_schema_add_fallback_type_test", "system", "block")
	case "config_schema_deprecated_test.settings":
		kernel.EnableModules("config_schema_deprecated_test")
		config := kernel.Config("config_schema_deprecated_test.settings")
		assert.NoError(t, config.Set("complex_structure_deprecated.type", "fruits"))
		assert.NoError(t, config.Set("complex_structure_deprecated.products", phparray.List("apricot", "apple")))
		assert.NoError(t, config.Save(t.Context()))
	case "editor.editor.funky":
		testkit.Skip(t, "the ckeditor5 module's constraints (CKEditor5EnabledConfigurablePlugins, ...) are not ported")
		kernel.EnableModules("filter", "editor", "ckeditor5")
	case "field.field.node.config_mapping_test.comment_config_mapping_test":
		kernel.EnableModules("user", "field", "node", "comment", "taxonomy", "config_mapping_test")
	}
	if raw, ok := mappingTestEntities[configName]; ok {
		data, err := serialization.JSONDecode(raw)
		assert.NoError(t, err)
		_, err = kernel.Active.Write(t.Context(), configName, data.(*phparray.Array))
		assert.NoError(t, err)
	}

	var mapping typeddata.TypedDataInterface = typedConfigGet(t, configName)
	if propertyPath != "" {
		mapping = get(t, mapping, propertyPath)
	}

	m, ok := mapping.(*schema.Mapping)
	if !ok {
		t.Fatalf("%T is not a Mapping", mapping)
	}
	optional := map[string]bool{}
	for _, k := range expectedOptionalKeys {
		optional[k] = true
	}
	expectedRequiredKeys := []string{}
	for _, k := range expectedValidKeys {
		if !optional[k] {
			expectedRequiredKeys = append(expectedRequiredKeys, k)
		}
	}
	assert.Equal(t, expectedValidKeys, nonNil(m.ValidKeys()))
	assert.Equal(t, expectedRequiredKeys, nonNil(m.RequiredKeys()))
	dynamic, err := m.DynamicallyValidKeys()
	assert.NoError(t, err)
	assertPHPSame(t, expectedDynamicallyValidKeys, dynamic)
	assert.Equal(t, expectedOptionalKeys, nonNil(m.OptionalKeys()))
}

// MappingTest_testInvalidMappingKeyDefinition ports:
//
//	#[TestWith([FALSE, 42, "The mapping definition at `foobar` is invalid: its `invalid` key contains a integer. It must be an array."])]
//	#[TestWith([FALSE, 10.2, "The mapping definition at `foobar` is invalid: its `invalid` key contains a double. It must be an array."])]
//	#[TestWith([FALSE, "type", "The mapping definition at `foobar` is invalid: its `invalid` key contains a string. It must be an array."])]
//	#[TestWith([FALSE, FALSE, "The mapping definition at `foobar` is invalid: its `invalid` key contains a boolean. It must be an array."])]
//	#[TestWith([TRUE, 42, "The mapping definition at `my_module.settings:foobar` is invalid: its `invalid` key contains a integer. It must be an array."])]
//	#[TestWith([TRUE, 10.2, "The mapping definition at `my_module.settings:foobar` is invalid: its `invalid` key contains a double. It must be an array."])]
//	#[TestWith([TRUE, "type", "The mapping definition at `my_module.settings:foobar` is invalid: its `invalid` key contains a string. It must be an array."])]
//	#[TestWith([TRUE, FALSE, "The mapping definition at `my_module.settings:foobar` is invalid: its `invalid` key contains a boolean. It must be an array."])]
//	// phpcs:enable
//	public function testInvalidMappingKeyDefinition(bool $has_parent, mixed $invalid_key_definition, string $expected_message): void {
//	  $definition = new MapDataDefinition([
//	    'type' => 'mapping',
//	    'mapping' => [
//	      'valid' => [
//	        'type' => 'boolean',
//	        'label' => 'This is a valid key-value pair in this mapping',
//	      ],
//	      'invalid' => $invalid_key_definition,
//	    ],
//	  ]);
//	  $parent = NULL;
//	  if ($has_parent) {
//	    $parent = new Mapping(
//	      new MapDataDefinition(['type' => 'mapping', 'mapping' => []]),
//	      'my_module.settings',
//	    );
//	  }
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage($expected_message);
//	  new Mapping($definition, 'foobar', $parent);
//	}
func MappingTest_testInvalidMappingKeyDefinition(t *testing.T) {
	// adapt: the #[TestWith] data sets run as subtests.
	for _, c := range []struct {
		hasParent       bool
		invalid         any
		expectedMessage string
	}{
		{false, int64(42), "The mapping definition at `foobar` is invalid: its `invalid` key contains a integer. It must be an array."},
		{false, 10.2, "The mapping definition at `foobar` is invalid: its `invalid` key contains a double. It must be an array."},
		{false, "type", "The mapping definition at `foobar` is invalid: its `invalid` key contains a string. It must be an array."},
		{false, false, "The mapping definition at `foobar` is invalid: its `invalid` key contains a boolean. It must be an array."},
		{true, int64(42), "The mapping definition at `my_module.settings:foobar` is invalid: its `invalid` key contains a integer. It must be an array."},
		{true, 10.2, "The mapping definition at `my_module.settings:foobar` is invalid: its `invalid` key contains a double. It must be an array."},
		{true, "type", "The mapping definition at `my_module.settings:foobar` is invalid: its `invalid` key contains a string. It must be an array."},
		{true, false, "The mapping definition at `my_module.settings:foobar` is invalid: its `invalid` key contains a boolean. It must be an array."},
	} {
		t.Run(c.expectedMessage, func(t *testing.T) {
			definition := typeddata.NewMapDataDefinition(phparray.Of(
				"type", "mapping",
				"mapping", phparray.Of(
					"valid", phparray.Of(
						"type", "boolean",
						"label", "This is a valid key-value pair in this mapping",
					),
					"invalid", c.invalid,
				),
			))
			var parent typeddata.TraversableTypedDataInterface
			if c.hasParent {
				p, err := schema.NewMapping(typeddata.NewMapDataDefinition(phparray.Of("type", "mapping", "mapping", phparray.New())), "my_module.settings", nil)
				assert.NoError(t, err)
				parent = p
			}
			_, err := schema.NewMapping(definition, "foobar", parent)
			assert.ErrorIs(t, err, typeddata.ErrLogic)
			assert.ErrorContains(t, err, c.expectedMessage)
		})
	}
}

// MappingTest_testInvalidRequiredKeyFlag ports:
//
//	#[TestWith([TRUE])]
//	#[TestWith([1])]
//	#[TestWith(["true"])]
//	#[TestWith([0])]
//	#[TestWith(["false"])]
//	public function testInvalidRequiredKeyFlag(mixed $required_key_flag_value): void {
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('The `requiredKey` flag must either be omitted or have `false` as the value.');
//	  new Mapping(new MapDataDefinition([
//	    'type' => 'mapping',
//	    'mapping' => [
//	      'something' => [
//	        'requiredKey' => $required_key_flag_value,
//	      ],
//	    ],
//	  ]));
//	}
func MappingTest_testInvalidRequiredKeyFlag(t *testing.T) {
	// adapt: the #[TestWith] data sets run as subtests.
	for _, flag := range []any{true, int64(1), "true", int64(0), "false"} {
		t.Run(phparray.ScalarString(flag), func(t *testing.T) {
			_, err := schema.NewMapping(typeddata.NewMapDataDefinition(phparray.Of(
				"type", "mapping",
				"mapping", phparray.Of(
					"something", phparray.Of("requiredKey", flag),
				),
			)), nil, nil)
			assert.ErrorIs(t, err, typeddata.ErrLogic)
			assert.ErrorContains(t, err, "The `requiredKey` flag must either be omitted or have `false` as the value.")
		})
	}
}
