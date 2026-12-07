// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Config/TypedConfigTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TypedConfigTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->installConfig('config_test');
//	}
func TypedConfigTest_setUp(t *testing.T) {
	setUpKernel(t, []string{"config_test"}, "config_test.validation")
	installConfig(t, "config_test")
}

// TypedConfigTest_testTypedDataAPI ports:
//
//	public function testTypedDataAPI(): void {
//	  /** @var \Drupal\Core\Config\TypedConfigManagerInterface $typed_config_manager */
//	  $typed_config_manager = \Drupal::service('config.typed');
//
//	  // Test non-existent data.
//	  try {
//	    $typed_config_manager->get('config_test.non_existent');
//	    $this->fail('Expected error when trying to get non-existent typed config.');
//	  }
//	  catch (\InvalidArgumentException $e) {
//	    $this->assertEquals('Missing required data for typed configuration: config_test.non_existent', $e->getMessage());
//	  }
//
//	  /** @var \Drupal\Core\Config\Schema\TypedConfigInterface $typed_config */
//	  $typed_config = $typed_config_manager->get('config_test.validation');
//
//	  // Test a primitive.
//	  $string_data = $typed_config->get('llama');
//	  $this->assertInstanceOf(StringInterface::class, $string_data);
//	  $this->assertEquals('llama', $string_data->getValue());
//
//	  // Test complex data.
//	  $mapping = $typed_config->get('cat');
//	  /** @var \Drupal\Core\TypedData\ComplexDataInterface $mapping */
//	  $this->assertInstanceOf(ComplexDataInterface::class, $mapping);
//	  $this->assertInstanceOf(StringInterface::class, $mapping->get('type'));
//	  $this->assertEquals('kitten', $mapping->get('type')->getValue());
//	  $this->assertInstanceOf(IntegerInterface::class, $mapping->get('count'));
//	  $this->assertEquals(2, $mapping->get('count')->getValue());
//	  // Verify the item metadata is available.
//	  $this->assertInstanceOf(ComplexDataDefinitionInterface::class, $mapping->getDataDefinition());
//	  $this->assertArrayHasKey('type', $mapping->getProperties());
//	  $this->assertArrayHasKey('count', $mapping->getProperties());
//
//	  // Test accessing sequences.
//	  $sequence = $typed_config->get('giraffe');
//	  /** @var \Drupal\Core\TypedData\ListInterface $sequence */
//	  $this->assertInstanceOf(SequenceDataDefinition::class, $sequence->getDataDefinition());
//	  $this->assertSame(Sequence::class, $sequence->getDataDefinition()->getClass());
//	  $this->assertSame('sequence', $sequence->getDataDefinition()->getDataType());
//	  $this->assertInstanceOf(ComplexDataInterface::class, $sequence);
//	  $this->assertInstanceOf(StringInterface::class, $sequence->get('hum1'));
//	  $this->assertEquals('hum1', $sequence->get('hum1')->getValue());
//	  $this->assertEquals('hum2', $sequence->get('hum2')->getValue());
//	  $this->assertCount(2, $sequence->getIterator());
//	  // Verify the item metadata is available.
//	  $this->assertInstanceOf(SequenceDataDefinition::class, $sequence->getDataDefinition());
//
//	  // Test accessing typed config objects for simple config and config
//	  // entities.
//	  $typed_config_manager = \Drupal::service('config.typed');
//	  $typed_config = $typed_config_manager->createFromNameAndData('config_test.validation', \Drupal::configFactory()->get('config_test.validation')->get());
//	  $this->assertInstanceOf(TypedConfigInterface::class, $typed_config);
//	  $this->assertEquals([
//	    '_core',
//	    'llama',
//	    'cat',
//	    'giraffe',
//	    'uuid',
//	    'string__not_blank',
//	    'host',
//	    'block_id',
//	    'block_revision_id',
//	    'block_serialized',
//	    'composite',
//	    'string_concat_value_1',
//	    'string_concat_value_2',
//	    'string_concat_values',
//	  ], array_keys($typed_config->getElements()));
//	  $this->assertSame('config_test.validation', $typed_config->getName());
//	  $this->assertSame('config_test.validation', $typed_config->getPropertyPath());
//	  $this->assertSame('config_test.validation.llama', $typed_config->get('llama')->getPropertyPath());
//
//	  $config_test_entity = \Drupal::entityTypeManager()->getStorage('config_test')->create([
//	    'id' => 'test',
//	    'label' => 'Test',
//	    'weight' => 11,
//	    'style' => 'test_style',
//	  ]);
//
//	  $typed_config = $typed_config_manager->createFromNameAndData($config_test_entity->getConfigDependencyName(), $config_test_entity->toArray());
//	  $this->assertInstanceOf(TypedConfigInterface::class, $typed_config);
//	  $this->assertEquals(
//	    [
//	      'uuid',
//	      'langcode',
//	      'status',
//	      'dependencies',
//	      'id',
//	      'label',
//	      'weight',
//	      'style',
//	      'size',
//	      'size_value',
//	      'protected_property',
//	    ],
//	    array_keys($typed_config->getElements()));
//	}
func TypedConfigTest_testTypedDataAPI(t *testing.T) {
	m := kernel.TypedConfig

	// Test non-existent data.
	_, err := m.Get(t.Context(), "config_test.non_existent")
	assert.ErrorIs(t, err, typeddata.ErrInvalidArgument)
	assert.ErrorContains(t, err, "Missing required data for typed configuration: config_test.non_existent")

	typed := typedConfigGet(t, "config_test.validation")

	// Test a primitive.
	stringData := element(t, typed, "llama")
	_, isString := stringData.(typeddata.StringInterface)
	assert.True(t, isString)
	assert.Equal[any](t, "llama", stringData.Value())

	// Test complex data.
	mapping, isComplex := element(t, typed, "cat").(typeddata.ComplexDataInterface)
	assert.True(t, isComplex)
	catType, err := mapping.Get("type")
	assert.NoError(t, err)
	_, isString = catType.(typeddata.StringInterface)
	assert.True(t, isString)
	assert.Equal[any](t, "kitten", catType.Value())
	count, err := mapping.Get("count")
	assert.NoError(t, err)
	_, isInt := count.(typeddata.IntegerInterface)
	assert.True(t, isInt)
	assert.True(t, phparray.LooseEqual(int64(2), count.Value()))
	// Verify the item metadata is available.
	_, isComplexDef := mapping.DataDefinition().(typeddata.ComplexDataDefinitionInterface)
	assert.True(t, isComplexDef)
	properties, err := mapping.Properties(false)
	assert.NoError(t, err)
	assert.True(t, properties.Has("type"))
	assert.True(t, properties.Has("count"))

	// Test accessing sequences.
	sequence := element(t, typed, "giraffe").(*schema.Sequence)
	_, isSequenceDef := sequence.DataDefinition().(*schema.SequenceDataDefinition)
	assert.True(t, isSequenceDef)
	assert.Same(t, schema.ClassSequence, sequence.DataDefinition().Class())
	assert.Same(t, "sequence", sequence.DataDefinition().DataType())
	var _ typeddata.ComplexDataInterface = sequence
	hum1, err := sequence.Get("hum1")
	assert.NoError(t, err)
	_, isString = hum1.(typeddata.StringInterface)
	assert.True(t, isString)
	assert.Equal[any](t, "hum1", hum1.Value())
	hum2, err := sequence.Get("hum2")
	assert.NoError(t, err)
	assert.Equal[any](t, "hum2", hum2.Value())
	iterator, err := sequence.Iterator()
	assert.NoError(t, err)
	assert.Equal(t, 2, iterator.Len())

	// Test accessing typed config objects for simple config and config
	// entities.
	stored, err := kernel.Factory.Get(t.Context(), "config_test.validation")
	assert.NoError(t, err)
	created, err := m.CreateFromNameAndData("config_test.validation", stored.Get("").(*phparray.Array))
	assert.NoError(t, err)
	typed, ok := created.(schema.TypedConfigInterface)
	assert.True(t, ok)
	elements, err := typed.Elements()
	assert.NoError(t, err)
	assert.Equal(t, []string{
		"_core",
		"llama",
		"cat",
		"giraffe",
		"uuid",
		"string__not_blank",
		"host",
		"block_id",
		"block_revision_id",
		"block_serialized",
		"composite",
		"string_concat_value_1",
		"string_concat_value_2",
		"string_concat_values",
	}, keys(elements))
	assert.Same(t, "config_test.validation", typed.Name())
	assert.Same(t, "config_test.validation", typed.PropertyPath())
	assert.Same(t, "config_test.validation.llama", element(t, typed, "llama").PropertyPath())

	// adapt: Gopal has no config_test entity storage; the name and toArray() of the
	// created entity are those Drupal returns (read from the reference site).
	entityData := phparray.Of(
		"uuid", "68ee0443-e9de-4afd-ac20-f840fb00c5aa", "langcode", "en", "status", true,
		"dependencies", phparray.New(), "id", "test", "label", "Test", "weight", int64(11),
		"style", "test_style", "size", nil, "size_value", nil, "protected_property", nil,
	)
	created, err = m.CreateFromNameAndData("config_test.dynamic.test", entityData)
	assert.NoError(t, err)
	typed, ok = created.(schema.TypedConfigInterface)
	assert.True(t, ok)
	elements, err = typed.Elements()
	assert.NoError(t, err)
	assert.Equal(t, []string{
		"uuid",
		"langcode",
		"status",
		"dependencies",
		"id",
		"label",
		"weight",
		"style",
		"size",
		"size_value",
		"protected_property",
	}, keys(elements))
}

// TypedConfigTest_testNotBlankInteractionWithNotNull ports:
//
//	#[TestWith(["", FALSE, "This value should not be blank."])]
//	#[TestWith(["", TRUE, "This value should not be blank."])]
//	#[TestWith([NULL, FALSE, "This value should not be blank."])]
//	#[TestWith([NULL, TRUE, "This value should not be null."])]
//	public function testNotBlankInteractionWithNotNull(?string $value, bool $is_required, string $expected_message): void {
//	  \Drupal::configFactory()->getEditable('config_test.validation')
//	    ->set('string__not_blank', $value)
//	    ->save();
//
//	  $typed_config = \Drupal::service('config.typed')->get('config_test.validation');
//	  $typed_config->get('string__not_blank')->getDataDefinition()->setRequired($is_required);
//	  $result = $typed_config->validate();
//
//	  // Expect 1 validation error message: the one from `NotBlank` or `NotNull`.
//	  $this->assertCount(1, $result);
//	  $this->assertSame('string__not_blank', $result->get(0)->getPropertyPath());
//	  $this->assertEquals($expected_message, $result->get(0)->getMessage());
//	}
func TypedConfigTest_testNotBlankInteractionWithNotNull(t *testing.T) {
	// adapt: the #[TestWith] cases run as subtests of the one setUp the generated test
	// calls; each case starts from a fresh kernel as PHPUnit does.
	cases := []struct {
		value           any
		isRequired      bool
		expectedMessage string
	}{
		{"", false, "This value should not be blank."},
		{"", true, "This value should not be blank."},
		{nil, false, "This value should not be blank."},
		{nil, true, "This value should not be null."},
	}
	for i, c := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			if i > 0 {
				TypedConfigTest_setUp(t)
			}
			configSet(t, "config_test.validation", "string__not_blank", c.value)
			assert.NoError(t, configSave(t, "config_test.validation"))

			typed := typedConfigGet(t, "config_test.validation")
			e := element(t, typed, "string__not_blank")
			e.DataDefinition().(interface {
				SetRequired(bool) typeddata.DataDefinitionInterface
			}).SetRequired(c.isRequired)
			result := validate(t, typed)

			// Expect 1 validation error message: the one from `NotBlank` or `NotNull`.
			assert.Equal(t, 1, result.Count())
			assert.Same(t, "string__not_blank", result.At(0).PropertyPath())
			assert.Equal(t, c.expectedMessage, message(result.At(0)))
		})
	}
}

// TypedConfigTest_testSimpleConfigValidation ports:
//
//	public function testSimpleConfigValidation(): void {
//	  $config = \Drupal::configFactory()->getEditable('config_test.validation');
//	  /** @var \Drupal\Core\Config\TypedConfigManagerInterface $typed_config_manager */
//	  $typed_config_manager = \Drupal::service('config.typed');
//	  /** @var \Drupal\Core\Config\Schema\TypedConfigInterface $typed_config */
//	  $typed_config = $typed_config_manager->get('config_test.validation');
//
//	  $result = $typed_config->validate();
//	  $this->assertInstanceOf(ConstraintViolationListInterface::class, $result);
//	  $this->assertEmpty($result);
//
//	  // Test constraints on primitive types.
//	  $config->set('llama', 'elephant');
//	  $config->save();
//
//	  $typed_config = $typed_config_manager->get('config_test.validation');
//	  $result = $typed_config->validate();
//	  // Its not a valid llama anymore.
//	  $this->assertCount(1, $result);
//	  $this->assertEquals('no valid llama', $result->get(0)->getMessage());
//
//	  // Test constraints on mapping.
//	  $config->set('llama', 'llama');
//	  $config->set('cat.type', 'nyans');
//	  $config->save();
//
//	  $typed_config = $typed_config_manager->get('config_test.validation');
//	  $result = $typed_config->validate();
//	  $this->assertEmpty($result);
//
//	  // Test constrains on nested mapping.
//	  $config->set('cat.type', 'tiger');
//	  $config->save();
//
//	  $typed_config = $typed_config_manager->get('config_test.validation');
//	  $result = $typed_config->validate();
//	  $this->assertCount(1, $result);
//	  $this->assertEquals('no valid cat', $result->get(0)->getMessage());
//
//	  // Test constrains on sequences elements.
//	  $config->set('cat.type', 'nyans');
//	  $config->set('giraffe', ['muh', 'hum2']);
//	  $config->save();
//	  $typed_config = $typed_config_manager->get('config_test.validation');
//	  $result = $typed_config->validate();
//	  $this->assertCount(1, $result);
//	  $this->assertEquals('Giraffes just hum', $result->get(0)->getMessage());
//
//	  // Test constrains on the sequence itself.
//	  $config->set('giraffe', ['hum', 'hum2', 'invalid-key' => 'hum']);
//	  $config->save();
//
//	  $typed_config = $typed_config_manager->get('config_test.validation');
//	  $result = $typed_config->validate();
//	  $this->assertCount(1, $result);
//	  $this->assertEquals('giraffe', $result->get(0)->getPropertyPath());
//	  $this->assertEquals('Invalid giraffe key.', $result->get(0)->getMessage());
//
//	  // Validates mapping.
//	  $typed_config = $typed_config_manager->get('config_test.validation');
//	  $value = $typed_config->getValue();
//	  unset($value['giraffe']);
//	  $value['elephant'] = 'foo';
//	  $value['zebra'] = 'foo';
//	  $typed_config->setValue($value);
//	  $result = $typed_config->validate();
//	  $this->assertCount(3, $result);
//	  // 2 constraint violations triggered by the default validation constraint
//	  // for `type: mapping`
//	  // @see \Drupal\Core\Validation\Plugin\Validation\Constraint\ValidKeysConstraint
//	  $this->assertSame('elephant', $result->get(0)->getPropertyPath());
//	  $this->assertEquals("'elephant' is not a supported key.", $result->get(0)->getMessage());
//	  $this->assertSame('zebra', $result->get(1)->getPropertyPath());
//	  $this->assertEquals("'zebra' is not a supported key.", $result->get(1)->getMessage());
//	  // 1 additional constraint violation triggered by the custom
//	  // constraint for the `config_test.validation` type, which indirectly
//	  // extends `type: mapping` (via `type: config_object`).
//	  // @see \Drupal\config_test\ConfigValidation::validateMapping()
//	  $this->assertEquals('', $result->get(2)->getPropertyPath());
//	  $this->assertEquals('Unexpected keys: elephant, zebra', $result->get(2)->getMessage());
//	}
func TypedConfigTest_testSimpleConfigValidation(t *testing.T) {
	const name = "config_test.validation"
	get := func() schema.TypedConfigInterface { return typedConfigGet(t, name) }
	save := func() {
		t.Helper()
		assert.NoError(t, configSave(t, name))
	}
	typed := get()

	result := validate(t, typed)
	assert.Equal(t, 0, result.Count())

	// Test constraints on primitive types.
	configSet(t, name, "llama", "elephant")
	save()

	result = validate(t, get())
	// Its not a valid llama anymore.
	assert.Equal(t, 1, result.Count())
	assert.Equal(t, "no valid llama", message(result.At(0)))

	// Test constraints on mapping.
	configSet(t, name, "llama", "llama")
	configSet(t, name, "cat.type", "nyans")
	save()

	result = validate(t, get())
	assert.Equal(t, 0, result.Count())

	// Test constrains on nested mapping.
	configSet(t, name, "cat.type", "tiger")
	save()

	result = validate(t, get())
	assert.Equal(t, 1, result.Count())
	assert.Equal(t, "no valid cat", message(result.At(0)))

	// Test constrains on sequences elements.
	configSet(t, name, "cat.type", "nyans")
	configSet(t, name, "giraffe", phparray.List("muh", "hum2"))
	save()
	result = validate(t, get())
	assert.Equal(t, 1, result.Count())
	assert.Equal(t, "Giraffes just hum", message(result.At(0)))

	// Test constrains on the sequence itself.
	configSet(t, name, "giraffe", phparray.Of(int64(0), "hum", int64(1), "hum2", "invalid-key", "hum"))
	save()

	result = validate(t, get())
	assert.Equal(t, 1, result.Count())
	assert.Equal(t, "giraffe", result.At(0).PropertyPath())
	assert.Equal(t, "Invalid giraffe key.", message(result.At(0)))

	// Validates mapping.
	typed = get()
	value := typed.Value().(*phparray.Array).Copy()
	value.Delete("giraffe")
	value.Set("elephant", "foo")
	value.Set("zebra", "foo")
	assert.NoError(t, typed.SetValue(value, true))
	result = validate(t, typed)
	assert.Equal(t, 3, result.Count())
	// 2 constraint violations triggered by the default validation constraint
	// for `type: mapping`
	// @see \Drupal\Core\Validation\Plugin\Validation\Constraint\ValidKeysConstraint
	assert.Same(t, "elephant", result.At(0).PropertyPath())
	assert.Equal(t, "'elephant' is not a supported key.", message(result.At(0)))
	assert.Same(t, "zebra", result.At(1).PropertyPath())
	assert.Equal(t, "'zebra' is not a supported key.", message(result.At(1)))
	// 1 additional constraint violation triggered by the custom
	// constraint for the `config_test.validation` type, which indirectly
	// extends `type: mapping` (via `type: config_object`).
	// @see \Drupal\config_test\ConfigValidation::validateMapping()
	assert.Equal(t, "", result.At(2).PropertyPath())
	assert.Equal(t, "Unexpected keys: elephant, zebra", message(result.At(2)))
}
