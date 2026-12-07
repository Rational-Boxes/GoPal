// Ported from Drupal 11.4.14 core/modules/text/tests/src/Kernel/TextWithSummaryItemTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package text_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/text/texttest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TextWithSummaryItemTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->installEntitySchema('entity_test_rev');
//
//	  // Create the necessary formats.
//	  $this->installConfig(['filter']);
//	  FilterFormat::create([
//	    'format' => 'no_filters',
//	    'name' => 'No filters',
//	    'filters' => [],
//	  ])->save();
//	}
func TextWithSummaryItemTest_setUp(t *testing.T) {
	// adapt: parent::setUp() is FieldKernelTestBase::setUp() with $modules = ['filter']
	// (texttest.NewKernel: fieldtest's kernel with the filter and text modules).
	kernel = texttest.NewKernel(t, nil, false)
	kernel.InstallEntitySchema("entity_test_rev")
	// Create the necessary formats.
	kernel.Filter.InstallConfig("filter")
	format, err := kernel.Filter.FormatStorage().Create(kernel.Ctx, phparray.Of(
		"format", "no_filters",
		"name", "No filters",
		"filters", phparray.New(),
	))
	assert.NoError(t, err)
	_, err = format.Save(kernel.Ctx)
	assert.NoError(t, err)
}

// TextWithSummaryItemTest_testCrudAndUpdate ports:
//
//	public function testCrudAndUpdate(): void {
//	  $entity_type = 'entity_test';
//	  $this->createField($entity_type);
//
//	  // Create an entity with a summary and no text format.
//	  $storage = $this->container->get('entity_type.manager')
//	    ->getStorage($entity_type);
//	  $entity = $storage->create();
//	  $entity->summary_field->value = $value = $this->randomMachineName();
//	  $entity->summary_field->summary = $summary = $this->randomMachineName();
//	  $entity->summary_field->format = NULL;
//	  $entity->name->value = $this->randomMachineName();
//	  $entity->save();
//
//	  $entity = $storage->load($entity->id());
//	  $this->assertInstanceOf(FieldItemListInterface::class, $entity->summary_field);
//	  $this->assertInstanceOf(FieldItemInterface::class, $entity->summary_field[0]);
//	  $this->assertEquals($value, $entity->summary_field->value);
//	  $this->assertEquals($summary, $entity->summary_field->summary);
//	  $this->assertNull($entity->summary_field->format);
//	  // Even if no format is given, if text processing is enabled, the default
//	  // format is used.
//	  $this->assertSame("<p>{$value}</p>\n", (string) $entity->summary_field->processed);
//	  $this->assertSame("<p>{$summary}</p>\n", (string) $entity->summary_field->summary_processed);
//
//	  // Change the format, this should update the processed properties.
//	  $entity->summary_field->format = 'no_filters';
//	  $this->assertSame($value, (string) $entity->summary_field->processed);
//	  $this->assertSame($summary, (string) $entity->summary_field->summary_processed);
//
//	  // Test the generateSampleValue() method.
//	  $entity = $this->container->get('entity_type.manager')
//	    ->getStorage($entity_type)
//	    ->create();
//	  $entity->summary_field->generateSampleItems();
//	  $this->entityValidateAndSave($entity);
//	}
func TextWithSummaryItemTest_testCrudAndUpdate(t *testing.T) {
	entityType := "entity_test"
	createField(t, entityType)

	// Create an entity with a summary and no text format.
	e := kernel.Create(entityType, phparray.New())
	items := fieldItems(t, e, "summary_field")
	value := testkit.RandomMachineName(t, 8)
	summary := testkit.RandomMachineName(t, 8)
	assert.NoError(t, items.SetProperty("value", value))
	assert.NoError(t, items.SetProperty("summary", summary))
	assert.NoError(t, items.SetProperty("format", nil))
	assert.NoError(t, fieldItems(t, e, "name").SetProperty("value", testkit.RandomMachineName(t, 8)))
	kernel.Save(e)
	e = kernel.Load(entityType, e.ID())
	items = fieldItems(t, e, "summary_field")
	item, err := items.Get(0)
	assert.NoError(t, err)
	_, ok := item.(field.FieldItemInterface)
	assert.True(t, ok)
	assert.Equal[any](t, value, items.Property("value"))
	assert.Equal[any](t, summary, items.Property("summary"))
	assert.Nil(t, items.Property("format"))
	// Even if no format is given, if text processing is enabled, the default format is
	// used.
	assert.Same(t, "<p>"+value+"</p>\n", markupString(items.Property("processed")))
	assert.Same(t, "<p>"+summary+"</p>\n", markupString(items.Property("summary_processed")))

	// Change the format, this should update the processed properties.
	assert.NoError(t, items.SetProperty("format", "no_filters"))
	assert.Same(t, value, markupString(items.Property("processed")))
	assert.Same(t, summary, markupString(items.Property("summary_processed")))

	// Test the generateSampleValue() method.
	e = kernel.Create(entityType, phparray.New())
	assert.NoError(t, fieldItems(t, e, "summary_field").GenerateSampleItems(1))
	entityValidateAndSave(t, e)
}

// createField ports:
//
//	protected function createField($entity_type): void {
//	  // Create a field .
//	  $this->fieldStorage = FieldStorageConfig::create([
//	    'field_name' => 'summary_field',
//	    'entity_type' => $entity_type,
//	    'type' => 'text_with_summary',
//	    'settings' => [
//	      'max_length' => 10,
//	    ],
//	  ]);
//	  $this->fieldStorage->save();
//	  $this->field = FieldConfig::create([
//	    'field_storage' => $this->fieldStorage,
//	    'bundle' => $entity_type,
//	  ]);
//	  $this->field->save();
//	}
func createField(t *testing.T, entityType string) {
	t.Helper()
	fieldStorage := kernel.CreateFieldStorage(phparray.Of(
		"field_name", "summary_field",
		"entity_type", entityType,
		"type", "text_with_summary",
		"settings", phparray.Of("max_length", int64(10)),
	))
	kernel.SaveConfig(fieldStorage)
	f := kernel.CreateField(phparray.Of(
		"field_storage", fieldStorage,
		"bundle", entityType,
	))
	kernel.SaveConfig(f)
}
