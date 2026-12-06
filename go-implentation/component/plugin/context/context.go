package context

// Importers alias this package (plugincontext) to keep the standard library's context.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.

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
func (c *Context) Value() (any, error) { return nil, nil }

// HasValue is hasContextValue(): a value or a default that is not nil.
func (c *Context) HasValue() bool { return false }

// Definition is getContextDefinition().
func (c *Context) Definition() Definition { return c.definition }
