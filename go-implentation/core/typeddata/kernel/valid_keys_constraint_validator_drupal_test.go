// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/TypedData/ValidKeysConstraintValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"fmt"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/configtest"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"testing"
)

// ValidKeysConstraintValidatorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  // Install the Block module and create a Block config entity, so that we can
//	  // test that the validator infers the required keys from a defined schema.
//	  $this->enableModules(['system', 'block']);
//	  // Also install the config_schema_test module, to enable testing with
//	  // config entities as the example in the test cases below, simulating both
//	  // possible schema states: fully validatable and not fully validatable.
//	  // @see \Drupal\KernelTests\Config\Schema\MappingTest::testMappingInterpretations()
//	  $this->enableModules(['config_schema_test']);
//	  /** @var \Drupal\Core\Extension\ThemeInstallerInterface $theme_installer */
//	  $theme_installer = $this->container->get('theme_installer');
//	  $theme_installer->install(['stark']);
//
//	  $block = Block::create([
//	    'id' => 'branding',
//	    'plugin' => 'system_branding_block',
//	    'theme' => 'stark',
//	    'status' => TRUE,
//	    'weight' => 0,
//	    'provider' => 'system',
//	    'settings' => [
//	      'use_site_logo' => TRUE,
//	      'use_site_name' => TRUE,
//	      'use_site_slogan' => TRUE,
//	      'label_display' => '0',
//	    ],
//	  ]);
//	  $block->save();
//
//	  $this->config = $this->container->get('config.typed')
//	    ->get('block.block.branding');
//	}
func ValidKeysConstraintValidatorTest_setUp(t *testing.T) {
	// Install the Block module and create a Block config entity, so that we can
	// test that the validator infers the required keys from a defined schema.
	validKeysKernel = configtest.NewKernel(t, []string{"system", "block"}, configtest.KernelOptions{})
	// Also install the config_schema_test module, to enable testing with
	// config entities as the example in the test cases below, simulating both
	// possible schema states: fully validatable and not fully validatable.
	validKeysKernel.EnableModules("config_schema_test")
	validKeysKernel.InstallThemes("stark")

	// adapt: GoPal has no Block entity; Block::create([...])->save() is replaced by the
	// data the reference site stores for it.
	data, err := serialization.JSONDecode(blockBrandingData)
	assert.NoError(t, err)
	_, err = validKeysKernel.Active.Write(t.Context(), "block.block.branding", data.(*phparray.Array))
	assert.NoError(t, err)

	validKeysConfig = typedConfig(t, "block.block.branding")
}

// ValidKeysConstraintValidatorTest_testSupportedKeys ports:
//
//	public function testSupportedKeys(): void {
//	  // Start from the valid config.
//	  $this->assertEmpty($this->config->validate());
//
//	  // Then modify only one thing: generate a non-existent `foobar` setting.
//	  $data = $this->config->toArray();
//	  $data['settings']['foobar'] = TRUE;
//	  $this->assertValidationErrors('block.block.branding', $data,
//	    // Now 1 validation error should be triggered: one for the unsupported
//	    // key.
//	    // @see \Drupal\system\Plugin\Block\SystemBrandingBlock::defaultConfiguration()
//	    // @see \Drupal\system\Plugin\Block\SystemPoweredByBlock::defaultConfiguration()
//	    [
//	      'settings.foobar' => "'foobar' is not a supported key.",
//	    ],
//	  );
//	}
func ValidKeysConstraintValidatorTest_testSupportedKeys(t *testing.T) {
	// Start from the valid config.
	assert.Equal(t, 0, mustValidate(t, validKeysConfig).Count())

	// Then modify only one thing: generate a non-existent `foobar` setting.
	data := toArray(t, validKeysConfig)
	data.Value("settings").(*phparray.Array).Set("foobar", true)
	// Now 1 validation error should be triggered: one for the unsupported
	// key.
	assertValidationErrors(t, "block.block.branding", data, phparray.Of(
		"settings.foobar", "'foobar' is not a supported key.",
	))
}

// ValidKeysConstraintValidatorTest_testUnknownKeys ports:
//
//	public function testUnknownKeys(): void {
//	  // Start from the valid config.
//	  $this->assertEmpty($this->config->validate());
//
//	  // Then modify only one thing: the block plugin that is being used.
//	  $data = $this->config->toArray();
//	  $data['plugin'] = 'system_powered_by_block';
//	  $this->assertValidationErrors('block.block.branding', $data,
//	    // Now 3 validation errors should be triggered: one for each of the
//	    // settings that exist in the "branding" block but not the "powered by"
//	    // block.
//	    // @see \Drupal\system\Plugin\Block\SystemBrandingBlock::defaultConfiguration()
//	    // @see \Drupal\system\Plugin\Block\SystemPoweredByBlock::defaultConfiguration()
//	    [
//	      'settings' => [
//	        "'use_site_logo' is an unknown key because plugin is system_powered_by_block (see config schema type block.settings.*).",
//	        "'use_site_name' is an unknown key because plugin is system_powered_by_block (see config schema type block.settings.*).",
//	        "'use_site_slogan' is an unknown key because plugin is system_powered_by_block (see config schema type block.settings.*).",
//	      ],
//	    ],
//	  );
//	}
func ValidKeysConstraintValidatorTest_testUnknownKeys(t *testing.T) {
	// Start from the valid config.
	assert.Equal(t, 0, mustValidate(t, validKeysConfig).Count())

	// Then modify only one thing: the block plugin that is being used.
	data := toArray(t, validKeysConfig)
	data.Set("plugin", "system_powered_by_block")
	// Now 3 validation errors should be triggered: one for each of the
	// settings that exist in the "branding" block but not the "powered by"
	// block.
	assertValidationErrors(t, "block.block.branding", data, phparray.Of(
		"settings", phparray.List(
			"'use_site_logo' is an unknown key because plugin is system_powered_by_block (see config schema type block.settings.*).",
			"'use_site_name' is an unknown key because plugin is system_powered_by_block (see config schema type block.settings.*).",
			"'use_site_slogan' is an unknown key because plugin is system_powered_by_block (see config schema type block.settings.*).",
		),
	))
}

// ValidKeysConstraintValidatorTest_testRequiredKeys ports:
//
//	#[TestWith([TRUE, ["settings" => "'label_display' is a required key."]])]
//	#[TestWith([FALSE, []])]
//	public function testRequiredKeys(bool $block_is_fully_validatable, array $expected_validation_errors): void {
//	  // Set or unset the `FullyValidatable` constraint on `block.block.*`.
//	  \Drupal::state()->set('config_schema_test_block_fully_validatable', $block_is_fully_validatable);
//	  $this->container->get('kernel')->rebuildContainer();
//	  $this->config = $this->container->get('config.typed')
//	    ->get('block.block.branding');
//
//	  // Start from the valid config.
//	  $this->assertEmpty($this->config->validate());
//
//	  // Then modify only one thing: remove the `label_display` setting.
//	  $data = $this->config->toArray();
//	  unset($data['settings']['label_display']);
//	  $this->config = $this->container->get('config.typed')
//	    ->createFromNameAndData('block.block.branding', $data);
//
//	  // Now 1 validation error should be triggered: one for the missing
//	  // (statically) required key. It is only required because all block plugins
//	  // are required to set it: see `type: block_settings`.
//	  // @see \Drupal\system\Plugin\Block\SystemBrandingBlock::defaultConfiguration()
//	  // @see \Drupal\system\Plugin\Block\SystemPoweredByBlock::defaultConfiguration()
//	  $this->assertValidationErrors('block.block.branding', $data, $expected_validation_errors);
//	}
func ValidKeysConstraintValidatorTest_testRequiredKeys(t *testing.T) {
	// adapt: the #[TestWith] data sets run as subtests, each with a fresh setUp().
	for _, c := range []struct {
		blockIsFullyValidatable  bool
		expectedValidationErrors *phparray.Array
	}{
		{true, phparray.Of("settings", "'label_display' is a required key.")},
		{false, phparray.New()},
	} {
		t.Run(fmt.Sprint(c.blockIsFullyValidatable), func(t *testing.T) {
			ValidKeysConstraintValidatorTest_setUp(t)
			// Set or unset the `FullyValidatable` constraint on `block.block.*`.
			rebuildWithFullyValidatableBlocks(t, c.blockIsFullyValidatable)

			// Start from the valid config.
			assert.Equal(t, 0, mustValidate(t, validKeysConfig).Count())

			// Then modify only one thing: remove the `label_display` setting.
			data := toArray(t, validKeysConfig)
			data.Value("settings").(*phparray.Array).Delete("label_display")
			var err error
			validKeysConfig, err = validKeysKernel.TypedConfig.CreateFromNameAndData("block.block.branding", data)
			assert.NoError(t, err)

			// Now 1 validation error should be triggered: one for the missing
			// (statically) required key. It is only required because all block plugins
			// are required to set it: see `type: block_settings`.
			assertValidationErrors(t, "block.block.branding", data, c.expectedValidationErrors)
		})
	}
}

// ValidKeysConstraintValidatorTest_testDynamicallyRequiredKeys ports:
//
//	#[TestWith([
//	  TRUE,
//	  [
//	    "settings" => "'use_site_name' is a required key because plugin is system_branding_block (see config schema type block.settings.system_branding_block).",
//	  ],
//	])]
//	#[TestWith([FALSE, []])]
//	public function testDynamicallyRequiredKeys(bool $block_is_fully_validatable, array $expected_validation_errors): void {
//	  // Set or unset the `FullyValidatable` constraint on `block.block.*`.
//	  \Drupal::state()->set('config_schema_test_block_fully_validatable', $block_is_fully_validatable);
//	  $this->container->get('kernel')->rebuildContainer();
//	  $this->config = $this->container->get('config.typed')
//	    ->get('block.block.branding');
//
//	  // Start from the valid config.
//	  $this->assertEmpty($this->config->validate());
//
//	  // Then modify only one thing: remove the `use_site_name` setting.
//	  $data = $this->config->toArray();
//	  unset($data['settings']['use_site_name']);
//	  $this->config = $this->container->get('config.typed')
//	    ->createFromNameAndData('block.block.branding', $data);
//
//	  // Now 1 validation error should be triggered: one for the missing
//	  // required key. It is only dynamically required because not
//	  // all block plugins support this key in their configuration.
//	  // @see \Drupal\system\Plugin\Block\SystemBrandingBlock::defaultConfiguration()
//	  // @see \Drupal\system\Plugin\Block\SystemPoweredByBlock::defaultConfiguration()
//	  $this->assertValidationErrors('block.block.branding', $data, $expected_validation_errors);
//	}
func ValidKeysConstraintValidatorTest_testDynamicallyRequiredKeys(t *testing.T) {
	// adapt: the #[TestWith] data sets run as subtests, each with a fresh setUp().
	for _, c := range []struct {
		blockIsFullyValidatable  bool
		expectedValidationErrors *phparray.Array
	}{
		{true, phparray.Of("settings", "'use_site_name' is a required key because plugin is system_branding_block (see config schema type block.settings.system_branding_block).")},
		{false, phparray.New()},
	} {
		t.Run(fmt.Sprint(c.blockIsFullyValidatable), func(t *testing.T) {
			ValidKeysConstraintValidatorTest_setUp(t)
			// Set or unset the `FullyValidatable` constraint on `block.block.*`.
			rebuildWithFullyValidatableBlocks(t, c.blockIsFullyValidatable)

			// Start from the valid config.
			assert.Equal(t, 0, mustValidate(t, validKeysConfig).Count())

			// Then modify only one thing: remove the `use_site_name` setting.
			data := toArray(t, validKeysConfig)
			data.Value("settings").(*phparray.Array).Delete("use_site_name")
			var err error
			validKeysConfig, err = validKeysKernel.TypedConfig.CreateFromNameAndData("block.block.branding", data)
			assert.NoError(t, err)

			// Now 1 validation error should be triggered: one for the missing
			// required key. It is only dynamically required because not
			// all block plugins support this key in their configuration.
			assertValidationErrors(t, "block.block.branding", data, c.expectedValidationErrors)
		})
	}
}

// ValidKeysConstraintValidatorTest_testBothUnknownAndDynamicallyRequiredKeys ports:
//
//	#[TestWith([
//	  TRUE,
//	  [
//	    "'primary' is a required key because plugin is local_tasks_block (see config schema type block.settings.local_tasks_block).",
//	    "'secondary' is a required key because plugin is local_tasks_block (see config schema type block.settings.local_tasks_block).",
//	  ],
//	])]
//	#[TestWith([FALSE, []])]
//	public function testBothUnknownAndDynamicallyRequiredKeys(bool $block_is_fully_validatable, array $additional_expected_validation_errors): void {
//	  // Set or unset the `FullyValidatable` constraint on `block.block.*`.
//	  \Drupal::state()->set('config_schema_test_block_fully_validatable', $block_is_fully_validatable);
//	  $this->container->get('kernel')->rebuildContainer();
//	  $this->config = $this->container->get('config.typed')
//	    ->get('block.block.branding');
//
//	  // Start from the valid config.
//	  $this->assertEmpty($this->config->validate());
//
//	  // Then modify only one thing: the block plugin that is being used.
//	  $data = $this->config->toArray();
//	  $data['plugin'] = 'local_tasks_block';
//	  $this->config = $this->container->get('config.typed')
//	    ->createFromNameAndData('block.block.branding', $data);
//
//	  // Now 3 validation errors should be triggered: one for each of the settings
//	  // that exist in the "branding" block but not the "powered by" block.
//	  // @see \Drupal\system\Plugin\Block\SystemBrandingBlock::defaultConfiguration()
//	  // @see \Drupal\system\Plugin\Block\SystemPoweredByBlock::defaultConfiguration()
//	  $this->assertValidationErrors('block.block.branding', $data,
//	    [
//	      'settings' => [
//	        "'use_site_logo' is an unknown key because plugin is local_tasks_block (see config schema type block.settings.local_tasks_block).",
//	        "'use_site_name' is an unknown key because plugin is local_tasks_block (see config schema type block.settings.local_tasks_block).",
//	        "'use_site_slogan' is an unknown key because plugin is local_tasks_block (see config schema type block.settings.local_tasks_block).",
//	        ...$additional_expected_validation_errors,
//	      ],
//	    ],
//	  );
//	}
func ValidKeysConstraintValidatorTest_testBothUnknownAndDynamicallyRequiredKeys(t *testing.T) {
	// adapt: the #[TestWith] data sets run as subtests, each with a fresh setUp().
	for _, c := range []struct {
		blockIsFullyValidatable          bool
		additionalExpectedValidationErrs []any
	}{
		{true, []any{
			"'primary' is a required key because plugin is local_tasks_block (see config schema type block.settings.local_tasks_block).",
			"'secondary' is a required key because plugin is local_tasks_block (see config schema type block.settings.local_tasks_block).",
		}},
		{false, nil},
	} {
		t.Run(fmt.Sprint(c.blockIsFullyValidatable), func(t *testing.T) {
			ValidKeysConstraintValidatorTest_setUp(t)
			// Set or unset the `FullyValidatable` constraint on `block.block.*`.
			rebuildWithFullyValidatableBlocks(t, c.blockIsFullyValidatable)

			// Start from the valid config.
			assert.Equal(t, 0, mustValidate(t, validKeysConfig).Count())

			// Then modify only one thing: the block plugin that is being used.
			data := toArray(t, validKeysConfig)
			data.Set("plugin", "local_tasks_block")
			var err error
			validKeysConfig, err = validKeysKernel.TypedConfig.CreateFromNameAndData("block.block.branding", data)
			assert.NoError(t, err)

			// Now 3 validation errors should be triggered: one for each of the settings
			// that exist in the "branding" block but not the "powered by" block.
			expected := phparray.List(
				"'use_site_logo' is an unknown key because plugin is local_tasks_block (see config schema type block.settings.local_tasks_block).",
				"'use_site_name' is an unknown key because plugin is local_tasks_block (see config schema type block.settings.local_tasks_block).",
				"'use_site_slogan' is an unknown key because plugin is local_tasks_block (see config schema type block.settings.local_tasks_block).",
			)
			for _, m := range c.additionalExpectedValidationErrs {
				expected.Append(m)
			}
			assertValidationErrors(t, "block.block.branding", data, phparray.Of("settings", expected))
		})
	}
}

// ValidKeysConstraintValidatorTest_testValidation ports:
//
//	public function testValidation(): void {
//	  // Create a data definition that specifies certain allowed keys.
//	  $definition = MapDataDefinition::create('mapping')
//	    ->addConstraint('ValidKeys', ['allowedKeys' => ['north', 'south', 'west']]);
//	  $definition['mapping'] = [
//	    'north' => ['type' => 'string', 'requiredKey' => FALSE],
//	    'east' => ['type' => 'string', 'requiredKey' => FALSE],
//	    'south' => ['type' => 'string', 'requiredKey' => FALSE],
//	    'west' => ['type' => 'string', 'requiredKey' => FALSE],
//	  ];
//	  // @todo Remove this line in https://www.drupal.org/project/drupal/issues/3403782
//	  $definition->setClass('Drupal\Core\Config\Schema\Mapping');
//
//	  /** @var \Drupal\Core\TypedData\TypedDataManagerInterface $typed_config */
//	  $typed_config = $this->container->get('config.typed');
//	  // @see \Drupal\Core\Config\TypedConfigManager::buildDataDefinition()
//	  // @see \Drupal\Core\TypedData\TypedDataManager::createDataDefinition()
//	  $definition->setTypedDataManager($typed_config);
//
//	  // Passing a non-array value should raise an exception.
//	  try {
//	    // We must clone the definition because the instance is modified when
//	    // processing.
//	    // @see \Drupal\Core\Config\Schema\Mapping::processRequiredKeyFlags()
//	    $typed_config->create(clone $definition, 2501)->validate();
//	    $this->fail('Expected an exception but none was raised.');
//	  }
//	  catch (UnexpectedTypeException $e) {
//	    $this->assertSame('Expected argument of type "array", "int" given', $e->getMessage());
//	  }
//
//	  // Empty arrays are valid.
//	  $this->assertCount(0, $typed_config->create(clone $definition, [])->validate());
//
//	  // Indexed arrays are never valid.
//	  $violations = $typed_config->create(clone $definition, ['north', 'south'])->validate();
//	  $this->assertCount(1, $violations);
//	  $this->assertSame('Numerically indexed arrays are not allowed.', (string) $violations->get(0)->getMessage());
//
//	  // Arrays with automatically assigned keys, AND a valid key, should be
//	  // considered invalid overall.
//	  $violations = $typed_config->create(clone $definition, ['north', 'south' => 'west'])->validate();
//	  $this->assertCount(1, $violations);
//	  $this->assertSame("'0' is not a supported key.", (string) $violations->get(0)->getMessage());
//
//	  // Associative arrays with an invalid key should be invalid.
//	  $violations = $typed_config->create(clone $definition, ['north' => 'south', 'east' => 'west'])->validate();
//	  $this->assertCount(1, $violations);
//	  $this->assertSame("'east' is not a supported key.", (string) $violations->get(0)->getMessage());
//
//	  // If the array only contains the allowed keys, it's fine.
//	  $value = [
//	    'north' => 'Boston',
//	    'south' => 'Atlanta',
//	    'west' => 'San Francisco',
//	  ];
//	  $violations = $typed_config->create(clone $definition, $value)->validate();
//	  $this->assertCount(0, $violations);
//
//	  // If, in the mapping definition, some keys do NOT have
//	  // `requiredKey: false` set, then they MUST be set. In other
//	  // words, all keys are required unless they individually
//	  // specify otherwise.
//	  // First test without changing the value: no error should occur because all
//	  // keys passed to the ValidKeys constraint have a value.
//	  unset($definition['mapping']['south']['requiredKey']);
//	  unset($definition['mapping']['east']['requiredKey']);
//	  $violations = $typed_config->create(clone $definition, $value)->validate();
//	  $this->assertCount(0, $violations);
//
//	  // If in the mapping definition some keys that do NOT have
//	  // `requiredKey: false` set, then they MUST be set.
//	  // First test without changing the value: no error should occur because all
//	  // keys passed to the ValidKeys constraint have a value.
//	  unset($definition['mapping']['south']['requiredKey']);
//	  unset($definition['mapping']['east']['requiredKey']);
//	  $violations = $typed_config->create(clone $definition, $value)->validate();
//	  $this->assertCount(0, $violations);
//	  // Then remove the required key-value pair: this must trigger an error, but
//	  // only if the root type has opted in.
//	  unset($value['south']);
//	  $violations = $typed_config->create(clone $definition, $value)->validate();
//	  $this->assertCount(0, $violations);
//	  $definition->addConstraint('FullyValidatable', NULL);
//	  $violations = $typed_config->create(clone $definition, $value)->validate();
//	  $this->assertCount(1, $violations);
//	  $this->assertSame("'south' is a required key.", (string) $violations->get(0)->getMessage());
//	}
func ValidKeysConstraintValidatorTest_testValidation(t *testing.T) {
	// Create a data definition that specifies certain allowed keys.
	definition := typeddata.CreateMapDataDefinition("mapping")
	definition.AddConstraint("ValidKeys", phparray.Of("allowedKeys", phparray.List("north", "south", "west")))
	definition.Set("mapping", phparray.Of(
		"north", phparray.Of("type", "string", "requiredKey", false),
		"east", phparray.Of("type", "string", "requiredKey", false),
		"south", phparray.Of("type", "string", "requiredKey", false),
		"west", phparray.Of("type", "string", "requiredKey", false),
	))
	// @todo Remove this line in https://www.drupal.org/project/drupal/issues/3403782
	definition.SetClass(`Drupal\Core\Config\Schema\Mapping`)

	typedConfig := validKeysKernel.TypedConfig
	definition.SetTypedDataManager(typedConfig)

	// create() is $typed_config->create(clone $definition, $value)->validate().
	create := func(value any) (*validation.ConstraintViolationList, error) {
		// We must clone the definition because the instance is modified when
		// processing.
		typed, err := typedConfig.Create(definition.Clone(), value, nil, nil)
		if err != nil {
			return nil, err
		}
		return typed.Validate()
	}
	mustCreate := func(value any) *validation.ConstraintViolationList {
		t.Helper()
		violations, err := create(value)
		if err != nil {
			t.Fatal(err)
		}
		return violations
	}

	// Passing a non-array value should raise an exception.
	_, err := create(int64(2501))
	assert.ErrorIs(t, err, validation.ErrUnexpectedType)
	assert.ErrorContains(t, err, `Expected argument of type "array", "int" given`)

	// Empty arrays are valid.
	assert.Equal(t, 0, mustCreate(phparray.New()).Count())

	// Indexed arrays are never valid.
	violations := mustCreate(phparray.List("north", "south"))
	assert.Equal(t, 1, violations.Count())
	assert.Same(t, "Numerically indexed arrays are not allowed.", validation.MessageString(violations.Violations()[0].Message()))

	// Arrays with automatically assigned keys, AND a valid key, should be
	// considered invalid overall.
	violations = mustCreate(phparray.Of(int64(0), "north", "south", "west"))
	assert.Equal(t, 1, violations.Count())
	assert.Same(t, "'0' is not a supported key.", validation.MessageString(violations.Violations()[0].Message()))

	// Associative arrays with an invalid key should be invalid.
	violations = mustCreate(phparray.Of("north", "south", "east", "west"))
	assert.Equal(t, 1, violations.Count())
	assert.Same(t, "'east' is not a supported key.", validation.MessageString(violations.Violations()[0].Message()))

	// If the array only contains the allowed keys, it's fine.
	value := phparray.Of(
		"north", "Boston",
		"south", "Atlanta",
		"west", "San Francisco",
	)
	assert.Equal(t, 0, mustCreate(value).Count())

	// If, in the mapping definition, some keys do NOT have
	// `requiredKey: false` set, then they MUST be set. In other
	// words, all keys are required unless they individually
	// specify otherwise.
	// First test without changing the value: no error should occur because all
	// keys passed to the ValidKeys constraint have a value.
	mapping := definition.Get("mapping").(*phparray.Array)
	mapping.Value("south").(*phparray.Array).Delete("requiredKey")
	mapping.Value("east").(*phparray.Array).Delete("requiredKey")
	assert.Equal(t, 0, mustCreate(value).Count())

	// (The PHP test repeats the same two unset() calls and assertion.)
	mapping.Value("south").(*phparray.Array).Delete("requiredKey")
	mapping.Value("east").(*phparray.Array).Delete("requiredKey")
	assert.Equal(t, 0, mustCreate(value).Count())
	// Then remove the required key-value pair: this must trigger an error, but
	// only if the root type has opted in.
	value.Delete("south")
	assert.Equal(t, 0, mustCreate(value).Count())
	definition.AddConstraint("FullyValidatable", nil)
	violations = mustCreate(value)
	assert.Equal(t, 1, violations.Count())
	assert.Same(t, "'south' is a required key.", validation.MessageString(violations.Violations()[0].Message()))
}

// ValidKeysConstraintValidatorTest_testValidKeyInference ports:
//
//	public function testValidKeyInference(): void {
//	  // Install the System module and its config so that we can test that the
//	  // validator infers the allowed keys from a defined schema.
//	  $this->enableModules(['system']);
//	  $this->installConfig('system');
//
//	  $config = $this->container->get('config.typed')
//	    ->get('system.site');
//	  $config->getDataDefinition()
//	    ->addConstraint('ValidKeys', ['allowedKeys' => '<infer>'],);
//
//	  $data = $config->getValue();
//	  $data['invalid-key'] = "There's a snake in my boots.";
//	  $config->setValue($data);
//	  $violations = $config->validate();
//	  $this->assertCount(1, $violations);
//	  $this->assertSame("'invalid-key' is not a supported key.", (string) $violations->get(0)->getMessage());
//
//	  // Ensure that ValidKeys will freak out if the option is not exactly
//	  // `<infer>`.
//	  $config->getDataDefinition()
//	    ->addConstraint('ValidKeys', ['allowedKeys' => 'infer']);
//	  $this->expectExceptionMessage("'infer' is not a valid set of allowed keys.");
//	  $config->validate();
//	}
func ValidKeysConstraintValidatorTest_testValidKeyInference(t *testing.T) {
	// Install the System module and its config so that we can test that the
	// validator infers the allowed keys from a defined schema.
	validKeysKernel.EnableModules("system")
	assert.NoError(t, validKeysKernel.InstallConfig("system"))

	config := typedConfig(t, "system.site")
	config.DataDefinition().(interface {
		AddConstraint(string, any) typeddata.DataDefinitionInterface
	}).AddConstraint("ValidKeys", phparray.Of("allowedKeys", "<infer>"))

	data := config.Value().(*phparray.Array).Copy()
	data.Set("invalid-key", "There's a snake in my boots.")
	assert.NoError(t, config.SetValue(data, true))
	violations := mustValidate(t, config)
	assert.Equal(t, 1, violations.Count())
	assert.Same(t, "'invalid-key' is not a supported key.", validation.MessageString(violations.Violations()[0].Message()))

	// Ensure that ValidKeys will freak out if the option is not exactly
	// `<infer>`.
	config.DataDefinition().(interface {
		AddConstraint(string, any) typeddata.DataDefinitionInterface
	}).AddConstraint("ValidKeys", phparray.Of("allowedKeys", "infer"))
	_, err := config.Validate()
	assert.ErrorContains(t, err, "'infer' is not a valid set of allowed keys.")
}

// ValidKeysConstraintValidatorTest_testMarkedAsOptional ports:
//
//	public function testMarkedAsOptional(): void {
//	  \Drupal::state()->set('config_schema_test_block_fully_validatable', TRUE);
//	  $this->container->get('kernel')->rebuildContainer();
//	  $this->config = $this->container->get('config.typed')
//	    ->get('block.block.branding');
//
//	  $violations = $this->config->validate();
//	  $this->assertCount(0, $violations);
//
//	  // Reference to the mapping in the schema, to allow adjusting it for testing
//	  // purposes.
//	  assert($this->config->getDataDefinition() instanceof MapDataDefinition);
//	  $mapping = $this->config->getDataDefinition()['mapping'];
//
//	  // Removing a key-value pair should trigger a validation error.
//	  $data = $this->config->getValue();
//	  unset($data['status']);
//	  $this->config->setValue($data);
//	  $violations = $this->config->validate();
//	  $this->assertCount(1, $violations);
//	  $this->assertSame("'status' is a required key.", (string) $violations->get(0)
//	    ->getMessage());
//
//	  // Unless a key is explicitly marked as optional.
//	  $mapping['status']['requiredKey'] = FALSE;
//	  $this->config->getDataDefinition()['mapping'] = $mapping;
//	  $violations = $this->config->validate();
//	  $this->assertCount(0, $violations);
//	}
func ValidKeysConstraintValidatorTest_testMarkedAsOptional(t *testing.T) {
	rebuildWithFullyValidatableBlocks(t, true)

	assert.Equal(t, 0, mustValidate(t, validKeysConfig).Count())

	// Reference to the mapping in the schema, to allow adjusting it for testing
	// purposes.
	definition, ok := validKeysConfig.DataDefinition().(*typeddata.MapDataDefinition)
	assert.True(t, ok)
	mapping := definition.Get("mapping").(*phparray.Array).Copy()

	// Removing a key-value pair should trigger a validation error.
	data := validKeysConfig.Value().(*phparray.Array).Copy()
	data.Delete("status")
	assert.NoError(t, validKeysConfig.SetValue(data, true))
	violations := mustValidate(t, validKeysConfig)
	assert.Equal(t, 1, violations.Count())
	assert.Same(t, "'status' is a required key.", validation.MessageString(violations.Violations()[0].Message()))

	// Unless a key is explicitly marked as optional.
	mapping.Value("status").(*phparray.Array).Set("requiredKey", false)
	definition.Set("mapping", mapping)
	assert.Equal(t, 0, mustValidate(t, validKeysConfig).Count())
}
