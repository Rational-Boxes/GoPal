// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/TypedData/RecursiveContextualValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/entitytest"
	corefield "github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"testing"
)

// RecursiveContextualValidatorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->installEntitySchema('user');
//	  $this->installEntitySchema('entity_test');
//	}
func RecursiveContextualValidatorTest_setUp(t *testing.T) {
	// adapt: KernelTestBase with the entity_test and user modules is entitytest.NewKernel.
	rcvKernel = entitytest.NewKernel(t)
	rcvKernel.InstallEntitySchema("user", "entity_test")
}

// RecursiveContextualValidatorTest_testRecursiveValidate ports:
//
//	public function testRecursiveValidate(): void {
//	  $entity = EntityTest::create();
//	  $adapter = EntityAdapter::createFromEntity($entity);
//	  // This would trigger the ValidReferenceConstraint due to EntityTest
//	  // defaulting uid to 1, which doesn't exist. Ensure that we don't get a
//	  // violation for that.
//	  $this->assertCount(0, \Drupal::typedDataManager()->getValidator()->validate($adapter, $adapter->getConstraints()));
//	}
func RecursiveContextualValidatorTest_testRecursiveValidate(t *testing.T) {
	entity := rcvKernel.Create("entity_test", phparray.New())
	adapter, err := coreentity.CreateEntityAdapterFromEntity(entity)
	if !assert.NoError(t, err) {
		return
	}
	// This would trigger the ValidReferenceConstraint due to EntityTest
	// defaulting uid to 1, which doesn't exist. Ensure that we don't get a
	// violation for that.
	constraints, err := adapter.Constraints()
	if !assert.NoError(t, err) {
		return
	}
	violations, err := rcvKernel.TypedData.Validator().Validate(adapter, constraints, nil)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 0, violations.Count())
}

// RecursiveContextualValidatorTest_testRecursiveViolationPropagation ports:
//
//	public function testRecursiveViolationPropagation(): void {
//	  // We create an entity reference field with a constraint which will
//	  // trigger the validation of the referenced entities. Then we add a
//	  // required field and populate it only on the parent entity, so that
//	  // the child entity fails the validation.
//	  $definitions['field_test'] = BaseFieldDefinition::create('entity_reference')
//	    ->setLabel('Test reference')
//	    ->setSetting('target_type', 'entity_test')
//	    ->addConstraint('TestValidatedReferenceConstraint');
//	  $definitions['string_required'] = BaseFieldDefinition::create('string')
//	    ->setLabel('Required string')
//	    ->setRequired(TRUE);
//	  $this->container->get('state')->set('entity_test.additional_base_field_definitions', $definitions);
//
//	  $this->installEntitySchema('entity_test');
//	  $child = EntityTest::create([
//	    'name' => 'test2',
//	    'user_id' => ['target_id' => 0],
//	  ]);
//	  $parent = EntityTest::create([
//	    'name' => 'test',
//	    'user_id' => ['target_id' => 0],
//	    'string_required' => 'some string',
//	    'field_test' => ['entity' => $child],
//	  ]);
//	  // The child entity should fail the validation and the violation should
//	  // propagate to the parent.
//	  $violations = $parent->validate();
//	  $this->assertCount(1, $violations);
//	  $this->assertEquals('field_test', $violations[0]->getPropertyPath());
//	  $this->assertEquals('Invalid referenced entity.', $violations[0]->getMessage());
//	}
func RecursiveContextualValidatorTest_testRecursiveViolationPropagation(t *testing.T) {
	// We create an entity reference field with a constraint which will
	// trigger the validation of the referenced entities. Then we add a
	// required field and populate it only on the parent entity, so that
	// the child entity fails the validation.
	definitions := phparray.New()
	definitions.Set("field_test", corefield.CreateBaseFieldDefinition(rcvKernel.FieldTypes, "entity_reference").
		SetLabel("Test reference").
		SetSetting("target_type", "entity_test").
		AddConstraint("TestValidatedReferenceConstraint", phparray.New()))
	definitions.Set("string_required", corefield.CreateBaseFieldDefinition(rcvKernel.FieldTypes, "string").
		SetLabel("Required string").
		SetRequired(true))
	// adapt: the entity_test.additional_base_field_definitions state is
	// entitytest.AdditionalBaseFields.
	entitytest.AdditionalBaseFields["entity_test"] = definitions
	t.Cleanup(func() { delete(entitytest.AdditionalBaseFields, "entity_test") })
	rcvKernel.ResetCaches()
	rcvKernel.InstallEntitySchema("entity_test")

	child := rcvKernel.Create("entity_test", phparray.Of(
		"name", "test2",
		"user_id", phparray.Of("target_id", int64(0)),
	))
	parent := rcvKernel.Create("entity_test", phparray.Of(
		"name", "test",
		"user_id", phparray.Of("target_id", int64(0)),
		"string_required", "some string",
		"field_test", phparray.Of("entity", child),
	))

	// The child entity should fail the validation and the violation should
	// propagate to the parent.
	violations, err := parent.ContentEntity().Validate()
	if !assert.NoError(t, err) {
		return
	}
	if !assert.Equal(t, 1, violations.Count()) {
		return
	}
	assert.Equal(t, "field_test", violations.At(0).PropertyPath())
	assert.Equal(t, "Invalid referenced entity.", phparray.ScalarString(violations.At(0).Message()))
}

// rcvKernel is the container of RecursiveContextualValidatorTest.
var rcvKernel *entitytest.Kernel
