// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Action/ConfigActionAttributeTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package action_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ConfigActionAttributeTest_testNoLabelNoDeriver ports:
//
//	public function testNoLabelNoDeriver(): void {
//	  $this->expectException(InvalidPluginDefinitionException::class);
//	  $this->expectExceptionMessage("The 'test' config action plugin must have either an admin label or a deriver");
//	  new ConfigAction('test');
//	}
func ConfigActionAttributeTest_testNoLabelNoDeriver(t *testing.T) {
	testkit.TODO(t)
}
