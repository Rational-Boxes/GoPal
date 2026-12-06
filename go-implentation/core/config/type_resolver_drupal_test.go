// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/TypeResolverTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"errors"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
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
	// The #[TestWith] data sets.
	cases := []struct {
		name, message string
		data          *phparray.Array
	}{
		{"[foo.%bar.qux]", "`foo.%bar.qux` is not a valid dynamic type expression. Dynamic type expressions must contain at least `%parent`, `%key`, or `%type`.`", phparray.Of("foo", "foo")},
		{"[%paren.field_type]", "`%paren.field_type` is not a valid dynamic type expression. Dynamic type expressions must contain at least `%parent`, `%key`, or `%type`.", phparray.New()},
		{"[something.%type]", "`%type` can only used when immediately preceded by `%parent` in `something.%type`", phparray.Of("something", "something")},
	}
	for _, c := range cases {
		_, err := schema.ResolveDynamicTypeName(c.name, c.data)
		var logic *schema.ErrInvalidExpression
		assert.True(t, errors.As(err, &logic), c.name)
		assert.ErrorContains(t, err, c.message)
	}
}
