package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	_ "github.com/Rational-Boxes/GoPal/go-implentation/core/validation/constraint"
)

// kernelTypedDataManager is $this->container->get('typed_data_manager') of a kernel test
// without modules: the data types and constraints of core's TypedData and Validation
// namespaces. adapt: Gopal has no kernel container; the services are built directly.
func kernelTypedDataManager(t *testing.T) *typeddata.TypedDataManager {
	t.Helper()
	namespaces := []string{`Drupal\Core\TypedData`, `Drupal\Core\Validation`}
	m := typeddata.NewTypedDataManager(namespaces, nil)
	m.SetValidationConstraintManager(validation.NewConstraintManager(namespaces, nil))
	return m
}
