// Ported from Drupal 11.4.14 core/modules/text/tests/src/Kernel/TextProcessedAttachmentsTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package text_test

import (
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/text"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/text/texttest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TextProcessedAttachmentsTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  FilterFormat::create([
//	    'format' => 'test_assets_format',
//	    'name' => 'Test assets format',
//	    'filters' => [
//	      'filter_test_assets' => [
//	        'status' => TRUE,
//	      ],
//	    ],
//	  ])->save();
//
//	  FieldStorageConfig::create([
//	    'field_name' => 'formatted_text',
//	    'entity_type' => 'entity_test',
//	    'type' => 'text',
//	  ])->save();
//
//	  FieldConfig::create([
//	    'entity_type' => 'entity_test',
//	    'bundle' => 'entity_test',
//	    'field_name' => 'formatted_text',
//	    'label' => 'Formatted text',
//	  ])->save();
//	}
func TextProcessedAttachmentsTest_setUp(t *testing.T) {
	// adapt: parent::setUp() is EntityKernelTestBase::setUp() with $modules =
	// ['filter_test']: the text test kernel (FieldKernelTestBase's, which also installs the
	// entity_test and user schema) with filter_test.
	kernel = texttest.NewKernel(t, []string{"filter_test"}, false)
	format, err := kernel.Filter.FormatStorage().Create(kernel.Ctx, phparray.Of(
		"format", "test_assets_format",
		"name", "Test assets format",
		"filters", phparray.Of("filter_test_assets", phparray.Of("status", true)),
	))
	assert.NoError(t, err)
	_, err = format.Save(kernel.Ctx)
	assert.NoError(t, err)
	kernel.SaveConfig(kernel.CreateFieldStorage(phparray.Of(
		"field_name", "formatted_text",
		"entity_type", "entity_test",
		"type", "text",
	)))
	kernel.SaveConfig(kernel.CreateField(phparray.Of(
		"entity_type", "entity_test",
		"bundle", "entity_test",
		"field_name", "formatted_text",
		"label", "Formatted text",
	)))
}

// TextProcessedAttachmentsTest_testGetAttachmentsContainsFilterLibrary ports:
//
//	public function testGetAttachmentsContainsFilterLibrary(): void {
//	  $entity = $this->entityTypeManager
//	    ->getStorage('entity_test')
//	    ->create(['name' => $this->randomMachineName()]);
//	  $entity->formatted_text = [
//	    'value' => 'Hello, world!',
//	    'format' => 'test_assets_format',
//	  ];
//
//	  /** @var \Drupal\text\TextProcessed $processed */
//	  $processed = $entity->get('formatted_text')->get(0)->get('processed');
//
//	  $attachments = $processed->getAttachments();
//	  $this->assertContains('filter/caption', $attachments['library']);
//	}
func TextProcessedAttachmentsTest_testGetAttachmentsContainsFilterLibrary(t *testing.T) {
	e := kernel.Create("entity_test", phparray.Of("name", testkit.RandomMachineName(t, 8)))
	assert.NoError(t, fieldItems(t, e, "formatted_text").SetValue(phparray.Of("value", "Hello, world!", "format", "test_assets_format"), true))
	item, err := fieldItems(t, e, "formatted_text").Get(0)
	assert.NoError(t, err)
	property, err := item.(typeddata.ComplexDataInterface).Get("processed")
	assert.NoError(t, err)
	processed := property.(*text.TextProcessed)
	attachments := processed.Attachments()
	library, _ := attachments.Value("library").(*phparray.Array)
	assert.True(t, library != nil && slices.Contains(keysOrValues(library), "filter/caption"), "assertContains('filter/caption')", attachments)
}
