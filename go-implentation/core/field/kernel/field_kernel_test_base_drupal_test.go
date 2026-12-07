// Ported from Drupal 11.4.14 the base class FieldKernelTestBase (core/modules/field/tests/src/Kernel/FieldKernelTestBase.php),
// inherited by core/tests/Drupal/KernelTests/Core/Field/FieldType/PasswordItemTest.php.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/field/fieldtest"
)

// FieldKernelTestBase_setUp is FieldKernelTestBase::setUp(); see fieldtest.NewKernel.
func FieldKernelTestBase_setUp(t *testing.T) {
	k = fieldtest.NewKernel(t)
	// The password service, with the relaxed hashing cost KernelTestBase sets
	// (password.options cost 4).
	k.FieldTypes.Container.(validation.ServiceMap)["password"] = password.PHPPassword{Cost: 4}
}
