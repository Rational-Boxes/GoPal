package entity

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/hook"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// FieldModuleHandler is the part of ModuleHandlerInterface the entity field manager uses
// (*extension.ModuleHandler implements it). Alter's data is passed as given: field
// definition arrays are *phparray.Array, which listeners change in place.
type FieldModuleHandler interface {
	InvokeAll(ctx context.Context, hookName string, args ...any) (*phparray.Array, error)
	InvokeAllWith(ctx context.Context, hookName string, callback func(l hook.Listener, module string) error) error
	Alter(ctx context.Context, kind string, data, context1, context2 any) error
}

// LastInstalledFieldStorageDefinitions is the part of
// EntityLastInstalledSchemaRepositoryInterface the entity field manager uses.
type LastInstalledFieldStorageDefinitions interface {
	LastInstalledFieldStorageDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error)
}

// FieldableClassStatics are the static methods of a fieldable entity class
// (FieldableEntityInterface::baseFieldDefinitions() and bundleFieldDefinitions()). Nil
// methods are inherited from the parent class in the class registry.
type FieldableClassStatics struct {
	// BaseFieldDefinitions returns field definitions keyed by field name.
	BaseFieldDefinitions func(et EntityTypeInterface) (*phparray.Array, error)
	// BundleFieldDefinitions returns bundle field definitions keyed by field name.
	BundleFieldDefinitions func(et EntityTypeInterface, bundle string, base *phparray.Array) (*phparray.Array, error)
}

var fieldableStatics sync.Map // class name → FieldableClassStatics

// RegisterFieldableClass records the field static methods of a class registered with
// RegisterClass.
func RegisterFieldableClass(class string, s FieldableClassStatics) {
	fieldableStatics.Store(normalizeClass(class), s)
}

// FieldableStatics resolves a class's field static methods, inherited along its parents.
func FieldableStatics(class string) FieldableClassStatics {
	var out FieldableClassStatics
	seen := map[string]bool{}
	for name := normalizeClass(class); name != "" && !seen[name]; {
		seen[name] = true
		if v, ok := fieldableStatics.Load(name); ok {
			s := v.(FieldableClassStatics)
			if out.BaseFieldDefinitions == nil {
				out.BaseFieldDefinitions = s.BaseFieldDefinitions
			}
			if out.BundleFieldDefinitions == nil {
				out.BundleFieldDefinitions = s.BundleFieldDefinitions
			}
		}
		c := LookupClass(name)
		if c == nil {
			break
		}
		name = c.Parent
	}
	return out
}

// revisionMetadataKeyer is ContentEntityTypeInterface::getRevisionMetadataKey().
type revisionMetadataKeyer interface {
	RevisionMetadataKey(key string) string
}

// typedDataCacheClearer is TypedDataManagerInterface::clearCachedDefinitions().
type typedDataCacheClearer interface{ ClearCachedDefinitions() }

// displayModeInfoClearer is EntityDisplayRepositoryInterface::clearDisplayModeInfo().
type displayModeInfoClearer interface{ ClearDisplayModeInfo() }

// fieldInfo is what the manager reads of the field definitions it collects.
type fieldInfo interface {
	Label() any
	IsTranslatable() bool
	IsComputed() bool
}

// EntityFieldManagerDeps are EntityFieldManager's constructor arguments. DisplayRepository
// and KeyValueFactory are kept as given; FieldTypeManager is the
// plugin.manager.field.field_type service BaseFieldDefinition::create() reads from \Drupal.
type EntityFieldManagerDeps struct {
	EntityTypeManager      EntityTypeManagerInterface
	BundleInfo             EntityTypeBundleInfoInterface
	DisplayRepository      any
	TypedDataManager       typeddata.ManagerInterface
	LanguageManager        language.ManagerInterface
	KeyValueFactory        any
	ModuleHandler          FieldModuleHandler
	CacheBackend           cache.Backend
	LastInstalledSchema    LastInstalledFieldStorageDefinitions
	FieldTypeManager       field.FieldTypePluginManagerInterface
	Services               *Services
	StringTranslation      stringtranslation.Translation
	CacheTagsInvalidator   cache.TagsInvalidator
	DisableCachesByDefault bool
}

// EntityFieldManager is Drupal\Core\Entity\EntityFieldManager. Field definition arrays are
// *phparray.Array keyed by field name whose values are field.FieldDefinitionInterface or
// field.FieldStorageDefinitionInterface values.
type EntityFieldManager struct {
	deps      EntityFieldManagerDeps
	useCaches bool

	extraFields                   *phparray.Array
	baseFieldDefinitions          map[string]*phparray.Array
	fieldDefinitions              map[string]map[string]map[string]*phparray.Array
	fieldStorageDefinitions       map[string]*phparray.Array
	activeFieldStorageDefinitions map[string]*phparray.Array
	baseFieldOverrides            map[string]map[string][]field.FieldDefinitionInterface
	fieldMap                      *phparray.Array
	fieldMapByFieldType           map[string]*phparray.Array
}

// NewEntityFieldManager is `new EntityFieldManager(...)`.
func NewEntityFieldManager(deps EntityFieldManagerDeps) *EntityFieldManager {
	m := &EntityFieldManager{deps: deps, useCaches: !deps.DisableCachesByDefault}
	m.resetStatic()
	m.fieldMap = phparray.New()
	m.fieldMapByFieldType = map[string]*phparray.Array{}
	return m
}

func (m *EntityFieldManager) resetStatic() {
	m.baseFieldDefinitions = map[string]*phparray.Array{}
	m.fieldDefinitions = map[string]map[string]map[string]*phparray.Array{}
	m.fieldStorageDefinitions = map[string]*phparray.Array{}
	m.activeFieldStorageDefinitions = map[string]*phparray.Array{}
}

// SetFieldTypeManager sets the field type manager BaseFieldDefinition::create() uses.
func (m *EntityFieldManager) SetFieldTypeManager(ftm field.FieldTypePluginManagerInterface) {
	m.deps.FieldTypeManager = ftm
}

func (m *EntityFieldManager) t(s string) *stringtranslation.TranslatableMarkup {
	tr := m.deps.StringTranslation
	if tr == nil && m.deps.Services != nil {
		tr = m.deps.Services.StringTranslation
	}
	return stringtranslation.NewTranslatableMarkup(s, nil, nil, tr)
}

func (m *EntityFieldManager) langcode() string {
	if m.deps.LanguageManager == nil {
		return language.LangcodeNotSpecified
	}
	if l := m.deps.LanguageManager.CurrentLanguage(language.TypeInterface); l != nil {
		return l.ID()
	}
	return language.LangcodeNotSpecified
}

// cacheGet is UseCacheBackendTrait::cacheGet().
func (m *EntityFieldManager) cacheGet(ctx context.Context, cid string) (*cache.Item, error) {
	if !m.useCaches || m.deps.CacheBackend == nil {
		return nil, nil
	}
	return m.deps.CacheBackend.Get(ctx, cid, false)
}

// cacheSet is UseCacheBackendTrait::cacheSet().
func (m *EntityFieldManager) cacheSet(ctx context.Context, cid string, data any, tags []string) error {
	if !m.useCaches || m.deps.CacheBackend == nil {
		return nil
	}
	return m.deps.CacheBackend.Set(ctx, cid, data, cache.Permanent, tags)
}

func cachedArray(item *cache.Item) *phparray.Array {
	if a, ok := item.Data.(*phparray.Array); ok {
		return a
	}
	return phparray.New()
}

var fieldInfoTags = []string{"entity_types", "entity_field_info"}

// BaseFieldDefinitions is getBaseFieldDefinitions().
func (m *EntityFieldManager) BaseFieldDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error) {
	if defs, ok := m.baseFieldDefinitions[entityTypeID]; ok {
		return defs, nil
	}
	cid := "entity_base_field_definitions:" + entityTypeID + ":" + m.langcode()
	item, err := m.cacheGet(ctx, cid)
	if err != nil {
		return nil, err
	}
	if item != nil {
		m.baseFieldDefinitions[entityTypeID] = cachedArray(item)
	} else {
		defs, err := m.buildBaseFieldDefinitions(ctx, entityTypeID)
		if err != nil {
			return nil, err
		}
		m.baseFieldDefinitions[entityTypeID] = defs
		if err := m.cacheSet(ctx, cid, defs, fieldInfoTags); err != nil {
			return nil, err
		}
	}
	return m.baseFieldDefinitions[entityTypeID], nil
}

func (m *EntityFieldManager) createBoolean() *field.BaseFieldDefinition {
	d := field.CreateBaseFieldDefinition(m.deps.FieldTypeManager, "boolean")
	d.SetTypedDataManager(m.deps.TypedDataManager)
	return d
}

func labelString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(fmt.Stringer); ok {
		return s.String()
	}
	return phparray.ScalarString(v)
}

// buildBaseFieldDefinitions is buildBaseFieldDefinitions().
func (m *EntityFieldManager) buildBaseFieldDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error) {
	et, err := m.deps.EntityTypeManager.Definition(entityTypeID, true)
	if err != nil {
		return nil, err
	}
	class := et.Class()
	keys := phparray.New()
	for k, v := range et.Keys().All() {
		if phparray.ToBool(v) {
			keys.Set(k, v)
		}
	}
	key := func(k string) string { return phparray.ScalarString(keys.Value(k)) }

	if !et.EntityClassImplements(ClassFieldableEntityInterface) {
		return nil, Errorf(ErrLogic, "Getting the base fields is not supported for entity type %s.", labelString(et.Label()))
	}

	defs := phparray.New()
	if s := FieldableStatics(class); s.BaseFieldDefinitions != nil {
		d, err := s.BaseFieldDefinitions(et)
		if err != nil {
			return nil, err
		}
		if d != nil {
			// PHP copies the returned array; the definition objects are shared.
			defs = shallowCopy(d)
		}
	} else {
		return nil, Errorf(ErrLogic, "Class %s has no baseFieldDefinitions()", class)
	}

	if et.IsTranslatable() {
		if keys.Has("langcode") && defs.Value(key("langcode")) != nil {
			if d, ok := defs.Value(key("langcode")).(interface {
				SetTranslatable(bool) *field.BaseFieldDefinition
			}); ok {
				d.SetTranslatable(true)
			} else if d, ok := defs.Value(key("langcode")).(interface{ SetTranslatable(bool) }); ok {
				d.SetTranslatable(true)
			}
		}
		if defs.Value(key("default_langcode")) == nil {
			defs.Set(key("default_langcode"), m.createBoolean().
				SetLabel(m.t("Default translation")).
				SetDescription(m.t("A flag indicating whether this is the default translation.")).
				SetTranslatable(true).
				SetRevisionable(true).
				SetDefaultValue(true))
		}
	}

	if et.IsRevisionable() {
		fieldName := "revision_default"
		if r, ok := et.(revisionMetadataKeyer); ok {
			fieldName = r.RevisionMetadataKey("revision_default")
		}
		defs.Set(fieldName, m.createBoolean().
			SetLabel(m.t("Default revision")).
			SetDescription(m.t("A flag indicating whether this was a default revision when it was saved.")).
			SetStorageRequired(true).
			SetInternal(true).
			SetTranslatable(false).
			SetRevisionable(true))
	}

	if et.IsRevisionable() && et.IsTranslatable() {
		defs.Set(key("revision_translation_affected"), m.createBoolean().
			SetLabel(m.t("Revision translation affected")).
			SetDescription(m.t("Indicates if the last edit of a translation belongs to current revision.")).
			SetReadOnly(true).
			SetRevisionable(true).
			SetTranslatable(true))
	}

	provider := et.Provider()
	for _, d := range defs.Values() {
		if b, ok := d.(field.BaseFieldDefinitionInterface); ok {
			b.SetProvider(provider)
		}
	}

	if m.deps.ModuleHandler != nil {
		err := m.deps.ModuleHandler.InvokeAllWith(ctx, "entity_base_field_info", func(l hook.Listener, module string) error {
			res, err := l(et)
			if err != nil {
				return err
			}
			mod, _ := res.(*phparray.Array)
			if mod == nil {
				return nil
			}
			for name, d := range mod.All() {
				if b, ok := d.(field.BaseFieldDefinitionInterface); ok && b.Provider() == "" {
					b.SetProvider(module)
				}
				defs.Set(name, d)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	for name, d := range defs.All() {
		if b, ok := d.(field.BaseFieldDefinitionInterface); ok {
			b.SetName(phparray.ScalarString(name))
			b.SetTargetEntityTypeID(entityTypeID)
			b.SetTargetBundle("")
		}
	}

	if m.deps.ModuleHandler != nil {
		if err := m.deps.ModuleHandler.Alter(ctx, "entity_base_field_info", defs, et, nil); err != nil {
			return nil, err
		}
	}

	for _, k := range []string{"id", "revision", "uuid", "bundle"} {
		if !keys.Has(k) {
			continue
		}
		fieldName := key(k)
		d, ok := defs.Value(fieldName).(field.FieldStorageDefinitionInterface)
		if !ok {
			return nil, Errorf(ErrLogic, "The %s field definition does not exist and it is used as %s entity key.", fieldName, k)
		}
		if d.IsRevisionable() {
			return nil, Errorf(ErrLogic, "The %s field cannot be revisionable as it is used as %s entity key.", labelString(d.Label()), k)
		}
		if d.IsTranslatable() {
			return nil, Errorf(ErrLogic, "The %s field cannot be translatable as it is used as %s entity key.", labelString(d.Label()), k)
		}
	}

	if et.IsTranslatable() {
		var langcodeField fieldInfo
		if keys.Has("langcode") {
			langcodeField, _ = defs.Value(key("langcode")).(fieldInfo)
		}
		if langcodeField == nil || !langcodeField.IsTranslatable() {
			return nil, Errorf(ErrLogic, `The %s entity type cannot be translatable as it does not define a translatable "langcode" field.`, labelString(et.Label()))
		}
	}

	return defs, nil
}

func shallowCopy(a *phparray.Array) *phparray.Array {
	out := phparray.New()
	for k, v := range a.All() {
		out.Set(k, v)
	}
	return out
}

// arrayReplace is array_replace($a, $b) for field definition arrays.
func arrayReplace(a, b *phparray.Array) *phparray.Array {
	out := shallowCopy(a)
	for k, v := range b.All() {
		out.Set(k, v)
	}
	return out
}

// FieldDefinitions is getFieldDefinitions().
func (m *EntityFieldManager) FieldDefinitions(ctx context.Context, entityTypeID, bundle string) (*phparray.Array, error) {
	langcode := m.langcode()
	if d, ok := m.fieldDefinitions[entityTypeID][bundle][langcode]; ok {
		return d, nil
	}
	base, err := m.BaseFieldDefinitions(ctx, entityTypeID)
	if err != nil {
		return nil, err
	}
	store := func(b string, defs *phparray.Array) {
		if m.fieldDefinitions[entityTypeID] == nil {
			m.fieldDefinitions[entityTypeID] = map[string]map[string]*phparray.Array{}
		}
		if m.fieldDefinitions[entityTypeID][b] == nil {
			m.fieldDefinitions[entityTypeID][b] = map[string]*phparray.Array{}
		}
		m.fieldDefinitions[entityTypeID][b][langcode] = arrayReplace(base, defs)
	}
	cidOf := func(b string) string {
		return "entity_bundle_field_definitions:" + entityTypeID + ":" + b + ":" + langcode
	}
	item, err := m.cacheGet(ctx, cidOf(bundle))
	if err != nil {
		return nil, err
	}
	if item != nil {
		store(bundle, cachedArray(item))
		return m.fieldDefinitions[entityTypeID][bundle][langcode], nil
	}

	// Rebuild every bundle of the entity type at once, the given one first.
	var bundles []string
	if m.deps.BundleInfo != nil {
		info, err := m.deps.BundleInfo.BundleInfo(ctx, entityTypeID)
		if err != nil {
			return nil, err
		}
		if info != nil {
			for _, k := range info.Keys() {
				if b := phparray.ScalarString(k); b != bundle {
					bundles = append(bundles, b)
				}
			}
		}
	}
	var items []cache.SetItem
	for _, b := range append([]string{bundle}, bundles...) {
		defs, err := m.buildBundleFieldDefinitions(ctx, entityTypeID, b, base)
		if err != nil {
			return nil, err
		}
		items = append(items, cache.SetItem{CID: cidOf(b), Data: defs, Expire: cache.Permanent, Tags: fieldInfoTags})
		store(b, defs)
	}
	if len(items) > 0 && m.useCaches && m.deps.CacheBackend != nil {
		if err := m.deps.CacheBackend.SetMultiple(ctx, items); err != nil {
			return nil, err
		}
	}
	return m.fieldDefinitions[entityTypeID][bundle][langcode], nil
}

// buildBundleFieldDefinitions is buildBundleFieldDefinitions().
func (m *EntityFieldManager) buildBundleFieldDefinitions(ctx context.Context, entityTypeID, bundle string, base *phparray.Array) (*phparray.Array, error) {
	et, err := m.deps.EntityTypeManager.Definition(entityTypeID, true)
	if err != nil {
		return nil, err
	}
	storage, err := m.deps.EntityTypeManager.Storage(entityTypeID)
	if err != nil {
		return nil, err
	}
	class, err := storage.EntityClass(bundle)
	if err != nil {
		return nil, err
	}
	defs := phparray.New()
	if s := FieldableStatics(class); s.BundleFieldDefinitions != nil {
		d, err := s.BundleFieldDefinitions(et, bundle, base)
		if err != nil {
			return nil, err
		}
		if d != nil {
			defs = shallowCopy(d)
		}
	}

	if m.baseFieldOverrides == nil {
		m.baseFieldOverrides = map[string]map[string][]field.FieldDefinitionInterface{}
		overrideStorage, err := m.deps.EntityTypeManager.Storage("base_field_override")
		if err != nil {
			return nil, err
		}
		overrides, err := overrideStorage.LoadMultiple(ctx, nil)
		if err != nil {
			return nil, err
		}
		for _, o := range overrides {
			fd, ok := any(o).(field.FieldDefinitionInterface)
			if p, isProvider := any(o).(FieldDefinitionProvider); !ok && isProvider {
				fd, ok = p.FieldDefinition(), true
			}
			if !ok {
				continue
			}
			byBundle := m.baseFieldOverrides[fd.TargetEntityTypeID()]
			if byBundle == nil {
				byBundle = map[string][]field.FieldDefinitionInterface{}
				m.baseFieldOverrides[fd.TargetEntityTypeID()] = byBundle
			}
			byBundle[fd.TargetBundle()] = append(byBundle[fd.TargetBundle()], fd)
		}
	}
	for _, o := range m.baseFieldOverrides[entityTypeID][bundle] {
		if base.Value(o.Name()) != nil {
			defs.Set(o.Name(), o)
		}
	}

	provider := et.Provider()
	for _, d := range defs.Values() {
		if b, ok := d.(field.BaseFieldDefinitionInterface); ok {
			b.SetProvider(provider)
		}
	}

	if m.deps.ModuleHandler != nil {
		err := m.deps.ModuleHandler.InvokeAllWith(ctx, "entity_bundle_field_info", func(l hook.Listener, module string) error {
			res, err := l(et, bundle, base)
			if err != nil {
				return err
			}
			mod, _ := res.(*phparray.Array)
			if mod == nil {
				return nil
			}
			for name, d := range mod.All() {
				if b, ok := d.(field.BaseFieldDefinitionInterface); ok {
					b.SetProvider(module)
				}
				defs.Set(name, d)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	for name, d := range defs.All() {
		if b, ok := d.(field.BaseFieldDefinitionInterface); ok {
			b.SetName(phparray.ScalarString(name))
			b.SetTargetEntityTypeID(entityTypeID)
			b.SetTargetBundle(bundle)
		} else if f, ok := d.(*field.FieldDefinition); ok {
			f.SetTargetBundle(bundle)
		}
	}

	if m.deps.ModuleHandler != nil {
		if err := m.deps.ModuleHandler.Alter(ctx, "entity_bundle_field_info", defs, et, bundle); err != nil {
			return nil, err
		}
	}
	return defs, nil
}

// FieldStorageDefinitions is getFieldStorageDefinitions().
func (m *EntityFieldManager) FieldStorageDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error) {
	if d, ok := m.fieldStorageDefinitions[entityTypeID]; ok {
		return d, nil
	}
	out := phparray.New()
	base, err := m.BaseFieldDefinitions(ctx, entityTypeID)
	if err != nil {
		return nil, err
	}
	for name, d := range base.All() {
		if fi, ok := d.(fieldInfo); !ok || !fi.IsComputed() {
			out.Set(name, d)
		}
	}
	// As in PHP, the base fields are the entity type's definitions while the others are
	// built: a hook_entity_field_storage_info() implementation that instantiates the
	// entity type's storage (the field module's checks its class) reads them instead of
	// recursing.
	m.fieldStorageDefinitions[entityTypeID] = out.Copy()
	cid := "entity_field_storage_definitions:" + entityTypeID + ":" + m.langcode()
	item, err := m.cacheGet(ctx, cid)
	if err != nil {
		return nil, err
	}
	var storageDefs *phparray.Array
	if item != nil {
		storageDefs = cachedArray(item)
	} else {
		if storageDefs, err = m.buildFieldStorageDefinitions(ctx, entityTypeID); err != nil {
			return nil, err
		}
		if err := m.cacheSet(ctx, cid, storageDefs, fieldInfoTags); err != nil {
			return nil, err
		}
	}
	for k, v := range storageDefs.All() {
		if !out.Has(k) {
			out.Set(k, v)
		}
	}
	m.fieldStorageDefinitions[entityTypeID] = out
	return out, nil
}

// ActiveFieldStorageDefinitions is getActiveFieldStorageDefinitions().
func (m *EntityFieldManager) ActiveFieldStorageDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error) {
	if _, ok := m.activeFieldStorageDefinitions[entityTypeID]; !ok {
		defs := phparray.New()
		if m.deps.LastInstalledSchema != nil {
			d, err := m.deps.LastInstalledSchema.LastInstalledFieldStorageDefinitions(ctx, entityTypeID)
			if err != nil {
				return nil, err
			}
			if d != nil {
				defs = d
			}
		}
		m.activeFieldStorageDefinitions[entityTypeID] = defs
	}
	if d := m.activeFieldStorageDefinitions[entityTypeID]; d.Len() > 0 {
		return d, nil
	}
	return m.FieldStorageDefinitions(ctx, entityTypeID)
}

// SetFieldMap is setFieldMap().
func (m *EntityFieldManager) SetFieldMap(fieldMap *phparray.Array) *EntityFieldManager {
	if fieldMap == nil {
		fieldMap = phparray.New()
	}
	m.fieldMap = fieldMap
	return m
}

// FieldMap is getFieldMap(): entity type → field name → [type, bundles].
func (m *EntityFieldManager) FieldMap(ctx context.Context) (*phparray.Array, error) {
	if m.fieldMap.Len() > 0 {
		return m.fieldMap, nil
	}
	const cid = "entity_field_map"
	item, err := m.cacheGet(ctx, cid)
	if err != nil {
		return nil, err
	}
	if item != nil {
		m.fieldMap = cachedArray(item)
		return m.fieldMap, nil
	}
	// The per-bundle fields come from the entity.definitions.bundle_field_map key/value
	// collection, which FieldDefinitionListener maintains, when there is a key/value
	// factory; without one they are collected from the bundles' field definitions.
	var bundleMaps map[string]any
	if f, ok := m.deps.KeyValueFactory.(kv.Factory); ok && f != nil {
		all, err := f.Get(BundleFieldMapCollection).GetAll(ctx)
		if err != nil {
			return nil, err
		}
		bundleMaps = all
		if bundleMaps == nil {
			bundleMaps = map[string]any{}
		}
	}
	for _, et := range m.deps.EntityTypeManager.Definitions() {
		if !et.EntityClassImplements(ClassFieldableEntityInterface) {
			continue
		}
		id := et.ID()
		var bundles []string
		if m.deps.BundleInfo != nil {
			info, err := m.deps.BundleInfo.BundleInfo(ctx, id)
			if err != nil {
				return nil, err
			}
			if info != nil {
				for _, k := range info.Keys() {
					bundles = append(bundles, phparray.ScalarString(k))
				}
			}
		}
		byType, _ := m.fieldMap.Value(id).(*phparray.Array)
		if byType == nil {
			byType = phparray.New()
			m.fieldMap.Set(id, byType)
		}
		base, err := m.BaseFieldDefinitions(ctx, id)
		if err != nil {
			return nil, err
		}
		for name, d := range base.All() {
			combined := phparray.New()
			for _, b := range bundles {
				combined.Set(b, b)
			}
			byType.Set(name, phparray.Of("type", fieldType(d), "bundles", combined))
		}
		if bundleMaps != nil {
			// FieldDefinitionListener keeps the bundle fields in the key/value collection.
			continue
		}
		for _, b := range bundles {
			fields, err := m.FieldDefinitions(ctx, id, b)
			if err != nil {
				return nil, err
			}
			for name, d := range fields.All() {
				entry, _ := byType.Value(name).(*phparray.Array)
				if entry == nil {
					entry = phparray.Of("bundles", phparray.New())
					byType.Set(name, entry)
				}
				entry.Set("type", fieldType(d))
				bs, _ := entry.Value("bundles").(*phparray.Array)
				if bs == nil {
					bs = phparray.New()
					entry.Set("bundles", bs)
				}
				bs.Set(b, b)
			}
		}
	}
	typeIDs := make([]string, 0, len(bundleMaps))
	for id := range bundleMaps {
		typeIDs = append(typeIDs, id)
	}
	sort.Strings(typeIDs)
	for _, id := range typeIDs {
		bundleFieldMap, _ := bundleMaps[id].(*phparray.Array)
		if bundleFieldMap == nil {
			continue
		}
		byType, _ := m.fieldMap.Value(id).(*phparray.Array)
		if byType == nil {
			byType = phparray.New()
			m.fieldMap.Set(id, byType)
		}
		for name, v := range bundleFieldMap.All() {
			entry, _ := v.(*phparray.Array)
			if entry == nil {
				continue
			}
			existing, _ := byType.Value(name).(*phparray.Array)
			if existing == nil {
				byType.Set(name, entry.Copy())
				continue
			}
			bs, _ := existing.Value("bundles").(*phparray.Array)
			if bs == nil {
				bs = phparray.New()
				existing.Set("bundles", bs)
			}
			if more, ok := entry.Value("bundles").(*phparray.Array); ok {
				for k, b := range more.All() {
					if !bs.Has(k) {
						bs.Set(k, b)
					}
				}
			}
		}
	}
	if err := m.cacheSet(ctx, cid, m.fieldMap, fieldInfoTags); err != nil {
		return nil, err
	}
	return m.fieldMap, nil
}

// BundleFieldMapCollection is the key/value collection of the per-bundle field map
// (entity.definitions.bundle_field_map): entity type ID => field name => type and bundles.
const BundleFieldMapCollection = "entity.definitions.bundle_field_map"

func fieldType(d any) any {
	if t, ok := d.(interface{ Type() string }); ok {
		return t.Type()
	}
	return nil
}

// FieldMapByFieldType is getFieldMapByFieldType().
func (m *EntityFieldManager) FieldMapByFieldType(ctx context.Context, fieldTypeID string) (*phparray.Array, error) {
	if f, ok := m.fieldMapByFieldType[fieldTypeID]; ok {
		return f, nil
	}
	fm, err := m.FieldMap(ctx)
	if err != nil {
		return nil, err
	}
	filtered := phparray.New()
	for et, fields := range fm.All() {
		fa, _ := fields.(*phparray.Array)
		if fa == nil {
			continue
		}
		for name, info := range fa.All() {
			ia, _ := info.(*phparray.Array)
			if ia != nil && phparray.LooseEqual(ia.Value("type"), fieldTypeID) {
				byType, _ := filtered.Value(et).(*phparray.Array)
				if byType == nil {
					byType = phparray.New()
					filtered.Set(et, byType)
				}
				byType.Set(name, ia)
			}
		}
	}
	m.fieldMapByFieldType[fieldTypeID] = filtered
	return filtered, nil
}

// buildFieldStorageDefinitions is buildFieldStorageDefinitions().
func (m *EntityFieldManager) buildFieldStorageDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error) {
	et, err := m.deps.EntityTypeManager.Definition(entityTypeID, true)
	if err != nil {
		return nil, err
	}
	defs := phparray.New()
	if m.deps.ModuleHandler == nil {
		return defs, nil
	}
	err = m.deps.ModuleHandler.InvokeAllWith(ctx, "entity_field_storage_info", func(l hook.Listener, module string) error {
		res, err := l(et)
		if err != nil {
			return err
		}
		mod, _ := res.(*phparray.Array)
		if mod == nil {
			return nil
		}
		for name, d := range mod.All() {
			if b, ok := d.(field.BaseFieldDefinitionInterface); ok {
				b.SetProvider(module)
				b.SetName(phparray.ScalarString(name))
				b.SetTargetEntityTypeID(entityTypeID)
			}
			defs.Set(name, d)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := m.deps.ModuleHandler.Alter(ctx, "entity_field_storage_info", defs, et, nil); err != nil {
		return nil, err
	}
	return defs, nil
}

// ClearCachedFieldDefinitions is clearCachedFieldDefinitions().
func (m *EntityFieldManager) ClearCachedFieldDefinitions(ctx context.Context) error {
	m.resetStatic()
	m.fieldMap = phparray.New()
	m.fieldMapByFieldType = map[string]*phparray.Array{}
	if c, ok := m.deps.DisplayRepository.(displayModeInfoClearer); ok {
		c.ClearDisplayModeInfo()
	}
	m.extraFields = nil
	m.baseFieldOverrides = nil
	inv := m.deps.CacheTagsInvalidator
	if inv == nil && m.deps.Services != nil {
		inv = m.deps.Services.CacheTagsInvalidator
	}
	if inv != nil {
		if err := inv.InvalidateTags(ctx, []string{"entity_field_info"}); err != nil {
			return err
		}
	}
	if c, ok := m.deps.TypedDataManager.(typedDataCacheClearer); ok {
		c.ClearCachedDefinitions()
	}
	return nil
}

// UseCaches is useCaches().
func (m *EntityFieldManager) UseCaches(useCaches bool) {
	m.useCaches = useCaches
	if !useCaches {
		m.resetStatic()
		m.baseFieldOverrides = nil
	}
}

// ExtraFields is getExtraFields(): ['form' => …, 'display' => …] for the bundle.
func (m *EntityFieldManager) ExtraFields(ctx context.Context, entityTypeID, bundle string) (*phparray.Array, error) {
	if m.extraFields == nil {
		extra, err := m.loadExtraFields(ctx)
		if err != nil {
			return nil, err
		}
		m.extraFields = extra
	}
	if byType, ok := m.extraFields.Value(entityTypeID).(*phparray.Array); ok {
		if b, ok := byType.Value(bundle).(*phparray.Array); ok {
			return b, nil
		}
	}
	return phparray.Of("form", phparray.New(), "display", phparray.New()), nil
}

// loadExtraFields is loadExtraFields().
func (m *EntityFieldManager) loadExtraFields(ctx context.Context) (*phparray.Array, error) {
	cid := "entity_extra_field_info:" + m.langcode()
	item, err := m.cacheGet(ctx, cid)
	if err != nil {
		return nil, err
	}
	if item != nil {
		return cachedArray(item), nil
	}
	extra := phparray.New()
	if m.deps.ModuleHandler != nil {
		if extra, err = m.deps.ModuleHandler.InvokeAll(ctx, "entity_extra_field_info"); err != nil {
			return nil, err
		}
		if extra == nil {
			extra = phparray.New()
		}
		if err := m.deps.ModuleHandler.Alter(ctx, "entity_extra_field_info", extra, nil, nil); err != nil {
			return nil, err
		}
	}
	for _, byBundle := range extra.Values() {
		ba, _ := byBundle.(*phparray.Array)
		if ba == nil {
			continue
		}
		for _, fields := range ba.Values() {
			if fa, ok := fields.(*phparray.Array); ok {
				for _, k := range []string{"form", "display"} {
					if !fa.Has(k) {
						fa.Set(k, phparray.New())
					}
				}
			}
		}
	}
	if err := m.cacheSet(ctx, cid, extra, []string{"entity_field_info"}); err != nil {
		return nil, err
	}
	return extra, nil
}

// PreWarm is preWarm().
func (m *EntityFieldManager) PreWarm(ctx context.Context) error {
	_, err := m.FieldMap(ctx)
	return err
}

// FieldDefinitionProvider is a config entity that is a field definition in PHP
// (FieldConfig, BaseFieldOverride). Go cannot give one value both EntityInterface's and
// DataDefinitionInterface's toArray(), so such an entity hands out its field definition
// view, which shares its state.
type FieldDefinitionProvider interface {
	FieldDefinition() field.FieldDefinitionInterface
}

// FieldConfigMarker is what `instanceof FieldConfigInterface` checks in getFieldLabels().
type FieldConfigMarker interface {
	IsFieldConfig() bool
}

// FieldLabels is getFieldLabels(): the most used label of a configurable field across the
// entity type's bundles, and all its labels.
func (m *EntityFieldManager) FieldLabels(ctx context.Context, entityTypeID, fieldName string) (string, *phparray.Array, error) {
	counter := map[string]int{}
	all := phparray.New()
	var order []string
	if m.deps.BundleInfo != nil {
		info, err := m.deps.BundleInfo.BundleInfo(ctx, entityTypeID)
		if err != nil {
			return "", nil, err
		}
		if info != nil {
			for _, b := range info.Keys() {
				fields, err := m.FieldDefinitions(ctx, entityTypeID, phparray.ScalarString(b))
				if err != nil {
					return "", nil, err
				}
				d := fields.Value(fieldName)
				if fc, ok := d.(FieldConfigMarker); !ok || !fc.IsFieldConfig() {
					continue
				}
				label := labelString(d.(fieldInfo).Label())
				if _, seen := counter[label]; !seen {
					order = append(order, label)
				}
				counter[label]++
				all.Set(label, true)
			}
		}
	}
	if len(counter) == 0 {
		return fieldName, all, nil
	}
	sort.SliceStable(order, func(i, j int) bool {
		a, b := order[i], order[j]
		if counter[a] == counter[b] {
			return strings.Compare(a, b) < 0
		}
		return counter[a] > counter[b]
	})
	return order[0], all, nil
}
