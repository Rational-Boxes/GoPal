package discovery

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/exception"
)

// Interface is DiscoveryInterface. Definitions maps plugin ID to definition.
type Interface interface {
	Definition(pluginID string, exceptionOnInvalid bool) (any, error)
	Definitions() *phparray.Array
	HasDefinition(pluginID string) bool
}

// PluginNotFoundError is a PluginNotFoundException: the missing plugin and Drupal's message.
// It matches exception.ErrPluginNotFound and exception.ErrPlugin.
type PluginNotFoundError struct {
	PluginID string
	Message  string
}

func (e *PluginNotFoundError) Error() string { return e.Message }

// Is matches exception.ErrPluginNotFound and its base exception.ErrPlugin.
func (e *PluginNotFoundError) Is(target error) bool {
	return target == exception.ErrPluginNotFound || target == exception.ErrPlugin
}

// ClassName is static::class in DiscoveryTrait's "plugin does not exist" message; PHP names
// the discovery class, Gopal a fixed name.
const ClassName = `Drupal\Component\Plugin\Discovery\DiscoveryInterface`

// DoGetDefinition is DiscoveryTrait::doGetDefinition(): the definition, nil when missing
// and exceptionOnInvalid is false, otherwise an error wrapping exception.ErrPluginNotFound
// that lists the valid IDs.
func DoGetDefinition(definitions *phparray.Array, pluginID string, exceptionOnInvalid bool) (any, error) {
	return doGetDefinition(definitions, pluginID, exceptionOnInvalid, ClassName)
}

func doGetDefinition(definitions *phparray.Array, pluginID string, exceptionOnInvalid bool, class string) (any, error) {
	// isset(): a NULL definition counts as missing.
	if v, ok := definitions.Get(pluginID); ok && v != nil {
		return v, nil
	}
	if !exceptionOnInvalid {
		return nil, nil
	}
	ids := make([]string, 0, definitions.Len())
	for _, k := range definitions.Keys() {
		ids = append(ids, phparray.ScalarString(k))
	}
	return nil, &PluginNotFoundError{
		PluginID: pluginID,
		Message:  `The "` + pluginID + `" plugin does not exist. Valid plugin IDs for ` + class + ` are: ` + strings.Join(ids, ", "),
	}
}

// Trait is DiscoveryTrait. PHP's abstract getDefinitions() is the Defs function.
type Trait struct {
	Defs func() *phparray.Array
}

// Definitions calls Defs.
func (t *Trait) Definitions() *phparray.Array {
	if t.Defs == nil {
		return phparray.New()
	}
	return t.Defs()
}

// Definition is getDefinition().
func (t *Trait) Definition(pluginID string, exceptionOnInvalid bool) (any, error) {
	return DoGetDefinition(t.Definitions(), pluginID, exceptionOnInvalid)
}

// HasDefinition is hasDefinition(): whether the definition is truthy (PHP (bool) cast).
func (t *Trait) HasDefinition(pluginID string) bool {
	return hasDefinition(t.Definition, pluginID)
}

func hasDefinition(get func(string, bool) (any, error), pluginID string) bool {
	v, _ := get(pluginID, false)
	return phparray.ToBool(v)
}

// CachedTrait is DiscoveryCachedTrait: Definition reads Cached, filling it from Defs once
// when it is nil (PHP's getDefinitions() sets $this->definitions as a side effect).
type CachedTrait struct {
	Trait
	Cached *phparray.Array
}

// Definition is DiscoveryCachedTrait::getDefinition().
func (t *CachedTrait) Definition(pluginID string, exceptionOnInvalid bool) (any, error) {
	if t.Cached == nil {
		t.Cached = t.Trait.Definitions()
	}
	return DoGetDefinition(t.Cached, pluginID, exceptionOnInvalid)
}

// HasDefinition is hasDefinition() through DiscoveryCachedTrait::getDefinition().
func (t *CachedTrait) HasDefinition(pluginID string) bool {
	return hasDefinition(t.Definition, pluginID)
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

// merge is the shared head of getDefinition() and getDefinitions(): call the register
// callback, then `$this->definitions += $this->decorated->getDefinitions()`.
//
// PHP starts $definitions as NULL, so `NULL += array` throws a TypeError unless
// setDefinition() ran first; Gopal starts from an empty array.
func (d *StaticDecorator) merge() {
	if d.Register != nil {
		d.Register()
	}
	if d.definitions == nil {
		d.definitions = phparray.New()
	}
	for k, v := range d.Decorated.Definitions().All() {
		if !d.definitions.Has(k) {
			d.definitions.Set(k, v)
		}
	}
}

// Definition is getDefinition().
func (d *StaticDecorator) Definition(pluginID string, exceptionOnInvalid bool) (any, error) {
	d.merge()
	// parent::getDefinition() is DiscoveryCachedTrait's; $definitions is set by now.
	return doGetDefinition(d.definitions, pluginID, exceptionOnInvalid, `Drupal\Component\Plugin\Discovery\StaticDiscoveryDecorator`)
}

// Definitions is getDefinitions().
func (d *StaticDecorator) Definitions() *phparray.Array {
	d.merge()
	// StaticDiscovery::getDefinitions() returns a copy (PHP arrays are values).
	return d.definitions.Copy()
}

// HasDefinition is hasDefinition().
func (d *StaticDecorator) HasDefinition(pluginID string) bool {
	return hasDefinition(d.Definition, pluginID)
}

// SetDefinition is StaticDiscovery::setDefinition().
func (d *StaticDecorator) SetDefinition(pluginID string, definition any) {
	if d.definitions == nil {
		d.definitions = phparray.New()
	}
	d.definitions.Set(pluginID, definition)
}

// DeleteDefinition is StaticDiscovery::deleteDefinition().
func (d *StaticDecorator) DeleteDefinition(pluginID string) {
	if d.definitions != nil {
		d.definitions.Delete(pluginID)
	}
}
