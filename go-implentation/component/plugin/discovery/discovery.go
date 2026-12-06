package discovery

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// Interface is DiscoveryInterface. Definitions maps plugin ID to definition.
type Interface interface {
	Definition(pluginID string, exceptionOnInvalid bool) (any, error)
	Definitions() *phparray.Array
	HasDefinition(pluginID string) bool
}

// DoGetDefinition is DiscoveryTrait::doGetDefinition(): the definition, nil when missing
// and exceptionOnInvalid is false, otherwise an error wrapping exception.ErrPluginNotFound
// that lists the valid IDs.
func DoGetDefinition(definitions *phparray.Array, pluginID string, exceptionOnInvalid bool) (any, error) {
	return nil, nil
}

// Trait is DiscoveryTrait. PHP's abstract getDefinitions() is the Defs function.
type Trait struct {
	Defs func() *phparray.Array
}

// Definitions calls Defs.
func (t *Trait) Definitions() *phparray.Array { return nil }

// Definition is getDefinition().
func (t *Trait) Definition(pluginID string, exceptionOnInvalid bool) (any, error) { return nil, nil }

// HasDefinition is hasDefinition(): whether the definition is truthy (PHP (bool) cast).
func (t *Trait) HasDefinition(pluginID string) bool { return false }

// CachedTrait is DiscoveryCachedTrait: Definition reads Cached, filling it from Defs once
// when it is nil (PHP's getDefinitions() sets $this->definitions as a side effect).
type CachedTrait struct {
	Trait
	Cached *phparray.Array
}

// Definition is DiscoveryCachedTrait::getDefinition().
func (t *CachedTrait) Definition(pluginID string, exceptionOnInvalid bool) (any, error) {
	return nil, nil
}

// StaticDecorator is StaticDiscoveryDecorator: static definitions (StaticDiscovery) merged
// with the decorated discovery's, after calling Register when it is set. PHP also forwards
// unknown methods to the decorated object with __call; Go callers use Decorated.
type StaticDecorator struct {
	Decorated   Interface
	Register    func()
	definitions *phparray.Array
}

// NewStaticDecorator is `new StaticDiscoveryDecorator($decorated, $registerDefinitions)`.
func NewStaticDecorator(decorated Interface, register func()) *StaticDecorator {
	return &StaticDecorator{Decorated: decorated, Register: register}
}

// Definition is getDefinition().
func (d *StaticDecorator) Definition(pluginID string, exceptionOnInvalid bool) (any, error) {
	return nil, nil
}

// Definitions is getDefinitions().
func (d *StaticDecorator) Definitions() *phparray.Array { return nil }

// HasDefinition is hasDefinition().
func (d *StaticDecorator) HasDefinition(pluginID string) bool { return false }

// SetDefinition is StaticDiscovery::setDefinition().
func (d *StaticDecorator) SetDefinition(pluginID string, definition any) {}

// DeleteDefinition is StaticDiscovery::deleteDefinition().
func (d *StaticDecorator) DeleteDefinition(pluginID string) {}
