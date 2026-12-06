// Package exception is Drupal\Component\Plugin\Exception: the plugin system's errors.
package exception

import "errors"

var (
	// ErrPlugin is PluginException, the base of the others.
	ErrPlugin = errors.New("plugin error")
	// ErrPluginNotFound is PluginNotFoundException.
	ErrPluginNotFound = errors.New("plugin not found")
	// ErrContext is ContextException.
	ErrContext = errors.New("plugin context error")
)

// ErrInvalidPluginDefinition is InvalidPluginDefinitionException.
var ErrInvalidPluginDefinition = errors.New("invalid plugin definition")

// InvalidPluginDefinitionError is an InvalidPluginDefinitionException: the plugin whose
// definition is wrong, and Drupal's message. It matches ErrInvalidPluginDefinition and
// ErrPlugin with errors.Is.
type InvalidPluginDefinitionError struct {
	PluginID string
	Message  string
}

func (e *InvalidPluginDefinitionError) Error() string { return e.Message }

// Is reports whether target is ErrInvalidPluginDefinition or ErrPlugin.
func (e *InvalidPluginDefinitionError) Is(target error) bool {
	return target == ErrInvalidPluginDefinition || target == ErrPlugin
}
