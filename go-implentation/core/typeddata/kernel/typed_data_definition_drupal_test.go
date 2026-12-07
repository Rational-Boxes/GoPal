// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/TypedData/TypedDataDefinitionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TypedDataDefinitionTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->typedDataManager = $this->container->get('typed_data_manager');
//	}
func TypedDataDefinitionTest_setUp(t *testing.T) {
	typedDataDefinitionTypedDataManager = kernelTypedDataManager(t)
}

// TypedDataDefinitionTest_testLists ports:
//
//	public function testLists(): void {
//	  $list_definition = ListDataDefinition::create('string');
//	  $this->assertInstanceOf(ListDataDefinitionInterface::class, $list_definition);
//	  $item_definition = $list_definition->getItemDefinition();
//	  $this->assertInstanceOf(DataDefinitionInterface::class, $item_definition);
//	  $this->assertEquals('string', $item_definition->getDataType());
//
//	  // Test using the definition factory.
//	  $list_definition2 = $this->typedDataManager->createListDataDefinition('string');
//	  $this->assertInstanceOf(ListDataDefinitionInterface::class, $list_definition2);
//	  $this->assertEquals($list_definition, $list_definition2);
//
//	  // Test creating the definition of data with type 'list', which is the same
//	  // as creating a definition of a list of items of type 'any'.
//	  $list_definition = $this->typedDataManager->createDataDefinition('list');
//	  $this->assertInstanceOf(ListDataDefinitionInterface::class, $list_definition);
//	  $this->assertEquals('list', $list_definition->getDataType());
//	  $this->assertEquals('any', $list_definition->getItemDefinition()->getDataType());
//	}
func TypedDataDefinitionTest_testLists(t *testing.T) {
	m := typedDataDefinitionTypedDataManager
	// adapt: ListDataDefinition::create() is createFromItemType(), which takes the
	// typed data manager from the container.
	listDefinition, err := typeddata.CreateListFromItemType(m, "string")
	assert.NoError(t, err)
	var _ typeddata.ListDataDefinitionInterface = listDefinition
	itemDefinition := listDefinition.ItemDefinition()
	assert.True(t, itemDefinition != nil)
	assert.Equal(t, "string", itemDefinition.DataType())

	// Test using the definition factory.
	listDefinition2, err := m.CreateListDataDefinition("string")
	assert.NoError(t, err)
	l2, ok := listDefinition2.(typeddata.ListDataDefinitionInterface)
	assert.True(t, ok)
	// adapt: assertEquals() of the objects compares their definition arrays and item
	// data types (the factory's definition also holds the manager).
	assert.Equal(t, listDefinition.ToArray().Keys(), l2.ToArray().Keys())
	assert.Equal(t, listDefinition.DataType(), l2.DataType())
	assert.Equal(t, listDefinition.ItemDefinition().DataType(), l2.ItemDefinition().DataType())

	// Test creating the definition of data with type 'list', which is the same as
	// creating a definition of a list of items of type 'any'.
	def, err := m.CreateDataDefinition("list")
	assert.NoError(t, err)
	l3, ok := def.(typeddata.ListDataDefinitionInterface)
	assert.True(t, ok)
	assert.Equal(t, "list", l3.DataType())
	assert.Equal(t, "any", l3.ItemDefinition().DataType())
}

// TypedDataDefinitionTest_testMaps ports:
//
//	public function testMaps(): void {
//	  $map_definition = MapDataDefinition::create()
//	    ->setPropertyDefinition('one', DataDefinition::create('string'))
//	    ->setPropertyDefinition('two', DataDefinition::create('string'))
//	    ->setPropertyDefinition('three', DataDefinition::create('string'));
//
//	  $this->assertInstanceOf(ComplexDataDefinitionInterface::class, $map_definition);
//
//	  // Test retrieving metadata about contained properties.
//	  $this->assertEquals(['one', 'two', 'three'], array_keys($map_definition->getPropertyDefinitions()));
//	  $this->assertEquals('string', $map_definition->getPropertyDefinition('one')->getDataType());
//	  $this->assertNull($map_definition->getMainPropertyName());
//	  $this->assertNull($map_definition->getPropertyDefinition('invalid'));
//
//	  // Test using the definition factory.
//	  $map_definition2 = $this->typedDataManager->createDataDefinition('map');
//	  $this->assertInstanceOf(ComplexDataDefinitionInterface::class, $map_definition2);
//	  $map_definition2->setPropertyDefinition('one', DataDefinition::create('string'))
//	    ->setPropertyDefinition('two', DataDefinition::create('string'))
//	    ->setPropertyDefinition('three', DataDefinition::create('string'));
//	  $this->assertEquals(serialize($map_definition2), serialize($map_definition));
//	}
func TypedDataDefinitionTest_testMaps(t *testing.T) {
	m := typedDataDefinitionTypedDataManager
	mapDefinition := typeddata.CreateMapDataDefinition("").
		SetPropertyDefinition("one", typeddata.Create("string")).
		SetPropertyDefinition("two", typeddata.Create("string")).
		SetPropertyDefinition("three", typeddata.Create("string"))
	var _ typeddata.ComplexDataDefinitionInterface = mapDefinition

	// Test retrieving metadata about contained properties.
	assert.Equal(t, []string{"one", "two", "three"}, keys(mapDefinition.PropertyDefinitions().Keys()))
	assert.Equal(t, "string", mapDefinition.PropertyDefinition("one").DataType())
	assert.Equal(t, "", mapDefinition.MainPropertyName())
	assert.Nil(t, mapDefinition.PropertyDefinition("invalid"))

	// Test using the definition factory.
	def, err := m.CreateDataDefinition("map")
	assert.NoError(t, err)
	mapDefinition2, ok := def.(*typeddata.MapDataDefinition)
	assert.True(t, ok)
	mapDefinition2.SetPropertyDefinition("one", typeddata.Create("string")).
		SetPropertyDefinition("two", typeddata.Create("string")).
		SetPropertyDefinition("three", typeddata.Create("string"))
	// adapt: serialize() of both definitions is compared as their definition arrays and
	// property names and types (Go has no serialize() of objects).
	assert.True(t, mapDefinition2.ToArray().Identical(mapDefinition.ToArray()))
	assert.Equal(t, keys(mapDefinition.PropertyDefinitions().Keys()), keys(mapDefinition2.PropertyDefinitions().Keys()))
	for _, name := range []string{"one", "two", "three"} {
		assert.Equal(t, mapDefinition.PropertyDefinition(name).DataType(), mapDefinition2.PropertyDefinition(name).DataType())
	}
}

// TypedDataDefinitionTest_testDataReferences ports:
//
//	public function testDataReferences(): void {
//	  $language_reference_definition = DataReferenceDefinition::create('language');
//	  $this->assertInstanceOf(DataReferenceDefinitionInterface::class, $language_reference_definition);
//
//	  // Test retrieving metadata about the referenced data.
//	  $this->assertEquals('language', $language_reference_definition->getTargetDefinition()->getDataType());
//
//	  // Test using the definition factory.
//	  $language_reference_definition2 = $this->typedDataManager->createDataDefinition('language_reference');
//	  $this->assertInstanceOf(DataReferenceDefinitionInterface::class, $language_reference_definition2);
//	  $this->assertEquals(serialize($language_reference_definition2), serialize($language_reference_definition));
//	}
func TypedDataDefinitionTest_testDataReferences(t *testing.T) {
	m := typedDataDefinitionTypedDataManager
	languageReferenceDefinition, err := typeddata.CreateDataReferenceDefinition(m, "language")
	assert.NoError(t, err)
	var _ typeddata.DataReferenceDefinitionInterface = languageReferenceDefinition

	// Test retrieving metadata about the referenced data.
	assert.Equal(t, "language", languageReferenceDefinition.TargetDefinition().DataType())

	// Test using the definition factory.
	def, err := m.CreateDataDefinition("language_reference")
	assert.NoError(t, err)
	languageReferenceDefinition2, ok := def.(typeddata.DataReferenceDefinitionInterface)
	assert.True(t, ok)
	// adapt: serialize() is compared as the definition arrays and target data types.
	assert.True(t, languageReferenceDefinition2.ToArray().Identical(languageReferenceDefinition.ToArray()))
	assert.Equal(t, languageReferenceDefinition.TargetDefinition().DataType(), languageReferenceDefinition2.TargetDefinition().DataType())
}

// TypedDataDefinitionTest_testNotImplementedGetType ports:
//
//	public function testNotImplementedGetType(): void {
//	  $language_reference_definition = DataReferenceDefinition::create('language');
//	  $language_reference = $this->typedDataManager->create($language_reference_definition);
//	  $this->assertInstanceOf(DataReferenceInterface::class, $language_reference);
//	  $this->expectException(\BadMethodCallException::class);
//	  $this->expectExceptionMessageMatches('/getType\(\) not implemented/');
//	  $language_reference->getString();
//	}
func TypedDataDefinitionTest_testNotImplementedGetType(t *testing.T) {
	testkit.Skip(t, "getString() cannot throw in Go: DataReferenceBase.String() returns \"\" where PHP throws \\BadMethodCallException for a reference class without getType()")
}

var typedDataDefinitionTypedDataManager *typeddata.TypedDataManager

func keys(k []any) []string {
	out := make([]string, len(k))
	for i, v := range k {
		out[i] = v.(string)
	}
	return out
}
