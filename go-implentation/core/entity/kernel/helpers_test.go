package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/entitytest"
)

// k is the booted kernel of the running test method (KernelTestBase's container).
var k *entitytest.Kernel

// mulrev is EntityTestMulRev::create($values).
func mulrev(t *testing.T, values *phparray.Array) entity.ContentEntityInterface {
	t.Helper()
	if values == nil {
		values = phparray.New()
	}
	return k.Create("entity_test_mulrev", values)
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
