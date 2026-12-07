// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Field/Entity/BaseFieldOverrideTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	corefield "github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	fieldentity "github.com/Rational-Boxes/GoPal/go-implentation/core/field/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"strings"
	"testing"
)

// BaseFieldOverrideTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->installEntitySchema('base_field_override');
//	}
func BaseFieldOverrideTest_setUp(t *testing.T) {
	KernelTestBase_setUp(t)
	// adapt: base_field_override is a config entity type; installEntitySchema() creates no
	// table for it, so there is nothing to install.
}

// BaseFieldOverrideTest_testGetClass ports:
//
//	#[DataProvider('getClassTestCases')]
//	public function testGetClass($field_type, $base_field_class, $expected_override_class): void {
//	  $base_field = BaseFieldDefinition::create($field_type)
//	    ->setName('Test Field')
//	    ->setTargetEntityTypeId('entity_test');
//	  if ($base_field_class) {
//	    $base_field->setClass($base_field_class);
//	  }
//	  $override = BaseFieldOverride::createFromBaseFieldDefinition($base_field, 'test_bundle');
//	  $this->assertEquals($expected_override_class, ltrim($override->getClass(), '\\'));
//	}
func BaseFieldOverrideTest_testGetClass(t *testing.T, a testkit.Args) {
	fieldType, _ := a[0].(string)
	baseField := corefield.CreateBaseFieldDefinition(k.FieldTypes, fieldType).
		SetName("Test Field").
		SetTargetEntityTypeID("entity_test")
	if class, ok := a[1].(string); ok && class != "" {
		baseField.SetClass(class)
	}
	override := must(fieldentity.CreateFromBaseFieldDefinition(k.Ctx, k.EntityTypes, baseField, "test_bundle"))
	assert.Equal(t, a[2].(string), strings.TrimLeft(override.Class(), `\`))
}

// BaseFieldOverrideTest_testDefaultValueCallback ports:
//
//	public function testDefaultValueCallback(): void {
//	  $base_field = BaseFieldDefinition::create('entity_reference')
//	    ->setName('Test Field')
//	    ->setTargetEntityTypeId('entity_test')
//	    ->setDefaultValueCallback(static::class . '::defaultValueCallbackPrimitive');
//	  $base_field_override = BaseFieldOverride::createFromBaseFieldDefinition($base_field, 'test_bundle');
//	  $entity = EntityTest::create([]);
//
//	  $this->assertEquals([['target_id' => 99]], $base_field->getDefaultValue($entity));
//	  $this->assertEquals([['target_id' => 99]], $base_field_override->getDefaultValue($entity));
//	}
func BaseFieldOverrideTest_testDefaultValueCallback(t *testing.T) {
	baseField := must(corefield.CreateBaseFieldDefinition(k.FieldTypes, "entity_reference").
		SetName("Test Field").
		SetTargetEntityTypeID("entity_test").
		SetDefaultValueCallback(classBaseFieldOverrideTest + "::defaultValueCallbackPrimitive"))
	override := must(fieldentity.CreateFromBaseFieldDefinition(k.Ctx, k.EntityTypes, baseField, "test_bundle"))
	entity := k.Create("entity_test", phparray.New())
	want := phparray.List(phparray.Of("target_id", int64(99)))
	assert.Equal(t, want, must(baseField.DefaultValue(entity)))
	assert.Equal(t, want, must(override.DefaultValue(entity)))
}

// BaseFieldOverrideTest_testInheritedProperties ports:
//
//	public function testInheritedProperties(): void {
//	  $base_field = BaseFieldDefinition::create('string')
//	    ->setName('Test Field')
//	    ->setTargetEntityTypeId('entity_test')
//	    ->setReadOnly(TRUE)
//	    // Ensure that the internal property is inherited from the base field and
//	    // not the parent class.
//	    // @see FieldConfigBase::isInternal
//	    ->setInternal(TRUE)
//	    ->setComputed(FALSE);
//
//	  // Getters of the properties to check.
//	  $methods = [
//	    'getUniqueIdentifier',
//	    'getClass',
//	    'isComputed',
//	    'isReadOnly',
//	    'isInternal',
//	  ];
//
//	  $override = BaseFieldOverride::createFromBaseFieldDefinition($base_field, 'test_bundle');
//	  foreach ($methods as $method) {
//	    $this->assertEquals($base_field->$method(), $override->$method());
//	  }
//	}
func BaseFieldOverrideTest_testInheritedProperties(t *testing.T) {
	baseField := corefield.CreateBaseFieldDefinition(k.FieldTypes, "string").
		SetName("Test Field").
		SetTargetEntityTypeID("entity_test").
		SetReadOnly(true).
		// Ensure that the internal property is inherited from the base field and
		// not the parent class.
		// @see FieldConfigBase::isInternal
		SetInternal(true).
		SetComputed(false)
	override := must(fieldentity.CreateFromBaseFieldDefinition(k.Ctx, k.EntityTypes, baseField, "test_bundle"))
	// Getters of the properties to check.
	assert.Equal(t, baseField.UniqueIdentifier(), override.UniqueIdentifier(), "getUniqueIdentifier")
	assert.Equal(t, baseField.Class(), override.Class(), "getClass")
	assert.Equal(t, baseField.IsComputed(), override.IsComputed(), "isComputed")
	assert.Equal(t, baseField.IsReadOnly(), override.IsReadOnly(), "isReadOnly")
	assert.Equal(t, baseField.IsInternal(), override.IsInternal(), "isInternal")
}

// classBaseFieldOverrideTest is static::class.
const classBaseFieldOverrideTest = `Drupal\KernelTests\Core\Field\Entity\BaseFieldOverrideTest`

// BaseFieldOverrideTest_defaultValueCallbackPrimitive is defaultValueCallbackPrimitive():
// a default value callback returning a primitive value.
func BaseFieldOverrideTest_defaultValueCallbackPrimitive(corefield.FieldableEntity, corefield.FieldDefinitionInterface) any {
	return int64(99)
}

func init() {
	corefield.RegisterCallback(classBaseFieldOverrideTest+"::defaultValueCallbackPrimitive", BaseFieldOverrideTest_defaultValueCallbackPrimitive)
}
