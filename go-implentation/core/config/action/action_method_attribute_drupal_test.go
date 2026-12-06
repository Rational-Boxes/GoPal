// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Action/ActionMethodAttributeTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package action_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/exception"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/action"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ActionMethodAttributeTest_testInvalidFunctionName ports:
//
//	public function testInvalidFunctionName(): void {
//	  $name = "hello Goodbye";
//	  $this->expectException(InvalidPluginDefinitionException::class);
//	  $this->expectExceptionMessage("'$name' is not a valid PHP function name.");
//	  new ActionMethod(name: $name);
//	}
func ActionMethodAttributeTest_testInvalidFunctionName(t *testing.T) {
	name := "hello Goodbye"
	err := action.ActionMethod{Name: name}.Validate()
	assert.ErrorIs(t, err, exception.ErrInvalidPluginDefinition)
	assert.ErrorContains(t, err, "'"+name+"' is not a valid PHP function name.")
}
