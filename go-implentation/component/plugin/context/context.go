package context

// Importers alias this package (plugincontext) to keep the standard library's context.

import (
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/exception"
)

// Definition is ContextDefinitionInterface (the parts Context uses).
type Definition interface {
	DataType() string
	IsRequired() bool
	DefaultValue() any
}

// Context is Drupal\Component\Plugin\Context\Context.
type Context struct {
	definition Definition
	value      any
}

// New is `new Context($definition, $value)`; value nil means none.
func New(definition Definition, value any) *Context {
	return &Context{definition: definition, value: value}
}

// Value is getContextValue(): the value, else the definition's default; with neither, a
// required context is an error wrapping exception.ErrContext ("The <type> context is
// required and not present.").
func (c *Context) Value() (any, error) {
	// Support optional contexts.
	if c.value == nil {
		definition := c.Definition()
		defaultValue := definition.DefaultValue()
		if defaultValue == nil && definition.IsRequired() {
			return nil, &contextError{fmt.Sprintf("The %s context is required and not present.", definition.DataType())}
		}
		// Keep the default value so that subsequent calls don't look it up again.
		c.value = defaultValue
	}
	return c.value, nil
}

// HasValue is hasContextValue(): a value or a default that is not nil.
func (c *Context) HasValue() bool {
	return c.value != nil || c.Definition().DefaultValue() != nil
}

// Definition is getContextDefinition().
func (c *Context) Definition() Definition { return c.definition }

// contextError is a ContextException with Drupal's message.
type contextError struct{ msg string }

func (e *contextError) Error() string { return e.msg }

// Is matches exception.ErrContext and its base exception.ErrPlugin.
func (e *contextError) Is(target error) bool {
	return target == exception.ErrContext || target == exception.ErrPlugin
}
