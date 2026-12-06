// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/TypeResolverTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// TypeResolverTest_testInvalidType ports:
//
//	#[TestWith(["[foo.%bar.qux]", "`foo.%bar.qux` is not a valid dynamic type expression. Dynamic type expressions must contain at least `%parent`, `%key`, or `%type`.`", ["foo" => "foo"]])]
//	#[TestWith(["[%paren.field_type]", "`%paren.field_type` is not a valid dynamic type expression. Dynamic type expressions must contain at least `%parent`, `%key`, or `%type`."])]
//	#[TestWith(["[something.%type]", "`%type` can only used when immediately preceded by `%parent` in `something.%type`", ["something" => "something"]])]
//	// phpcs:enable
//	public function testInvalidType(string $name, string $message, array $data = []): void {
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage($message);
//	  TypeResolver::resolveDynamicTypeName($name, $data);
//	}
func TypeResolverTest_testInvalidType(t *testing.T) {
	testkit.TODO(t)
}
