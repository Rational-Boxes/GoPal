package schema

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// ErrConfigSchemaAlter is ConfigSchemaAlterException: hook_config_schema_info_alter()
// added or removed schema definitions.
var ErrConfigSchemaAlter = errors.New("config schema alter")

// kindError is an error of a kind (errors.Is) with Drupal's message.
type kindError struct {
	kind error
	msg  string
}

func (e *kindError) Error() string        { return e.msg }
func (e *kindError) Is(target error) bool { return target == e.kind }

func errorf(kind error, format string, args ...any) error {
	return &kindError{kind: kind, msg: fmt.Sprintf(format, args...)}
}

// TypedConfigManager is Drupal\Core\Config\TypedConfigManager, the config.typed service.
// It lives in this package (PHP: Drupal\Core\Config) because it builds the schema
// elements and the config package cannot import them.
//
// PHP's class extends TypedDataManager and overrides its definitions with the config
// schema types; Go methods do not dispatch to an embedding type, so it implements
// TypedDataManagerInterface itself.
type TypedConfigManager struct {
	configStorage config.Storage
	schemaStorage config.Storage

	mu          sync.Mutex
	definitions *phparray.Array

	validator         validation.ValidatorInterface
	constraintManager typeddata.ConstraintFactory

	// AlterInfo is hook_config_schema_info_alter() (nil: no module implements it).
	AlterInfo func(definitions *phparray.Array) error
	// Container is what constraint validators are created from (the class resolver).
	Container validation.Container
	// Languages is the language manager.
	Languages language.ManagerInterface
	// Translation is the string_translation service violation messages are translated
	// with.
	Translation stringtranslation.Translation
}

var (
	_ typeddata.TypedDataManagerInterface = (*TypedConfigManager)(nil)
	_ config.TypedConfigManager           = (*TypedConfigManager)(nil)
)

// NewTypedConfigManager is `new TypedConfigManager($config_storage, $schema_storage, ...)`.
func NewTypedConfigManager(configStorage, schemaStorage config.Storage, constraintManager typeddata.ConstraintFactory) *TypedConfigManager {
	return &TypedConfigManager{configStorage: configStorage, schemaStorage: schemaStorage, constraintManager: constraintManager}
}

// Get is get($name): the typed configuration of the stored configuration object.
func (m *TypedConfigManager) Get(ctx context.Context, name string) (typeddata.TypedDataInterface, error) {
	data, err := m.configStorage.Read(ctx, name)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, errorf(typeddata.ErrInvalidArgument, "Missing required data for typed configuration: %s", name)
	}
	return m.CreateFromNameAndData(name, data)
}

// CreateFromNameAndData is createFromNameAndData().
func (m *TypedConfigManager) CreateFromNameAndData(name string, data *phparray.Array) (typeddata.TypedDataInterface, error) {
	definition, err := m.DefinitionOrError(name)
	if err != nil {
		return nil, err
	}
	dataDefinition, err := m.BuildDataDefinition(definition, data, nil, nil)
	if err != nil {
		return nil, err
	}
	return m.Create(dataDefinition, data, name, nil)
}

// arrayAccess is the ArrayAccess of DataDefinition.
type arrayAccess interface {
	Get(offset string) any
	Set(offset string, value any)
	Has(offset string) bool
}

// BuildDataDefinition is buildDataDefinition($definition, $value, $name, $parent). The
// definition array is not changed (PHP passes it by value).
func (m *TypedConfigManager) BuildDataDefinition(definition *phparray.Array, value any, name any, parent typeddata.TraversableTypedDataInterface) (typeddata.DataDefinitionInterface, error) {
	if definition == nil {
		definition = phparray.New()
	} else {
		definition = definition.Copy()
	}
	if !definition.Has("type") {
		definition.Set("type", "undefined")
	}
	replace := phparray.New()
	typ := phparray.ScalarString(definition.Value("type"))
	if strings.Index(typ, "]") > 0 {
		if v, ok := value.(*phparray.Array); ok {
			replace = v.Copy()
		}
		if parent != nil {
			replace.Set("%parent", parent)
		}
		if name != nil {
			replace.Set("%key", name)
		}
		resolved, err := ResolveDynamicTypeName(typ, replace)
		if err != nil {
			return nil, err
		}
		typ = resolved
		definition.Delete("type")
	}
	withReplacements, err := m.definitionWithReplacements(typ, replace)
	if err != nil {
		return nil, err
	}
	for k, v := range withReplacements.All() {
		if !definition.Has(k) {
			definition.Set(k, v)
		}
	}
	dataDefinition, err := m.CreateDataDefinition(phparray.ScalarString(definition.Value("type")))
	if err != nil {
		return nil, err
	}
	access, ok := dataDefinition.(arrayAccess)
	if !ok {
		return nil, errorf(typeddata.ErrLogic, "the data definition %T does not implement ArrayAccess", dataDefinition)
	}
	for k, v := range definition.All() {
		if !access.Has(keyString(k)) {
			access.Set(keyString(k), v)
		}
	}
	if parent != nil {
		root := parent.Root()
		rootType := root.DataDefinition().DataType()
		optedIn, err := fullyValidatable(root)
		if err != nil {
			return nil, err
		}
		staticRoot, err := StaticTypeRoot(parent)
		if err != nil {
			return nil, err
		}
		if rootType != staticRoot.DataDefinition().DataType() {
			if optedIn, err = fullyValidatable(staticRoot); err != nil {
				return nil, err
			}
		}
		if optedIn {
			if s, ok := dataDefinition.(interface {
				SetRequired(bool) typeddata.DataDefinitionInterface
			}); ok {
				s.SetRequired(!access.Has("nullable") || access.Get("nullable") == false)
			}
		}
	}
	return dataDefinition, nil
}

// fullyValidatable reports whether data has the FullyValidatable constraint.
func fullyValidatable(data typeddata.TypedDataInterface) (bool, error) {
	constraints, err := data.Constraints()
	if err != nil {
		return false, err
	}
	for _, c := range constraints {
		if c.IsA(ClassFullyValidatableConstraint) {
			return true, nil
		}
	}
	return false, nil
}

// StaticTypeRoot is TypedConfigManager::getStaticTypeRoot(): the closest ancestor (or the
// object) whose type is dynamic, else the root.
func StaticTypeRoot(object typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
	root := object.Root()
	var current typeddata.TypedDataInterface = object
	for current != root {
		original, err := originalType(current)
		if err != nil {
			return nil, err
		}
		if strings.Contains(original, "]") {
			return current, nil
		}
		current = current.Parent()
	}
	return root, nil
}

// determineType is determineType().
func (m *TypedConfigManager) determineType(basePluginID string, definitions *phparray.Array) string {
	if definitions.Value(basePluginID) != nil {
		return basePluginID
	}
	if strings.Index(basePluginID, ".") > 0 {
		if name := m.fallbackName(basePluginID); name != "" {
			return name
		}
	}
	return "undefined"
}

// definitionWithReplacements is getDefinitionWithReplacements(): the definition merged
// with the type it extends (and, with replacements, with the resolved dynamic type).
func (m *TypedConfigManager) definitionWithReplacements(basePluginID string, replacements *phparray.Array) (*phparray.Array, error) {
	definitions, err := m.DefinitionsOrError()
	if err != nil {
		return nil, err
	}
	typ := m.determineType(basePluginID, definitions)
	definition, _ := definitions.Value(typ).(*phparray.Array)
	if definition == nil {
		definition = phparray.New()
	} else {
		definition = definition.Copy()
	}
	if t := definition.Value("type"); t != nil {
		merge, err := m.definitionWithReplacements(phparray.ScalarString(t), phparray.New())
		if err != nil {
			return nil, err
		}
		definition = utility.MergeDeepArray([]*phparray.Array{merge, definition}, true)
		defType := phparray.ScalarString(definition.Value("type"))
		if replacements.Len() > 0 && strings.Index(defType, "]") > 0 {
			resolved, err := ResolveDynamicTypeName(defType, replacements)
			if err != nil {
				return nil, err
			}
			subType := m.determineType(resolved, definitions)
			subDefinition, _ := definitions.Value(subType).(*phparray.Array)
			if subDefinition == nil {
				subDefinition = phparray.New()
			}
			subDefinition = subDefinition.Copy()
			if st := subDefinition.Value("type"); st != nil {
				subMerge, err := m.definitionWithReplacements(phparray.ScalarString(st), phparray.New())
				if err != nil {
					return nil, err
				}
				subDefinition = utility.MergeDeepArray([]*phparray.Array{subMerge, subDefinition}, true)
			}
			definition = utility.MergeDeepArray([]*phparray.Array{subDefinition, definition}, true)
			typ = typ + "||" + subType
		}
		definition.Delete("type")
		if replacements.Len() > 0 {
			m.mu.Lock()
			m.definitions.Set(typ, definition.Copy())
			m.mu.Unlock()
		}
	}
	for _, kv := range [][2]any{
		{"definition_class", `\Drupal\Core\TypedData\DataDefinition`},
		{"type", typ},
		{"unwrap_for_canonical_representation", true},
	} {
		if !definition.Has(kv[0]) {
			definition.Set(kv[0], kv[1])
		}
	}
	return definition, nil
}

// DefinitionOrError is getDefinition($base_plugin_id) with the error of loading the
// definitions.
func (m *TypedConfigManager) DefinitionOrError(basePluginID string) (*phparray.Array, error) {
	return m.definitionWithReplacements(basePluginID, phparray.New())
}

// Definition is getDefinition(): the merged schema definition (nil when the definitions
// cannot be loaded).
func (m *TypedConfigManager) Definition(dataType string) *phparray.Array {
	d, _ := m.DefinitionOrError(dataType)
	return d
}

// DefinitionsOrError is getDefinitions(): the discovered schema types, altered.
func (m *TypedConfigManager) DefinitionsOrError() (*phparray.Array, error) {
	m.mu.Lock()
	defined := m.definitions
	m.mu.Unlock()
	if defined != nil {
		return defined, nil
	}
	definitions, err := m.findDefinitions()
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	m.definitions = definitions
	m.mu.Unlock()
	return definitions, nil
}

// Definitions is getDefinitions().
func (m *TypedConfigManager) Definitions() *phparray.Array {
	d, err := m.DefinitionsOrError()
	if err != nil {
		return phparray.New()
	}
	return d
}

// findDefinitions is findDefinitions(): ConfigSchemaDiscovery (later files override
// earlier ones), processDefinition() and alterDefinitions().
func (m *TypedConfigManager) findDefinitions() (*phparray.Array, error) {
	ctx := context.Background()
	definitions := phparray.New()
	names, err := m.schemaStorage.ListAll(ctx, "")
	if err != nil {
		return nil, err
	}
	schemas, err := m.schemaStorage.ReadMultiple(ctx, names)
	if err != nil {
		return nil, err
	}
	for _, s := range schemas.Values() {
		schema, ok := s.(*phparray.Array)
		if !ok {
			continue
		}
		for typ, definition := range schema.All() {
			definitions.Set(typ, definition)
		}
	}
	for _, definition := range definitions.Values() {
		if d, ok := definition.(*phparray.Array); ok {
			if c, ok := d.Value("class").(string); ok {
				d.Set("class", strings.TrimLeft(c, `\`))
			}
		}
	}
	if m.AlterInfo != nil {
		discovered := definitions.Keys()
		if err := m.AlterInfo(definitions); err != nil {
			return nil, err
		}
		if err := checkAlteredKeys(discovered, definitions.Keys()); err != nil {
			return nil, err
		}
	}
	return definitions, nil
}

// checkAlteredKeys is the check of alterDefinitions().
func checkAlteredKeys(discovered, altered []any) error {
	if phparray.LooseEqual(phparray.List(discovered...), phparray.List(altered...)) {
		return nil
	}
	diff := func(a, b []any) string {
		in := map[string]bool{}
		for _, k := range b {
			in[keyString(k)] = true
		}
		var out []string
		for _, k := range a {
			if !in[keyString(k)] {
				out = append(out, keyString(k))
			}
		}
		return strings.Join(out, ",")
	}
	added, removed := diff(altered, discovered), diff(discovered, altered)
	switch {
	case added != "" && removed != "":
		return errorf(ErrConfigSchemaAlter, "Invoking hook_config_schema_info_alter() has added (%s) and removed (%s) schema definitions", added, removed)
	case added != "":
		return errorf(ErrConfigSchemaAlter, "Invoking hook_config_schema_info_alter() has added (%s) schema definitions", added)
	}
	return errorf(ErrConfigSchemaAlter, "Invoking hook_config_schema_info_alter() has removed (%s) schema definitions", removed)
}

// HasDefinition is hasDefinition().
func (m *TypedConfigManager) HasDefinition(dataType string) bool {
	return m.Definitions().Value(dataType) != nil
}

// ClearCachedDefinitions is clearCachedDefinitions(): the schema storage is reset too.
func (m *TypedConfigManager) ClearCachedDefinitions() {
	if r, ok := m.schemaStorage.(interface{ Reset() }); ok {
		r.Reset()
	}
	m.mu.Lock()
	m.definitions = nil
	m.mu.Unlock()
}

// FindFallback is findFallback(): the wildcard type name a name falls back to ("" for
// none).
func (m *TypedConfigManager) FindFallback(name string) string {
	if _, err := m.DefinitionsOrError(); err != nil {
		return ""
	}
	return m.fallbackName(name)
}

var (
	fallbackLast    = regexp.MustCompile(`([^.:]+)([.:*]*)$`)
	fallbackOneStar = regexp.MustCompile(`\.([:.*]*)$`)
)

// fallbackName is getFallbackName().
func (m *TypedConfigManager) fallbackName(name string) string {
	replaced := fallbackLast.ReplaceAllString(name, "*${2}")
	if replaced == name {
		return ""
	}
	m.mu.Lock()
	definitions := m.definitions
	m.mu.Unlock()
	if definitions.Value(replaced) != nil {
		return replaced
	}
	oneStar := fallbackOneStar.ReplaceAllString(replaced, ".*")
	if oneStar != replaced && definitions.Value(oneStar) != nil {
		return oneStar
	}
	return m.fallbackName(replaced)
}

// HasConfigSchema is hasConfigSchema().
func (m *TypedConfigManager) HasConfigSchema(name string) bool {
	definition, err := m.DefinitionOrError(name)
	if err != nil || definition == nil {
		return false
	}
	return phparray.ScalarString(definition.Value("class")) != ClassUndefined
}

// CreateInstance is createInstance().
func (m *TypedConfigManager) CreateInstance(dataType string, definition typeddata.DataDefinitionInterface, name any, parent typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
	if d, ok := definition.(interface {
		TypedDataManager() typeddata.ManagerInterface
		SetTypedDataManager(typeddata.ManagerInterface)
	}); ok && d.TypedDataManager() == nil {
		d.SetTypedDataManager(m)
	}
	typeDefinition, err := m.DefinitionOrError(dataType)
	if err != nil {
		return nil, err
	}
	class := phparray.ScalarString(typeDefinition.Value("class"))
	if c := definition.Class(); c != "" {
		class = c
	}
	if class == "" {
		return nil, errorf(typeddata.ErrPlugin, "The plugin (%s) did not specify an instance class.", dataType)
	}
	c := typeddata.LookupClass(class)
	if c == nil || c.CreateInstance == nil {
		return nil, errorf(typeddata.ErrPlugin, `Class "%s" not found`, strings.TrimLeft(class, `\`))
	}
	data, err := c.CreateInstance(definition, name, parent)
	if err != nil {
		return nil, err
	}
	data.SetTypedDataManager(m)
	return data, nil
}

// Create is create().
func (m *TypedConfigManager) Create(definition typeddata.DataDefinitionInterface, value any, name any, parent typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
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
func (m *TypedConfigManager) CreateDataDefinition(dataType string) (typeddata.DataDefinitionInterface, error) {
	typeDefinition, err := m.DefinitionOrError(dataType)
	if err != nil {
		return nil, err
	}
	class := phparray.ScalarString(typeDefinition.Value("definition_class"))
	c := typeddata.LookupClass(class)
	if c == nil || c.CreateFromDataType == nil {
		return nil, errorf(typeddata.ErrPlugin, `Class "%s" not found`, strings.TrimLeft(class, `\`))
	}
	def, err := c.CreateFromDataType(dataType, m)
	if err != nil {
		return nil, err
	}
	if d, ok := def.(interface {
		SetTypedDataManager(typeddata.ManagerInterface)
	}); ok {
		d.SetTypedDataManager(m)
	}
	return def, nil
}

// CreateListDataDefinition is createListDataDefinition().
func (m *TypedConfigManager) CreateListDataDefinition(itemType string) (typeddata.DataDefinitionInterface, error) {
	typeDefinition, err := m.DefinitionOrError(itemType)
	if err != nil {
		return nil, err
	}
	class := phparray.ScalarString(typeDefinition.Value("list_definition_class"))
	c := typeddata.LookupClass(class)
	if c == nil || c.CreateFromItemType == nil {
		return nil, errorf(typeddata.ErrPlugin, `Class "%s" not found`, strings.TrimLeft(class, `\`))
	}
	return c.CreateFromItemType(itemType, m)
}

// PropertyInstance is getPropertyInstance() without the prototype cache: the property's
// definition is created with the value and the object as parent.
func (m *TypedConfigManager) PropertyInstance(object typeddata.TypedDataInterface, propertyName any, value any) (typeddata.TypedDataInterface, error) {
	var definition typeddata.DataDefinitionInterface
	switch o := object.(type) {
	case typeddata.ComplexDataInterface:
		if cd, ok := o.DataDefinition().(typeddata.ComplexDataDefinitionInterface); ok {
			definition = cd.PropertyDefinition(keyString(propertyName))
		}
	case typeddata.ListInterface:
		definition = o.ItemDefinition()
	default:
		return nil, errorf(typeddata.ErrInvalidArgument, "The passed object has to either implement the ComplexDataInterface or the ListInterface.")
	}
	if definition == nil {
		return nil, errorf(typeddata.ErrInvalidArgument, "Property %s is unknown.", keyString(propertyName))
	}
	return m.Create(definition, value, propertyName, object.(typeddata.TraversableTypedDataInterface))
}

// SetValidator is setValidator().
func (m *TypedConfigManager) SetValidator(v validation.ValidatorInterface) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.validator = v
}

// Validator is getValidator().
func (m *TypedConfigManager) Validator() validation.ValidatorInterface {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.validator == nil {
		translator := &validation.DrupalTranslator{Translation: m.Translation}
		m.validator = typeddata.NewRecursiveValidator(validation.NewExecutionContextFactory(translator), validation.NewConstraintValidatorFactory(m.Container), m)
	}
	return m.validator
}

// SetValidationConstraintManager is setValidationConstraintManager().
func (m *TypedConfigManager) SetValidationConstraintManager(cm typeddata.ConstraintFactory) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.constraintManager = cm
}

// ValidationConstraintManager is getValidationConstraintManager().
func (m *TypedConfigManager) ValidationConstraintManager() typeddata.ConstraintFactory {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.constraintManager
}

// DefaultConstraints is getDefaultConstraints().
func (m *TypedConfigManager) DefaultConstraints(definition typeddata.DataDefinitionInterface) *phparray.Array {
	constraints := phparray.New()
	typeDefinition := m.Definition(definition.DataType())
	var typeClass string
	if typeDefinition != nil {
		typeClass = phparray.ScalarString(typeDefinition.Value("class"))
	}
	if typeddata.IsSubclassOf(typeClass, typeddata.InterfacePrimitive) {
		constraints.Set("PrimitiveType", phparray.New())
	}
	if typeDefinition != nil {
		if c, ok := typeDefinition.Value("constraints").(*phparray.Array); ok {
			for k, v := range c.All() {
				if !constraints.Has(k) {
					constraints.Set(k, v)
				}
			}
		}
	}
	if definition.IsRequired() {
		constraints.Set("NotNull", phparray.New())
	}
	if typeddata.IsSubclassOf(definition.Class(), typeddata.InterfaceOptionsProvider) {
		constraints.Set("AllowedValues", phparray.New())
	}
	return constraints
}

// CanonicalRepresentation is getCanonicalRepresentation().
func (m *TypedConfigManager) CanonicalRepresentation(data typeddata.TypedDataInterface) any {
	definition := data.DataDefinition()
	if l, ok := definition.(typeddata.ListDataDefinitionInterface); ok {
		definition = l.ItemDefinition()
	}
	if definition != nil {
		if typeDefinition := m.Definition(definition.DataType()); typeDefinition != nil && phparray.ToBool(typeDefinition.Value("unwrap_for_canonical_representation")) {
			return data.Value()
		}
	}
	return data
}

// Service returns a service of the manager's container (nil without one).
func (m *TypedConfigManager) Service(id string) any {
	if m.Container == nil {
		return nil
	}
	return m.Container.Service(id)
}

// LanguageManager returns the language manager.
func (m *TypedConfigManager) LanguageManager() language.ManagerInterface { return m.Languages }

// CastData is StorableConfigBase::castValue(NULL, $data) for the configuration object
// name: the data cast to its schema types, mappings in schema order and sequences sorted
// as their orderby says.
func (m *TypedConfigManager) CastData(name string, data *phparray.Array) (*phparray.Array, error) {
	wrapper, err := m.CreateFromNameAndData(name, data)
	if err != nil {
		return nil, err
	}
	c := &caster{name: name, wrapper: wrapper}
	v, err := c.castValue(nil, data)
	if err != nil {
		return nil, err
	}
	out, _ := v.(*phparray.Array)
	return out, nil
}

type caster struct {
	name    string
	wrapper typeddata.TypedDataInterface
}

func (c *caster) unsupported(key any) error {
	return errorf(config.ErrUnsupportedDataType, "Invalid data type for config element %s:%s", c.name, keyString(key))
}

// validateValue is StorableConfigBase::validateValue().
func (c *caster) validateValue(key any, value any) error {
	switch x := value.(type) {
	case *phparray.Array:
		for k, v := range x.All() {
			if err := c.validateValue(keyString(key)+"."+keyString(k), v); err != nil {
				return err
			}
		}
	case nil, string, bool, int, int64, float64:
	default:
		return c.unsupported(key)
	}
	return nil
}

func isScalar(v any) bool {
	switch v.(type) {
	case string, bool, int, int64, float64:
		return true
	}
	return false
}

// castValue is StorableConfigBase::castValue().
func (c *caster) castValue(key any, value any) (any, error) {
	element := c.wrapper
	if key != nil {
		tc, ok := element.(TypedConfigInterface)
		if !ok {
			return nil, errorf(typeddata.ErrInvalidArgument, "The configuration property %s doesn't exist.", keyString(key))
		}
		e, err := tc.Get(keyString(key))
		if err != nil {
			return nil, err
		}
		element = e
	}
	switch element.(type) {
	case *Undefined, *Ignore:
		if err := c.validateValue(key, value); err != nil {
			return nil, err
		}
		return value, nil
	}
	if value == nil || isScalar(value) {
		if p, ok := element.(typeddata.PrimitiveInterface); ok {
			_, isInt := element.(typeddata.IntegerInterface)
			_, isFloat := element.(typeddata.FloatInterface)
			if value == nil || (value == "" && (isInt || isFloat)) {
				return nil, nil
			}
			return p.CastedValue(), nil
		}
		return value, nil
	}
	arr, ok := value.(*phparray.Array)
	if !ok {
		return nil, c.unsupported(key)
	}
	arr = arr.Copy()
	for k, nested := range arr.All() {
		var lookup any = k
		if phparray.ToBool(key) {
			lookup = keyString(key) + "." + keyString(k)
		}
		cast, err := c.castValue(lookup, nested)
		if err != nil {
			return nil, err
		}
		arr.Set(k, cast)
	}
	if mapping, ok := element.(*Mapping); ok && arr.Len() > 1 {
		if definitionMapping, ok := mapping.DataDefinition().ToArray().Value("mapping").(*phparray.Array); ok {
			sorted := phparray.New()
			for k := range definitionMapping.All() {
				if arr.Has(k) {
					sorted.Set(k, arr.Value(k))
				}
			}
			for k, v := range arr.All() {
				sorted.Set(k, v)
			}
			arr = sorted
		}
	}
	if seq, ok := element.(*Sequence); ok {
		if def, ok := seq.DataDefinition().(*SequenceDataDefinition); ok {
			switch def.OrderBy() {
			case "key":
				arr = phparray.Ksort(arr)
			case "value":
				values := arr.Values()
				sort.SliceStable(values, func(i, j int) bool { return phparray.Compare(values[i], values[j]) < 0 })
				arr = phparray.List(values...)
			}
		}
	}
	return arr, nil
}
