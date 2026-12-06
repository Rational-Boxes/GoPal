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
