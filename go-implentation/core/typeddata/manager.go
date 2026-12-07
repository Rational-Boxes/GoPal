package typeddata

import (
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// ConstraintFactory is ConstraintManager::create(), the part of the validation constraint
// manager typed data uses (*validation.ConstraintManager implements it).
type ConstraintFactory interface {
	Create(name string, options any) (*validation.Constraint, error)
}

// TypedDataManagerInterface is TypedDataManagerInterface.
type TypedDataManagerInterface interface {
	ManagerInterface
	// Definitions is getDefinitions().
	Definitions() *phparray.Array
	// HasDefinition is hasDefinition().
	HasDefinition(dataType string) bool
	// CreateInstance is createInstance($data_type, ['data_definition' => …, 'name' => …,
	// 'parent' => …]).
	CreateInstance(dataType string, definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) (TypedDataInterface, error)
	// Create is create($definition, $value, $name, $parent): value nil sets no value.
	Create(definition DataDefinitionInterface, value any, name any, parent TraversableTypedDataInterface) (TypedDataInterface, error)
	// CreateListDataDefinition is createListDataDefinition().
	CreateListDataDefinition(itemType string) (DataDefinitionInterface, error)
	// PropertyInstance is getPropertyInstance($object, $property_name, $value).
	PropertyInstance(object TypedDataInterface, propertyName any, value any) (TypedDataInterface, error)
	// Validator is getValidator().
	Validator() validation.ValidatorInterface
	// ValidationConstraintManager is getValidationConstraintManager().
	ValidationConstraintManager() ConstraintFactory
	// CanonicalRepresentation is getCanonicalRepresentation().
	CanonicalRepresentation(data TypedDataInterface) any
}

// TypedDataManager is Drupal\Core\TypedData\TypedDataManager, the typed_data_manager
// service: a plugin manager over the data types registered for its namespaces.
type TypedDataManager struct {
	plugins plugin.DefaultPluginManager

	mu                sync.Mutex
	validator         validation.ValidatorInterface
	constraintManager ConstraintFactory
	prototypes        map[string]TypedDataInterface

	// Container is what constraint validators are created from (the class resolver).
	Container validation.Container
	// Languages is the language manager (\Drupal::languageManager()) the language data
	// type and DrupalTranslator use.
	Languages language.ManagerInterface
	// Translation is the string_translation service violation messages are translated
	// with.
	Translation stringtranslation.Translation
}

var (
	_ TypedDataManagerInterface = (*TypedDataManager)(nil)
	_ LanguageManagerProvider   = (*TypedDataManager)(nil)
)

// NewTypedDataManager is `new TypedDataManager($namespaces, $cache_backend,
// $module_handler, $class_resolver)`: the data types registered for namespaces, altered by
// hook_data_type_info_alter().
func NewTypedDataManager(namespaces []string, moduleHandler plugin.Alterer) *TypedDataManager {
	m := &TypedDataManager{prototypes: map[string]TypedDataInterface{}}
	m.plugins.Discovery = plugin.NewAttributeClassDiscovery(DataTypePluginSubdir, namespaces)
	m.plugins.ModuleHandler = moduleHandler
	m.plugins.AlterHook = "data_type_info"
	return m
}

// PluginManager returns the underlying plugin manager (to add derivers or definitions).
func (m *TypedDataManager) PluginManager() *plugin.DefaultPluginManager { return &m.plugins }

// LanguageManager returns the language manager.
func (m *TypedDataManager) LanguageManager() language.ManagerInterface { return m.Languages }

// Definitions is getDefinitions().
func (m *TypedDataManager) Definitions() *phparray.Array { return m.plugins.Definitions() }

// Definition is getDefinition($data_type, FALSE): nil when the data type is unknown.
func (m *TypedDataManager) Definition(dataType string) *phparray.Array {
	d, _ := m.plugins.Definition(dataType, false)
	def, _ := d.(*phparray.Array)
	return def
}

// DefinitionOrError is getDefinition($data_type): an error wrapping
// exception.ErrPluginNotFound for an unknown data type.
func (m *TypedDataManager) DefinitionOrError(dataType string) (*phparray.Array, error) {
	d, err := m.plugins.Definition(dataType, true)
	if err != nil {
		return nil, err
	}
	def, _ := d.(*phparray.Array)
	return def, nil
}

// HasDefinition is hasDefinition().
func (m *TypedDataManager) HasDefinition(dataType string) bool {
	return m.plugins.HasDefinition(dataType)
}

// managed is a definition that can be given the manager PHP takes from the container.
type managed interface {
	TypedDataManager() ManagerInterface
	SetTypedDataManager(ManagerInterface)
}

// adopt gives a definition without a typed data manager this one (PHP's definitions fall
// back to \Drupal::typedDataManager()).
func (m *TypedDataManager) adopt(definition DataDefinitionInterface) {
	if d, ok := definition.(managed); ok && d.TypedDataManager() == nil {
		d.SetTypedDataManager(m)
	}
}

// CreateInstance is createInstance().
func (m *TypedDataManager) CreateInstance(dataType string, definition DataDefinitionInterface, name any, parent TraversableTypedDataInterface) (TypedDataInterface, error) {
	typeDef, err := m.DefinitionOrError(dataType)
	if err != nil {
		return nil, err
	}
	if typeDef == nil {
		return nil, Errorf(ErrInvalidArgument, "Invalid data type '%s' has been given", dataType)
	}
	m.adopt(definition)
	// Allow per-data definition overrides of the used classes.
	class := definition.Class()
	if class == "" {
		return nil, Errorf(ErrPlugin, "The plugin (%s) did not specify an instance class.", dataType)
	}
	c := LookupClass(class)
	if c == nil || c.CreateInstance == nil {
		return nil, Errorf(ErrPlugin, `Class "%s" not found`, normalizeClass(class))
	}
	data, err := c.CreateInstance(definition, name, parent)
	if err != nil {
		return nil, err
	}
	data.SetTypedDataManager(m)
	return data, nil
}

// Create is create().
func (m *TypedDataManager) Create(definition DataDefinitionInterface, value any, name any, parent TraversableTypedDataInterface) (TypedDataInterface, error) {
	data, err := m.CreateInstance(definition.DataType(), definition, name, parent)
	if err != nil {
		return nil, err
	}
	if value != nil {
		if err := data.SetValue(value, false); err != nil {
			return nil, err
		}
	}
	return data, nil
}

// CreateDataDefinition is createDataDefinition().
func (m *TypedDataManager) CreateDataDefinition(dataType string) (DataDefinitionInterface, error) {
	typeDef := m.Definition(dataType)
	if typeDef == nil {
		return nil, Errorf(ErrInvalidArgument, "Invalid data type '%s' has been given", dataType)
	}
	class := phparray.ScalarString(typeDef.Value("definition_class"))
	c := LookupClass(class)
	if c == nil || c.CreateFromDataType == nil {
		return nil, Errorf(ErrPlugin, `Class "%s" not found`, normalizeClass(class))
	}
	def, err := c.CreateFromDataType(dataType, m)
	if err != nil {
		return nil, err
	}
	if d, ok := def.(managed); ok {
		d.SetTypedDataManager(m)
	}
	return def, nil
}

// CreateListDataDefinition is createListDataDefinition().
func (m *TypedDataManager) CreateListDataDefinition(itemType string) (DataDefinitionInterface, error) {
	typeDef := m.Definition(itemType)
	if typeDef == nil {
		return nil, Errorf(ErrInvalidArgument, "Invalid data type '%s' has been given", itemType)
	}
	class := phparray.ScalarString(typeDef.Value("list_definition_class"))
	c := LookupClass(class)
	if c == nil || c.CreateFromItemType == nil {
		return nil, Errorf(ErrPlugin, `Class "%s" not found`, normalizeClass(class))
	}
	return c.CreateFromItemType(itemType, m)
}

// PropertyInstance is getPropertyInstance(). Prototypes are kept per root data type and
// settings, property path and (for complex data) property name; each call returns a clone
// with its context and value set.
func (m *TypedDataManager) PropertyInstance(object TypedDataInterface, propertyName any, value any) (TypedDataInterface, error) {
	rootDefinition := object.Root().DataDefinition()
	// If the root object is a list, look at the data type and the settings of its item
	// definition.
	if l, ok := rootDefinition.(ListDataDefinitionInterface); ok && l.ItemDefinition() != nil {
		rootDefinition = l.ItemDefinition()
	}
	parts := []string{rootDefinition.DataType()}
	if settings := rootDefinition.Settings(); settings != nil && settings.Len() > 0 {
		parts = append(parts, phparray.PrintR(settings))
	}
	parts = append(parts, object.PropertyPath())
	_, isComplex := object.(ComplexDataInterface)
	if isComplex {
		parts = append(parts, nameString(propertyName))
	}
	key := strings.Join(parts, ":")

	m.mu.Lock()
	prototype, ok := m.prototypes[key]
	m.mu.Unlock()
	if !ok {
		var definition DataDefinitionInterface
		switch o := object.(type) {
		case ComplexDataInterface:
			if cd, ok := o.DataDefinition().(ComplexDataDefinitionInterface); ok {
				definition = cd.PropertyDefinition(nameString(propertyName))
			}
		case ListInterface:
			definition = o.ItemDefinition()
		default:
			return nil, Errorf(ErrInvalidArgument, "The passed object has to either implement the ComplexDataInterface or the ListInterface.")
		}
		if definition == nil {
			return nil, Errorf(ErrInvalidArgument, "Property %s is unknown.", nameString(propertyName))
		}
		// Create the prototype without any value, but with initial parenting so that
		// constructors can set up the objects correctly.
		p, err := m.Create(definition, nil, propertyName, object.(TraversableTypedDataInterface))
		if err != nil {
			return nil, err
		}
		// Unset the parent so that it is not statically cached within the prototype.
		p.SetContext(nil, nil)
		m.mu.Lock()
		m.prototypes[key] = p
		m.mu.Unlock()
		prototype = p
	}
	// Clone the prototype, update its parenting information, and assign the value.
	property := Clone(prototype)
	property.SetContext(propertyName, object.(TraversableTypedDataInterface))
	if value != nil {
		if err := property.SetValue(value, false); err != nil {
			return nil, err
		}
	}
	return property, nil
}

// SetValidator is setValidator().
func (m *TypedDataManager) SetValidator(v validation.ValidatorInterface) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.validator = v
}

// Validator is getValidator(): a RecursiveValidator with Drupal's translator, created on
// first use.
func (m *TypedDataManager) Validator() validation.ValidatorInterface {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.validator == nil {
		translator := &validation.DrupalTranslator{Translation: m.Translation}
		m.validator = NewRecursiveValidator(validation.NewExecutionContextFactory(translator), validation.NewConstraintValidatorFactory(m.Container), m)
	}
	return m.validator
}

// SetValidationConstraintManager is setValidationConstraintManager().
func (m *TypedDataManager) SetValidationConstraintManager(cm ConstraintFactory) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.constraintManager = cm
}

// ValidationConstraintManager is getValidationConstraintManager().
func (m *TypedDataManager) ValidationConstraintManager() ConstraintFactory {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.constraintManager
}

// DefaultConstraints is getDefaultConstraints().
func (m *TypedDataManager) DefaultConstraints(definition DataDefinitionInterface) *phparray.Array {
	constraints := phparray.New()
	typeDef := m.Definition(definition.DataType())
	var typeClass string
	if typeDef != nil {
		typeClass = phparray.ScalarString(typeDef.Value("class"))
	}
	// Auto-generate a constraint for data types implementing a primitive interface.
	if IsSubclassOf(typeClass, InterfacePrimitive) {
		constraints.Set("PrimitiveType", phparray.New())
	}
	// Add in constraints specified by the data type.
	if typeDef != nil {
		if c, ok := typeDef.Value("constraints").(*phparray.Array); ok {
			for k, v := range c.All() {
				if !constraints.Has(k) {
					constraints.Set(k, v)
				}
			}
		}
	}
	// Add the NotNull constraint for required data.
	if definition.IsRequired() {
		constraints.Set("NotNull", phparray.New())
	}
	// Check if the class provides allowed values.
	if IsSubclassOf(definition.Class(), InterfaceOptionsProvider) {
		constraints.Set("AllowedValues", phparray.New())
	}
	return constraints
}

// ClearCachedDefinitions is clearCachedDefinitions(): the prototypes go too.
func (m *TypedDataManager) ClearCachedDefinitions() {
	m.plugins.ClearCachedDefinitions()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.prototypes = map[string]TypedDataInterface{}
}

// CanonicalRepresentation is getCanonicalRepresentation(): the value for data types that
// unwrap (the default), the data object otherwise.
func (m *TypedDataManager) CanonicalRepresentation(data TypedDataInterface) any {
	definition := data.DataDefinition()
	// In case a list is passed, respect the 'wrapped' key of its data type.
	if l, ok := definition.(ListDataDefinitionInterface); ok {
		definition = l.ItemDefinition()
	}
	if definition != nil {
		if typeDef := m.Definition(definition.DataType()); typeDef != nil && phparray.ToBool(typeDef.Value("unwrap_for_canonical_representation")) {
			return data.Value()
		}
	}
	return data
}

// Service returns a service of the manager's container (nil without one), for code that
// takes services from \Drupal in PHP.
func (m *TypedDataManager) Service(id string) any {
	if m.Container == nil {
		return nil
	}
	return m.Container.Service(id)
}
