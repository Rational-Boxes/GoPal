// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/EntityConstraintViolationListTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// EntityConstraintViolationListTest_testFilterByFields ports:
//
//	public function testFilterByFields(): void {
//	  $account = $this->prophesize('\Drupal\Core\Session\AccountInterface')->reveal();
//	  $entity = $this->setupEntity($account);
//
//	  $constraint_list = $this->setupConstraintListWithoutCompositeConstraint($entity);
//	  $violations = iterator_to_array($constraint_list);
//
//	  $this->assertSame($constraint_list->filterByFields(['name']), $constraint_list);
//	  $this->assertCount(4, $constraint_list);
//	  $this->assertEquals(array_values(iterator_to_array($constraint_list)), [
//	    $violations[2],
//	    $violations[3],
//	    $violations[4],
//	    $violations[5],
//	  ]);
//	}
func EntityConstraintViolationListTest_testFilterByFields(t *testing.T) {
	var account sdk.Account = ecvlAccount{}
	e := ecvlSetupEntity(account)

	constraintList := ecvlSetupConstraintListWithoutCompositeConstraint(e)
	violations := constraintList.Violations()

	assert.True(t, constraintList.FilterByFields([]string{"name"}) == constraintList)
	assert.Equal(t, 4, constraintList.Count())
	assert.Equal(t, []validation.ConstraintViolationInterface{violations[2], violations[3], violations[4], violations[5]}, constraintList.Violations())
}

// EntityConstraintViolationListTest_testFilterByFieldsWithCompositeConstraints ports:
//
//	public function testFilterByFieldsWithCompositeConstraints(): void {
//	  $account = $this->prophesize('\Drupal\Core\Session\AccountInterface')->reveal();
//	  $entity = $this->setupEntity($account);
//
//	  $constraint_list = $this->setupConstraintListWithCompositeConstraint($entity);
//	  $violations = iterator_to_array($constraint_list);
//
//	  $this->assertSame($constraint_list->filterByFields(['name']), $constraint_list);
//	  $this->assertCount(4, $constraint_list);
//	  $this->assertEquals(array_values(iterator_to_array($constraint_list)), [
//	    $violations[2],
//	    $violations[3],
//	    $violations[4],
//	    $violations[5],
//	  ]);
//	}
func EntityConstraintViolationListTest_testFilterByFieldsWithCompositeConstraints(t *testing.T) {
	var account sdk.Account = ecvlAccount{}
	e := ecvlSetupEntity(account)

	constraintList := ecvlSetupConstraintListWithCompositeConstraint(t, e)
	violations := constraintList.Violations()

	assert.True(t, constraintList.FilterByFields([]string{"name"}) == constraintList)
	assert.Equal(t, 4, constraintList.Count())
	assert.Equal(t, []validation.ConstraintViolationInterface{violations[2], violations[3], violations[4], violations[5]}, constraintList.Violations())
}

// EntityConstraintViolationListTest_testFilterByFieldAccess ports:
//
//	public function testFilterByFieldAccess(): void {
//	  $account = $this->prophesize('\Drupal\Core\Session\AccountInterface')->reveal();
//	  $entity = $this->setupEntity($account);
//
//	  $constraint_list = $this->setupConstraintListWithoutCompositeConstraint($entity);
//	  $violations = iterator_to_array($constraint_list);
//
//	  $this->assertSame($constraint_list->filterByFieldAccess($account), $constraint_list);
//	  $this->assertCount(4, $constraint_list);
//	  $this->assertEquals(array_values(iterator_to_array($constraint_list)), [
//	    $violations[2],
//	    $violations[3],
//	    $violations[4],
//	    $violations[5],
//	  ]);
//	}
func EntityConstraintViolationListTest_testFilterByFieldAccess(t *testing.T) {
	var account sdk.Account = ecvlAccount{}
	e := ecvlSetupEntity(account)

	constraintList := ecvlSetupConstraintListWithoutCompositeConstraint(e)
	violations := constraintList.Violations()

	got, err := constraintList.FilterByFieldAccess(context.Background(), account)
	assert.NoError(t, err)
	assert.True(t, got == constraintList)
	assert.Equal(t, 4, constraintList.Count())
	assert.Equal(t, []validation.ConstraintViolationInterface{violations[2], violations[3], violations[4], violations[5]}, constraintList.Violations())
}

// EntityConstraintViolationListTest_testFilterByFieldAccessWithCompositeConstraint ports:
//
//	public function testFilterByFieldAccessWithCompositeConstraint(): void {
//	  $account = $this->prophesize('\Drupal\Core\Session\AccountInterface')->reveal();
//	  $entity = $this->setupEntity($account);
//
//	  $constraint_list = $this->setupConstraintListWithCompositeConstraint($entity);
//	  $violations = iterator_to_array($constraint_list);
//
//	  $this->assertSame($constraint_list->filterByFieldAccess($account), $constraint_list);
//	  $this->assertCount(4, $constraint_list);
//	  $this->assertEquals(array_values(iterator_to_array($constraint_list)), [
//	    $violations[2],
//	    $violations[3],
//	    $violations[4],
//	    $violations[5],
//	  ]);
//	}
func EntityConstraintViolationListTest_testFilterByFieldAccessWithCompositeConstraint(t *testing.T) {
	var account sdk.Account = ecvlAccount{}
	e := ecvlSetupEntity(account)

	constraintList := ecvlSetupConstraintListWithCompositeConstraint(t, e)
	violations := constraintList.Violations()

	got, err := constraintList.FilterByFieldAccess(context.Background(), account)
	assert.NoError(t, err)
	assert.True(t, got == constraintList)
	assert.Equal(t, 4, constraintList.Count())
	assert.Equal(t, []validation.ConstraintViolationInterface{violations[2], violations[3], violations[4], violations[5]}, constraintList.Violations())
}

// EntityConstraintViolationListTest_testFindByCodes ports:
//
//	public function testFindByCodes(): void {
//	  $account = $this->prophesize('\Drupal\Core\Session\AccountInterface')->reveal();
//	  $entity = $this->setupEntity($account);
//
//	  $constraint_list = $this->setupConstraintListWithoutCompositeConstraint($entity);
//	  $violations = iterator_to_array($constraint_list);
//
//	  $codes = ['test-code-violation-name', 'test-code-violation2-name'];
//	  $actual = $constraint_list->findByCodes($codes);
//	  $this->assertCount(2, $actual);
//	  $this->assertEquals(iterator_to_array($actual), [$violations[0], $violations[1]]);
//	}
func EntityConstraintViolationListTest_testFindByCodes(t *testing.T) {
	var account sdk.Account = ecvlAccount{}
	e := ecvlSetupEntity(account)

	constraintList := ecvlSetupConstraintListWithoutCompositeConstraint(e)
	violations := constraintList.Violations()

	codes := []string{"test-code-violation-name", "test-code-violation2-name"}
	actual := constraintList.FindByCodes(codes...)
	assert.Equal(t, 2, actual.Count())
	assert.Equal(t, []validation.ConstraintViolationInterface{violations[0], violations[1]}, actual.Violations())
}

// ecvlAccount is the prophesized AccountInterface.
type ecvlAccount struct{ sdk.Account }

// ecvlItems is a prophesized FieldItemListInterface whose access('edit', $account)
// returns edit.
type ecvlItems struct {
	field.FieldItemListInterface
	account sdk.Account
	edit    bool
}

func (i *ecvlItems) Access(_ context.Context, operation string, account sdk.Account) (bool, error) {
	if operation != "edit" || account != i.account {
		// Prophecy returns NULL for calls without a promise.
		return false, nil
	}
	return i.edit, nil
}

// ecvlEntity is the prophesized FieldableEntityInterface.
type ecvlEntity struct {
	entity.FieldableEntityInterface
	fields map[string]field.FieldItemListInterface
}

func (e *ecvlEntity) HasField(name string) bool {
	_, ok := e.fields[name]
	return ok
}

func (e *ecvlEntity) Get(name string) (field.FieldItemListInterface, error) {
	return e.fields[name], nil
}

// ecvlSetupEntity ports:
//
//	protected function setupEntity(AccountInterface $account): FieldableEntityInterface {
//	  $name_field_item_list = $this->prophesize(FieldItemListInterface::class);
//	  $name_field_item_list->access('edit', $account)
//	    ->willReturn(FALSE);
//
//	  $type_field_item_list = $this->prophesize(FieldItemListInterface::class);
//	  $type_field_item_list->access('edit', $account)
//	    ->willReturn(TRUE);
//
//	  $prophecy = $this->prophesize(FieldableEntityInterface::class);
//	  $prophecy->hasField('name')
//	    ->willReturn(TRUE);
//	  $prophecy->hasField('type')
//	    ->willReturn(TRUE);
//	  $prophecy->get('name')
//	    ->willReturn($name_field_item_list->reveal());
//	  $prophecy->get('type')
//	    ->willReturn($type_field_item_list->reveal());
//
//	  return $prophecy->reveal();
//	}
func ecvlSetupEntity(account sdk.Account) entity.FieldableEntityInterface {
	return &ecvlEntity{fields: map[string]field.FieldItemListInterface{
		"name": &ecvlItems{account: account, edit: false},
		"type": &ecvlItems{account: account, edit: true},
	}}
}

// ecvlSetupConstraintListWithoutCompositeConstraint ports:
//
//	protected function setupConstraintListWithoutCompositeConstraint(FieldableEntityInterface $entity): EntityConstraintViolationList {
//	  $violations = [];
//
//	  // Add two violations to two specific fields.
//	  $violations[] = new ConstraintViolation('test name violation', '', [], '', 'name', 'invalid', NULL, 'test-code-violation-name');
//	  $violations[] = new ConstraintViolation('test name violation2', '', [], '', 'name', 'invalid', NULL, 'test-code-violation2-name');
//
//	  $violations[] = new ConstraintViolation('test type violation', '', [], '', 'type', 'invalid', NULL, 'test-code-violation-type');
//	  $violations[] = new ConstraintViolation('test type violation2', '', [], '', 'type', 'invalid', NULL, 'test-code-violation2-type');
//
//	  // Add two entity level specific violations.
//	  $violations[] = new ConstraintViolation('test entity violation', '', [], '', '', 'invalid');
//	  $violations[] = new ConstraintViolation('test entity violation2', '', [], '', '', 'invalid');
//
//	  return new EntityConstraintViolationList($entity, $violations);
//	}
func ecvlSetupConstraintListWithoutCompositeConstraint(e entity.FieldableEntityInterface) *entity.EntityConstraintViolationList {
	v := func(message, path, code string) any {
		return validation.NewConstraintViolation(message, "", nil, "", path, "invalid", nil, code, nil, nil)
	}
	return entity.NewEntityConstraintViolationList(e,
		// Add two violations to two specific fields.
		v("test name violation", "name", "test-code-violation-name"),
		v("test name violation2", "name", "test-code-violation2-name"),
		v("test type violation", "type", "test-code-violation-type"),
		v("test type violation2", "type", "test-code-violation2-type"),
		// Add two entity level specific violations.
		v("test entity violation", "", ""),
		v("test entity violation2", "", ""),
	)
}

// ecvlSetupConstraintListWithCompositeConstraint ports:
//
//	protected function setupConstraintListWithCompositeConstraint(FieldableEntityInterface $entity): EntityConstraintViolationList {
//	  $violations = [];
//
//	  // Add two violations to two specific fields.
//	  $violations[] = new ConstraintViolation('test name violation', '', [], '', 'name', 'invalid');
//	  $violations[] = new ConstraintViolation('test name violation2', '', [], '', 'name', 'invalid');
//
//	  $violations[] = new ConstraintViolation('test type violation', '', [], '', 'type', 'invalid');
//	  $violations[] = new ConstraintViolation('test type violation2', '', [], '', 'type', 'invalid');
//
//	  // Add two entity level specific violations with a compound constraint.
//	  $composite_constraint = new EntityTestCompositeConstraint();
//	  $violations[] = new ConstraintViolation('test composite violation', '', [], '', '', 'invalid', NULL, NULL, $composite_constraint);
//	  $violations[] = new ConstraintViolation('test composite violation2', '', [], '', '', 'invalid', NULL, NULL, $composite_constraint);
//	  return new EntityConstraintViolationList($entity, $violations);
//	}
func ecvlSetupConstraintListWithCompositeConstraint(t *testing.T, e entity.FieldableEntityInterface) *entity.EntityConstraintViolationList {
	v := func(message, path string, c *validation.Constraint) any {
		return validation.NewConstraintViolation(message, "", nil, "", path, "invalid", nil, "", c, nil)
	}
	// Add two entity level specific violations with a compound constraint.
	compositeConstraint, err := validation.NewConstraint(ecvlEntityTestCompositeConstraint)
	assert.NoError(t, err)
	return entity.NewEntityConstraintViolationList(e,
		// Add two violations to two specific fields.
		v("test name violation", "name", nil),
		v("test name violation2", "name", nil),
		v("test type violation", "type", nil),
		v("test type violation2", "type", nil),
		v("test composite violation", "", compositeConstraint),
		v("test composite violation2", "", compositeConstraint),
	)
}

// ecvlEntityTestCompositeConstraint is entity_test's EntityTestCompositeConstraint, a
// CompositeConstraintBase covering name and type.
const ecvlEntityTestCompositeConstraint = `Drupal\entity_test\Plugin\Validation\Constraint\EntityTestCompositeConstraint`

func init() {
	validation.RegisterConstraintClass(validation.ConstraintClass{
		Name: ecvlEntityTestCompositeConstraint, Parent: validation.ClassConstraintBase,
		Props:          phparray.Of("message", "Multiple fields are validated"),
		Params:         []string{"options", "message", "groups", "payload"},
		NamedArguments: true,
	})
	entity.RegisterCompositeConstraint(ecvlEntityTestCompositeConstraint, func(any) []string {
		return []string{"name", "type"}
	})
}
