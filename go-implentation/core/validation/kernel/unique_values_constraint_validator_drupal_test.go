// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Validation/UniqueValuesConstraintValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"math"
	"math/rand/v2"
	"testing"
)

// UniqueValuesConstraintValidatorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->installEntitySchema('user');
//	  $this->setUpCurrentUser();
//	  $this->installEntitySchema('entity_test_unique_constraint');
//	}
func UniqueValuesConstraintValidatorTest_setUp(t *testing.T) {
	// KernelTestBase::setUp() with entity_test, unique_field_constraint_test and user.
	entityClassSetUps["UniqueFieldConstraintTest"](t)
	ek.InstallEntitySchema("user")
	// $this->setUpCurrentUser(). adapt: Gopal's user stand-in is only saved; there is no
	// current_user service to set, and nothing in this test checks access.
	ek.Save(ek.Create("user", phparray.Of("name", testkit.RandomMachineName(t, 8))))
	ek.InstallEntitySchema("entity_test_unique_constraint")
}

// UniqueValuesConstraintValidatorTest_testValidation ports:
//
//	public function testValidation(): void {
//	  // Create entity with two values for the testing field.
//	  $definition = [
//	    'id' => (int) rand(0, getrandmax()),
//	    'user_id' => 0,
//	    'field_test_text' => [
//	      'text1',
//	      'text2',
//	    ],
//	  ];
//	  $entity = EntityTestUniqueConstraint::create($definition);
//	  $violations = $entity->validate();
//	  $this->assertCount(0, $violations);
//	  $entity->save();
//	  $violations = $entity->validate();
//	  $this->assertCount(0, $violations);
//
//	  // Create another entity with two values for the testing field.
//	  $definition = [
//	    'id' => (int) rand(0, getrandmax()),
//	    'user_id' => 0,
//	    'field_test_text' => [
//	      'text3',
//	      'text4',
//	    ],
//	  ];
//	  $entity = EntityTestUniqueConstraint::create($definition);
//	  $violations = $entity->validate();
//	  $this->assertCount(0, $violations);
//	  $entity->save();
//	  $violations = $entity->validate();
//	  $this->assertCount(0, $violations);
//
//	  // Add existing value.
//	  $value = 'text1';
//	  $entity->get('field_test_text')->appendItem($value);
//	  $violations = $entity->validate();
//	  $this->assertCount(1, $violations);
//	  $this->assertEquals('field_test_text.2', $violations[0]->getPropertyPath());
//	  $this->assertEquals(sprintf('A unique field entity with unique_field_test %s already exists.', $value), $violations[0]->getMessage());
//
//	  // Create another entity with two values, but one value is existing.
//	  $definition = [
//	    'id' => (int) rand(0, getrandmax()),
//	    'user_id' => 0,
//	    'field_test_text' => [
//	      'text5',
//	      'text1',
//	    ],
//	  ];
//	  $entity = EntityTestUniqueConstraint::create($definition);
//	  $violations = $entity->validate();
//	  $this->assertCount(1, $violations);
//	  $this->assertEquals('field_test_text.1', $violations[0]->getPropertyPath());
//	  $this->assertEquals(sprintf('A unique field entity with unique_field_test %s already exists.', $definition['field_test_text'][1]), $violations[0]->getMessage());
//
//	}
func UniqueValuesConstraintValidatorTest_testValidation(t *testing.T) {
	// Create entity with two values for the testing field.
	definition := phparray.Of(
		"id", uvRandID(),
		"user_id", int64(0),
		"field_test_text", phparray.List("text1", "text2"),
	)
	entity := uvCreate(t, definition)
	assert.Equal(t, 0, uvValidate(t, entity).Count())
	ek.Save(entity)
	assert.Equal(t, 0, uvValidate(t, entity).Count())

	// Create another entity with two values for the testing field.
	definition = phparray.Of(
		"id", uvRandID(),
		"user_id", int64(0),
		"field_test_text", phparray.List("text3", "text4"),
	)
	entity = uvCreate(t, definition)
	assert.Equal(t, 0, uvValidate(t, entity).Count())
	ek.Save(entity)
	assert.Equal(t, 0, uvValidate(t, entity).Count())

	// Add existing value.
	value := "text1"
	_, err := must(entity.ContentEntity().Get("field_test_text")).AppendItem(value)
	assert.NoError(t, err)
	violations := uvValidate(t, entity)
	if assert.Equal(t, 1, violations.Count()) {
		uvAssertViolation(t, violations, 0, "field_test_text.2", "unique_field_test", value)
	}

	// Create another entity with two values, but one value is existing.
	definition = phparray.Of(
		"id", uvRandID(),
		"user_id", int64(0),
		"field_test_text", phparray.List("text5", "text1"),
	)
	entity = uvCreate(t, definition)
	violations = uvValidate(t, entity)
	if assert.Equal(t, 1, violations.Count()) {
		uvAssertViolation(t, violations, 0, "field_test_text.1", "unique_field_test", "text1")
	}
}

// UniqueValuesConstraintValidatorTest_testValidationReference ports:
//
//	public function testValidationReference(): void {
//
//	  $users = [];
//	  for ($i = 0; $i <= 5; $i++) {
//	    $users[$i] = $this->createUser();
//	  }
//
//	  // Create new entity with two identical references.
//	  $definition = [
//	    'user_id' => 0,
//	    'field_test_reference' => [
//	      $users[0]->id(),
//	      $users[0]->id(),
//	    ],
//	  ];
//	  $entity = EntityTestUniqueConstraint::create($definition);
//	  $violations = $entity->validate();
//	  $this->assertCount(1, $violations);
//	  $this->assertEquals('field_test_reference.1', $violations[0]->getPropertyPath());
//	  $this->assertEquals(sprintf('A unique field entity with unique_reference_test %s already exists.', $definition['field_test_reference'][1]), $violations[0]->getMessage());
//
//	  // Create entity with two references for the testing field.
//	  $definition = [
//	    'user_id' => 0,
//	    'field_test_reference' => [
//	      $users[1]->id(),
//	      $users[2]->id(),
//	    ],
//	  ];
//	  $entity = EntityTestUniqueConstraint::create($definition);
//	  $violations = $entity->validate();
//	  $this->assertCount(0, $violations);
//	  $entity->save();
//	  $violations = $entity->validate();
//	  $this->assertCount(0, $violations);
//
//	  // Create another entity with two references for the testing field.
//	  $definition = [
//	    'user_id' => 0,
//	    'field_test_reference' => [
//	      $users[3]->id(),
//	      $users[4]->id(),
//	    ],
//	  ];
//	  $entity = EntityTestUniqueConstraint::create($definition);
//	  $violations = $entity->validate();
//	  $this->assertCount(0, $violations);
//	  $entity->save();
//	  $violations = $entity->validate();
//	  $this->assertCount(0, $violations);
//
//	  // Create another entity with two references, but one reference is existing.
//	  $definition = [
//	    'user_id' => 0,
//	    'field_test_reference' => [
//	      $users[5]->id(),
//	      $users[1]->id(),
//	    ],
//	  ];
//	  $entity = EntityTestUniqueConstraint::create($definition);
//	  $violations = $entity->validate();
//	  $this->assertCount(1, $violations);
//	  $this->assertEquals('field_test_reference.1', $violations[0]->getPropertyPath());
//	  $this->assertEquals(sprintf('A unique field entity with unique_reference_test %s already exists.', $definition['field_test_reference'][1]), $violations[0]->getMessage());
//
//	}
func UniqueValuesConstraintValidatorTest_testValidationReference(t *testing.T) {
	users := make([]any, 6)
	for i := 0; i <= 5; i++ {
		users[i] = uvCreateUser(t).ID()
	}

	// Create new entity with two identical references.
	entity := uvCreate(t, phparray.Of(
		"user_id", int64(0),
		"field_test_reference", phparray.List(users[0], users[0]),
	))
	violations := uvValidate(t, entity)
	if assert.Equal(t, 1, violations.Count()) {
		uvAssertViolation(t, violations, 0, "field_test_reference.1", "unique_reference_test", users[0])
	}

	// Create entity with two references for the testing field.
	entity = uvCreate(t, phparray.Of(
		"user_id", int64(0),
		"field_test_reference", phparray.List(users[1], users[2]),
	))
	assert.Equal(t, 0, uvValidate(t, entity).Count())
	ek.Save(entity)
	assert.Equal(t, 0, uvValidate(t, entity).Count())

	// Create another entity with two references for the testing field.
	entity = uvCreate(t, phparray.Of(
		"user_id", int64(0),
		"field_test_reference", phparray.List(users[3], users[4]),
	))
	assert.Equal(t, 0, uvValidate(t, entity).Count())
	ek.Save(entity)
	assert.Equal(t, 0, uvValidate(t, entity).Count())

	// Create another entity with two references, but one reference is existing.
	entity = uvCreate(t, phparray.Of(
		"user_id", int64(0),
		"field_test_reference", phparray.List(users[5], users[1]),
	))
	violations = uvValidate(t, entity)
	if assert.Equal(t, 1, violations.Count()) {
		uvAssertViolation(t, violations, 0, "field_test_reference.1", "unique_reference_test", users[1])
	}
}

// UniqueValuesConstraintValidatorTest_testValidationOwn ports:
//
//	public function testValidationOwn(): void {
//	  // Create new entity with two identical values for the testing field.
//	  $definition = [
//	    'user_id' => 0,
//	    'field_test_text' => [
//	      'text0',
//	      'text0',
//	    ],
//	  ];
//	  $entity = EntityTestUniqueConstraint::create($definition);
//	  $violations = $entity->validate();
//	  $this->assertCount(1, $violations);
//	  $this->assertEquals('field_test_text.1', $violations[0]->getPropertyPath());
//	  $this->assertEquals(sprintf('A unique field entity with unique_field_test %s already exists.', $definition['field_test_text'][1]), $violations[0]->getMessage());
//
//	  // Create entity with two different values for the testing field.
//	  $definition = [
//	    'user_id' => 0,
//	    'field_test_text' => [
//	      'text1',
//	      'text2',
//	    ],
//	  ];
//	  $entity = EntityTestUniqueConstraint::create($definition);
//	  $violations = $entity->validate();
//	  $this->assertCount(0, $violations);
//	  $entity->save();
//	  $violations = $entity->validate();
//	  $this->assertCount(0, $violations);
//
//	  // Add existing value.
//	  $entity->get('field_test_text')->appendItem($definition['field_test_text'][0]);
//	  $violations = $entity->validate();
//	  $this->assertCount(1, $violations);
//	  $this->assertEquals('field_test_text.2', $violations[0]->getPropertyPath());
//	  $this->assertEquals(sprintf('A unique field entity with unique_field_test %s already exists.', $definition['field_test_text'][0]), $violations[0]->getMessage());
//
//	}
func UniqueValuesConstraintValidatorTest_testValidationOwn(t *testing.T) {
	// Create new entity with two identical values for the testing field.
	entity := uvCreate(t, phparray.Of(
		"user_id", int64(0),
		"field_test_text", phparray.List("text0", "text0"),
	))
	violations := uvValidate(t, entity)
	if assert.Equal(t, 1, violations.Count()) {
		uvAssertViolation(t, violations, 0, "field_test_text.1", "unique_field_test", "text0")
	}

	// Create entity with two different values for the testing field.
	entity = uvCreate(t, phparray.Of(
		"user_id", int64(0),
		"field_test_text", phparray.List("text1", "text2"),
	))
	assert.Equal(t, 0, uvValidate(t, entity).Count())
	ek.Save(entity)
	assert.Equal(t, 0, uvValidate(t, entity).Count())

	// Add existing value.
	_, err := must(entity.ContentEntity().Get("field_test_text")).AppendItem("text1")
	assert.NoError(t, err)
	violations = uvValidate(t, entity)
	if assert.Equal(t, 1, violations.Count()) {
		uvAssertViolation(t, violations, 0, "field_test_text.2", "unique_field_test", "text1")
	}
}

// UniqueValuesConstraintValidatorTest_testValidationMultiple ports:
//
//	public function testValidationMultiple(): void {
//	  // Create entity with two different values for the testing field.
//	  $definition = [
//	    'user_id' => 0,
//	    'field_test_text' => [
//	      'multi0',
//	      'multi1',
//	    ],
//	  ];
//	  $entity = EntityTestUniqueConstraint::create($definition);
//	  $violations = $entity->validate();
//	  $this->assertCount(0, $violations);
//	  $entity->save();
//	  $violations = $entity->validate();
//	  $this->assertCount(0, $violations);
//
//	  // Create new entity with three identical values in unique field.
//	  $definition = [
//	    'user_id' => 0,
//	    'field_test_text' => [
//	      'multi2',
//	      'multi2',
//	      'multi2',
//	    ],
//	  ];
//	  $entity = EntityTestUniqueConstraint::create($definition);
//	  $violations = $entity->validate();
//	  $this->assertCount(2, $violations);
//	  $this->assertEquals('field_test_text.1', $violations[0]->getPropertyPath());
//	  $this->assertEquals(sprintf('A unique field entity with unique_field_test %s already exists.', $definition['field_test_text'][1]), $violations[0]->getMessage());
//	  $this->assertEquals('field_test_text.2', $violations[1]->getPropertyPath());
//	  $this->assertEquals(sprintf('A unique field entity with unique_field_test %s already exists.', $definition['field_test_text'][2]), $violations[1]->getMessage());
//
//	  // Create new entity with two identical values and one existing value in
//	  // unique field.
//	  $definition = [
//	    'user_id' => 0,
//	    'field_test_text' => [
//	      'multi3',
//	      'multi1',
//	      'multi3',
//	    ],
//	  ];
//	  $entity = EntityTestUniqueConstraint::create($definition);
//	  $violations = $entity->validate();
//	  $this->assertCount(2, $violations);
//	  $this->assertEquals('field_test_text.1', $violations[0]->getPropertyPath());
//	  $this->assertEquals(sprintf('A unique field entity with unique_field_test %s already exists.', $definition['field_test_text'][1]), $violations[0]->getMessage());
//	  $this->assertEquals('field_test_text.2', $violations[1]->getPropertyPath());
//	  $this->assertEquals(sprintf('A unique field entity with unique_field_test %s already exists.', $definition['field_test_text'][2]), $violations[1]->getMessage());
//
//	}
func UniqueValuesConstraintValidatorTest_testValidationMultiple(t *testing.T) {
	// Create entity with two different values for the testing field.
	entity := uvCreate(t, phparray.Of(
		"user_id", int64(0),
		"field_test_text", phparray.List("multi0", "multi1"),
	))
	assert.Equal(t, 0, uvValidate(t, entity).Count())
	ek.Save(entity)
	assert.Equal(t, 0, uvValidate(t, entity).Count())

	// Create new entity with three identical values in unique field.
	entity = uvCreate(t, phparray.Of(
		"user_id", int64(0),
		"field_test_text", phparray.List("multi2", "multi2", "multi2"),
	))
	violations := uvValidate(t, entity)
	if assert.Equal(t, 2, violations.Count()) {
		uvAssertViolation(t, violations, 0, "field_test_text.1", "unique_field_test", "multi2")
		uvAssertViolation(t, violations, 1, "field_test_text.2", "unique_field_test", "multi2")
	}

	// Create new entity with two identical values and one existing value in
	// unique field.
	entity = uvCreate(t, phparray.Of(
		"user_id", int64(0),
		"field_test_text", phparray.List("multi3", "multi1", "multi3"),
	))
	violations = uvValidate(t, entity)
	if assert.Equal(t, 2, violations.Count()) {
		uvAssertViolation(t, violations, 0, "field_test_text.1", "unique_field_test", "multi1")
		uvAssertViolation(t, violations, 1, "field_test_text.2", "unique_field_test", "multi3")
	}
}

// UniqueValuesConstraintValidatorTest_testValidationCaseInsensitive ports:
//
//	public function testValidationCaseInsensitive(): void {
//	  // Create entity with two values for the testing field.
//	  $definition = [
//	    'id' => (int) rand(0, getrandmax()),
//	    'user_id' => 0,
//	    'field_test_text' => [
//	      'text1',
//	      'text2',
//	    ],
//	  ];
//	  $entity = EntityTestUniqueConstraint::create($definition);
//	  $entity->save();
//
//	  // Create another entity with two values for the testing field, one
//	  // identical to other value, but with different capitalization which should
//	  // still trigger a validation error.
//	  $definition = [
//	    'id' => (int) rand(0, getrandmax()),
//	    'user_id' => 0,
//	    'field_test_text' => [
//	      'Text1',
//	      'text3',
//	    ],
//	  ];
//	  $entity = EntityTestUniqueConstraint::create($definition);
//	  $violations = $entity->validate();
//	  $this->assertCount(1, $violations);
//	  $this->assertEquals('field_test_text.0', $violations[0]->getPropertyPath());
//	}
func UniqueValuesConstraintValidatorTest_testValidationCaseInsensitive(t *testing.T) {
	// Create entity with two values for the testing field.
	entity := uvCreate(t, phparray.Of(
		"id", uvRandID(),
		"user_id", int64(0),
		"field_test_text", phparray.List("text1", "text2"),
	))
	ek.Save(entity)

	// Create another entity with two values for the testing field, one
	// identical to other value, but with different capitalization which should
	// still trigger a validation error.
	entity = uvCreate(t, phparray.Of(
		"id", uvRandID(),
		"user_id", int64(0),
		"field_test_text", phparray.List("Text1", "text3"),
	))
	violations := uvValidate(t, entity)
	if assert.Equal(t, 1, violations.Count()) {
		assert.Equal(t, "field_test_text.0", violations.At(0).PropertyPath())
	}
}

// uvRandID is (int) rand(0, getrandmax()).
func uvRandID() int64 { return rand.Int64N(math.MaxInt32 + 1) }

// uvCreate is EntityTestUniqueConstraint::create($definition).
func uvCreate(t *testing.T, definition *phparray.Array) coreentity.ContentEntityInterface {
	t.Helper()
	return ek.Create("entity_test_unique_constraint", definition)
}

// uvValidate is $entity->validate().
func uvValidate(t *testing.T, e coreentity.ContentEntityInterface) *coreentity.EntityConstraintViolationList {
	t.Helper()
	violations, err := e.ContentEntity().Validate()
	if err != nil {
		t.Fatal(err)
	}
	return violations
}

// uvAssertViolation checks the property path and the message
// (sprintf('A unique field entity with %s %s already exists.', $label, $value)) of
// $violations[$i].
func uvAssertViolation(t *testing.T, violations *coreentity.EntityConstraintViolationList, i int, path, label string, value any) {
	t.Helper()
	v := violations.At(i)
	assert.Equal(t, path, v.PropertyPath())
	assert.Equal(t, "A unique field entity with "+label+" "+phparray.ScalarString(value)+" already exists.", message(v))
}

// uvCreateUser is UserCreationTrait::createUser(). adapt: Gopal's user stand-in has only a
// name; no mail, password, status or role is set.
func uvCreateUser(t *testing.T) coreentity.ContentEntityInterface {
	t.Helper()
	u := ek.Create("user", phparray.Of("name", testkit.RandomMachineName(t, 8)))
	ek.Save(u)
	return u
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
