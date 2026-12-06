// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Uuid/UuidTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package uuid_test

import (
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/uuid"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UuidTest_testGenerateUuid ports:
//
//	#[DataProvider('providerUuidInstances')]
//	public function testGenerateUuid(UuidInterface $instance): void {
//	  $this->assertTrue(Uuid::isValid($instance->generate()), sprintf('UUID generation for %s works.', get_class($instance)));
//	}
func UuidTest_testGenerateUuid(t *testing.T, a testkit.Args) {
	instance := a.Get(0, nil).(uuid.Generator)
	assert.True(t, uuid.IsValid(instance.Generate()), fmt.Sprintf("UUID generation for %T works.", instance))
}

// UuidTest_testUuidIsUnique ports:
//
//	#[DataProvider('providerUuidInstances')]
//	public function testUuidIsUnique(UuidInterface $instance): void {
//	  $this->assertNotEquals($instance->generate(), $instance->generate(), sprintf('Same UUID was not generated twice with %s.', get_class($instance)));
//	}
func UuidTest_testUuidIsUnique(t *testing.T, a testkit.Args) {
	instance := a.Get(0, nil).(uuid.Generator)
	assert.NotEqual(t, instance.Generate(), instance.Generate(), fmt.Sprintf("Same UUID was not generated twice with %T.", instance))
}

// UuidTest_testValidation ports:
//
//	#[DataProvider('providerTestValidation')]
//	public function testValidation($uuid, $is_valid, $message): void {
//	  $this->assertSame($is_valid, Uuid::isValid($uuid), $message);
//	}
func UuidTest_testValidation(t *testing.T, a testkit.Args) {
	value, isValid, message := a.Str(0), a.Bool(1), a.Str(2)
	assert.Same(t, isValid, uuid.IsValid(value), message)
}

// UuidTest_providerUuidInstances_manual ports the data provider:
//
//	public static function providerUuidInstances(): array {
//
//	  $instances = [];
//	  $instances[][] = new Php();
//
//	  // If valid PECL extensions exists add to list.
//	  if (function_exists('uuid_create') && !function_exists('uuid_make')) {
//	    $instances[][] = new Pecl();
//	  }
//
//	  // If we are on Windows add the com implementation as well.
//	  if (function_exists('com_create_guid')) {
//	    $instances[][] = new Com();
//	  }
//
//	  return $instances;
//	}
func UuidTest_providerUuidInstances_manual() []testkit.Case {
	// adapt: PHP adds the Pecl and Com generators when their extensions exist; Gopal has one.
	return []testkit.Case{
		{Name: "#0", Args: testkit.Args{uuid.Random{}}},
	}
}
