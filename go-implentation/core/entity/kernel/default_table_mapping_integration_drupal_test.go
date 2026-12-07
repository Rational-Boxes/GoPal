// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Entity/DefaultTableMappingIntegrationTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/entitytest"
	entitysql "github.com/Rational-Boxes/GoPal/go-implentation/core/entity/sql"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

var tableMapping *entitysql.TableMapping

// DefaultTableMappingIntegrationTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->tableMapping = $this->entityTypeManager->getStorage('entity_test_mulrev')->getTableMapping();
//
//	  // Ensure that the tables for the new field are created.
//	  $this->applyEntityUpdates('entity_test_mulrev');
//	}
func DefaultTableMappingIntegrationTest_setUp(t *testing.T) {
	k = entitytest.NewKernel(t)
	k.InstallEntitySchema("user", "entity_test")
	// The test class's #[Hook('entity_base_field_info')] implementation.
	k.Modules.On("default_table_mapping_integration_test", "entity_base_field_info", func(args ...any) (any, error) {
		definitions := phparray.New()
		if args[0].(entity.EntityTypeInterface).ID() == "entity_test_mulrev" {
			definitions.Set("multivalued_base_field", field.CreateBaseFieldDefinition(k.FieldTypes, "string").
				SetName("multivalued_base_field").
				SetTargetEntityTypeID("entity_test_mulrev").
				SetTargetBundle("entity_test_mulrev").
				SetCardinality(field.CardinalityUnlimited).
				SetTranslatable(false).
				SetRevisionable(false))
		}
		return definitions, nil
	})
	k.ResetCaches()
	tableMapping = k.Storage("entity_test_mulrev").TableMapping()

	k.ApplyEntityUpdates("entity_test_mulrev")
}

// DefaultTableMappingIntegrationTest_testGetFieldTableName ports:
//
//	public function testGetFieldTableName(): void {
//	  // Test the field table name for a single-valued base field, which is stored
//	  // in the entity's base table.
//	  $expected = 'entity_test_mulrev';
//	  $this->assertEquals($this->tableMapping->getFieldTableName('uuid'), $expected);
//
//	  // Test the field table name for a translatable and revisionable base field,
//	  // which is stored in the entity's data table.
//	  $expected = 'entity_test_mulrev_property_data';
//	  $this->assertEquals($this->tableMapping->getFieldTableName('name'), $expected);
//
//	  // Test the field table name for a multi-valued base field, which is stored
//	  // in a dedicated table.
//	  $expected = 'entity_test_mulrev__multivalued_base_field';
//	  $this->assertEquals($this->tableMapping->getFieldTableName('multivalued_base_field'), $expected);
//	}
func DefaultTableMappingIntegrationTest_testGetFieldTableName(t *testing.T) {
	assert.Equal(t, "entity_test_mulrev", must(tableMapping.FieldTableName("uuid")))
	assert.Equal(t, "entity_test_mulrev_property_data", must(tableMapping.FieldTableName("name")))
	assert.Equal(t, "entity_test_mulrev__multivalued_base_field", must(tableMapping.FieldTableName("multivalued_base_field")))
}

// DefaultTableMappingIntegrationTest_testGetAllFieldTableNames ports:
//
//	public function testGetAllFieldTableNames(): void {
//	  // Check a field that is stored in all the shared tables.
//	  $expected = [
//	    'entity_test_mulrev',
//	    'entity_test_mulrev_property_data',
//	    'entity_test_mulrev_revision',
//	    'entity_test_mulrev_property_revision',
//	  ];
//	  $this->assertEquals($expected, $this->tableMapping->getAllFieldTableNames('id'));
//
//	  // Check a field that is stored only in the base table.
//	  $expected = ['entity_test_mulrev'];
//	  $this->assertEquals($expected, $this->tableMapping->getAllFieldTableNames('uuid'));
//
//	  // Check a field that is stored only in the revision table.
//	  $expected = ['entity_test_mulrev_revision'];
//	  $this->assertEquals($expected, $this->tableMapping->getAllFieldTableNames('revision_default'));
//
//	  // Check a field that field that is stored in the data and revision data
//	  // tables.
//	  $expected = [
//	    'entity_test_mulrev_property_data',
//	    'entity_test_mulrev_property_revision',
//	  ];
//	  $this->assertEquals($expected, $this->tableMapping->getAllFieldTableNames('name'));
//
//	  // Check a field that is stored in dedicated data and revision data tables.
//	  $expected = [
//	    'entity_test_mulrev__multivalued_base_field',
//	    'entity_test_mulrev_r__f86e511394',
//	  ];
//	  $this->assertEquals($expected, $this->tableMapping->getAllFieldTableNames('multivalued_base_field'));
//	}
func DefaultTableMappingIntegrationTest_testGetAllFieldTableNames(t *testing.T) {
	assert.Equal(t, []string{
		"entity_test_mulrev",
		"entity_test_mulrev_property_data",
		"entity_test_mulrev_revision",
		"entity_test_mulrev_property_revision",
	}, tableMapping.AllFieldTableNames("id"))

	assert.Equal(t, []string{"entity_test_mulrev"}, tableMapping.AllFieldTableNames("uuid"))

	assert.Equal(t, []string{"entity_test_mulrev_revision"}, tableMapping.AllFieldTableNames("revision_default"))

	assert.Equal(t, []string{
		"entity_test_mulrev_property_data",
		"entity_test_mulrev_property_revision",
	}, tableMapping.AllFieldTableNames("name"))

	// adapt: decision 10 hashes only names over PostgreSQL's 63 characters, so the
	// 51-character revision table keeps its name instead of Drupal's 48-character
	// 'entity_test_mulrev_r__f86e511394'.
	assert.Equal(t, []string{
		"entity_test_mulrev__multivalued_base_field",
		"entity_test_mulrev_revision__multivalued_base_field",
	}, tableMapping.AllFieldTableNames("multivalued_base_field"))
}

// DefaultTableMappingIntegrationTest_testGetTableNames ports:
//
//	public function testGetTableNames(): void {
//	  $storage_definitions = \Drupal::service('entity_field.manager')->getFieldStorageDefinitions('entity_test_mulrev');
//	  $dedicated_data_table = $this->tableMapping->getDedicatedDataTableName($storage_definitions['multivalued_base_field']);
//	  $dedicated_revision_table = $this->tableMapping->getDedicatedRevisionTableName($storage_definitions['multivalued_base_field']);
//
//	  // Check that both the data and the revision tables exist for a multi-valued
//	  // base field.
//	  $database_schema = \Drupal::database()->schema();
//	  $this->assertTrue($database_schema->tableExists($dedicated_data_table));
//	  $this->assertTrue($database_schema->tableExists($dedicated_revision_table));
//
//	  // Check that the table mapping contains both the data and the revision
//	  // tables exist for a multi-valued base field.
//	  $expected = [
//	    'entity_test_mulrev',
//	    'entity_test_mulrev_property_data',
//	    'entity_test_mulrev_revision',
//	    'entity_test_mulrev_property_revision',
//	    $dedicated_data_table,
//	    $dedicated_revision_table,
//	  ];
//	  $this->assertEquals($expected, $this->tableMapping->getTableNames());
//	}
func DefaultTableMappingIntegrationTest_testGetTableNames(t *testing.T) {
	storageDefinitions, err := k.Fields.FieldStorageDefinitions(k.Ctx, "entity_test_mulrev")
	assert.NoError(t, err)
	d := storageDefinitions.Value("multivalued_base_field").(field.FieldStorageDefinitionInterface)
	dedicatedDataTable := tableMapping.DedicatedDataTableName(d, false)
	dedicatedRevisionTable := tableMapping.DedicatedRevisionTableName(d, false)

	schema := k.Conn.Schema()
	assert.True(t, must(schema.TableExists(k.Ctx, dedicatedDataTable, true)))
	assert.True(t, must(schema.TableExists(k.Ctx, dedicatedRevisionTable, true)))

	assert.Equal(t, []string{
		"entity_test_mulrev",
		"entity_test_mulrev_property_data",
		"entity_test_mulrev_revision",
		"entity_test_mulrev_property_revision",
		dedicatedDataTable,
		dedicatedRevisionTable,
	}, tableMapping.TableNames())
}
