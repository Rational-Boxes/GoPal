// Ported from Drupal 11.4.14 core/modules/text/tests/src/Kernel/TextItemBaseTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package text_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/text"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TextItemBaseTest_testTextFieldSampleValue ports:
//
//	#[DataProvider('providerTextFieldSampleValue')]
//	public function testTextFieldSampleValue($max_length): void {
//	  // Create a text field.
//	  $field_definition = BaseFieldDefinition::create('text')
//	    ->setTargetEntityTypeId('foo');
//
//	  // Ensure testing of max_lengths from 1 to 3 because generateSampleValue
//	  // creates a sentence with a maximum number of words set to 1/3 of the
//	  // max_length of the field.
//	  $field_definition->setSetting('max_length', $max_length);
//	  $sample_value = TextItemBase::generateSampleValue($field_definition);
//	  $this->assertEquals($max_length, strlen($sample_value['value']));
//	}
func TextItemBaseTest_testTextFieldSampleValue(t *testing.T, a testkit.Args) {
	maxLength := a.Int(0)
	// Create a text field.
	fieldDefinition := field.CreateBaseFieldDefinition(kernel.FieldTypes, "text").SetTargetEntityTypeID("foo")
	// Ensure testing of max_lengths from 1 to 3 because generateSampleValue creates a
	// sentence with a maximum number of words set to 1/3 of the max_length of the field.
	fieldDefinition.SetSetting("max_length", maxLength)
	sampleValue, err := text.GenerateSampleValue(fieldDefinition)
	assert.NoError(t, err)
	assert.Equal(t, maxLength, int64(len(phparray.ScalarString(sampleValue.Value("value")))))
}

// TextItemBaseTest_testCalculateDependencies ports:
//
//	public function testCalculateDependencies(): void {
//	  $this->installEntitySchema('user');
//	  $this->installEntitySchema('entity_test');
//	  $format = FilterFormat::create([
//	    'format' => 'test_format',
//	    'name' => 'Test format',
//	  ]);
//	  $format->save();
//	  $fieldName = $this->randomMachineName();
//	  $field_storage = FieldStorageConfig::create([
//	    'field_name' => $fieldName,
//	    'entity_type' => 'entity_test',
//	    'type' => 'text',
//	  ]);
//	  $field_storage->save();
//	  $field = FieldConfig::create([
//	    'field_name' => $fieldName,
//	    'entity_type' => 'entity_test',
//	    'bundle' => 'entity_test',
//	    'settings' => [
//	      'allowed_formats' => [$format->id()],
//	    ],
//	  ]);
//	  $field->save();
//
//	  $field->calculateDependencies();
//	  $this->assertEquals([
//	    'module' => [
//	      'entity_test',
//	      'text',
//	    ],
//	    'config' => [
//	      "field.storage.entity_test.$fieldName",
//	      'filter.format.test_format',
//	    ],
//	  ], $field->getDependencies());
//	}
func TextItemBaseTest_testCalculateDependencies(t *testing.T) {
	kernel.InstallEntitySchema("user")
	kernel.InstallEntitySchema("entity_test")
	format, err := kernel.Filter.FormatStorage().Create(kernel.Ctx, phparray.Of("format", "test_format", "name", "Test format"))
	assert.NoError(t, err)
	_, err = format.Save(kernel.Ctx)
	assert.NoError(t, err)
	fieldName := testkit.RandomMachineName(t, 8)
	fieldStorage := kernel.CreateFieldStorage(phparray.Of(
		"field_name", fieldName,
		"entity_type", "entity_test",
		"type", "text",
	))
	kernel.SaveConfig(fieldStorage)
	f := kernel.CreateField(phparray.Of(
		"field_name", fieldName,
		"entity_type", "entity_test",
		"bundle", "entity_test",
		"settings", phparray.Of("allowed_formats", phparray.List(format.ID())),
	))
	kernel.SaveConfig(f)
	_, err = f.CalculateDependencies(kernel.Ctx)
	assert.NoError(t, err)
	expected := phparray.Of(
		"module", phparray.List("entity_test", "text"),
		"config", phparray.List("field.storage.entity_test."+fieldName, "filter.format.test_format"),
	)
	assert.True(t, expected.Equal(f.Dependencies()), "dependencies", f.Dependencies())
}
