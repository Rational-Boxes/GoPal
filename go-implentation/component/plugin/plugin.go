package plugin

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
)

// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// DerivativeSeparator is PluginBase::DERIVATIVE_SEPARATOR.
const DerivativeSeparator = ":"

// Base is Drupal\Component\Plugin\PluginBase.
type Base struct {
	Configuration *phparray.Array
	ID            string
	PluginDef     any
}

// NewBase is `new PluginBase($configuration, $plugin_id, $plugin_definition)`.
func NewBase(configuration *phparray.Array, pluginID string, definition any) *Base {
	return &Base{Configuration: configuration, ID: pluginID, PluginDef: definition}
}

// PluginID is getPluginId().
func (b *Base) PluginID() string { return "" }

// BaseID is getBaseId(): the part before DerivativeSeparator.
func (b *Base) BaseID() string { return "" }

// DerivativeID is getDerivativeId(): the part after DerivativeSeparator; ok is false (PHP
// NULL) without one.
func (b *Base) DerivativeID() (id string, ok bool) { return "", false }

// Definition is getPluginDefinition().
func (b *Base) Definition() any { return nil }

// Factory is FactoryInterface.
type Factory interface {
	CreateInstance(pluginID string, configuration *phparray.Array) (any, error)
}

// Mapper is MapperInterface.
type Mapper interface {
	GetInstance(options *phparray.Array) (any, error)
}

// ManagerBase is Drupal\Component\Plugin\PluginManagerBase. Fallback is
// FallbackPluginManagerInterface::getFallbackPluginId() for managers that have one. Name is
// the manager's name in errors (PHP uses its class).
type ManagerBase struct {
	discovery.Interface
	Factory  Factory
	Mapper   Mapper
	Fallback func(pluginID string, configuration *phparray.Array) string
	Name     string
}

// CreateInstance is createInstance(): when the factory reports exception.ErrPluginNotFound
// and Fallback is set, the fallback plugin is created instead.
func (m *ManagerBase) CreateInstance(pluginID string, configuration *phparray.Array) (any, error) {
	return nil, nil
}

// GetInstance is getInstance(): without a Mapper it is an error ("<Name> does not support
// this method unless <Name>::$mapper is set.").
func (m *ManagerBase) GetInstance(options *phparray.Array) (any, error) { return nil, nil }
