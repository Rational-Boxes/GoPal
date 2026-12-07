// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Validation/UniqueFieldConstraintTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"math/rand/v2"
	"strconv"
	"testing"
)

// UniqueFieldConstraintTest_testEntityWithStringId ports:
//
//	public function testEntityWithStringId(): void {
//	  $this->installEntitySchema('entity_test_string_id');
//
//	  EntityTestStringId::create([
//	    'id' => 'foo',
//	    'name' => $this->randomString(),
//	  ])->save();
//
//	  // Reload the entity.
//	  $entity = EntityTestStringId::load('foo');
//
//	  // Check that an existing entity validates when the value is preserved.
//	  $violations = $entity->name->validate();
//	  $this->assertCount(0, $violations);
//
//	  // Create a new entity with a different ID and a different field value.
//	  EntityTestStringId::create([
//	    'id' => 'bar',
//	    'name' => $this->randomString(),
//	  ]);
//
//	  // Check that a new entity with a different field value validates.
//	  $violations = $entity->name->validate();
//	  $this->assertCount(0, $violations);
//	}
func UniqueFieldConstraintTest_testEntityWithStringId(t *testing.T) {
	ek.InstallEntitySchema("entity_test_string_id")

	ek.Save(ek.Create("entity_test_string_id", phparray.Of(
		"id", "foo",
		"name", testkit.RandomString(t, 8),
	)))

	// Reload the entity.
	entity := ek.Load("entity_test_string_id", "foo")

	// Check that an existing entity validates when the value is preserved.
	violations := validateField(t, entity, "name")
	assert.Equal(t, 0, violations.Count())

	// Create a new entity with a different ID and a different field value.
	ek.Create("entity_test_string_id", phparray.Of(
		"id", "bar",
		"name", testkit.RandomString(t, 8),
	))

	// Check that a new entity with a different field value validates.
	violations = validateField(t, entity, "name")
	assert.Equal(t, 0, violations.Count())
}

// UniqueFieldConstraintTest_testEntityWithStringIdWithViolation ports:
//
//	#[DataProvider('providerTestEntityWithStringIdWithViolation')]
//	public function testEntityWithStringIdWithViolation($id): void {
//	  $this->installEntitySchema('entity_test_string_id');
//
//	  $value = $this->randomString();
//
//	  EntityTestStringId::create([
//	    'id' => 'first_entity',
//	    'name' => $value,
//	  ])->save();
//
//	  $entity = EntityTestStringId::create([
//	    'id' => $id,
//	    'name' => $value,
//	  ]);
//	  /** @var \Symfony\Component\Validator\ConstraintViolationList $violations */
//	  $violations = $entity->get('name')->validate();
//
//	  $message = 'A ' . $entity->getEntityType()->getSingularLabel() . ' with Name ' . Html::escape($value) . ' already exists.';
//
//	  // Check that the validation has created the appropriate violation.
//	  $this->assertCount(1, $violations);
//	  $this->assertEquals($message, $violations[0]->getMessage());
//	}
func UniqueFieldConstraintTest_testEntityWithStringIdWithViolation(t *testing.T, a testkit.Args) {
	// The data provider's PHP expressions are evaluated per run.
	id := a[0]
	if p, ok := id.(testkit.PHP); ok {
		switch p.Source {
		case "mt_rand(1, 127)":
			id = int64(1 + rand.IntN(127))
		case "(string) mt_rand(1, 127)":
			id = strconv.Itoa(1 + rand.IntN(127))
		case "Random::machineName()":
			id = testkit.RandomMachineName(t, 8)
		default:
			t.Fatalf("untranslated provider value %s", p.Source)
		}
	}
	ek.InstallEntitySchema("entity_test_string_id")

	value := testkit.RandomString(t, 8)

	ek.Save(ek.Create("entity_test_string_id", phparray.Of(
		"id", "first_entity",
		"name", value,
	)))
	entity := ek.Create("entity_test_string_id", phparray.Of(
		"id", id,
		"name", value,
	))
	violations := validateField(t, entity, "name")
	msg := "A " + phparray.ScalarString(entity.EntityType().SingularLabel()) + " with Name " + utility.Escape(value) + " already exists."

	// Check that the validation has created the appropriate violation.
	if assert.Equal(t, 1, violations.Count()) {
		assert.Equal(t, msg, message(violations.At(0)))
	}
}

// UniqueFieldConstraintTest_testViolationDespiteNoAccess ports:
//
//	public function testViolationDespiteNoAccess(): void {
//	  $this->installEntitySchema('entity_test');
//
//	  // Create and save an entity with a given field value in the field that has
//	  // the unique constraint.
//	  EntityTest::create([
//	    'name' => 'A totally unique entity name',
//	  ])->save();
//
//	  // Prepare a second entity with the same value in the unique field.
//	  $entity = EntityTest::create([
//	    'name' => 'A totally unique entity name',
//	  ]);
//	  /** @var \Symfony\Component\Validator\ConstraintViolationList $violations */
//	  $violations = $entity->get('name')->validate();
//
//	  $message = 'A ' . $entity->getEntityType()->getSingularLabel() . ' with Name A totally unique entity name already exists.';
//
//	  // Check that the validation has created the appropriate violation.
//	  $this->assertCount(1, $violations);
//	  $this->assertEquals($message, $violations[0]->getMessage());
//	}
func UniqueFieldConstraintTest_testViolationDespiteNoAccess(t *testing.T) {
	ek.InstallEntitySchema("entity_test")

	// Create and save an entity with a given field value in the field that has
	// the unique constraint.
	ek.Save(ek.Create("entity_test", phparray.Of(
		"name", "A totally unique entity name",
	)))

	// Prepare a second entity with the same value in the unique field.
	entity := ek.Create("entity_test", phparray.Of(
		"name", "A totally unique entity name",
	))
	violations := validateField(t, entity, "name")
	msg := "A " + phparray.ScalarString(entity.EntityType().SingularLabel()) + " with Name A totally unique entity name already exists."

	// Check that the validation has created the appropriate violation.
	if assert.Equal(t, 1, violations.Count()) {
		assert.Equal(t, msg, message(violations.At(0)))
	}
}

// validateField is $entity->get($field_name)->validate().
func validateField(t *testing.T, e coreentity.ContentEntityInterface, fieldName string) *validation.ConstraintViolationList {
	t.Helper()
	items, err := e.ContentEntity().Get(fieldName)
	if err != nil {
		t.Fatal(err)
	}
	violations, err := items.Validate()
	if err != nil {
		t.Fatal(err)
	}
	return violations
}
