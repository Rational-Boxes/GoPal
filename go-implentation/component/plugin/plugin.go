package plugin

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/exception"
)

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
func (b *Base) PluginID() string { return b.ID }

// BaseID is getBaseId(): the part before DerivativeSeparator.
func (b *Base) BaseID() string {
	id := b.PluginID()
	// strpos() is falsy for a separator at position 0, which therefore does not split.
	if i := strings.Index(id, DerivativeSeparator); i > 0 {
		return id[:i]
	}
	return id
}

// DerivativeID is getDerivativeId(): the part after DerivativeSeparator; ok is false (PHP
// NULL) without one.
func (b *Base) DerivativeID() (id string, ok bool) {
	pluginID := b.PluginID()
	if i := strings.Index(pluginID, DerivativeSeparator); i > 0 {
		return pluginID[i+len(DerivativeSeparator):], true
	}
	return "", false
}

// Definition is getPluginDefinition().
func (b *Base) Definition() any { return b.PluginDef }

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
	if configuration == nil {
		configuration = phparray.New()
	}
	inst, err := m.Factory.CreateInstance(pluginID, configuration)
	if err != nil && m.Fallback != nil && errors.Is(err, exception.ErrPluginNotFound) {
		// handlePluginNotFound().
		return m.Factory.CreateInstance(m.Fallback(pluginID, configuration), configuration)
	}
	return inst, err
}

// GetInstance is getInstance(): without a Mapper it is an error ("<Name> does not support
// this method unless <Name>::$mapper is set.").
func (m *ManagerBase) GetInstance(options *phparray.Array) (any, error) {
	if m.Mapper == nil {
		return nil, &badMethodCallError{fmt.Sprintf("%s does not support this method unless %s::$mapper is set.", m.Name, m.Name)}
	}
	return m.Mapper.GetInstance(options)
}

// ErrBadMethodCall is PHP's \BadMethodCallException.
var ErrBadMethodCall = errors.New("bad method call")

type badMethodCallError struct{ msg string }

func (e *badMethodCallError) Error() string        { return e.msg }
func (e *badMethodCallError) Is(target error) bool { return target == ErrBadMethodCall }
