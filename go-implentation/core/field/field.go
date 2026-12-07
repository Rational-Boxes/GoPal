package field

import (
	"errors"
	"fmt"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// CardinalityUnlimited is FieldStorageDefinitionInterface::CARDINALITY_UNLIMITED.
const CardinalityUnlimited = -1

// Errors for the exceptions field definitions throw.
var (
	ErrInvalidArgument = errors.New("invalid argument") // \InvalidArgumentException
	ErrLogic           = errors.New("logic")            // \LogicException
	ErrField           = errors.New("field")            // FieldException
)

type fieldError struct {
	kind error
	msg  string
}

func (e *fieldError) Error() string        { return e.msg }
func (e *fieldError) Is(target error) bool { return target == e.kind }

func errorf(kind error, msg string) error { return &fieldError{kind: kind, msg: msg} }

// Errorf returns an error of the kind (ErrField, ErrLogic, ErrInvalidArgument) with a
// formatted message.
func Errorf(kind error, format string, args ...any) error {
	return &fieldError{kind: kind, msg: fmt.Sprintf(format, args...)}
}

// Class names of the field API.
const (
	ClassFieldItemBase = `Drupal\Core\Field\FieldItemBase`
	ClassFieldItemList = `Drupal\Core\Field\FieldItemList`
	ClassBooleanItem   = `Drupal\Core\Field\Plugin\Field\FieldType\BooleanItem`
	// InterfaceFieldItem and InterfaceFieldItemList are the interfaces field item and
	// item list classes implement (for typeddata.IsA).
	InterfaceFieldItem     = `Drupal\Core\Field\FieldItemInterface`
	InterfaceFieldItemList = `Drupal\Core\Field\FieldItemListInterface`
	// InterfaceOptionsProvider is OptionsProviderInterface.
	InterfaceOptionsProvider = typeddata.InterfaceOptionsProvider
	// InterfaceFieldDefinition is FieldDefinitionInterface.
	InterfaceFieldDefinition = `Drupal\Core\Field\FieldDefinitionInterface`
)

// FieldableEntity is what field definitions need from a FieldableEntityInterface (default
// value callbacks receive it). core/entity's content entities implement it.
type FieldableEntity interface {
	EntityTypeID() string
	Bundle() string
}

// FieldTypePluginManagerInterface is the part of FieldTypePluginManagerInterface field
// definitions use. Field type definitions are plugin definition arrays (id, class, label,
// default_widget …).
type FieldTypePluginManagerInterface interface {
	Definitions() *phparray.Array
	// Definition is getDefinition(): nil without an error when exceptionOnInvalid is false
	// and the field type is unknown.
	Definition(fieldType string, exceptionOnInvalid bool) (*phparray.Array, error)
	DefaultStorageSettings(fieldType string) *phparray.Array
	DefaultFieldSettings(fieldType string) *phparray.Array
}

// FieldStorageDefinitionInterface is Drupal\Core\Field\FieldStorageDefinitionInterface.
// Strings PHP returns as NULL are "".
type FieldStorageDefinitionInterface interface {
	Name() string
	Type() string
	Settings() *phparray.Array
	Setting(name string) any
	IsTranslatable() bool
	IsRevisionable() bool
	Label() any
	Description() any
	IsMultiple() bool
	Cardinality() int
	// PropertyDefinition is getPropertyDefinition(): nil when there is none.
	PropertyDefinition(name string) typeddata.DataDefinitionInterface
	// PropertyDefinitions is getPropertyDefinitions(): name → DataDefinitionInterface.
	PropertyDefinitions() *phparray.Array
	PropertyNames() []string
	// MainPropertyName is getMainPropertyName(): "" is NULL.
	MainPropertyName() string
	TargetEntityTypeID() string
	Schema() (*phparray.Array, error)
	Columns() (*phparray.Array, error)
	Constraints() *phparray.Array
	Constraint(name string) any
	Provider() string
	HasCustomStorage() bool
	IsBaseField() bool
	UniqueStorageIdentifier() string
	IsDeleted() bool
}

// FieldDefinitionInterface is Drupal\Core\Field\FieldDefinitionInterface.
type FieldDefinitionInterface interface {
	typeddata.ListDataDefinitionInterface
	Name() string
	Type() string
	TargetEntityTypeID() string
	TargetBundle() string
	IsDisplayConfigurable(displayContext string) bool
	// DisplayOptions is getDisplayOptions(): nil is NULL.
	DisplayOptions(displayContext string) *phparray.Array
	DefaultValueLiteral() *phparray.Array
	// DefaultValueCallback is getDefaultValueCallback(): nil or the callback name.
	DefaultValueCallback() any
	DefaultValue(entity FieldableEntity) (*phparray.Array, error)
	IsTranslatable() bool
	FieldStorageDefinition() FieldStorageDefinitionInterface
	UniqueIdentifier() string
}

// Class holds the static methods of a field item or field item list class. Nil methods
// are inherited from Parent.
type Class struct {
	Name   string
	Parent string
	// MainPropertyName is FieldItemInterface::mainPropertyName() ("" is NULL).
	MainPropertyName func() string
	// PropertyDefinitions is FieldItemInterface::propertyDefinitions().
	PropertyDefinitions func(storage FieldStorageDefinitionInterface) *phparray.Array
	// Schema is FieldItemInterface::schema().
	Schema func(storage FieldStorageDefinitionInterface) *phparray.Array
	// ProcessDefaultValue is FieldItemListInterface::processDefaultValue().
	ProcessDefaultValue func(defaultValue *phparray.Array, entity FieldableEntity, definition FieldDefinitionInterface) *phparray.Array
	// DefaultStorageSettings is FieldItemInterface::defaultStorageSettings().
	DefaultStorageSettings func() *phparray.Array
	// DefaultFieldSettings is FieldItemInterface::defaultFieldSettings().
	DefaultFieldSettings func() *phparray.Array
	// StorageSettingsSummary is FieldItemInterface::storageSettingsSummary().
	StorageSettingsSummary func(storage FieldStorageDefinitionInterface) []any
	// FieldSettingsSummary is FieldItemInterface::fieldSettingsSummary().
	FieldSettingsSummary func(definition FieldDefinitionInterface) []any
	// GenerateSampleValue is FieldItemInterface::generateSampleValue(): nil is PHP's NULL
	// (FieldItemBase generates nothing).
	GenerateSampleValue func(definition FieldDefinitionInterface) (*phparray.Array, error)
	// PreconfiguredOptions is PreconfiguredFieldUiOptionsInterface::getPreconfiguredOptions();
	// nil for classes that do not implement the interface.
	PreconfiguredOptions func() *phparray.Array
	// StorageSettingsToConfigData and StorageSettingsFromConfigData are
	// FieldItemInterface::storageSettingsToConfigData() and storageSettingsFromConfigData();
	// FieldSettingsToConfigData and FieldSettingsFromConfigData are the field settings'
	// forms. FieldItemBase returns the settings unchanged.
	StorageSettingsToConfigData   func(settings *phparray.Array) *phparray.Array
	StorageSettingsFromConfigData func(settings *phparray.Array) *phparray.Array
	FieldSettingsToConfigData     func(settings *phparray.Array) *phparray.Array
	FieldSettingsFromConfigData   func(settings *phparray.Array) *phparray.Array
	// CalculateDependencies is FieldItemInterface::calculateDependencies($field_definition);
	// CalculateStorageDependencies is calculateStorageDependencies($field_storage_definition).
	// Both return dependency type => names; FieldItemBase returns none.
	CalculateDependencies        func(definition FieldDefinitionInterface) *phparray.Array
	CalculateStorageDependencies func(storage FieldStorageDefinitionInterface) *phparray.Array
	// OnDependencyRemoval is FieldItemInterface::onDependencyRemoval($field_definition,
	// $dependencies): whether the definition changed. FieldItemBase changes nothing.
	OnDependencyRemoval func(definition FieldDefinitionInterface, dependencies *phparray.Array) bool
}

var (
	classMu sync.RWMutex
	classes = map[string]*Class{}
)

func normalizeClass(n string) string {
	if len(n) > 0 && n[0] == '\\' {
		return n[1:]
	}
	return n
}

// RegisterClass records a field item or item list class.
func RegisterClass(c Class) {
	c.Name, c.Parent = normalizeClass(c.Name), normalizeClass(c.Parent)
	classMu.Lock()
	defer classMu.Unlock()
	classes[c.Name] = &c
}

// LookupClass resolves a class with its inherited static methods; nil when unknown.
func LookupClass(name string) *Class {
	classMu.RLock()
	defer classMu.RUnlock()
	c := classes[normalizeClass(name)]
	if c == nil {
		return nil
	}
	out := *c
	for p := classes[c.Parent]; p != nil; p = classes[p.Parent] {
		if out.MainPropertyName == nil {
			out.MainPropertyName = p.MainPropertyName
		}
		if out.PropertyDefinitions == nil {
			out.PropertyDefinitions = p.PropertyDefinitions
		}
		if out.Schema == nil {
			out.Schema = p.Schema
		}
		if out.ProcessDefaultValue == nil {
			out.ProcessDefaultValue = p.ProcessDefaultValue
		}
		if out.DefaultStorageSettings == nil {
			out.DefaultStorageSettings = p.DefaultStorageSettings
		}
		if out.DefaultFieldSettings == nil {
			out.DefaultFieldSettings = p.DefaultFieldSettings
		}
		if out.StorageSettingsSummary == nil {
			out.StorageSettingsSummary = p.StorageSettingsSummary
		}
		if out.FieldSettingsSummary == nil {
			out.FieldSettingsSummary = p.FieldSettingsSummary
		}
		if out.GenerateSampleValue == nil {
			out.GenerateSampleValue = p.GenerateSampleValue
		}
		if out.PreconfiguredOptions == nil {
			out.PreconfiguredOptions = p.PreconfiguredOptions
		}
		if out.StorageSettingsToConfigData == nil {
			out.StorageSettingsToConfigData = p.StorageSettingsToConfigData
		}
		if out.StorageSettingsFromConfigData == nil {
			out.StorageSettingsFromConfigData = p.StorageSettingsFromConfigData
		}
		if out.FieldSettingsToConfigData == nil {
			out.FieldSettingsToConfigData = p.FieldSettingsToConfigData
		}
		if out.FieldSettingsFromConfigData == nil {
			out.FieldSettingsFromConfigData = p.FieldSettingsFromConfigData
		}
		if out.CalculateDependencies == nil {
			out.CalculateDependencies = p.CalculateDependencies
		}
		if out.CalculateStorageDependencies == nil {
			out.CalculateStorageDependencies = p.CalculateStorageDependencies
		}
		if out.OnDependencyRemoval == nil {
			out.OnDependencyRemoval = p.OnDependencyRemoval
		}
	}
	return &out
}

func init() {
	RegisterClass(Class{Name: ClassFieldItemBase,
		MainPropertyName:              func() string { return "value" },
		PropertyDefinitions:           func(FieldStorageDefinitionInterface) *phparray.Array { return phparray.New() },
		Schema:                        func(FieldStorageDefinitionInterface) *phparray.Array { return phparray.New() },
		DefaultStorageSettings:        func() *phparray.Array { return phparray.New() },
		DefaultFieldSettings:          func() *phparray.Array { return phparray.New() },
		StorageSettingsSummary:        func(FieldStorageDefinitionInterface) []any { return []any{} },
		FieldSettingsSummary:          func(FieldDefinitionInterface) []any { return []any{} },
		GenerateSampleValue:           func(FieldDefinitionInterface) (*phparray.Array, error) { return nil, nil },
		StorageSettingsToConfigData:   func(s *phparray.Array) *phparray.Array { return s },
		StorageSettingsFromConfigData: func(s *phparray.Array) *phparray.Array { return s },
		FieldSettingsToConfigData:     func(s *phparray.Array) *phparray.Array { return s },
		FieldSettingsFromConfigData:   func(s *phparray.Array) *phparray.Array { return s },
		CalculateDependencies:         func(FieldDefinitionInterface) *phparray.Array { return phparray.New() },
		CalculateStorageDependencies:  func(FieldStorageDefinitionInterface) *phparray.Array { return phparray.New() },
		OnDependencyRemoval:           func(FieldDefinitionInterface, *phparray.Array) bool { return false },
	})
	// BooleanItem itself is registered by core/field/fieldtype; this stand-in keeps the
	// inherited static methods available to code that does not import it.
	RegisterClass(Class{Name: ClassBooleanItem, Parent: ClassFieldItemBase})
	RegisterClass(Class{Name: ClassFieldItemList,
		ProcessDefaultValue: func(v *phparray.Array, _ FieldableEntity, _ FieldDefinitionInterface) *phparray.Array { return v },
	})
}

// DefaultValueCallback is a default value callback: a function name or
// "ClassName::methodName", registered with RegisterCallback.
type DefaultValueCallback func(entity FieldableEntity, definition FieldDefinitionInterface) any

var callbacks sync.Map

// RegisterCallback makes a default value callback callable by its PHP name.
func RegisterCallback(name string, fn DefaultValueCallback) {
	callbacks.Store(normalizeClass(name), fn)
}

func callCallback(name any, entity FieldableEntity, def FieldDefinitionInterface) (any, error) {
	fn, ok := callbacks.Load(normalizeClass(phparray.ScalarString(name)))
	if !ok {
		return nil, errorf(ErrInvalidArgument, "Default value callback "+phparray.ScalarString(name)+" is not registered")
	}
	return fn.(DefaultValueCallback)(entity, def), nil
}

// NormalizeValue is FieldInputValueNormalizerTrait::normalizeValue().
func NormalizeValue(value any, mainPropertyName string) (*phparray.Array, error) {
	if value == nil {
		return phparray.New(), nil
	}
	a, ok := value.(*phparray.Array)
	if !ok {
		if mainPropertyName == "" {
			return nil, errorf(ErrInvalidArgument, "A main property is required when normalizing scalar field values.")
		}
		return phparray.List(phparray.Of(mainPropertyName, value)), nil
	}
	if a.Len() > 0 && !phparray.IsNumeric(a.Keys()[0]) {
		return phparray.Of(int64(0), a), nil
	}
	return a, nil
}

// checkCallback is setDefaultValueCallback()'s check: a callback is a string or NULL.
func checkCallback(callback any) error {
	if callback == nil {
		return nil
	}
	if _, ok := callback.(string); !ok {
		return errorf(ErrInvalidArgument, `Default value callback must be a string, like "function_name" or "ClassName::methodName"`)
	}
	return nil
}

// processDefaultValue calls the item list class's processDefaultValue().
func processDefaultValue(listClass string, value *phparray.Array, entity FieldableEntity, def FieldDefinitionInterface) (*phparray.Array, error) {
	c := LookupClass(listClass)
	if c == nil || c.ProcessDefaultValue == nil {
		return nil, errorf(ErrLogic, `Class "`+listClass+`" not found`)
	}
	return c.ProcessDefaultValue(value, entity, def), nil
}

// mainPropertyNameOf is $class::mainPropertyName() for an item definition's class.
func mainPropertyNameOf(item typeddata.DataDefinitionInterface) string {
	if item == nil {
		return ""
	}
	// The static mainPropertyName() is inherited (FieldItemBase's is 'value').
	for c := LookupClass(item.Class()); c != nil; c = LookupClass(c.Parent) {
		if c.MainPropertyName != nil {
			return c.MainPropertyName()
		}
		if c.Parent == "" {
			break
		}
	}
	return ""
}

// displayOptions and displayConfigurable implement the shared display methods of
// BaseFieldDefinition and FieldDefinition on a definition array.
func displayContext(def *phparray.Array, ctx string, create bool) *phparray.Array {
	display, ok := def.Value("display").(*phparray.Array)
	if !ok {
		if !create {
			return nil
		}
		display = phparray.New()
		def.Set("display", display)
	}
	c, ok := display.Value(ctx).(*phparray.Array)
	if !ok {
		if !create {
			return nil
		}
		c = phparray.New()
		display.Set(ctx, c)
	}
	return c
}

func setDisplayConfigurable(def *phparray.Array, ctx string, configurable bool) {
	if c := displayContext(def, ctx, false); !phparray.ToBool(c) {
		displayContext(def, ctx, true).Set("options", phparray.Of("region", "hidden"))
	}
	displayContext(def, ctx, true).Set("configurable", configurable)
}

func isDisplayConfigurable(def *phparray.Array, ctx string) bool {
	if c := displayContext(def, ctx, false); c != nil {
		return phparray.ToBool(c.Value("configurable"))
	}
	return false
}

func setDisplayOptions(def *phparray.Array, ctx string, options *phparray.Array) {
	displayContext(def, ctx, true).Set("options", options)
}

func getDisplayOptions(def *phparray.Array, ctx string) *phparray.Array {
	if c := displayContext(def, ctx, false); c != nil {
		o, _ := c.Value("options").(*phparray.Array)
		return o
	}
	return nil
}

// BaseFieldDefinitionInterface is what `instanceof BaseFieldDefinition` checks: a field
// definition that is its own storage definition and whose provider, name, target entity
// type and bundle the entity field manager sets. *BaseFieldDefinition implements it; test
// doubles of BaseFieldDefinition embed one.
type BaseFieldDefinitionInterface interface {
	FieldDefinitionInterface
	FieldStorageDefinitionInterface
	SetProvider(provider string) *BaseFieldDefinition
	SetName(name string) *BaseFieldDefinition
	SetTargetEntityTypeID(entityTypeID string) *BaseFieldDefinition
	SetTargetBundle(bundle string) *BaseFieldDefinition
	SetTranslatable(translatable bool) *BaseFieldDefinition
}

var _ BaseFieldDefinitionInterface = (*BaseFieldDefinition)(nil)

// CallDefaultValueCallback calls the registered default value callback name (PHP's
// call_user_func($callback, $entity, $definition)), for field definitions outside this
// package (FieldConfigBase).
func CallDefaultValueCallback(name any, entity FieldableEntity, def FieldDefinitionInterface) (any, error) {
	return callCallback(name, entity, def)
}

// ProcessDefaultValue is $list_class::processDefaultValue($value, $entity, $definition).
func ProcessDefaultValue(listClass string, value *phparray.Array, entity FieldableEntity, def FieldDefinitionInterface) (*phparray.Array, error) {
	return processDefaultValue(listClass, value, entity, def)
}
