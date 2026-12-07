// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Field/FieldType/PasswordItemTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"strings"
	"testing"
)

// PasswordItemTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->fieldStorage = FieldStorageConfig::create([
//	    'field_name' => 'test_field',
//	    'entity_type' => 'entity_test',
//	    'type' => 'password',
//	  ]);
//	  $this->fieldStorage->save();
//
//	  $this->field = FieldConfig::create([
//	    'field_storage' => $this->fieldStorage,
//	    'bundle' => 'entity_test',
//	    'required' => TRUE,
//	  ]);
//	  $this->field->save();
//	}
func PasswordItemTest_setUp(t *testing.T) {
	FieldKernelTestBase_setUp(t)
	fieldStorage := k.CreateFieldStorage(phparray.Of(
		"field_name", "test_field",
		"entity_type", "entity_test",
		"type", "password",
	))
	k.SaveConfig(fieldStorage)
	f := k.CreateField(phparray.Of(
		"field_storage", fieldStorage,
		"bundle", "entity_test",
		"required", true,
	))
	k.SaveConfig(f)
}

// PasswordItemTest_testPreSavePreHashed ports:
//
//	public function testPreSavePreHashed(): void {
//	  $entity = EntityTest::create([
//	    'name' => $this->randomString(),
//	  ]);
//	  $entity->test_field = 'this_is_not_a_real_hash';
//	  $entity->test_field->pre_hashed = TRUE;
//
//	  $entity->save();
//	  $this->assertSame('this_is_not_a_real_hash', $entity->test_field->value);
//	  $this->assertFalse($entity->test_field->pre_hashed);
//	}
func PasswordItemTest_testPreSavePreHashed(t *testing.T) {
	entity := k.Create("entity_test", phparray.Of("name", testkit.RandomString(t, 8)))
	setField(t, entity, "this_is_not_a_real_hash")
	assert.NoError(t, must(entity.ContentEntity().Get("test_field")).SetProperty("pre_hashed", true))
	k.Save(entity)
	assert.Same(t, "this_is_not_a_real_hash", entity.ContentEntity().FieldValue("test_field", "value"))
	assert.False(t, entity.ContentEntity().FieldValue("test_field", "pre_hashed").(bool))
}

// PasswordItemTest_testPreSaveNewNull ports:
//
//	public function testPreSaveNewNull(): void {
//	  $entity = EntityTest::create([
//	    'name' => $this->randomString(),
//	  ]);
//	  $entity->test_field = NULL;
//
//	  $entity->save();
//	  $this->assertNull($entity->test_field->value);
//	}
func PasswordItemTest_testPreSaveNewNull(t *testing.T) {
	entity := k.Create("entity_test", phparray.Of("name", testkit.RandomString(t, 8)))
	setField(t, entity, nil)
	k.Save(entity)
	assert.Nil(t, entity.ContentEntity().FieldValue("test_field", "value"))
}

// PasswordItemTest_testPreSaveNewEmptyString ports:
//
//	public function testPreSaveNewEmptyString(): void {
//	  $entity = EntityTest::create([
//	    'name' => $this->randomString(),
//	  ]);
//	  $entity->test_field = '';
//
//	  $entity->save();
//
//	  // The string starts with the portable password string and is a hash of an
//	  // empty string.
//	  $this->assertStringStartsWith('$2y$', $entity->test_field->value);
//	  $this->assertTrue($this->container->get('password')->check('', $entity->test_field->value));
//	}
func PasswordItemTest_testPreSaveNewEmptyString(t *testing.T) {
	entity := k.Create("entity_test", phparray.Of("name", testkit.RandomString(t, 8)))
	setField(t, entity, "")
	k.Save(entity)
	// The string starts with the portable password string and is a hash of an
	// empty string.
	value := phparray.ScalarString(entity.ContentEntity().FieldValue("test_field", "value"))
	assert.True(t, strings.HasPrefix(value, "$2y$"), value)
	assert.True(t, passwordService().Check("", value))
}

// PasswordItemTest_testPreSaveNewMultipleSpacesString ports:
//
//	public function testPreSaveNewMultipleSpacesString(): void {
//	  $entity = EntityTest::create([
//	    'name' => $this->randomString(),
//	  ]);
//	  $entity->test_field = '       ';
//
//	  $entity->save();
//
//	  // The string starts with the portable password string and is a hash of an
//	  // empty string.
//	  $this->assertStringStartsWith('$2y$', $entity->test_field->value);
//	  $this->assertTrue($this->container->get('password')->check('', $entity->test_field->value));
//	}
func PasswordItemTest_testPreSaveNewMultipleSpacesString(t *testing.T) {
	entity := k.Create("entity_test", phparray.Of("name", testkit.RandomString(t, 8)))
	setField(t, entity, "       ")
	k.Save(entity)
	// The string starts with the portable password string and is a hash of an
	// empty string.
	value := phparray.ScalarString(entity.ContentEntity().FieldValue("test_field", "value"))
	assert.True(t, strings.HasPrefix(value, "$2y$"), value)
	assert.True(t, passwordService().Check("", value))
}

// PasswordItemTest_testPreSaveExistingNull ports:
//
//	public function testPreSaveExistingNull(): void {
//	  $entity = EntityTest::create();
//	  $entity->test_field = $this->randomString();
//	  $entity->save();
//
//	  $this->assertNotNull($entity->test_field->value);
//
//	  $entity->test_field = NULL;
//	  $entity->save();
//
//	  $this->assertNull($entity->test_field->value);
//	}
func PasswordItemTest_testPreSaveExistingNull(t *testing.T) {
	entity := k.Create("entity_test", phparray.New())
	setField(t, entity, testkit.RandomString(t, 8))
	k.Save(entity)
	assert.True(t, entity.ContentEntity().FieldValue("test_field", "value") != nil)

	setField(t, entity, nil)
	k.Save(entity)
	assert.Nil(t, entity.ContentEntity().FieldValue("test_field", "value"))
}

// PasswordItemTest_testPreSaveExistingEmptyString ports:
//
//	public function testPreSaveExistingEmptyString(): void {
//	  $entity = EntityTest::create();
//	  $entity->test_field = $this->randomString();
//	  $entity->save();
//
//	  $hashed_password = $entity->test_field->value;
//
//	  $entity->test_field = '';
//	  $entity->save();
//
//	  $this->assertSame($hashed_password, $entity->test_field->value);
//	}
func PasswordItemTest_testPreSaveExistingEmptyString(t *testing.T) {
	entity := k.Create("entity_test", phparray.New())
	setField(t, entity, testkit.RandomString(t, 8))
	k.Save(entity)
	hashedPassword := entity.ContentEntity().FieldValue("test_field", "value")

	setField(t, entity, "")
	k.Save(entity)
	assert.Same(t, hashedPassword, entity.ContentEntity().FieldValue("test_field", "value"))
}

// PasswordItemTest_testPreSaveExistingMultipleSpacesString ports:
//
//	public function testPreSaveExistingMultipleSpacesString(): void {
//	  $entity = EntityTest::create();
//	  $entity->test_field = $this->randomString();
//	  $entity->save();
//
//	  $entity->test_field = '     ';
//	  $entity->save();
//
//	  // @todo Fix this bug in https://www.drupal.org/project/drupal/issues/3238399.
//	  $this->assertSame('     ', $entity->test_field->value);
//	}
func PasswordItemTest_testPreSaveExistingMultipleSpacesString(t *testing.T) {
	entity := k.Create("entity_test", phparray.New())
	setField(t, entity, testkit.RandomString(t, 8))
	k.Save(entity)

	setField(t, entity, "     ")
	k.Save(entity)
	// @todo Fix this bug in https://www.drupal.org/project/drupal/issues/3238399.
	assert.Same(t, "     ", entity.ContentEntity().FieldValue("test_field", "value"))
}

// PasswordItemTest_testPreSaveExceptionNew ports:
//
//	public function testPreSaveExceptionNew(): void {
//	  $entity = EntityTest::create();
//	  $entity->test_field = str_repeat('a', PasswordInterface::PASSWORD_MAX_LENGTH + 1);
//	  $this->expectException(EntityStorageException::class);
//	  $this->expectExceptionMessage('Failed to hash the Test entity password.');
//	  $entity->save();
//	}
func PasswordItemTest_testPreSaveExceptionNew(t *testing.T) {
	entity := k.Create("entity_test", phparray.New())
	setField(t, entity, strings.Repeat("a", password.MaxLength+1))
	_, err := k.Storage("entity_test").Save(k.Ctx, entity)
	assert.ErrorIs(t, err, coreentity.ErrEntityStorage)
	assert.ErrorContains(t, err, "Failed to hash the Test entity password.")
}

// PasswordItemTest_testPreSaveExceptionExisting ports:
//
//	public function testPreSaveExceptionExisting(): void {
//	  $entity = EntityTest::create();
//	  $entity->test_field = 'will_be_hashed';
//	  $entity->save();
//
//	  $this->assertNotEquals('will_be_hashed', $entity->test_field->value);
//
//	  $this->expectException(EntityStorageException::class);
//	  $this->expectExceptionMessage('Failed to hash the Test entity password.');
//	  $entity->test_field = str_repeat('a', PasswordInterface::PASSWORD_MAX_LENGTH + 1);
//	  $entity->save();
//	}
func PasswordItemTest_testPreSaveExceptionExisting(t *testing.T) {
	entity := k.Create("entity_test", phparray.New())
	setField(t, entity, "will_be_hashed")
	k.Save(entity)
	assert.NotEqual[any](t, "will_be_hashed", entity.ContentEntity().FieldValue("test_field", "value"))

	setField(t, entity, strings.Repeat("a", password.MaxLength+1))
	_, err := k.Storage("entity_test").Save(k.Ctx, entity)
	assert.ErrorIs(t, err, coreentity.ErrEntityStorage)
	assert.ErrorContains(t, err, "Failed to hash the Test entity password.")
}

// setField is `$entity->test_field = $value`.
func setField(t *testing.T, e coreentity.ContentEntityInterface, value any) {
	t.Helper()
	if err := e.ContentEntity().SetFieldValue("test_field", value); err != nil {
		t.Fatal(err)
	}
}

// passwordService is $this->container->get('password').
func passwordService() password.Hasher {
	return k.FieldTypes.Container.Service("password").(password.Hasher)
}
