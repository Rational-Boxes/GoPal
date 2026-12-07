package constraint_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// cvContext is the mocked ExecutionContextInterface: getObject() returns object and
// addViolation() calls are counted.
type cvContext struct {
	validation.ExecutionContextInterface
	object     any
	violations int
}

func (c *cvContext) Object() any                       { return c.object }
func (c *cvContext) AddViolation(any, *phparray.Array) { c.violations++ }
