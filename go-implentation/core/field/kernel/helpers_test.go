package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/field/fieldtest"
)

// k is the booted kernel of the running test method (the test's $this->container).
var k *fieldtest.Kernel

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
