package validation

import (
	"log/slog"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// ConstraintPluginSubdir is the subdirectory constraint plugins are found in.
const ConstraintPluginSubdir = "Plugin/Validation/Constraint"

// Symfony constraint classes ConstraintManager::registerDefinitions() registers.
const (
	ClassCallback       = `Symfony\Component\Validator\Constraints\Callback`
	ClassBlank          = `Symfony\Component\Validator\Constraints\Blank`
	ClassNotBlank       = `Symfony\Component\Validator\Constraints\NotBlank`
	ClassChoice         = `Symfony\Component\Validator\Constraints\Choice`
	ClassFile           = `Symfony\Component\Validator\Constraints\File`
	ClassImage          = `Symfony\Component\Validator\Constraints\Image`
	ClassPositiveOrZero = `Symfony\Component\Validator\Constraints\PositiveOrZero`
	ClassIdenticalTo    = `Symfony\Component\Validator\Constraints\IdenticalTo`
	// ClassEmailConstraint is Drupal's EmailConstraint, which core/validation/constraint
	// registers.
	ClassEmailConstraint = `Drupal\Core\Validation\Plugin\Validation\Constraint\EmailConstraint`
)

// RegisterConstraintPlugin records a constraint plugin attribute (#[Constraint(...)]) of a
// class in namespace. type is FALSE (any type), a data type or a list of them.
func RegisterConstraintPlugin(namespace, id, label, class string, typ any) {
	def := phparray.Of("id", id, "label", stringtranslation.NewTranslatableMarkup(label, nil, stringtranslation.Options{"context": "Validation"}, nil), "class", normalizeClass(class))
	if typ == nil {
		// The attribute's default type is [] (no data type).
		typ = phparray.New()
	}
	def.Set("type", typ)
	plugin.RegisterDefinition(ConstraintPluginSubdir, namespace, def)
}

// ConstraintManager is Drupal\Core\Validation\ConstraintManager, the
// validation.constraint service. Container is \Drupal::getContainer(), which the factory
// passes to container-aware constraint plugins.
type ConstraintManager struct {
	plugin.DefaultPluginManager
	Container Container
	// Deprecation receives the E_USER_DEPRECATED messages of create() (default:
	// slog.Debug).
	Deprecation func(message string)
	registered  bool
}

// NewConstraintManager is `new ConstraintManager($namespaces, $cache_backend,
// $module_handler)`. The definitions include the Symfony constraints of
// registerDefinitions().
func NewConstraintManager(namespaces []string, moduleHandler plugin.Alterer) *ConstraintManager {
	m := &ConstraintManager{}
	m.Discovery = discovery.Interface(&staticDecorator{inner: plugin.NewAttributeClassDiscovery(ConstraintPluginSubdir, namespaces), register: m.registerDefinitions})
	m.ModuleHandler = moduleHandler
	m.AlterHook = "validation_constraint"
	m.DefaultPluginManager.ProcessDefinition = func(def *phparray.Array, _ string) error {
		m.processDefinition(def)
		return nil
	}
	return m
}

// staticDecorator is StaticDiscoveryDecorator: the decorated discovery's definitions plus
// those the register callback sets.
type staticDecorator struct {
	discovery.Trait
	inner    discovery.Interface
	register func(set func(id string, def *phparray.Array))
}

// Definitions is getDefinitions(): the registered definitions first, then those of the
// decorated discovery that do not have the same ID ($this->definitions += ...).
func (d *staticDecorator) Definitions() *phparray.Array {
	defs := phparray.New()
	d.register(func(id string, def *phparray.Array) { defs.Set(id, def) })
	for id, def := range d.inner.Definitions().All() {
		if !defs.Has(id) {
			defs.Set(id, def)
		}
	}
	return defs
}

func (d *staticDecorator) Definition(id string, exceptionOnInvalid bool) (any, error) {
	return discovery.DoGetDefinition(d.Definitions(), id, exceptionOnInvalid)
}

func (d *staticDecorator) HasDefinition(id string) bool {
	v, _ := d.Definition(id, false)
	return phparray.ToBool(v)
}

// registerDefinitions is registerDefinitions(): the constraints shipped with Symfony.
func (m *ConstraintManager) registerDefinitions(set func(id string, def *phparray.Array)) {
	label := func(s string) *stringtranslation.TranslatableMarkup {
		return stringtranslation.NewTranslatableMarkup(s, nil, nil, nil)
	}
	set("Callback", phparray.Of("label", label("Callback"), "class", ClassCallback, "type", false))
	set("Blank", phparray.Of("label", label("Blank"), "class", ClassBlank, "type", false))
	set("NotBlank", phparray.Of("label", label("Not blank"), "class", ClassNotBlank, "type", false))
	set("Email", phparray.Of("label", label("Email"), "class", ClassEmailConstraint, "type", phparray.List("string")))
	set("Choice", phparray.Of("label", label("Choice"), "class", ClassChoice, "type", false))
	set("File", phparray.Of("label", label("File"), "class", ClassFile, "type", phparray.List("string")))
	set("Image", phparray.Of("label", label("Image"), "class", ClassImage, "type", phparray.List("string")))
	set("PositiveOrZero", phparray.Of("label", label("Positive or zero"), "class", ClassPositiveOrZero, "type", phparray.List("integer")))
	set("IdenticalTo", phparray.Of("label", label("IdenticalTo"), "class", ClassIdenticalTo, "type", false))
}

// processDefinition is processDefinition(): "type" is FALSE or a list.
func (m *ConstraintManager) processDefinition(def *phparray.Array) {
	t := def.Value("type")
	if b, ok := t.(bool); ok && !b {
		return
	}
	if _, ok := t.(*phparray.Array); !ok {
		def.Set("type", phparray.List(t))
	}
}

// DefinitionsByType is getDefinitionsByType().
func (m *ConstraintManager) DefinitionsByType(typ string) *phparray.Array {
	out := phparray.New()
	for id, d := range m.Definitions().All() {
		def, _ := d.(*phparray.Array)
		if def == nil {
			continue
		}
		switch t := def.Value("type").(type) {
		case bool:
			if !t {
				out.Set(id, def)
			}
		case *phparray.Array:
			for _, v := range t.Values() {
				if phparray.LooseEqual(v, typ) {
					out.Set(id, def)
					break
				}
			}
		}
	}
	return out
}

func (m *ConstraintManager) deprecate(message string) {
	if m.Deprecation != nil {
		m.Deprecation(message)
		return
	}
	slog.Debug(message)
}

// Create is create($name, $options): options is nil (no options), an associative array,
// or any other value, which becomes the "value" option.
func (m *ConstraintManager) Create(name string, options any) (*Constraint, error) {
	arr, ok := options.(*phparray.Array)
	if !ok {
		if options != nil {
			arr = phparray.Of("value", options, "_options_not_passed_as_array", true)
		} else {
			arr = phparray.New()
		}
	}
	if arr.Len() > 0 && (arr.Has("_options_not_passed_as_array") || arr.IsList()) {
		m.deprecate(`Passing any non-associative-array options to configure constraint plugin "` + name + `" is deprecated in drupal:11.4.0 and will not be supported in drupal:12.0.0. See https://www.drupal.org/node/3554746`)
	}
	return m.CreateInstance(name, arr)
}

// CreateInstance is createInstance(): the ConstraintFactory.
func (m *ConstraintManager) CreateInstance(pluginID string, configuration *phparray.Array) (*Constraint, error) {
	if configuration == nil {
		configuration = phparray.New()
	} else {
		configuration = configuration.Copy()
	}
	notArray := phparray.ToBool(configuration.Value("_options_not_passed_as_array"))
	configuration.Delete("_options_not_passed_as_array")

	d, err := m.Definition(pluginID, true)
	if err != nil {
		return nil, err
	}
	def, _ := d.(*phparray.Array)
	class := normalizeClass(phparray.ScalarString(def.Value("class")))
	if class == "" {
		return nil, Errorf(ErrLogic /* PluginException */, `The plugin (%s) did not specify an instance class.`, pluginID)
	}
	cl := LookupConstraintClass(class)
	if cl == nil {
		return nil, Errorf(ErrLogic /* PluginException */, `Plugin (%s) instance class "%s" does not exist.`, pluginID, class)
	}

	if ConstraintClassIsA(class, InterfaceCompositeConstraint) {
		if option := cl.compositeOption(); option != "" {
			if nested, ok := configuration.Value(option).(*phparray.Array); ok {
				nested = nested.Copy()
				for key, value := range nested.All() {
					if va, ok := value.(*phparray.Array); ok {
						for id, cfg := range va.All() {
							cfgArr, _ := cfg.(*phparray.Array)
							c, err := m.CreateInstance(phparray.ScalarString(id), cfgArr)
							if err != nil {
								return nil, err
							}
							nested.Set(key, c)
						}
					}
				}
				configuration.Set(option, nested)
			}
		}
	}

	if create := cl.create(); create != nil {
		container := m.Container
		if container == nil {
			container = ServiceMap{}
		}
		return create(container, configuration, pluginID, def)
	}

	if !ConstraintClassIsA(class, ClassConstraintBase) {
		return nil, Errorf(ErrLogic, `Plugin (%s) class "%s" is not a constraint.`, pluginID, class)
	}
	isList := configuration.Len() > 0 && configuration.IsList()
	if notArray || isList {
		m.deprecate(`Passing any non-associative-array options to configure constraint plugin "` + pluginID + `" is deprecated in drupal:11.4.0 and will not be supported in drupal:12.0.0. See https://www.drupal.org/node/3554746`)
		return newConstraint(m, class, configuration)
	}
	if configuration.Len() == 0 {
		return newConstraint(m, class)
	}
	if cl.namedArguments() {
		return newConstraintNamed(m, class, configuration)
	}
	return newConstraint(m, class, configuration)
}
