package entity

import (
	"context"
	"fmt"
	"strconv"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/hook"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
)

// ContentStorageImplementation is what a concrete content storage provides to
// ContentEntityStorageBase: its abstract methods.
type ContentStorageImplementation interface {
	StorageImplementation
	// DoLoadMultipleRevisionsFieldItems is doLoadMultipleRevisionsFieldItems(): revision ID
	// order is kept.
	DoLoadMultipleRevisionsFieldItems(ctx context.Context, revisionIDs []any) ([]EntityInterface, error)
	// DoSaveFieldItems is doSaveFieldItems(): names empty saves every field.
	DoSaveFieldItems(ctx context.Context, e ContentEntityInterface, names []string) error
	// DoDeleteFieldItems is doDeleteFieldItems().
	DoDeleteFieldItems(ctx context.Context, entities []EntityInterface) error
	// DoDeleteRevisionFieldItems is doDeleteRevisionFieldItems().
	DoDeleteRevisionFieldItems(ctx context.Context, revision ContentEntityInterface) error
}

// ContentFieldManager is the part of entity_field.manager content storages use.
type ContentFieldManager interface {
	FieldDefinitionsLister
	BaseFieldDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error)
	FieldStorageDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error)
	ActiveFieldStorageDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error)
}

// QueryExtras are the parts of an entity query beyond QueryInterface that
// ContentEntityStorageBase uses (Drupal\Core\Entity\Query\QueryInterface).
type QueryExtras interface {
	AllRevisions() QueryInterface
	LatestRevision() QueryInterface
	AddTag(tag string) QueryInterface
	AddMetaData(key string, data any) QueryInterface
}

// ContentEntityStorageBase is Drupal\Core\Entity\ContentEntityStorageBase.
type ContentEntityStorageBase struct {
	StorageBase

	cthis ContentStorageImplementation

	bundleKey                 string
	entityFieldManager        ContentFieldManager
	bundleInfo                EntityTypeBundleInfoInterface
	cacheBackend              cache.Backend
	ignoreStaticRevisionCache bool
}

// ContentStorageDeps are the constructor arguments of ContentEntityStorageBase.
type ContentStorageDeps struct {
	EntityFieldManager ContentFieldManager
	Cache              cache.Backend
	MemoryCache        MemoryCacheInterface
	BundleInfo         EntityTypeBundleInfoInterface
	Services           *Services
}

// InitContentStorage is ContentEntityStorageBase::__construct() for the outermost storage
// value this.
func (s *ContentEntityStorageBase) InitContentStorage(this ContentStorageImplementation, entityType EntityTypeInterface, d ContentStorageDeps) {
	s.StorageBase.Init(this, entityType, d.MemoryCache, d.Services)
	s.cthis = this
	s.bundleKey = entityType.Key("bundle")
	s.entityFieldManager = d.EntityFieldManager
	s.cacheBackend = d.Cache
	s.bundleInfo = d.BundleInfo
	if s.uuidService == nil && d.Services != nil && d.Services.UUID != nil {
		s.uuidService = d.Services.UUID
	}
}

// SetEntityTypeDefinition replaces the entity type (setEntityType()).
func (s *ContentEntityStorageBase) SetEntityTypeDefinition(et EntityTypeInterface) {
	s.entityType = et
	s.bundleKey = et.Key("bundle")
}

// BundleKey is $this->bundleKey ("" is FALSE).
func (s *ContentEntityStorageBase) BundleKey() string { return s.bundleKey }

// EntityFieldManager is $this->entityFieldManager.
func (s *ContentEntityStorageBase) EntityFieldManager() ContentFieldManager {
	return s.entityFieldManager
}

// CacheBackend is $this->cacheBackend (cache.entity).
func (s *ContentEntityStorageBase) CacheBackend() cache.Backend { return s.cacheBackend }

// Create is create().
func (s *ContentEntityStorageBase) Create(ctx context.Context, values *phparray.Array) (EntityInterface, error) {
	if values == nil {
		values = phparray.New()
	}
	bundle := s.bundleFromValues(values)
	class, err := s.EntityClass(bundle)
	if err != nil {
		return nil, err
	}
	if err := Static(class).PreCreate(s.this, values); err != nil {
		return nil, err
	}
	if s.uuidKey != "" && s.uuidService != nil && values.Value(s.uuidKey) == nil {
		values.Set(s.uuidKey, s.uuidService.Generate())
	}
	e, err := s.this.DoCreate(ctx, values)
	if err != nil {
		return nil, err
	}
	e.EnforceIsNew(true)
	if err := e.PostCreate(ctx, s.this); err != nil {
		return nil, err
	}
	if err := s.this.InvokeHook(ctx, "create", e); err != nil {
		return nil, err
	}
	return e, nil
}

// DoCreate is doCreate(): an empty entity of the bundle's class whose field values are
// initialised (initFieldValues()).
func (s *ContentEntityStorageBase) DoCreate(ctx context.Context, values *phparray.Array) (EntityInterface, error) {
	bundle := s.bundleFromValues(values)
	if s.bundleKey != "" && bundle == "" {
		return nil, Errorf(ErrEntityStorage, "Missing bundle for entity type %s", s.entityTypeID)
	}
	class, err := s.EntityClass(bundle)
	if err != nil {
		return nil, err
	}
	e, err := NewContentEntity(class, phparray.New(), s.entityTypeID, bundle, nil, s.services)
	if err != nil {
		return nil, err
	}
	ce, ok := e.(ContentEntityInterface)
	if !ok {
		return nil, Errorf(ErrLogic, "%s is not a content entity class", class)
	}
	if err := s.InitFieldValues(ctx, ce, values, nil); err != nil {
		return nil, err
	}
	return e, nil
}

// bundleFromValues is getBundleFromValues().
func (s *ContentEntityStorageBase) bundleFromValues(values *phparray.Array) string {
	if s.bundleKey == "" || values.Value(s.bundleKey) == nil {
		return ""
	}
	switch v := values.Value(s.bundleKey).(type) {
	case *phparray.Array:
		if v.Len() == 0 {
			return ""
		}
		first := v.Values()[0]
		if phparray.IsNumeric(v.Keys()[0]) {
			if a, ok := first.(*phparray.Array); ok && a.Len() > 0 {
				return phparray.ScalarString(a.Values()[0])
			}
			return phparray.ScalarString(first)
		}
		return phparray.ScalarString(first)
	case EntityInterface:
		return phparray.ScalarString(v.ID())
	default:
		return phparray.ScalarString(v)
	}
}

// EntityClass is getEntityClass(): a bundle class from the bundle info, else the entity
// type's class.
func (s *ContentEntityStorageBase) EntityClass(bundle string) (string, error) {
	class := s.baseEntityClass
	if bundle == "" {
		bundle = s.entityTypeID
	}
	if s.bundleInfo == nil {
		return class, nil
	}
	info, err := s.bundleInfo.BundleInfo(context.Background(), s.entityTypeID)
	if err != nil || info == nil {
		return class, nil
	}
	b, _ := info.Value(bundle).(*phparray.Array)
	if b == nil {
		return class, nil
	}
	if bc := phparray.ScalarString(b.Value("class")); bc != "" {
		if !ClassExists(bc) {
			return "", Errorf(ErrEntityStorage, `Bundle class %s does not exist.`, bc)
		}
		if !IsSubclassOf(bc, class) {
			return "", Errorf(ErrEntityStorage, `Bundle class %s does not extend entity class %s.`, bc, class)
		}
		return bc, nil
	}
	return class, nil
}

// InitFieldValues is initFieldValues(): the given values are set, the other fields get
// their default value. fieldNames limits the fields (nil: all).
func (s *ContentEntityStorageBase) InitFieldValues(ctx context.Context, e ContentEntityInterface, values *phparray.Array, fieldNames map[string]bool) error {
	values = values.Copy()
	c := e.ContentEntity()
	for name := range e.FieldDefinitions().All() {
		n := phparray.ScalarString(name)
		if fieldNames == nil || fieldNames[n] {
			if v := values.Value(n); v != nil {
				if err := c.SetFieldValue(n, v); err != nil {
					return err
				}
			} else if !values.Has(n) {
				items, err := e.Get(n)
				if err != nil {
					return err
				}
				if items != nil {
					if _, err := items.ApplyDefaultValue(true); err != nil {
						return err
					}
				}
			}
		}
		values.Delete(n)
	}
	// Set any passed values for non-defined fields also.
	for name, v := range values.All() {
		c.SetProperty(phparray.ScalarString(name), v)
	}
	return s.this.InvokeHook(ctx, "field_values_init", e)
}

// CreateTranslation is createTranslation().
func (s *ContentEntityStorageBase) CreateTranslation(ctx context.Context, e ContentEntityInterface, langcode string, values *phparray.Array) (ContentEntityInterface, error) {
	translation, err := e.ContentEntity().Translation(langcode)
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for name, d := range translation.FieldDefinitions().All() {
		if fi, ok := d.(fieldInfo); ok && fi.IsTranslatable() {
			names[phparray.ScalarString(name)] = true
		}
	}
	if values == nil {
		values = phparray.New()
	} else {
		values = values.Copy()
	}
	if k := s.langcodeKey; k != "" {
		values.Set(k, langcode)
	}
	if k := s.entityType.Key("default_langcode"); k != "" {
		values.Set(k, false)
	}
	if err := s.InitFieldValues(ctx, translation, values, names); err != nil {
		return nil, err
	}
	if err := s.this.InvokeHook(ctx, "translation_create", translation); err != nil {
		return nil, err
	}
	return translation, nil
}

// isAnyStoredRevisionTranslated is isAnyStoredRevisionTranslated().
func (s *ContentEntityStorageBase) isAnyStoredRevisionTranslated(ctx context.Context, e ContentEntityInterface) (bool, error) {
	if e.IsNew() {
		return false, nil
	}
	c := e.ContentEntity()
	for _, l := range c.TranslationLangcodes(false) {
		if c.TranslationStatus(l) == TranslationExisting {
			return true, nil
		}
	}
	q, err := s.this.Query("AND")
	if err != nil {
		return false, err
	}
	zero, one := 0, 1
	q.Condition(s.entityType.Key("id"), e.ID(), "", "").
		Condition(s.entityType.Key("default_langcode"), int64(0), "", "").
		AccessCheck(false).Range(&zero, &one)
	if s.entityType.IsRevisionable() {
		if x, ok := q.(QueryExtras); ok {
			x.AllRevisions()
		}
	}
	res, err := q.Execute(ctx)
	if err != nil {
		return false, err
	}
	return phparray.ToBool(res), nil
}

// CreateRevision is createRevision(). keepUntranslatableFields nil is NULL.
func (s *ContentEntityStorageBase) CreateRevision(ctx context.Context, e ContentEntityInterface, isDefault bool, keepUntranslatableFields *bool) (ContentEntityInterface, error) {
	newRevision := Clone(e).(ContentEntityInterface)
	nc := newRevision.ContentEntity()
	c := e.ContentEntity()
	originalKeep := keepUntranslatableFields
	// For translatable entities, create a merged revision of the active translation
	// and the other translations in the default revision. This permits the creation of
	// pending revisions that can always be saved as the new default revision without
	// reverting changes in other languages.
	if !e.IsNew() && !c.IsDefaultRevision() && c.IsTranslatable(ctx) {
		translated := len(c.TranslationLangcodes(false)) > 0
		if !translated {
			var err error
			if translated, err = s.isAnyStoredRevisionTranslated(ctx, e); err != nil {
				return nil, err
			}
		}
		if translated {
			activeLangcode := c.Language().ID()
			skipped := map[string]bool{}
			for _, n := range s.revisionTranslationMergeSkippedFieldNames() {
				skipped[n] = true
			}
			keep := false
			if keepUntranslatableFields != nil {
				keep = *keepUntranslatableFields
			} else {
				keep = c.IsDefaultTranslation() && s.isDefaultTranslationAffectedOnly(c)
			}
			loaded, err := s.this.Load(ctx, e.ID())
			if err != nil {
				return nil, err
			}
			defaultRevision, _ := loaded.(ContentEntityInterface)
			if defaultRevision == nil {
				return nil, Errorf(ErrEntityStorage, "The default revision of %s %v cannot be loaded.", s.entityTypeID, e.ID())
			}
			dc := defaultRevision.ContentEntity()
			translationLangcodes := dc.TranslationLangcodes(true)
			for _, langcode := range translationLangcodes {
				if langcode == activeLangcode {
					continue
				}
				drt, err := dc.Translation(langcode)
				if err != nil {
					return nil, err
				}
				var nrt ContentEntityInterface
				if nc.HasTranslation(langcode) {
					nrt, err = nc.Translation(langcode)
				} else {
					nrt, err = nc.AddTranslation(langcode, nil)
				}
				if err != nil {
					return nil, err
				}
				// Group synchronization settings: either all fields, or only the
				// translatable ones.
				var items *phparray.Array
				if keep {
					items, err = drt.ContentEntity().TranslatableFields(true)
				} else {
					items, err = drt.ContentEntity().Fields(true)
				}
				if err != nil {
					return nil, err
				}
				for name, v := range items.All() {
					n := phparray.ScalarString(name)
					if skipped[n] {
						continue
					}
					if l, ok := v.(field.FieldItemListInterface); ok && l != nil {
						if _, err := nrt.ContentEntity().Set(n, l.Value(), true); err != nil {
							return nil, err
						}
					}
				}
				// No need to copy untranslatable field values more than once.
				if err := nrt.ContentEntity().SetRevisionTranslationAffected(nil); err != nil {
					return nil, err
				}
				keep = true
			}
			// Make sure we do not inadvertently recreate removed translations.
			inDefault := map[string]bool{}
			for _, l := range translationLangcodes {
				inDefault[l] = true
			}
			for _, langcode := range nc.TranslationLangcodes(true) {
				if !inDefault[langcode] && langcode != activeLangcode {
					if err := nc.RemoveTranslation(langcode); err != nil {
						return nil, err
					}
				}
			}
			// The original entity is the new revision itself, as its values are already
			// merged.
			newRevision.SetOriginal(Clone(newRevision))
		}
	}
	if err := nc.SetNewRevision(true); err != nil {
		return nil, err
	}
	nc.IsDefaultRevision(isDefault)
	if err := nc.SetRevisionTranslationAffected(true); err != nil {
		return nil, err
	}
	if mh := s.moduleHandler; mh != nil {
		if _, err := mh.InvokeAll(ctx, s.entityTypeID+"_revision_create", newRevision, e, originalKeep); err != nil {
			return nil, err
		}
		if _, err := mh.InvokeAll(ctx, "entity_revision_create", newRevision, e, originalKeep); err != nil {
			return nil, err
		}
	}
	return newRevision, nil
}

// isDefaultTranslationAffectedOnly is isDefaultTranslationAffectedOnly() of the entity
// type's bundle (the entity_type.bundle.info untranslatable_fields setting).
func (s *ContentEntityStorageBase) isDefaultTranslationAffectedOnly(c *ContentEntityBase) bool {
	if s.bundleInfo == nil {
		return false
	}
	info, err := s.bundleInfo.BundleInfo(context.Background(), s.entityTypeID)
	if err != nil || info == nil {
		return false
	}
	b, _ := info.Value(c.Bundle()).(*phparray.Array)
	if b == nil {
		return false
	}
	u, _ := b.Value("untranslatable_fields.default_translation_affected").(bool)
	return u
}

// revisionTranslationMergeSkippedFieldNames is getRevisionTranslationMergeSkippedFieldNames().
func (s *ContentEntityStorageBase) revisionTranslationMergeSkippedFieldNames() []string {
	names := []string{s.entityType.Key("revision"), s.entityType.Key("revision_translation_affected")}
	for _, v := range RevisionMetadataKeysOf(s.entityType).Values() {
		names = append(names, phparray.ScalarString(v))
	}
	return names
}

func (s *ContentEntityStorageBase) latestRevisionCID(id any) string {
	return fmt.Sprintf("latest_revision_id:%s:%s", s.entityTypeID, phparray.ScalarString(id))
}

func (s *ContentEntityStorageBase) latestRevisionIDs(ctx context.Context, id any) map[string]any {
	if s.memoryCache != nil {
		if it, _ := s.memoryCache.Get(ctx, s.latestRevisionCID(id), false); it != nil {
			if m, ok := it.Data.(map[string]any); ok {
				return m
			}
		}
	}
	return map[string]any{}
}

func (s *ContentEntityStorageBase) setLatestRevisionIDs(ctx context.Context, id any, ids map[string]any) {
	if s.memoryCache != nil {
		_ = s.memoryCache.Set(ctx, s.latestRevisionCID(id), ids, cache.Permanent, []string{s.memoryCacheTag})
	}
}

// LatestRevisionID is getLatestRevisionId(): nil for an entity type without revisions.
func (s *ContentEntityStorageBase) LatestRevisionID(ctx context.Context, entityID any) (any, error) {
	if !s.entityType.IsRevisionable() {
		return nil, nil
	}
	ids := s.latestRevisionIDs(ctx, entityID)
	if _, ok := ids[language.LangcodeDefault]; !ok {
		q, err := s.this.Query("AND")
		if err != nil {
			return nil, err
		}
		if x, ok := q.(QueryExtras); ok {
			x.LatestRevision()
		}
		res, err := q.Condition(s.entityType.Key("id"), entityID, "", "").AccessCheck(false).Execute(ctx)
		if err != nil {
			return nil, err
		}
		var first any
		if a, ok := res.(*phparray.Array); ok && a.Len() > 0 {
			first = a.Keys()[0]
		}
		ids[language.LangcodeDefault] = first
		s.setLatestRevisionIDs(ctx, entityID, ids)
	}
	return ids[language.LangcodeDefault], nil
}

// LatestTranslationAffectedRevisionID is getLatestTranslationAffectedRevisionId().
func (s *ContentEntityStorageBase) LatestTranslationAffectedRevisionID(ctx context.Context, entityID any, langcode string) (any, error) {
	if !s.entityType.IsRevisionable() {
		return nil, nil
	}
	if !s.entityType.IsTranslatable() {
		return s.LatestRevisionID(ctx, entityID)
	}
	ids := s.latestRevisionIDs(ctx, entityID)
	if _, ok := ids[langcode]; !ok {
		q, err := s.this.Query("AND")
		if err != nil {
			return nil, err
		}
		x, _ := q.(QueryExtras)
		if x != nil {
			x.AllRevisions()
		}
		zero, one := 0, 1
		q.Condition(s.entityType.Key("id"), entityID, "", "").
			Condition(s.entityType.Key("revision_translation_affected"), int64(1), "=", langcode).
			Range(&zero, &one).
			Sort(s.entityType.Key("revision"), "DESC", "").
			AccessCheck(false)
		if x != nil {
			x.AddMetaData("entity_id", entityID)
			x.AddTag("latest_translated_affected_revision")
		}
		res, err := q.Execute(ctx)
		if err != nil {
			return nil, err
		}
		var first any
		if a, ok := res.(*phparray.Array); ok && a.Len() > 0 {
			first = a.Keys()[0]
		}
		ids[langcode] = first
		s.setLatestRevisionIDs(ctx, entityID, ids)
	}
	return ids[langcode], nil
}

// PreLoad is preLoad(): hook_entity_preload() may provide entities.
func (s *ContentEntityStorageBase) PreLoad(ctx context.Context, ids *[]any) ([]EntityInterface, error) {
	if s.moduleHandler == nil {
		return nil, nil
	}
	preloadIDs := []any{}
	if ids != nil && *ids != nil {
		preloadIDs = *ids
	}
	res, err := s.moduleHandler.InvokeAll(ctx, "entity_preload", preloadIDs, s.entityTypeID)
	if err != nil {
		return nil, err
	}
	var entities []EntityInterface
	if res != nil {
		for _, v := range res.Values() {
			if e, ok := v.(EntityInterface); ok {
				entities = addMissing(entities, []EntityInterface{e})
			}
		}
	}
	if len(entities) > 0 {
		if ids != nil && *ids != nil {
			*ids = without(*ids, entities)
		} else {
			q, err := s.this.Query("AND")
			if err != nil {
				return nil, err
			}
			found := make([]any, len(entities))
			for i, e := range entities {
				found[i] = e.ID()
			}
			r, err := q.AccessCheck(false).Condition(s.entityType.Key("id"), phparray.List(found...), "NOT IN", "").Execute(ctx)
			if err != nil {
				return nil, err
			}
			rest := []any{}
			if a, ok := r.(*phparray.Array); ok {
				rest = a.Values()
			}
			*ids = rest
		}
	}
	return entities, nil
}

// LoadRevision is loadRevision().
func (s *ContentEntityStorageBase) LoadRevision(ctx context.Context, revisionID any) (EntityInterface, error) {
	revisions, err := s.LoadMultipleRevisions(ctx, []any{revisionID})
	if err != nil {
		return nil, err
	}
	for _, r := range revisions {
		if phparray.LooseEqual(RevisionIDOf(r), revisionID) {
			return r, nil
		}
	}
	return nil, nil
}

// RevisionIDOf is $entity->getRevisionId() of a content entity (nil for others).
func RevisionIDOf(e EntityInterface) any {
	if ce, ok := e.(ContentEntityInterface); ok {
		return ce.ContentEntity().RevisionID()
	}
	return nil
}

func (s *ContentEntityStorageBase) buildRevisionCacheID(id any) string {
	return fmt.Sprintf("values:%s:revision:%s", s.entityTypeID, phparray.ScalarString(id))
}

// LoadMultipleRevisions is loadMultipleRevisions(): the revisions in the order of the
// given IDs.
func (s *ContentEntityStorageBase) LoadMultipleRevisions(ctx context.Context, revisionIDs []any) ([]EntityInterface, error) {
	var revisions []EntityInterface
	requested := revisionIDs
	have := func(id any) bool {
		for _, r := range revisions {
			if phparray.LooseEqual(RevisionIDOf(r), id) {
				return true
			}
		}
		return false
	}
	remaining := func() []any {
		out := []any{}
		for _, id := range revisionIDs {
			if !have(id) {
				out = append(out, id)
			}
		}
		return out
	}
	if !s.ignoreStaticRevisionCache && len(revisionIDs) > 0 {
		revisions = append(revisions, s.fromStaticRevisionCache(ctx, revisionIDs)...)
		revisionIDs = remaining()
	}
	persistent, err := s.fromPersistentRevisionCache(ctx, &revisionIDs)
	if err != nil {
		return nil, err
	}
	for _, group := range groupedEntitiesFromRevisions(persistent) {
		if err := s.this.PostLoad(ctx, group); err != nil {
			return nil, err
		}
	}
	revisions = append(revisions, persistent...)
	var queried []EntityInterface
	if len(revisionIDs) > 0 {
		queried, err = s.cthis.DoLoadMultipleRevisionsFieldItems(ctx, revisionIDs)
		if err != nil {
			return nil, err
		}
		if len(queried) > 0 {
			groups := groupedEntitiesFromRevisions(queried)
			for _, group := range groups {
				if err := s.invokeStorageLoadHook(ctx, group); err != nil {
					return nil, err
				}
			}
			if err := s.setPersistentRevisionCache(ctx, queried); err != nil {
				return nil, err
			}
			for _, group := range groups {
				if err := s.this.PostLoad(ctx, group); err != nil {
					return nil, err
				}
			}
			revisions = append(revisions, queried...)
		}
	}
	if !s.ignoreStaticRevisionCache && s.entityType.IsStaticallyCacheable() && s.memoryCache != nil {
		for _, e := range append(append([]EntityInterface{}, queried...), persistent...) {
			tags := []string{s.memoryCacheTag, fmt.Sprintf("%s:%s:revisions", s.entityTypeID, phparray.ScalarString(e.ID()))}
			_ = s.memoryCache.Set(ctx, s.buildRevisionCacheID(RevisionIDOf(e)), e, cache.Permanent, tags)
		}
	}
	// Return the revisions in the order of the requested IDs.
	out := []EntityInterface{}
	seen := map[string]bool{}
	for _, id := range requested {
		k := phparray.ScalarString(id)
		if seen[k] {
			continue
		}
		seen[k] = true
		for _, r := range revisions {
			if phparray.ScalarString(RevisionIDOf(r)) == k {
				out = append(out, r)
				break
			}
		}
	}
	return out, nil
}

// groupedEntitiesFromRevisions is getGroupedEntitiesFromRevisions(): groups in which every
// entity ID appears once.
func groupedEntitiesFromRevisions(revisions []EntityInterface) [][]EntityInterface {
	var groups [][]EntityInterface
	count := map[string]int{}
	for _, r := range revisions {
		k := phparray.ScalarString(r.ID())
		g := count[k]
		count[k] = g + 1
		for len(groups) <= g {
			groups = append(groups, nil)
		}
		groups[g] = append(groups[g], r)
	}
	return groups
}

// LoadRevisionUnchanged is loadRevisionUnchanged().
func (s *ContentEntityStorageBase) LoadRevisionUnchanged(ctx context.Context, revisionID any) (EntityInterface, error) {
	ids := []any{revisionID}
	revisions, err := s.fromPersistentRevisionCache(ctx, &ids)
	if err != nil {
		return nil, err
	}
	if len(revisions) > 0 {
		if err := s.this.PostLoad(ctx, revisions[:1]); err != nil {
			return nil, err
		}
		return revisions[0], nil
	}
	s.ignoreStaticRevisionCache = true
	defer func() { s.ignoreStaticRevisionCache = false }()
	return s.LoadRevision(ctx, revisionID)
}

// DoPreSave is doPreSave().
func (s *ContentEntityStorageBase) DoPreSave(ctx context.Context, e EntityInterface) (any, error) {
	ce, ok := e.(ContentEntityInterface)
	if !ok {
		return nil, Errorf(ErrLogic, "%s is not a content entity", s.entityTypeID)
	}
	c := ce.ContentEntity()
	// Sync the changes made in the fields array to the internal values array.
	c.UpdateOriginalValues()
	if s.entityType.IsRevisionable() && !e.IsNew() && !phparray.ToBool(c.LoadedRevisionID()) {
		// Update the loaded revision id for rare special cases when no loaded revision
		// is given when updating an existing entity. This for example happens when
		// calling save() in hook_entity_insert().
		c.UpdateLoadedRevisionID()
	}
	// Load the original entity, if any.
	if !e.IsNew() && e.Original() == nil && !c.WasDefaultRevision() {
		original, err := s.LoadRevisionUnchanged(ctx, c.LoadedRevisionID())
		if err != nil {
			return nil, err
		}
		e.SetOriginal(original)
	}
	id, err := s.StorageBase.DoPreSave(ctx, e)
	if err != nil {
		return nil, err
	}
	original, _ := e.Original().(ContentEntityInterface)
	if c.WasDefaultRevision() && !c.IsDefaultRevision() && original != nil &&
		phparray.LooseEqual(original.ContentEntity().RevisionID(), c.LoadedRevisionID()) && !c.IsNewRevision() {
		return nil, Errorf(ErrEntityStorage, "An existing default revision of the '%s' entity type can not be changed to a non-default revision.", s.entityTypeID)
	}
	if !e.IsNew() {
		// If the ID changed then original can't be loaded, throw an exception in that
		// case.
		if original == nil || !phparray.LooseEqual(e.ID(), original.ID()) {
			return nil, Errorf(ErrEntityStorage, "Update existing '%s' entity while changing the ID is not supported.", s.entityTypeID)
		}
		// Do not allow changing the revision ID when resaving the current revision.
		if !c.IsNewRevision() && !phparray.LooseEqual(c.RevisionID(), c.LoadedRevisionID()) {
			return nil, Errorf(ErrEntityStorage, "Update existing '%s' entity revision while changing the revision ID is not supported.", s.entityTypeID)
		}
	}
	return id, nil
}

// DoSave is doSave(): SavedNew, SavedUpdated, or 0 (FALSE) for a non-default revision.
func (s *ContentEntityStorageBase) DoSave(ctx context.Context, _ any, e EntityInterface) (int, error) {
	ce := e.(ContentEntityInterface)
	c := ce.ContentEntity()
	var ret int
	if e.IsNew() {
		// Ensure the entity is still seen as new after assigning it an id, while
		// storing its data.
		e.EnforceIsNew(true)
		if s.entityType.IsRevisionable() {
			if err := c.SetNewRevision(true); err != nil {
				return 0, err
			}
		}
		ret = SavedNew
	} else if c.IsDefaultRevision() {
		ret = SavedUpdated
	}
	if err := s.populateAffectedRevisionTranslations(ce); err != nil {
		return 0, err
	}
	// Populate the "revision_default" flag. Skip this when we are resaving the revision,
	// and the flag is set.
	if s.entityType.IsRevisionable() && (c.IsNewRevision() || c.IsDefaultRevision()) {
		key := RevisionMetadataKeyOf(s.entityType, "revision_default")
		if _, err := c.Set(key, c.IsDefaultRevision(), true); err != nil {
			return 0, err
		}
	}
	if err := s.cthis.DoSaveFieldItems(ctx, ce, nil); err != nil {
		return 0, err
	}
	return ret, nil
}

// DoPostSave is doPostSave().
func (s *ContentEntityStorageBase) DoPostSave(ctx context.Context, e EntityInterface, update bool) error {
	ce := e.(ContentEntityInterface)
	if update && s.entityType.IsTranslatable() {
		if err := s.invokeTranslationHooks(ctx, ce); err != nil {
			return err
		}
	}
	if err := s.StorageBase.DoPostSave(ctx, e, update); err != nil {
		return err
	}
	// The revision is stored, it can no longer be a new revision.
	if s.entityType.IsRevisionable() {
		c := ce.ContentEntity()
		c.UpdateLoadedRevisionID()
		if err := c.SetNewRevision(false); err != nil {
			return err
		}
	}
	return nil
}

// DoDelete is doDelete().
func (s *ContentEntityStorageBase) DoDelete(ctx context.Context, entities []EntityInterface) error {
	for _, e := range entities {
		if _, err := s.invokeFieldMethod("delete", e.(ContentEntityInterface), false); err != nil {
			return err
		}
	}
	return s.cthis.DoDeleteFieldItems(ctx, entities)
}

// DeleteRevision is deleteRevision().
func (s *ContentEntityStorageBase) DeleteRevision(ctx context.Context, revisionID any) error {
	r, err := s.LoadRevision(ctx, revisionID)
	if err != nil || r == nil {
		return err
	}
	revision := r.(ContentEntityInterface)
	// Prevent deleting the default revision.
	if revision.ContentEntity().IsDefaultRevision() {
		return Errorf(ErrEntityStorage, "Default revision can not be deleted")
	}
	if _, err := s.invokeFieldMethod("deleteRevision", revision, false); err != nil {
		return err
	}
	if err := s.cthis.DoDeleteRevisionFieldItems(ctx, revision); err != nil {
		return err
	}
	s.resetRevisionCache(ctx, []any{revisionID})
	return s.this.InvokeHook(ctx, "revision_delete", revision)
}

// invokeTranslationHooks is invokeTranslationHooks().
func (s *ContentEntityStorageBase) invokeTranslationHooks(ctx context.Context, e ContentEntityInterface) error {
	c := e.ContentEntity()
	translations := c.TranslationLangcodes(false)
	original, _ := e.Original().(ContentEntityInterface)
	var originalTranslations []string
	if original != nil {
		originalTranslations = original.ContentEntity().TranslationLangcodes(false)
	}
	inT, inO := map[string]bool{}, map[string]bool{}
	for _, l := range translations {
		inT[l] = true
	}
	for _, l := range originalTranslations {
		inO[l] = true
	}
	all := append(append([]string{}, translations...), originalTranslations...)
	seen := map[string]bool{}
	for _, langcode := range all {
		if seen[langcode] {
			continue
		}
		seen[langcode] = true
		switch {
		case inT[langcode] && !inO[langcode]:
			t, err := c.Translation(langcode)
			if err != nil {
				return err
			}
			if err := s.this.InvokeHook(ctx, "translation_insert", t); err != nil {
				return err
			}
		case !inT[langcode] && inO[langcode]:
			t, err := original.ContentEntity().Translation(langcode)
			if err != nil {
				return err
			}
			if err := s.this.InvokeHook(ctx, "translation_delete", t); err != nil {
				return err
			}
		}
	}
	return nil
}

// invokeStorageLoadHook is invokeStorageLoadHook().
func (s *ContentEntityStorageBase) invokeStorageLoadHook(ctx context.Context, entities []EntityInterface) error {
	if len(entities) == 0 {
		return nil
	}
	hi, ok := s.moduleHandler.(HookInvoker)
	if !ok {
		return nil
	}
	if err := hi.InvokeAllWith(ctx, "entity_storage_load", func(l hook.Listener, _ string) error {
		_, err := l(entities, s.entityTypeID)
		return err
	}); err != nil {
		return err
	}
	return hi.InvokeAllWith(ctx, s.entityTypeID+"_storage_load", func(l hook.Listener, _ string) error {
		_, err := l(entities)
		return err
	})
}

// InvokeStorageLoadHook is invokeStorageLoadHook() for concrete storages.
func (s *ContentEntityStorageBase) InvokeStorageLoadHook(ctx context.Context, entities []EntityInterface) error {
	return s.invokeStorageLoadHook(ctx, entities)
}

// InvokeHook is invokeHook(): the field methods run with presave, insert and update.
func (s *ContentEntityStorageBase) InvokeHook(ctx context.Context, hookName string, e EntityInterface) error {
	if ce, ok := e.(ContentEntityInterface); ok {
		switch hookName {
		case "presave":
			if _, err := s.invokeFieldMethod("preSave", ce, false); err != nil {
				return err
			}
		case "insert":
			if err := s.invokeFieldPostSave(ctx, ce, false); err != nil {
				return err
			}
		case "update":
			if err := s.invokeFieldPostSave(ctx, ce, true); err != nil {
				return err
			}
		}
	}
	return s.StorageBase.InvokeHook(ctx, hookName, e)
}

// invokeFieldMethod is invokeFieldMethod(): the method on every field item list of every
// translation (the translatable fields only for the non-default ones), the entity's
// language first. For postSave the result is langcode => field name => re-save wanted.
func (s *ContentEntityStorageBase) invokeFieldMethod(method string, e ContentEntityInterface, update bool) (map[string]map[string]bool, error) {
	result := map[string]map[string]bool{}
	c := e.ContentEntity()
	langcodes := c.TranslationLangcodes(true)
	current := c.Language().ID()
	if len(langcodes) > 0 && langcodes[0] != current {
		out := []string{current}
		for _, l := range langcodes {
			if l != current {
				out = append(out, l)
			}
		}
		langcodes = out
	}
	for _, langcode := range langcodes {
		translation, err := c.Translation(langcode)
		if err != nil {
			return nil, err
		}
		tc := translation.ContentEntity()
		var fields *phparray.Array
		if tc.IsDefaultTranslation() {
			fields, err = tc.Fields(true)
		} else {
			fields, err = tc.TranslatableFields(true)
		}
		if err != nil {
			return nil, err
		}
		result[langcode] = map[string]bool{}
		for name, f := range fields.All() {
			items, ok := f.(field.FieldItemListInterface)
			if !ok || items == nil {
				continue
			}
			n := phparray.ScalarString(name)
			switch method {
			case "preSave":
				err = items.PreSave()
			case "postSave":
				var r bool
				r, err = items.PostSave(update)
				result[langcode][n] = r
			case "delete":
				err = items.Delete()
			case "deleteRevision":
				err = items.DeleteRevision()
			default:
				return nil, Errorf(ErrInvalidArgument, "Unknown field method %s.", method)
			}
			if err != nil {
				return nil, err
			}
		}
	}
	// We need to call the delete method for field items of removed translations.
	if method == "postSave" {
		if original, ok := e.Original().(ContentEntityInterface); ok && original != nil {
			have := map[string]bool{}
			for _, l := range langcodes {
				have[l] = true
			}
			oc := original.ContentEntity()
			for _, removed := range oc.TranslationLangcodes(true) {
				if have[removed] {
					continue
				}
				translation, err := oc.Translation(removed)
				if err != nil {
					return nil, err
				}
				tc := translation.ContentEntity()
				if tc.IsDefaultTranslation() {
					f := false
					tc.SetDefaultTranslationEnforced(&f)
				}
				fields, err := tc.TranslatableFields(true)
				if err != nil {
					return nil, err
				}
				for _, f := range fields.Values() {
					if items, ok := f.(field.FieldItemListInterface); ok && items != nil {
						if err := items.Delete(); err != nil {
							return nil, err
						}
					}
				}
			}
		}
	}
	return result, nil
}

// invokeFieldPostSave is invokeFieldPostSave(): fields asking for it are saved again.
func (s *ContentEntityStorageBase) invokeFieldPostSave(ctx context.Context, e ContentEntityInterface, update bool) error {
	results, err := s.invokeFieldMethod("postSave", e, update)
	if err != nil {
		return err
	}
	var resave []string
	seen := map[string]bool{}
	for _, l := range e.ContentEntity().TranslationLangcodes(true) {
		for name, r := range results[l] {
			if r && !seen[name] {
				seen[name] = true
				resave = append(resave, name)
			}
		}
	}
	if len(resave) > 0 {
		return s.cthis.DoSaveFieldItems(ctx, e, resave)
	}
	return nil
}

// HasFieldValueChanged is hasFieldValueChanged().
func (s *ContentEntityStorageBase) HasFieldValueChanged(def field.FieldDefinitionInterface, e, original ContentEntityInterface) (bool, error) {
	name := def.Name()
	langcodes := e.ContentEntity().TranslationLangcodes(true)
	originalLangcodes := original.ContentEntity().TranslationLangcodes(true)
	if fmt.Sprint(langcodes) != fmt.Sprint(originalLangcodes) {
		// If the list of langcodes has changed, we need to save.
		return true, nil
	}
	for _, langcode := range langcodes {
		t, err := e.ContentEntity().Translation(langcode)
		if err != nil {
			return false, err
		}
		ot, err := original.ContentEntity().Translation(langcode)
		if err != nil {
			return false, err
		}
		items, err := t.Get(name)
		if err != nil {
			return false, err
		}
		oitems, err := ot.Get(name)
		if err != nil {
			return false, err
		}
		// If the field items are not equal, we need to save.
		if !items.FilterEmptyItems().Equals(oitems.FilterEmptyItems()) {
			return true, nil
		}
	}
	return false, nil
}

// populateAffectedRevisionTranslations is populateAffectedRevisionTranslations().
func (s *ContentEntityStorageBase) populateAffectedRevisionTranslations(e ContentEntityInterface) error {
	if !s.entityType.IsTranslatable() || !s.entityType.IsRevisionable() {
		return nil
	}
	c := e.ContentEntity()
	for _, langcode := range c.TranslationLangcodes(true) {
		translation, err := c.Translation(langcode)
		if err != nil {
			return err
		}
		tc := translation.ContentEntity()
		current := tc.IsRevisionTranslationAffected()
		if current == nil || (c.IsNewRevision() && !tc.IsRevisionTranslationAffectedEnforced()) {
			var affected any
			if tc.HasTranslationChanges() {
				affected = true
			}
			if err := tc.SetRevisionTranslationAffected(affected); err != nil {
				return err
			}
			tc.SetRevisionTranslationAffectedEnforced(false)
		}
	}
	return nil
}

// CleanIDs is cleanIds(): integer IDs keep only the numeric values, as int64.
func (s *ContentEntityStorageBase) CleanIDs(ids []any, entityKey string) []any {
	if entityKey != "revision" && !s.entityType.HasIntegerID() {
		return ids
	}
	out := []any{}
	for _, id := range ids {
		switch v := id.(type) {
		case int64:
			out = append(out, v)
		case int:
			out = append(out, int64(v))
		case float64:
			if v == float64(int64(v)) {
				out = append(out, int64(v))
			}
		case string:
			if n, err := strconv.ParseInt(v, 10, 64); err == nil {
				out = append(out, n)
			} else if f, err := strconv.ParseFloat(v, 64); err == nil && f == float64(int64(f)) {
				out = append(out, int64(f))
			}
		}
	}
	return out
}

// persistentEntry is what the persistent entity cache keeps of an entity: its values as
// loaded, its bundle and its translations (decision 3: no PHP serialization of objects).
func persistentEntry(e EntityInterface) *phparray.Array {
	c := e.(ContentEntityInterface).ContentEntity()
	translations := phparray.New()
	for _, l := range c.TranslationLangcodes(false) {
		translations.Append(l)
	}
	return phparray.Of("values", c.StorageValues(), "bundle", e.Bundle(), "translations", translations)
}

func (s *ContentEntityStorageBase) fromPersistentEntry(data any) (EntityInterface, error) {
	a, ok := data.(*phparray.Array)
	if !ok {
		return nil, nil
	}
	values, _ := a.Value("values").(*phparray.Array)
	if values == nil {
		return nil, nil
	}
	bundle := phparray.ScalarString(a.Value("bundle"))
	var translations []string
	if t, ok := a.Value("translations").(*phparray.Array); ok {
		for _, v := range t.Values() {
			translations = append(translations, phparray.ScalarString(v))
		}
	}
	class, err := s.EntityClass(bundle)
	if err != nil {
		return nil, err
	}
	return NewContentEntity(class, values.Copy(), s.entityTypeID, bundle, translations, s.services)
}

// FromPersistentCache is getFromPersistentCache(): ids keeps the misses.
func (s *ContentEntityStorageBase) FromPersistentCache(ctx context.Context, ids *[]any) ([]EntityInterface, error) {
	if !s.entityType.IsPersistentlyCacheable() || ids == nil || len(*ids) == 0 || s.cacheBackend == nil {
		return nil, nil
	}
	return s.fromPersistent(ctx, ids, s.BuildCacheID)
}

func (s *ContentEntityStorageBase) fromPersistent(ctx context.Context, ids *[]any, cid func(any) string) ([]EntityInterface, error) {
	cids := make([]string, len(*ids))
	for i, id := range *ids {
		cids[i] = cid(id)
	}
	items, _, err := s.cacheBackend.GetMultiple(ctx, cids, false)
	if err != nil {
		return nil, err
	}
	var entities []EntityInterface
	rest := []any{}
	for i, id := range *ids {
		if it, ok := items[cids[i]]; ok && it != nil {
			e, err := s.fromPersistentEntry(it.Data)
			if err != nil {
				return nil, err
			}
			if e != nil {
				entities = append(entities, e)
				continue
			}
		}
		rest = append(rest, id)
	}
	*ids = rest
	return entities, nil
}

func (s *ContentEntityStorageBase) fromPersistentRevisionCache(ctx context.Context, ids *[]any) ([]EntityInterface, error) {
	if !s.entityType.IsPersistentlyCacheable() || len(*ids) == 0 || s.cacheBackend == nil {
		return nil, nil
	}
	return s.fromPersistent(ctx, ids, s.buildRevisionCacheID)
}

// SetPersistentCache is setPersistentCache().
func (s *ContentEntityStorageBase) SetPersistentCache(ctx context.Context, entities []EntityInterface) error {
	if !s.entityType.IsPersistentlyCacheable() || s.cacheBackend == nil {
		return nil
	}
	var items []cache.SetItem
	for _, e := range entities {
		items = append(items, cache.SetItem{CID: s.BuildCacheID(e.ID()), Data: persistentEntry(e), Expire: cache.Permanent, Tags: []string{"entity_field_info"}})
	}
	return s.cacheBackend.SetMultiple(ctx, items)
}

func (s *ContentEntityStorageBase) setPersistentRevisionCache(ctx context.Context, entities []EntityInterface) error {
	if !s.entityType.IsPersistentlyCacheable() || s.cacheBackend == nil {
		return nil
	}
	var items []cache.SetItem
	for _, e := range entities {
		items = append(items, cache.SetItem{CID: s.buildRevisionCacheID(RevisionIDOf(e)), Data: persistentEntry(e), Expire: cache.Permanent,
			Tags: []string{"entity_field_info", fmt.Sprintf("%s:%s:revisions", s.entityTypeID, phparray.ScalarString(e.ID()))}})
	}
	return s.cacheBackend.SetMultiple(ctx, items)
}

func (s *ContentEntityStorageBase) fromStaticRevisionCache(ctx context.Context, revisionIDs []any) []EntityInterface {
	var out []EntityInterface
	if !s.entityType.IsStaticallyCacheable() || s.memoryCache == nil {
		return out
	}
	for _, id := range revisionIDs {
		if it, _ := s.memoryCache.Get(ctx, s.buildRevisionCacheID(id), false); it != nil {
			if e, ok := it.Data.(EntityInterface); ok {
				out = append(out, e)
			}
		}
	}
	return out
}

// SetStaticCache is setStaticCache(): revisionable entities are kept as revisions too.
func (s *ContentEntityStorageBase) SetStaticCache(ctx context.Context, entities []EntityInterface) {
	s.StorageBase.SetStaticCache(ctx, entities)
	if s.entityType.IsStaticallyCacheable() && s.entityType.IsRevisionable() && s.memoryCache != nil {
		for _, e := range entities {
			tags := []string{s.memoryCacheTag, fmt.Sprintf("%s:%s:revisions", s.entityTypeID, phparray.ScalarString(e.ID()))}
			_ = s.memoryCache.Set(ctx, s.buildRevisionCacheID(RevisionIDOf(e)), e, cache.Permanent, tags)
		}
	}
}

// LoadUnchanged is loadUnchanged().
func (s *ContentEntityStorageBase) LoadUnchanged(ctx context.Context, id any) (EntityInterface, error) {
	ids := []any{id}
	// The cache invalidation in the parent has the side effect that loading the same
	// entity again during the save process (for example in hook_entity_presave()) will
	// load the unchanged entity. Simulate this by explicitly removing the entity from
	// the static cache.
	s.StorageBase.ResetCache(ids)
	// Ensure that the revision is not loaded from the static revision cache.
	if s.entityType.IsStaticallyCacheable() && s.entityType.IsRevisionable() && s.memoryCache != nil {
		_ = s.memoryCache.InvalidateTags(ctx, []string{fmt.Sprintf("%s:%s:revisions", s.entityTypeID, phparray.ScalarString(id))})
	}
	// Load from the persistent cache and storage the entity, if any.
	entities, err := s.this.PreLoad(ctx, &ids)
	if err != nil {
		return nil, err
	}
	fromCache, err := s.FromPersistentCache(ctx, &ids)
	if err != nil {
		return nil, err
	}
	entities = addMissing(entities, fromCache)
	if len(entities) == 0 {
		return s.this.Load(ctx, id)
	}
	// As the entities are put into the persistent cache before the post load has been
	// executed we have to execute it if we have retrieved the entity directly from the
	// persistent cache.
	if err := s.this.PostLoad(ctx, entities); err != nil {
		return nil, err
	}
	s.SetStaticCache(ctx, entities)
	return FindByID(entities, id), nil
}

// ResetCache is resetCache(): nil ids resets everything.
func (s *ContentEntityStorageBase) ResetCache(ids []any) {
	ctx := context.Background()
	if len(ids) > 0 {
		s.StorageBase.ResetCache(ids)
		revisionable := s.entityType.IsRevisionable()
		var cids, revisionTags []string
		for _, id := range ids {
			cids = append(cids, s.BuildCacheID(id))
			if s.memoryCache != nil {
				_ = s.memoryCache.Delete(ctx, s.latestRevisionCID(id))
			}
			if revisionable {
				revisionTags = append(revisionTags, fmt.Sprintf("%s:%s:revisions", s.entityTypeID, phparray.ScalarString(id)))
			}
		}
		if s.entityType.IsPersistentlyCacheable() && s.cacheBackend != nil {
			_ = s.cacheBackend.DeleteMultiple(ctx, cids)
			if len(revisionTags) > 0 {
				_ = InvalidateTags(ctx, s.services, revisionTags)
			}
		}
		if s.entityType.IsStaticallyCacheable() && revisionable && len(revisionTags) > 0 && s.memoryCache != nil {
			_ = s.memoryCache.InvalidateTags(ctx, revisionTags)
		}
		return
	}
	s.StorageBase.ResetCache(nil)
	if s.entityType.IsPersistentlyCacheable() && s.cacheBackend != nil {
		_ = s.cacheBackend.DeleteAll(ctx)
	}
}

// resetRevisionCache is resetRevisionCache().
func (s *ContentEntityStorageBase) resetRevisionCache(ctx context.Context, revisionIDs []any) {
	var cids []string
	for _, id := range revisionIDs {
		cids = append(cids, s.buildRevisionCacheID(id))
	}
	if s.entityType.IsStaticallyCacheable() && s.memoryCache != nil {
		for _, cid := range cids {
			_ = s.memoryCache.Delete(ctx, cid)
		}
	}
	if s.entityType.IsPersistentlyCacheable() && s.cacheBackend != nil {
		_ = s.cacheBackend.DeleteMultiple(ctx, cids)
	}
}

// CreateEntityFromIDs is createEntityFromIds().
func (s *ContentEntityStorageBase) CreateEntityFromIDs(ctx context.Context, identifiers *phparray.Array) (EntityInterface, error) {
	props := phparray.New()
	if k := s.entityType.Key("id"); k != "" {
		props.Set(k, identifiers.Value("entity_id"))
	}
	if v := identifiers.Value("revision_id"); v != nil {
		if k := s.entityType.Key("revision"); k != "" {
			props.Set(k, v)
		}
	}
	if v := identifiers.Value("bundle"); v != nil {
		if k := s.entityType.Key("bundle"); k != "" {
			props.Set(k, v)
		}
	}
	return s.this.Create(ctx, props)
}
