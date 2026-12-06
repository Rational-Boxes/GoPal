// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Version/ConstraintTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package version_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/version"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// constraintArg builds the Constraint the provider's `new Constraint(…)` describes.
func constraintArg(t *testing.T, v any) *version.Constraint {
	t.Helper()
	n, ok := v.(testkit.New)
	if !ok || n.Class != `Drupal\Component\Version\Constraint` {
		t.Fatalf("argument 0 is %#v, want new Constraint(…)", v)
	}
	return version.NewConstraint(n.Args.Str(0), n.Args.Str(1))
}

// ConstraintTest_testIsCompatible ports:
//
//	#[DataProvider('providerIsCompatible')]
//	public function testIsCompatible(Constraint $version_info, string $current_version, bool $result): void {
//	  $this->assertSame($result, $version_info->isCompatible($current_version));
//	}
func ConstraintTest_testIsCompatible(t *testing.T, a testkit.Args) {
	versionInfo := constraintArg(t, a.Get(0, nil))
	currentVersion, result := a.Str(1), a.Bool(2)
	assert.Same(t, result, versionInfo.IsCompatible(currentVersion))
}
