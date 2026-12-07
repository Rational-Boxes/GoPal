package entity

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// EntityTypeInterface constants.
const (
	// IDMaxLength is EntityTypeInterface::ID_MAX_LENGTH.
	IDMaxLength = 32
	// BundleMaxLength is EntityTypeInterface::BUNDLE_MAX_LENGTH.
	BundleMaxLength = 32
)

// PHP class and interface names used by definitions and is_a() checks.
const (
	ClassEntityInterface                    = `Drupal\Core\Entity\EntityInterface`
	ClassEntityBase                         = `Drupal\Core\Entity\EntityBase`
	ClassContentEntityInterface             = `Drupal\Core\Entity\ContentEntityInterface`
	ClassFieldableEntityInterface           = `Drupal\Core\Entity\FieldableEntityInterface`
	ClassRevisionableInterface              = `Drupal\Core\Entity\RevisionableInterface`
	ClassTranslatableInterface              = `Drupal\Core\Entity\TranslatableInterface`
	ClassEntityChangedInterface             = `Drupal\Core\Entity\EntityChangedInterface`
	ClassEntityPublishedInterface           = `Drupal\Core\Entity\EntityPublishedInterface`
	ClassEntityHandlerInterface             = `Drupal\Core\Entity\EntityHandlerInterface`
	ClassEntityHandlerBase                  = `Drupal\Core\Entity\EntityHandlerBase`
	ClassEntityStorageInterface             = `Drupal\Core\Entity\EntityStorageInterface`
	ClassEntityStorageBase                  = `Drupal\Core\Entity\EntityStorageBase`
	ClassEntityAccessControlHandler         = `Drupal\Core\Entity\EntityAccessControlHandler`
	ClassEntityAccessControlHandlerIface    = `Drupal\Core\Entity\EntityAccessControlHandlerInterface`
	ClassEntityWithPluginCollectionIface    = `Drupal\Core\Entity\EntityWithPluginCollectionInterface`
	ClassKeyValueEntityStorage              = `Drupal\Core\Entity\KeyValueStore\KeyValueEntityStorage`
	ClassContentEntityStorageBase           = `Drupal\Core\Entity\ContentEntityStorageBase`
	ClassSqlContentEntityStorage            = `Drupal\Core\Entity\Sql\SqlContentEntityStorage`
	ClassEntityTypeInterface                = `Drupal\Core\Entity\EntityTypeInterface`
	ClassEntityViewBuilder                  = `Drupal\Core\Entity\EntityViewBuilder`
	ClassEntityListBuilder                  = `Drupal\Core\Entity\EntityListBuilder`
	ClassEntityFormInterface                = `Drupal\Core\Entity\EntityFormInterface`
	ClassEntityForm                         = `Drupal\Core\Entity\EntityForm`
	ClassContentEntityBase                  = `Drupal\Core\Entity\ContentEntityBase`
	ClassConfigEntityInterface              = `Drupal\Core\Config\Entity\ConfigEntityInterface`
	ClassThirdPartySettingsInterface        = `Drupal\Core\Config\Entity\ThirdPartySettingsInterface`
	ClassSynchronizableInterface            = `Drupal\Core\Entity\SynchronizableInterface`
	ClassRevisionLogInterface               = `Drupal\Core\Entity\RevisionLogInterface`
	ClassEntityDescriptionInterface         = `Drupal\Core\Entity\EntityDescriptionInterface`
	ClassTranslatableRevisionableInterface  = `Drupal\Core\Entity\TranslatableRevisionableInterface`
	ClassEntityPublishedTraitBaseFieldsHint = `Drupal\Core\Entity\EntityPublishedTrait`
)

func init() {
	for _, i := range []string{ClassEntityInterface, ClassFieldableEntityInterface, ClassRevisionableInterface,
		ClassTranslatableInterface, ClassEntityChangedInterface, ClassEntityPublishedInterface,
		ClassEntityHandlerInterface, ClassEntityStorageInterface, ClassEntityAccessControlHandlerIface,
		ClassEntityWithPluginCollectionIface, ClassEntityTypeInterface, ClassEntityFormInterface,
		ClassConfigEntityInterface, ClassThirdPartySettingsInterface, ClassSynchronizableInterface,
		ClassRevisionLogInterface, ClassEntityDescriptionInterface} {
		RegisterClass(Class{Name: i, Abstract: true})
	}
	RegisterClass(Class{Name: ClassContentEntityInterface, Abstract: true,
		Interfaces: []string{ClassFieldableEntityInterface, ClassRevisionableInterface, ClassTranslatableInterface,
			ClassEntityInterface, ClassSynchronizableInterface}})
	RegisterClass(Class{Name: ClassTranslatableRevisionableInterface, Abstract: true,
		Interfaces: []string{ClassTranslatableInterface, ClassRevisionableInterface}})
	RegisterClass(Class{Name: ClassEntityBase, Abstract: true, Interfaces: []string{ClassEntityInterface}})
	RegisterClass(Class{Name: ClassEntityHandlerBase, Abstract: true})
	RegisterClass(Class{Name: ClassEntityStorageBase, Parent: ClassEntityHandlerBase, Abstract: true,
		Interfaces: []string{ClassEntityStorageInterface, ClassEntityHandlerInterface}})
	RegisterClass(Class{Name: ClassContentEntityStorageInterface, Abstract: true,
		Interfaces: []string{ClassEntityStorageInterface}})
	RegisterClass(Class{Name: ClassContentEntityStorageBase, Parent: ClassEntityStorageBase, Abstract: true,
		Interfaces: []string{ClassContentEntityStorageInterface}})
	RegisterClass(Class{Name: ClassSqlContentEntityStorage, Parent: ClassContentEntityStorageBase})
	RegisterClass(Class{Name: ClassKeyValueEntityStorage, Parent: ClassEntityStorageBase})
	RegisterClass(Class{Name: ClassEntityAccessControlHandler, Parent: ClassEntityHandlerBase,
		Interfaces: []string{ClassEntityAccessControlHandlerIface, ClassEntityHandlerInterface},
		Handler:    newEntityAccessControlHandlerInstance})
	RegisterClass(Class{Name: ClassEntityViewBuilder, Parent: ClassEntityHandlerBase, Interfaces: []string{ClassEntityHandlerInterface}})
	RegisterClass(Class{Name: ClassEntityListBuilder, Parent: ClassEntityHandlerBase, Interfaces: []string{ClassEntityHandlerInterface}})
	RegisterClass(Class{Name: ClassEntityForm, Interfaces: []string{ClassEntityFormInterface}})
	RegisterClass(Class{Name: ClassContentEntityBase, Parent: ClassEntityBase, Abstract: true,
		Interfaces: []string{ClassContentEntityInterface, ClassTranslatableRevisionableInterface}})
}

// EntityTypeInterface is Drupal\Core\Entity\EntityTypeInterface. PHP's FALSE and NULL
// results for strings (getKey(), getHandlerClass(), getAdminPermission() …) are "".
type EntityTypeInterface interface {
	ID() string
	Provider() string
	Class() string
	SetClass(class string) EntityTypeInterface
	Get(property string) any
	Set(property string, value any) EntityTypeInterface
	IsInternal() bool
	IsStaticallyCacheable() bool
	IsRenderCacheable() bool
	IsPersistentlyCacheable() bool
	Keys() *phparray.Array
	Key(key string) string
	HasKey(key string) bool
	OriginalClass() string
	DecoratedClasses() []string
	EntityClassImplements(iface string) bool
	HandlerClasses() *phparray.Array
	HandlerClass(handlerType, nested string) string
	SetHandlerClass(handlerType string, value any) EntityTypeInterface
	HasHandlerClass(handlerType, nested string) bool
	StorageClass() string
	SetStorageClass(class string) (EntityTypeInterface, error)
	FormClass(operation string) string
	SetFormClass(operation, class string) EntityTypeInterface
	HasFormClasses() bool
	HasRouteProviders() bool
	ListBuilderClass() string
	SetListBuilderClass(class string) EntityTypeInterface
	HasListBuilderClass() bool
	ViewBuilderClass() string
	SetViewBuilderClass(class string) EntityTypeInterface
	HasViewBuilderClass() bool
	RouteProviderClasses() *phparray.Array
	AccessControlClass() string
	SetAccessClass(class string) EntityTypeInterface
	AdminPermission() string
	CollectionPermission() string
	PermissionGranularity() string
	LinkTemplates() *phparray.Array
	LinkTemplate(key string) string
	HasLinkTemplate(key string) bool
	SetLinkTemplate(key, path string) (EntityTypeInterface, error)
	BundleEntityType() string
	BundleOf() string
	BundleLabel() (string, error)
	BaseTable() string
	ShowRevisionUI() bool
	IsTranslatable() bool
	IsRevisionable() bool
	RevisionDataTable() string
	RevisionTable() string
	DataTable() string
	Label() any
	CollectionLabel() any
	SingularLabel() any
	PluralLabel() any
	CountLabel(count int) *stringtranslation.PluralTranslatableMarkup
	URICallback() any
	Group() string
	GroupLabel() any
	ListCacheContexts() []string
	ListCacheTags() []string
	BundleListCacheTags(bundle string) []string
	ConfigDependencyKey() string
	IsCommonReferenceTarget() bool
	Constraints() *phparray.Array
	SetConstraints(constraints *phparray.Array) EntityTypeInterface
	AddConstraint(name string, options any) EntityTypeInterface
	BundleConfigDependency(ctx context.Context, bundle string) (*phparray.Array, error)
	HasIntegerID() bool
	SetStringTranslation(t stringtranslation.Translation)
	// SetServices gives the entity type the services PHP takes from \Drupal
	// (getBundleLabel(), getBundleConfigDependency()).
	SetServices(s *Services)
}

// entityTypeDefaults are the declared properties of EntityType (and PluginDefinition) with
// their default values. Array defaults are built fresh for each entity type.
func entityTypeDefaults() map[string]any {
	return map[string]any{
		"id": nil, "class": nil, "provider": nil,
		"static_cache": true, "render_cache": true, "persistent_cache": true,
		"entity_keys": phparray.New(), "originalClass": nil, "decoratedClasses": phparray.New(),
		"handlers": phparray.New(), "admin_permission": nil, "collection_permission": nil,
		"permission_granularity": "entity_type", "links": phparray.New(),
		"bundle_entity_type": nil, "bundle_of": nil, "bundle_label": nil, "base_table": nil,
		"revision_data_table": nil, "revision_table": nil, "data_table": nil,
		"internal": false, "translatable": false, "show_revision_ui": false,
		"label": "", "label_collection": "", "label_singular": "", "label_plural": "",
		"label_count": phparray.New(), "uri_callback": nil, "group": nil, "group_label": nil,
		"field_ui_base_route": nil, "common_reference_target": false,
		"list_cache_contexts": phparray.New(), "list_cache_tags": phparray.New(),
		"constraints": phparray.New(), "additional": phparray.New(),
	}
}

// EntityTypeOptions let a subclass (ConfigEntityType, ContentEntityType) extend EntityType's
// constructor.
type EntityTypeOptions struct {
	// Properties are the subclass's declared properties with their defaults.
	Properties map[string]any
	// CheckStorageClass is the subclass's checkStorageClass().
	CheckStorageClass func(class string) error
}

// EntityType is Drupal\Core\Entity\EntityType. Its properties are kept as PHP values: arrays
// are *phparray.Array and labels a string or a *stringtranslation.TranslatableMarkup.
type EntityType struct {
	stringtranslation.StringTranslationTrait

	this         EntityTypeInterface
	props        map[string]any
	checkStorage func(class string) error
	services     *Services
}

var _ EntityTypeInterface = (*EntityType)(nil)

// NewEntityType is `new EntityType($definition)`.
func NewEntityType(definition *phparray.Array) (*EntityType, error) {
	return NewEntityTypeWith(definition, EntityTypeOptions{})
}

// NewEntityTypeWith is EntityType's constructor as a subclass calls it.
func NewEntityTypeWith(definition *phparray.Array, opts EntityTypeOptions) (*EntityType, error) {
	if definition == nil {
		definition = phparray.New()
	}
	t := &EntityType{props: entityTypeDefaults(), checkStorage: opts.CheckStorageClass}
	t.this = t
	for k, v := range opts.Properties {
		if a, ok := v.(*phparray.Array); ok {
			v = a.Copy()
		}
		t.props[k] = v
	}
	defID := phparray.ScalarString(definition.Value("id"))
	entityTypeID := defID
	if strings.Contains(defID, plugin.DerivativeSeparator) {
		parts := strings.Split(defID, plugin.DerivativeSeparator)
		entityTypeID = parts[0]
		if bundle := parts[1]; utf8.RuneCountInString(bundle) > BundleMaxLength {
			return nil, Errorf(ErrEntityTypeIDLength, "Attempt to create an entity type bundle class with an ID longer than %d characters: %s.", BundleMaxLength, bundle)
		}
	}
	if utf8.RuneCountInString(entityTypeID) > IDMaxLength {
		return nil, Errorf(ErrEntityTypeIDLength, "Attempt to create an entity type with an ID longer than %d characters: %s.", IDMaxLength, entityTypeID)
	}
	for k, v := range definition.All() {
		t.Set(phparray.ScalarString(k), v)
	}
	// Ensure defaults.
	keys := t.Keys()
	union(keys, phparray.Of("revision", "", "bundle", "", "langcode", "",
		"default_langcode", "default_langcode", "revision_translation_affected", "revision_translation_affected"))
	handlers := t.HandlerClasses()
	union(handlers, phparray.Of("access", ClassEntityAccessControlHandler))
	if v, ok := handlers.Get("storage"); ok && v != nil {
		if err := t.checkStorageClass(phparray.ScalarString(v)); err != nil {
			return nil, err
		}
	}
	if t.EntityClassImplements(ClassEntityChangedInterface) {
		t.AddConstraint("EntityChanged", nil)
	}
	if t.EntityClassImplements(ClassContentEntityInterface) {
		t.AddConstraint("EntityUntranslatableFields", nil)
	}
	if !phparray.ToBool(t.props["list_cache_tags"]) {
		t.props["list_cache_tags"] = phparray.List(defID + "_list")
	}
	return t, nil
}

// SetThis makes a subclass value the receiver of EntityType's calls to overridable methods.
func (t *EntityType) SetThis(this EntityTypeInterface) { t.this = this }

func (t *EntityType) checkStorageClass(class string) error {
	if t.checkStorage != nil {
		return t.checkStorage(class)
	}
	return nil
}

// union is PHP's `$a += $b` on arrays.
func union(a, b *phparray.Array) {
	for k, v := range b.All() {
		if !a.Has(k) {
			a.Set(k, v)
		}
	}
}

// arrayProp returns an array property, replacing a non-array value by an empty array so it
// can be written to.
func (t *EntityType) arrayProp(name string) *phparray.Array {
	if a, ok := t.props[name].(*phparray.Array); ok && a != nil {
		return a
	}
	a := phparray.New()
	t.props[name] = a
	return a
}

// ToString is PHP's string conversion of a definition value (strings, markup, scalars).
func ToString(v any) string {
	switch x := v.(type) {
	case interface{ String() string }:
		if x == nil {
			return ""
		}
		return x.String()
	}
	return phparray.ScalarString(v)
}

func stringList(v any) []string {
	out := []string{}
	switch x := v.(type) {
	case *phparray.Array:
		for _, e := range x.Values() {
			out = append(out, ToString(e))
		}
	case []string:
		out = append(out, x...)
	}
	return out
}

// Get is get(): a declared property, or one from the "additional" array.
func (t *EntityType) Get(property string) any {
	if v, ok := t.props[property]; ok {
		return v
	}
	return t.arrayProp("additional").Value(property)
}

// Set is set().
func (t *EntityType) Set(property string, value any) EntityTypeInterface {
	switch _, declared := t.props[property]; {
	case property == "class":
		t.SetClass(ToString(value))
	case declared:
		t.props[property] = value
	default:
		t.arrayProp("additional").Set(property, value)
	}
	return t.this
}

// ID is id().
func (t *EntityType) ID() string { return ToString(t.props["id"]) }

// Provider is getProvider().
func (t *EntityType) Provider() string { return ToString(t.props["provider"]) }

// Class is getClass().
func (t *EntityType) Class() string { return ToString(t.props["class"]) }

// SetClass is setClass(): a replaced class is recorded as decorated.
func (t *EntityType) SetClass(class string) EntityTypeInterface {
	if cur := t.Class(); cur != "" {
		if ToString(t.props["originalClass"]) == "" {
			t.props["originalClass"] = cur
		}
		t.arrayProp("decoratedClasses").Append(cur)
	}
	t.props["class"] = class
	return t.this
}

// OriginalClass is the deprecated getOriginalClass().
func (t *EntityType) OriginalClass() string {
	if c := ToString(t.props["originalClass"]); c != "" {
		return c
	}
	return t.Class()
}

// DecoratedClasses is getDecoratedClasses().
func (t *EntityType) DecoratedClasses() []string { return stringList(t.props["decoratedClasses"]) }

// EntityClassImplements is entityClassImplements(): is_subclass_of() on the entity class.
func (t *EntityType) EntityClassImplements(iface string) bool {
	return IsSubclassOf(t.this.Class(), iface)
}

// IsInternal is isInternal().
func (t *EntityType) IsInternal() bool { return phparray.ToBool(t.props["internal"]) }

// IsStaticallyCacheable is isStaticallyCacheable().
func (t *EntityType) IsStaticallyCacheable() bool { return phparray.ToBool(t.props["static_cache"]) }

// IsRenderCacheable is isRenderCacheable().
func (t *EntityType) IsRenderCacheable() bool { return phparray.ToBool(t.props["render_cache"]) }

// IsPersistentlyCacheable is isPersistentlyCacheable().
func (t *EntityType) IsPersistentlyCacheable() bool {
	return phparray.ToBool(t.props["persistent_cache"])
}

// Keys is getKeys().
func (t *EntityType) Keys() *phparray.Array { return t.arrayProp("entity_keys") }

// Key is getKey(): the key's field name, "" for none (PHP FALSE).
func (t *EntityType) Key(key string) string { return ToString(t.this.Keys().Value(key)) }

// HasKey is hasKey().
func (t *EntityType) HasKey(key string) bool { return phparray.ToBool(t.this.Keys().Value(key)) }

// HandlerClasses is getHandlerClasses().
func (t *EntityType) HandlerClasses() *phparray.Array { return t.arrayProp("handlers") }

// HandlerClass is getHandlerClass(): "" (NULL) unless the class exists.
func (t *EntityType) HandlerClass(handlerType, nested string) string {
	if !t.this.HasHandlerClass(handlerType, nested) {
		return ""
	}
	v := t.this.HandlerClasses().Value(handlerType)
	if nested != "" {
		if a, ok := v.(*phparray.Array); ok {
			return ToString(a.Value(nested))
		}
		return ""
	}
	return ToString(v)
}

// SetHandlerClass is setHandlerClass().
func (t *EntityType) SetHandlerClass(handlerType string, value any) EntityTypeInterface {
	t.HandlerClasses().Set(handlerType, value)
	return t.this
}

// HasHandlerClass is hasHandlerClass(): the handler is set and its class exists.
func (t *EntityType) HasHandlerClass(handlerType, nested string) bool {
	v, ok := t.this.HandlerClasses().Get(handlerType)
	if !ok || v == nil {
		return false
	}
	if nested != "" {
		a, isArr := v.(*phparray.Array)
		if !isArr {
			return false
		}
		if v, ok = a.Get(nested); !ok || v == nil {
			return false
		}
	}
	return ClassExists(ToString(v))
}

// StorageClass is getStorageClass().
func (t *EntityType) StorageClass() string { return t.this.HandlerClass("storage", "") }

// SetStorageClass is setStorageClass().
func (t *EntityType) SetStorageClass(class string) (EntityTypeInterface, error) {
	if err := t.checkStorageClass(class); err != nil {
		return nil, err
	}
	t.HandlerClasses().Set("storage", class)
	return t.this, nil
}

// FormClass is getFormClass().
func (t *EntityType) FormClass(operation string) string {
	return t.this.HandlerClass("form", operation)
}

// SetFormClass is setFormClass().
func (t *EntityType) SetFormClass(operation, class string) EntityTypeInterface {
	h := t.HandlerClasses()
	forms, ok := h.Value("form").(*phparray.Array)
	if !ok {
		forms = phparray.New()
		h.Set("form", forms)
	}
	forms.Set(operation, class)
	return t.this
}

// HasFormClasses is hasFormClasses().
func (t *EntityType) HasFormClasses() bool { return phparray.ToBool(t.HandlerClasses().Value("form")) }

// HasRouteProviders is hasRouteProviders().
func (t *EntityType) HasRouteProviders() bool {
	return phparray.ToBool(t.HandlerClasses().Value("route_provider"))
}

// ListBuilderClass is getListBuilderClass().
func (t *EntityType) ListBuilderClass() string { return t.this.HandlerClass("list_builder", "") }

// SetListBuilderClass is setListBuilderClass().
func (t *EntityType) SetListBuilderClass(class string) EntityTypeInterface {
	t.HandlerClasses().Set("list_builder", class)
	return t.this
}

// HasListBuilderClass is hasListBuilderClass().
func (t *EntityType) HasListBuilderClass() bool { return t.this.HasHandlerClass("list_builder", "") }

// ViewBuilderClass is getViewBuilderClass().
func (t *EntityType) ViewBuilderClass() string { return t.this.HandlerClass("view_builder", "") }

// SetViewBuilderClass is setViewBuilderClass().
func (t *EntityType) SetViewBuilderClass(class string) EntityTypeInterface {
	t.HandlerClasses().Set("view_builder", class)
	return t.this
}

// HasViewBuilderClass is hasViewBuilderClass().
func (t *EntityType) HasViewBuilderClass() bool { return t.this.HasHandlerClass("view_builder", "") }

// RouteProviderClasses is getRouteProviderClasses().
func (t *EntityType) RouteProviderClasses() *phparray.Array {
	if a, ok := t.HandlerClasses().Value("route_provider").(*phparray.Array); ok && a.Len() > 0 {
		return a
	}
	return phparray.New()
}

// AccessControlClass is getAccessControlClass().
func (t *EntityType) AccessControlClass() string { return t.this.HandlerClass("access", "") }

// SetAccessClass is setAccessClass().
func (t *EntityType) SetAccessClass(class string) EntityTypeInterface {
	t.HandlerClasses().Set("access", class)
	return t.this
}

// AdminPermission is getAdminPermission(): "" for none (PHP FALSE).
func (t *EntityType) AdminPermission() string { return ToString(t.props["admin_permission"]) }

// CollectionPermission is getCollectionPermission().
func (t *EntityType) CollectionPermission() string {
	return ToString(t.props["collection_permission"])
}

// PermissionGranularity is getPermissionGranularity().
func (t *EntityType) PermissionGranularity() string {
	return ToString(t.props["permission_granularity"])
}

// LinkTemplates is getLinkTemplates().
func (t *EntityType) LinkTemplates() *phparray.Array { return t.arrayProp("links") }

// LinkTemplate is getLinkTemplate(): "" for none (PHP FALSE).
func (t *EntityType) LinkTemplate(key string) string {
	return ToString(t.this.LinkTemplates().Value(key))
}

// HasLinkTemplate is hasLinkTemplate().
func (t *EntityType) HasLinkTemplate(key string) bool {
	v, ok := t.this.LinkTemplates().Get(key)
	return ok && v != nil
}

// SetLinkTemplate is setLinkTemplate(): paths must start with a slash.
func (t *EntityType) SetLinkTemplate(key, path string) (EntityTypeInterface, error) {
	if !strings.HasPrefix(path, "/") {
		return nil, Errorf(ErrInvalidArgument, "Link templates accepts paths, which have to start with a leading slash.")
	}
	t.LinkTemplates().Set(key, path)
	return t.this, nil
}

// BundleEntityType is getBundleEntityType().
func (t *EntityType) BundleEntityType() string { return ToString(t.props["bundle_entity_type"]) }

// BundleOf is getBundleOf().
func (t *EntityType) BundleOf() string { return ToString(t.props["bundle_of"]) }

// BundleLabel is getBundleLabel(): the bundle label, the bundle entity type's label, or
// "@type_label bundle".
func (t *EntityType) BundleLabel() (string, error) {
	if l := t.props["bundle_label"]; phparray.ToBool(l) || isMarkup(l) {
		return ToString(l), nil
	}
	if b := t.this.BundleEntityType(); b != "" {
		if t.services == nil || t.services.EntityTypeManager == nil {
			return "", Errorf(ErrLogic, "no entity type manager to look up the bundle entity type %s", b)
		}
		def, err := t.services.EntityTypeManager.Definition(b, true)
		if err != nil {
			return "", err
		}
		return ToString(def.Label()), nil
	}
	return stringtranslation.NewTranslatableMarkup("@type_label bundle", render.Args{"@type_label": t.this.Label()}, nil, t.Translation).String(), nil
}

func isMarkup(v any) bool {
	_, ok := v.(interface{ String() string })
	return ok
}

// BaseTable is getBaseTable().
func (t *EntityType) BaseTable() string { return ToString(t.props["base_table"]) }

// ShowRevisionUI is showRevisionUi().
func (t *EntityType) ShowRevisionUI() bool {
	return t.this.IsRevisionable() && phparray.ToBool(t.props["show_revision_ui"])
}

// IsTranslatable is isTranslatable().
func (t *EntityType) IsTranslatable() bool { return phparray.ToBool(t.props["translatable"]) }

// IsRevisionable is isRevisionable(): a revision key is set.
func (t *EntityType) IsRevisionable() bool { return t.this.HasKey("revision") }

// RevisionDataTable is getRevisionDataTable().
func (t *EntityType) RevisionDataTable() string { return ToString(t.props["revision_data_table"]) }

// RevisionTable is getRevisionTable().
func (t *EntityType) RevisionTable() string { return ToString(t.props["revision_table"]) }

// DataTable is getDataTable().
func (t *EntityType) DataTable() string { return ToString(t.props["data_table"]) }

// Label is getLabel(): a string or translatable markup.
func (t *EntityType) Label() any { return t.props["label"] }

func emptyLabel(v any) bool { return !isMarkup(v) && !phparray.ToBool(v) }

// CollectionLabel is getCollectionLabel().
func (t *EntityType) CollectionLabel() any {
	if emptyLabel(t.props["label_collection"]) {
		t.props["label_collection"] = stringtranslation.NewTranslatableMarkup("@label entities", render.Args{"@label": t.this.Label()}, nil, t.Translation)
	}
	return t.props["label_collection"]
}

// SingularLabel is getSingularLabel().
func (t *EntityType) SingularLabel() any {
	if emptyLabel(t.props["label_singular"]) {
		t.props["label_singular"] = strings.ToLower(ToString(t.this.Label()))
	}
	return t.props["label_singular"]
}

// PluralLabel is getPluralLabel().
func (t *EntityType) PluralLabel() any {
	if emptyLabel(t.props["label_plural"]) {
		t.props["label_plural"] = stringtranslation.NewTranslatableMarkup("@label entities", render.Args{"@label": t.this.SingularLabel()}, nil, t.Translation)
	}
	return t.props["label_plural"]
}

// CountLabel is getCountLabel().
func (t *EntityType) CountLabel(count int) *stringtranslation.PluralTranslatableMarkup {
	lc, _ := t.props["label_count"].(*phparray.Array)
	if !phparray.ToBool(lc) {
		return t.FormatPlural(count, "@count @label", "@count @label entities", render.Args{"@label": t.this.SingularLabel()}, stringtranslation.Options{"context": "Entity type label"})
	}
	opts := stringtranslation.Options{}
	if c, ok := lc.Get("context"); ok && c != nil {
		opts["context"] = c
	}
	return t.FormatPlural(count, ToString(lc.Value("singular")), ToString(lc.Value("plural")), render.Args{}, opts)
}

// URICallback is the deprecated getUriCallback().
func (t *EntityType) URICallback() any { return t.props["uri_callback"] }

// Group is getGroup().
func (t *EntityType) Group() string { return ToString(t.props["group"]) }

// GroupLabel is getGroupLabel().
func (t *EntityType) GroupLabel() any {
	if l := t.props["group_label"]; !emptyLabel(l) {
		return l
	}
	return t.T("Other", nil, stringtranslation.Options{"context": "Entity type group"})
}

// ListCacheContexts is getListCacheContexts().
func (t *EntityType) ListCacheContexts() []string { return stringList(t.props["list_cache_contexts"]) }

// ListCacheTags is getListCacheTags().
func (t *EntityType) ListCacheTags() []string { return stringList(t.props["list_cache_tags"]) }

// BundleListCacheTags is getBundleListCacheTags().
func (t *EntityType) BundleListCacheTags(bundle string) []string {
	return []string{t.this.ID() + "_list:" + bundle}
}

// ConfigDependencyKey is getConfigDependencyKey().
func (t *EntityType) ConfigDependencyKey() string { return "content" }

// IsCommonReferenceTarget is isCommonReferenceTarget().
func (t *EntityType) IsCommonReferenceTarget() bool {
	return phparray.ToBool(t.props["common_reference_target"])
}

// Constraints is getConstraints().
func (t *EntityType) Constraints() *phparray.Array { return t.arrayProp("constraints") }

// SetConstraints is setConstraints().
func (t *EntityType) SetConstraints(constraints *phparray.Array) EntityTypeInterface {
	t.props["constraints"] = constraints
	return t.this
}

// AddConstraint is addConstraint().
func (t *EntityType) AddConstraint(name string, options any) EntityTypeInterface {
	t.arrayProp("constraints").Set(name, options)
	return t.this
}

// BundleConfigDependency is getBundleConfigDependency().
func (t *EntityType) BundleConfigDependency(ctx context.Context, bundle string) (*phparray.Array, error) {
	b := t.this.BundleEntityType()
	if b == "" {
		return phparray.Of("type", "module", "name", t.this.Provider()), nil
	}
	if t.services == nil || t.services.EntityTypeManager == nil {
		return nil, Errorf(ErrLogic, "no entity type manager to load the bundle entity %s", bundle)
	}
	storage, err := t.services.EntityTypeManager.Storage(b)
	if err != nil {
		return nil, err
	}
	e, err := storage.Load(ctx, bundle)
	if err != nil {
		return nil, err
	}
	if e == nil {
		return nil, Errorf(ErrLogic, "Missing bundle entity, entity type %s, entity id %s.", b, bundle)
	}
	return phparray.Of("type", "config", "name", e.ConfigDependencyName()), nil
}

// HasIntegerID is hasIntegerId().
func (t *EntityType) HasIntegerID() bool { return false }

// SetServices records the services PHP reads from \Drupal.
func (t *EntityType) SetServices(s *Services) { t.services = s }

// Services returns the services given with SetServices (nil if none).
func (t *EntityType) Services() *Services { return t.services }

// GoString keeps test failure output short.
func (t *EntityType) GoString() string { return fmt.Sprintf("EntityType(%q)", t.ID()) }

// Properties returns the entity type's properties as an array (property => value), the
// definition array a new EntityType of the same class could be built from.
func (t *EntityType) Properties() *phparray.Array {
	keys := make([]string, 0, len(t.props))
	for k := range t.props {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := phparray.New()
	for _, k := range keys {
		out.Set(k, t.props[k])
	}
	return out
}
