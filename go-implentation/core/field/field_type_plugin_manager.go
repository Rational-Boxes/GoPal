package field

import (
	"context"
	"sort"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// FieldTypePluginSubdir is the subdirectory field type plugins are found in.
const FieldTypePluginSubdir = "Plugin/Field/FieldType"

// CoreNamespace is the namespace of the core field types.
const CoreNamespace = `Drupal\Core\Field`

// FallbackCategory is FieldTypeCategoryManagerInterface::FALLBACK_CATEGORY.
const FallbackCategory = "general"

// RegisterFieldType records a #[FieldType] attribute of a class in namespace. Unset keys
// get the attribute's defaults (description NULL, category "", weight 0, no_ui FALSE,
// constraints [] …). A label given as a string becomes translatable markup.
func RegisterFieldType(namespace string, definition *phparray.Array) {
	def := phparray.Of(
		"id", nil, "label", nil, "description", nil,
		"category", "", "weight", int64(0),
		"default_widget", nil, "default_formatter", nil,
		"no_ui", false, "list_class", nil, "cardinality", nil,
		"constraints", phparray.New(), "config_dependencies", phparray.New(),
		"column_groups", phparray.New(), "serialized_property_names", phparray.New(),
		"deriver", nil, "module", nil,
	)
	for k, v := range definition.All() {
		if s, ok := v.(string); ok && k == "label" {
			v = stringtranslation.NewTranslatableMarkup(s, nil, nil, nil)
		}
		def.Set(k, v)
	}
	plugin.RegisterDefinition(FieldTypePluginSubdir, namespace, def)
}

// FieldTypeCategoryManagerInterface is the part of FieldTypeCategoryManagerInterface the
// field type manager uses: the category definitions by ID.
type FieldTypeCategoryManagerInterface interface {
	Definitions() *phparray.Array
}

// ServiceContainer is what the field type manager takes services from for field type
// static methods that use \Drupal in PHP (entity_type.manager, uuid, module_handler …).
type ServiceContainer interface {
	Service(id string) any
}

// FieldTypePluginManager is Drupal\Core\Field\FieldTypePluginManager, the
// plugin.manager.field.field_type service: the field types registered for its namespaces.
type FieldTypePluginManager struct {
	plugins plugin.DefaultPluginManager

	// TypedDataManager creates field item lists and items.
	TypedDataManager typeddata.TypedDataManagerInterface
	// CategoryManager is plugin.manager.field.field_type_category.
	CategoryManager FieldTypeCategoryManagerInterface
	// ModuleHandler alters the UI definitions and preconfigured options.
	ModuleHandler plugin.Alterer
	// Container gives field type static methods the services PHP takes from \Drupal.
	Container ServiceContainer
	// StringTranslation is the string_translation service.
	StringTranslation stringtranslation.Translation
	// Assertions is zend.assertions: when set, a failed assert() is an error wrapping
	// utility.ErrAssertion; otherwise execution goes on as PHP's does with assertions off.
	Assertions bool
}

var (
	_ FieldTypePluginManagerInterface = (*FieldTypePluginManager)(nil)
	_ FieldItemListFactory            = (*FieldTypePluginManager)(nil)
	_ FieldItemFactory                = (*FieldTypePluginManager)(nil)
)

// NewFieldTypePluginManager is `new FieldTypePluginManager($namespaces, $cache_backend,
// $module_handler, $typed_data_manager, $field_type_category_manager)`: the field types
// registered for namespaces, altered by hook_field_info_alter(). Assertions are on, as in
// Drupal's tests and development sites.
func NewFieldTypePluginManager(namespaces []string, moduleHandler plugin.Alterer, typedDataManager typeddata.TypedDataManagerInterface, categoryManager FieldTypeCategoryManagerInterface) *FieldTypePluginManager {
	m := &FieldTypePluginManager{
		TypedDataManager: typedDataManager,
		CategoryManager:  categoryManager,
		ModuleHandler:    moduleHandler,
		Assertions:       true,
	}
	m.plugins.Discovery = plugin.NewAttributeClassDiscovery(FieldTypePluginSubdir, namespaces)
	m.plugins.ModuleHandler = moduleHandler
	m.plugins.AlterHook = "field_info"
	m.plugins.ProcessDefinition = m.processDefinition
	return m
}

// PluginManager returns the underlying plugin manager (its Discovery can be replaced, as
// tests do by reflection in PHP).
func (m *FieldTypePluginManager) PluginManager() *plugin.DefaultPluginManager { return &m.plugins }

// Service returns a service of the manager's container, nil without one.
func (m *FieldTypePluginManager) Service(id string) any {
	if m.Container == nil {
		return nil
	}
	return m.Container.Service(id)
}

// TypedDataManagerService returns the typed data manager.
func (m *FieldTypePluginManager) TypedDataManagerService() typeddata.TypedDataManagerInterface {
	return m.TypedDataManager
}

// processDefinition is processDefinition(): the default list class and category.
func (m *FieldTypePluginManager) processDefinition(definition *phparray.Array, _ string) error {
	if definition.Value("list_class") == nil {
		definition.Set("list_class", `\`+ClassFieldItemList)
	}
	if !phparray.ToBool(definition.Value("category")) {
		definition.Set("category", FallbackCategory)
	}
	return nil
}

// Definitions is getDefinitions().
func (m *FieldTypePluginManager) Definitions() *phparray.Array { return m.plugins.Definitions() }

// Definition is getDefinition(): nil without an error when exceptionOnInvalid is false and
// the field type is unknown.
func (m *FieldTypePluginManager) Definition(fieldType string, exceptionOnInvalid bool) (*phparray.Array, error) {
	d, err := m.plugins.Definition(fieldType, exceptionOnInvalid)
	if err != nil {
		return nil, err
	}
	def, _ := d.(*phparray.Array)
	return def, nil
}

// HasDefinition is hasDefinition().
func (m *FieldTypePluginManager) HasDefinition(fieldType string) bool {
	return m.plugins.HasDefinition(fieldType)
}

// ClearCachedDefinitions is clearCachedDefinitions().
func (m *FieldTypePluginManager) ClearCachedDefinitions() { m.plugins.ClearCachedDefinitions() }

// classOf is DefaultFactory::getPluginClass() for a field type, nil for unknown types.
func (m *FieldTypePluginManager) classOf(fieldType string) *Class {
	def, _ := m.Definition(fieldType, false)
	if def == nil || !phparray.ToBool(def.Value("class")) {
		return nil
	}
	return LookupClass(phparray.ScalarString(def.Value("class")))
}

// CreateInstance is createInstance($field_type, ['field_definition' => …, 'name' => …,
// 'parent' => …]): an item of the field type.
func (m *FieldTypePluginManager) CreateInstance(fieldType string, fieldDefinition FieldDefinitionInterface, name any, parent typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
	if m.TypedDataManager == nil {
		return nil, errorf(ErrLogic, "no typed data manager")
	}
	return m.TypedDataManager.CreateInstance("field_item:"+fieldType, fieldDefinition.ItemDefinition(), name, parent)
}

// CreateFieldItemList is createFieldItemList(): the entity's typed data property, created
// from a prototype.
func (m *FieldTypePluginManager) CreateFieldItemList(entity FieldableEntity, fieldName string, values any) (FieldItemListInterface, error) {
	if m.TypedDataManager == nil {
		return nil, errorf(ErrLogic, "no typed data manager")
	}
	e, ok := entity.(interface {
		TypedData() (typeddata.TypedDataInterface, error)
	})
	if !ok {
		return nil, errorf(ErrInvalidArgument, "the entity has no typed data")
	}
	data, err := e.TypedData()
	if err != nil {
		return nil, err
	}
	p, err := m.TypedDataManager.PropertyInstance(data, fieldName, values)
	if err != nil {
		return nil, err
	}
	list, ok := p.(FieldItemListInterface)
	if !ok {
		return nil, errorf(ErrLogic, "field "+fieldName+" is not a field item list")
	}
	return list, nil
}

// CreateFieldItem is createFieldItem().
func (m *FieldTypePluginManager) CreateFieldItem(items FieldItemListInterface, index int, values any) (typeddata.TypedDataInterface, error) {
	if m.TypedDataManager == nil {
		return nil, errorf(ErrLogic, "no typed data manager")
	}
	return m.TypedDataManager.PropertyInstance(items, index, values)
}

// DefaultStorageSettings is getDefaultStorageSettings().
func (m *FieldTypePluginManager) DefaultStorageSettings(fieldType string) *phparray.Array {
	if c := m.classOf(fieldType); c != nil && c.DefaultStorageSettings != nil {
		return c.DefaultStorageSettings()
	}
	return phparray.New()
}

// DefaultFieldSettings is getDefaultFieldSettings().
func (m *FieldTypePluginManager) DefaultFieldSettings(fieldType string) *phparray.Array {
	if c := m.classOf(fieldType); c != nil && c.DefaultFieldSettings != nil {
		return c.DefaultFieldSettings()
	}
	return phparray.New()
}

// StorageSettingsSummary is getStorageSettingsSummary().
func (m *FieldTypePluginManager) StorageSettingsSummary(storage FieldStorageDefinitionInterface) []any {
	if c := m.classOf(storage.Type()); c != nil && c.StorageSettingsSummary != nil {
		return c.StorageSettingsSummary(storage)
	}
	return []any{}
}

// FieldSettingsSummary is getFieldSettingsSummary().
func (m *FieldTypePluginManager) FieldSettingsSummary(definition FieldDefinitionInterface) []any {
	if c := m.classOf(definition.Type()); c != nil && c.FieldSettingsSummary != nil {
		return c.FieldSettingsSummary(definition)
	}
	return []any{}
}

// SortedDefinitions is CategorizingPluginManagerTrait::getSortedDefinitions(): by category,
// then label (natural, case-insensitive). nil definitions is getDefinitions().
func (m *FieldTypePluginManager) SortedDefinitions(definitions *phparray.Array, labelKey string) *phparray.Array {
	if definitions == nil {
		definitions = m.Definitions()
	}
	if labelKey == "" {
		labelKey = "label"
	}
	keys := definitions.Keys()
	str := func(k any, key string) string {
		d, _ := definitions.Value(k).(*phparray.Array)
		if d == nil {
			return ""
		}
		return phpString(d.Value(key))
	}
	sort.SliceStable(keys, func(i, j int) bool {
		ci, cj := str(keys[i], "category"), str(keys[j], "category")
		if ci != cj {
			return phparray.NatCompare(ci, cj, true) < 0
		}
		return phparray.NatCompare(str(keys[i], labelKey), str(keys[j], labelKey), true) < 0
	})
	out := phparray.New()
	for _, k := range keys {
		out.Set(k, definitions.Value(k))
	}
	return out
}

// phpString is PHP's (string) cast for definition values (strings and markup).
func phpString(v any) string {
	if s, ok := v.(interface{ String() string }); ok {
		return s.String()
	}
	return phparray.ScalarString(v)
}

// groupedDefinitionsTrait is CategorizingPluginManagerTrait::getGroupedDefinitions().
func (m *FieldTypePluginManager) groupedDefinitionsTrait(definitions *phparray.Array, labelKey string) *phparray.Array {
	grouped := phparray.New()
	for id, d := range m.SortedDefinitions(definitions, labelKey).All() {
		def, _ := d.(*phparray.Array)
		var category string
		if def != nil {
			category = phpString(def.Value("category"))
		}
		group, _ := grouped.Value(category).(*phparray.Array)
		if group == nil {
			group = phparray.New()
			grouped.Set(category, group)
		}
		group.Set(id, d)
	}
	return grouped
}

// GroupedDefinitions is getGroupedDefinitions($definitions, $label_key,
// $category_label_key): the definitions grouped by their category's label. nil
// definitions is getDefinitions(); "" keys are "label". A category that does not exist is
// a failed assertion; with assertions off its definitions join the fallback category.
func (m *FieldTypePluginManager) GroupedDefinitions(definitions *phparray.Array, labelKey, categoryLabelKey string) (*phparray.Array, error) {
	if categoryLabelKey == "" {
		categoryLabelKey = "label"
	}
	grouped := m.groupedDefinitionsTrait(definitions, labelKey)
	categoryInfo := phparray.New()
	if m.CategoryManager != nil {
		if c := m.CategoryManager.Definitions(); c != nil {
			categoryInfo = c
		}
	}
	// Ensure that all the referenced categories exist.
	for _, group := range grouped.Keys() {
		if categoryInfo.Has(group) {
			continue
		}
		if m.Assertions {
			return nil, &assertionError{msg: `"` + phparray.ScalarString(group) + `" must be defined in MODULE_NAME.field_type_categories.yml`}
		}
		fallback, _ := grouped.Value(FallbackCategory).(*phparray.Array)
		if fallback == nil {
			fallback = phparray.New()
			grouped.Set(FallbackCategory, fallback)
		}
		if defs, ok := grouped.Value(group).(*phparray.Array); ok {
			for id, d := range defs.All() {
				if !fallback.Has(id) {
					fallback.Set(id, d)
				}
			}
		}
		grouped.Delete(group)
	}
	normalized := phparray.New()
	for group, defs := range grouped.All() {
		var label string
		if info, ok := categoryInfo.Value(group).(*phparray.Array); ok {
			label = phpString(info.Value(categoryLabelKey))
		}
		normalized.Set(label, defs)
	}
	return normalized, nil
}

type assertionError struct{ msg string }

func (e *assertionError) Error() string        { return e.msg }
func (e *assertionError) Is(target error) bool { return target == utility.ErrAssertion }

// UIDefinitions is getUiDefinitions(): the field types Field UI offers, with their
// preconfigured options.
func (m *FieldTypePluginManager) UIDefinitions() *phparray.Array {
	definitions := phparray.New()
	for id, d := range m.Definitions().All() {
		def, _ := d.(*phparray.Array)
		// Filter out definitions that can not be configured in Field UI.
		if def != nil && phparray.ToBool(def.Value("no_ui")) {
			continue
		}
		definitions.Set(id, d)
	}
	// Add preconfigured definitions.
	for _, id := range definitions.Keys() {
		def, _ := definitions.Value(id).(*phparray.Array)
		if def == nil {
			continue
		}
		c := LookupClass(phparray.ScalarString(def.Value("class")))
		if c == nil || c.PreconfiguredOptions == nil {
			continue
		}
		for key, o := range m.PreconfiguredOptions(phparray.ScalarString(def.Value("id"))).All() {
			option, _ := o.(*phparray.Array)
			merged := phparray.New()
			if option != nil {
				for _, k := range []string{"label", "category", "weight", "description"} {
					if option.Has(k) {
						merged.Set(k, option.Value(k))
					}
				}
			}
			for k, v := range def.All() {
				if !merged.Has(k) {
					merged.Set(k, v)
				}
			}
			definitions.Set("field_ui:"+phparray.ScalarString(id)+":"+phparray.ScalarString(key), merged)
		}
	}
	return definitions
}

// EntityTypeUIDefinitions is getEntityTypeUiDefinitions(): the UI definitions, altered by
// hook_field_info_entity_type_ui_definitions_alter() for the entity type.
func (m *FieldTypePluginManager) EntityTypeUIDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error) {
	// A copy: PHP's alter receives its own array, not the cached definitions.
	definitions := m.UIDefinitions().Copy()
	if m.ModuleHandler != nil {
		if err := m.ModuleHandler.Alter(ctx, "field_info_entity_type_ui_definitions", definitions, entityTypeID, nil); err != nil {
			return nil, err
		}
	}
	return definitions, nil
}

// PreconfiguredOptions is getPreconfiguredOptions(), altered by
// hook_field_ui_preconfigured_options_alter().
func (m *FieldTypePluginManager) PreconfiguredOptions(fieldType string) *phparray.Array {
	options := phparray.New()
	if c := m.classOf(fieldType); c != nil && c.PreconfiguredOptions != nil {
		options = c.PreconfiguredOptions()
		if m.ModuleHandler != nil {
			_ = m.ModuleHandler.Alter(backgroundContext(), "field_ui_preconfigured_options", options, fieldType, nil)
		}
	}
	return options
}

// PluginClass is getPluginClass().
func (m *FieldTypePluginManager) PluginClass(fieldType string) (string, error) {
	def, err := m.Definition(fieldType, true)
	if err != nil {
		return "", err
	}
	return phparray.ScalarString(def.Value("class")), nil
}
