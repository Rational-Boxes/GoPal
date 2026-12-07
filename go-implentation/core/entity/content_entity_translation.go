package entity

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// This file is the translation part of ContentEntityBase (getTranslation(),
// addTranslation(), removeTranslation(), __clone() …), the state a storage needs from an
// entity (IsNew(), the original entity, the revision flags), and
// ContentEntityBase::baseFieldDefinitions().

// TranslationCreator is ContentEntityStorageInterface::createTranslation(), which
// addTranslation() calls on the entity's storage.
type TranslationCreator interface {
	CreateTranslation(ctx context.Context, e ContentEntityInterface, langcode string, values *phparray.Array) (ContentEntityInterface, error)
}

// IsNew is isNew(): the flag is shared by the entity's translations.
func (c *ContentEntityBase) IsNew() bool {
	return c.sharedIsNew || !phparray.ToBool(c.cthis.ID())
}

// EnforcedIsNew returns the enforceIsNew flag.
func (c *ContentEntityBase) EnforcedIsNew() bool { return c.sharedIsNew }

// EnforceIsNew is enforceIsNew().
func (c *ContentEntityBase) EnforceIsNew(value bool) EntityInterface {
	c.sharedIsNew = value
	return c.cthis
}

// Original is getOriginal() (shared by the translations).
func (c *ContentEntityBase) Original() EntityInterface { return c.sharedOriginal }

// SetOriginal is setOriginal().
func (c *ContentEntityBase) SetOriginal(original EntityInterface) EntityInterface {
	c.sharedOriginal = original
	return c.cthis
}

// IsSyncing is isSyncing() (SynchronizableEntityTrait).
func (c *ContentEntityBase) IsSyncing() bool { return c.isSyncing }

// SetSyncing is setSyncing().
func (c *ContentEntityBase) SetSyncing(syncing bool) *ContentEntityBase {
	c.isSyncing = syncing
	return c
}

// ActiveLangcode is $this->activeLangcode.
func (c *ContentEntityBase) ActiveLangcode() string { return c.activeLangcode }

// DefaultLangcode is $this->defaultLangcode.
func (c *ContentEntityBase) DefaultLangcode() string { return c.defaultLangcode }

// Translation is getTranslation().
func (c *ContentEntityBase) Translation(langcode string) (ContentEntityInterface, error) {
	// Ensure we always use the default language code when dealing with the original
	// entity language.
	if langcode != language.LangcodeDefault && langcode == c.defaultLangcode {
		langcode = language.LangcodeDefault
	}
	// Populate entity translation object cache so it will be available for all
	// translation objects.
	if t := c.translations[c.activeLangcode]; t != nil && t.entity == nil {
		t.entity = c.cthis
	}
	var translation ContentEntityInterface
	if t := c.translations[langcode]; t != nil {
		if t.entity != nil {
			translation = t.entity
		} else {
			// If the entity or the requested language is not a configured language,
			// we fall back to the entity itself, since in this case it cannot have
			// translations.
			translation = c.initializeTranslation(langcode)
			t.entity = translation
		}
	}
	if translation == nil {
		return nil, Errorf(ErrInvalidArgument, "Invalid translation language (%s) specified.", langcode)
	}
	return translation, nil
}

// initializeTranslation is initializeTranslation(): a copy of the entity whose shared
// state (contentShared) is the entity's own.
func (c *ContentEntityBase) initializeTranslation(langcode string) ContentEntityInterface {
	dup := shallowCopyEntity(c.cthis)
	dc := dup.(ContentEntityInterface).ContentEntity()
	dc.activeLangcode = langcode
	dc.typedData = nil
	return dup.(ContentEntityInterface)
}

// shallowCopyEntity is `clone $entity` without __clone(): the outermost value is copied and its
// bases point at the copy.
func shallowCopyEntity(e EntityInterface) EntityInterface {
	dup := cloneValue(e)
	db := dup.EntityBase()
	db.this = dup
	if ce, ok := dup.(ContentEntityInterface); ok {
		ce.ContentEntity().cthis = ce
	}
	return dup
}

// HasTranslation is hasTranslation().
func (c *ContentEntityBase) HasTranslation(langcode string) bool {
	if langcode == c.defaultLangcode {
		langcode = language.LangcodeDefault
	}
	t, ok := c.translations[langcode]
	return ok && t.status != TranslationRemoved
}

// IsNewTranslation is isNewTranslation().
func (c *ContentEntityBase) IsNewTranslation() bool {
	t := c.translations[c.activeLangcode]
	return t != nil && t.status == TranslationCreated
}

// AddTranslation is addTranslation(): the storage creates the translation.
func (c *ContentEntityBase) AddTranslation(langcode string, values *phparray.Array) (ContentEntityInterface, error) {
	// Make sure we do not attempt to create a translation if an invalid language is
	// specified or the entity cannot be translated.
	languages := c.getLanguages()
	l, ok := languages[langcode]
	if !ok || c.HasTranslation(langcode) || l.IsLocked() {
		return nil, Errorf(ErrInvalidArgument, "Invalid translation language (%s) specified.", langcode)
	}
	if d := languages[c.defaultLangcode]; d != nil && d.IsLocked() {
		return nil, Errorf(ErrInvalidArgument, "The entity cannot be translated since it is language neutral (%s).", c.defaultLangcode)
	}
	etm := c.Services().EntityTypeManager
	if etm == nil {
		return nil, Errorf(ErrLogic, "no entity type manager to create the %s translation", langcode)
	}
	storage, err := etm.Storage(c.EntityTypeID())
	if err != nil {
		return nil, err
	}
	creator, ok := storage.(TranslationCreator)
	if !ok {
		return nil, Errorf(ErrLogic, "the %s storage cannot create translations", c.EntityTypeID())
	}
	// Initialize the translation object.
	t := c.translations[langcode]
	status := TranslationCreated
	if t != nil && t.statusExisted {
		status = TranslationExisting
	}
	c.setTranslation(langcode, status)
	if values == nil {
		values = phparray.New()
	}
	// adapt: PHP's createTranslation() takes no context.
	return creator.CreateTranslation(context.Background(), c.cthis, langcode, values)
}

// RemoveTranslation is removeTranslation().
func (c *ContentEntityBase) RemoveTranslation(langcode string) error {
	t, ok := c.translations[langcode]
	if !ok || langcode == language.LangcodeDefault || langcode == c.defaultLangcode {
		return Errorf(ErrInvalidArgument, "The specified translation (%s) cannot be removed.", langcode)
	}
	for name, d := range c.cthis.FieldDefinitions().All() {
		if def, ok := d.(field.FieldDefinitionInterface); ok && def.IsTranslatable() {
			n := phparray.ScalarString(name)
			if byLang, ok := c.values.Value(n).(*phparray.Array); ok {
				byLang.Delete(langcode)
			}
			delete(c.fields[n], langcode)
		}
	}
	// If removing a translation which has not been saved yet, then we have to remove
	// it completely so that ::getTranslationStatus returns the proper status.
	if t.status == TranslationCreated {
		delete(c.translations, langcode)
		for i, l := range c.translationOrder {
			if l == langcode {
				c.translationOrder = append(c.translationOrder[:i:i], c.translationOrder[i+1:]...)
				break
			}
		}
		return nil
	}
	if t.status == TranslationExisting {
		t.statusExisted = true
	}
	t.status = TranslationRemoved
	t.entity = nil
	return nil
}

// TranslationStatus is getTranslationStatus(): -1 is NULL (no such translation).
func (c *ContentEntityBase) TranslationStatus(langcode string) int {
	if langcode == c.defaultLangcode {
		langcode = language.LangcodeDefault
	}
	if t, ok := c.translations[langcode]; ok {
		return t.status
	}
	return -1
}

// TranslationLanguages is getTranslationLanguages(): the languages of the existing
// translations, in the site's language order.
func (c *ContentEntityBase) TranslationLanguages(includeDefault bool) []*language.Language {
	want := map[string]bool{}
	for langcode, t := range c.translations {
		if t.status != TranslationRemoved && langcode != language.LangcodeDefault {
			want[langcode] = true
		}
	}
	if includeDefault {
		want[c.defaultLangcode] = true
	}
	languages := c.getLanguages()
	var out []*language.Language
	for _, langcode := range c.languageOrder {
		if want[langcode] {
			out = append(out, languages[langcode])
		}
	}
	return out
}

// TranslationLangcodes is array_keys(getTranslationLanguages()).
func (c *ContentEntityBase) TranslationLangcodes(includeDefault bool) []string {
	var out []string
	for _, l := range c.TranslationLanguages(includeDefault) {
		out = append(out, l.ID())
	}
	return out
}

// SetDefaultTranslationEnforced is setDefaultTranslationEnforced(): nil is NULL.
func (c *ContentEntityBase) SetDefaultTranslationEnforced(enforce *bool) *ContentEntityBase {
	c.enforceDefaultTranslation = enforce
	return c
}

// UpdateOriginalValues is updateOriginalValues(): the item lists' values become the raw
// values.
func (c *ContentEntityBase) UpdateOriginalValues() {
	if len(c.fields) == 0 {
		return
	}
	for name, d := range c.cthis.FieldDefinitions().All() {
		n := phparray.ScalarString(name)
		if fi, ok := d.(fieldInfo); ok && fi.IsComputed() {
			continue
		}
		for langcode, items := range c.fields[n] {
			if items == nil {
				continue
			}
			items.FilterEmptyItems()
			byLang, ok := c.values.Value(n).(*phparray.Array)
			if !ok {
				byLang = phparray.New()
				c.values.Set(n, byLang)
			}
			byLang.Set(langcode, items.Value())
		}
	}
}

// StorageValues returns the entity's values as a storage loads them: field name =>
// langcode (LANGCODE_DEFAULT for the default translation) => value, with each
// instantiated item list's current value. The persistent entity cache keeps these.
func (c *ContentEntityBase) StorageValues() *phparray.Array {
	out := phparray.New()
	for k, v := range c.values.All() {
		if a, ok := v.(*phparray.Array); ok {
			out.Set(k, a.Copy())
		}
	}
	for name, byLang := range c.fields {
		for langcode, items := range byLang {
			if items == nil {
				continue
			}
			l, ok := out.Value(name).(*phparray.Array)
			if !ok {
				l = phparray.New()
				out.Set(name, l)
			}
			l.Set(langcode, items.Value())
		}
	}
	return out
}

// WasDefaultRevision is wasDefaultRevision().
func (c *ContentEntityBase) WasDefaultRevision() bool {
	et := c.et()
	if !et.IsRevisionable() {
		return true
	}
	key := RevisionMetadataKeyOf(et, "revision_default")
	if c.cthis.IsNew() {
		return true
	}
	return phparray.ToBool(c.FieldValue(key, "value"))
}

// IsRevisionTranslationAffected is isRevisionTranslationAffected(): nil when the field has
// no value.
func (c *ContentEntityBase) IsRevisionTranslationAffected() any {
	if c.revisionTranslationAffectedKey != "" && c.HasField(c.revisionTranslationAffectedKey) {
		return c.FieldValue(c.revisionTranslationAffectedKey, "value")
	}
	return true
}

// SetRevisionTranslationAffected is setRevisionTranslationAffected(): nil is NULL.
func (c *ContentEntityBase) SetRevisionTranslationAffected(affected any) error {
	if c.revisionTranslationAffectedKey != "" && c.HasField(c.revisionTranslationAffectedKey) {
		_, err := c.cthis.(interface {
			Set(string, any, bool) (ContentEntityInterface, error)
		}).Set(c.revisionTranslationAffectedKey, affected, true)
		return err
	}
	return nil
}

// TranslatableFields is getTranslatableFields().
func (c *ContentEntityBase) TranslatableFields(includeComputed bool) (*phparray.Array, error) {
	out := phparray.New()
	for name, d := range c.cthis.FieldDefinitions().All() {
		fi, ok := d.(fieldInfo)
		if !ok || !fi.IsTranslatable() {
			continue
		}
		if !includeComputed && fi.IsComputed() {
			continue
		}
		items, err := c.cthis.Get(phparray.ScalarString(name))
		if err != nil {
			return nil, err
		}
		out.Set(name, items)
	}
	return out, nil
}

// PostClone is __clone(): the copy gets its own values, field item lists and translation
// state (translation objects created by getTranslation() share it instead).
func (c *ContentEntityBase) PostClone() {
	// The copy is its own outermost value (Clone() only repoints Base.this).
	if this, ok := c.This().(ContentEntityInterface); ok {
		c.cthis = this
	}
	old := c.contentShared
	definitions := c.cthis.FieldDefinitions()
	sh := &contentShared{
		values:                             old.values.Copy(),
		fields:                             map[string]map[string]field.FieldItemListInterface{},
		translations:                       map[string]*translationData{},
		translationOrder:                   append([]string(nil), old.translationOrder...),
		entityKeys:                         map[string]any{},
		translatableEntityKeys:             map[string]map[string]any{},
		newRevision:                        old.newRevision,
		isDefaultRevision:                  old.isDefaultRevision,
		loadedRevisionID:                   old.loadedRevisionID,
		enforceRevisionTranslationAffected: map[string]bool{},
		sharedIsNew:                        old.sharedIsNew,
		sharedOriginal:                     old.sharedOriginal,
		isSyncing:                          old.isSyncing,
	}
	for k, v := range old.values.All() {
		if a, ok := v.(*phparray.Array); ok {
			sh.values.Set(k, a.Copy())
		}
	}
	for k, t := range old.translations {
		sh.translations[k] = &translationData{status: t.status, statusExisted: t.statusExisted}
	}
	for k, v := range old.entityKeys {
		sh.entityKeys[k] = v
	}
	for k, m := range old.translatableEntityKeys {
		sh.translatableEntityKeys[k] = map[string]any{}
		for l, v := range m {
			sh.translatableEntityKeys[k][l] = v
		}
	}
	for k, v := range old.enforceRevisionTranslationAffected {
		sh.enforceRevisionTranslationAffected[k] = v
	}
	c.contentShared = sh
	c.typedData = nil
	// Ensure the fields array is actually cloned by overwriting the original reference
	// with one pointing to a copy of the array.
	for name, byLang := range old.fields {
		sh.fields[name] = map[string]field.FieldItemListInterface{}
		def, _ := definitions.Value(name).(fieldInfo)
		for langcode, items := range byLang {
			if items == nil {
				continue
			}
			// Untranslatable fields may have multiple references for the same field
			// object keyed by language. To avoid creating different field objects we
			// retain just the original value, as references will be recreated later as
			// needed.
			if def != nil && !def.IsTranslatable() && langcode != language.LangcodeDefault && len(byLang) > 1 {
				continue
			}
			cloned, ok := typeddata.Clone(items).(field.FieldItemListInterface)
			if !ok {
				continue
			}
			sh.fields[name][langcode] = cloned
		}
	}
	// Point the cloned item lists at the copy's translations.
	for name, byLang := range sh.fields {
		for langcode, items := range byLang {
			translation, err := c.Translation(langcode)
			if err != nil {
				continue
			}
			if data, err := translation.EntityBase().TypedData(); err == nil {
				if ctx, ok := items.(interface {
					SetContext(any, typeddata.TraversableTypedDataInterface)
				}); ok {
					if p, ok := data.(typeddata.TraversableTypedDataInterface); ok {
						ctx.SetContext(name, p)
					}
				}
			}
		}
	}
}

// CreateDuplicate is createDuplicate().
func (c *ContentEntityBase) CreateDuplicate(ctx context.Context) (EntityInterface, error) {
	if t := c.translations[c.activeLangcode]; t != nil && t.status == TranslationRemoved {
		return nil, Errorf(ErrInvalidArgument, "The entity object refers to a removed translation (%s) and cannot be manipulated.", c.activeLangcode)
	}
	dup := Clone(c.cthis).(ContentEntityInterface)
	dc := dup.ContentEntity()
	et := c.et()
	// Reset the entity ID and the UUID.
	if et.HasKey("id") {
		if err := dc.SetFieldValue(et.Key("id"), nil); err != nil {
			return nil, err
		}
	}
	dup.EnforceIsNew(true)
	dc.IsDefaultRevision(true)
	if et.HasKey("uuid") {
		var u any
		if g := c.Services().UUID; g != nil {
			u = g.Generate()
		}
		if err := dc.SetFieldValue(et.Key("uuid"), u); err != nil {
			return nil, err
		}
	}
	// Check whether the entity type supports revisions and initialize it if so.
	if et.IsRevisionable() {
		if err := dc.SetFieldValue(et.Key("revision"), nil); err != nil {
			return nil, err
		}
		dc.loadedRevisionID = nil
	}
	if mh := c.Services().ModuleHandler; mh != nil {
		if _, err := mh.InvokeAll(ctx, c.EntityTypeID()+"_duplicate", dup, c.cthis); err != nil {
			return nil, err
		}
		if _, err := mh.InvokeAll(ctx, "entity_duplicate", dup, c.cthis); err != nil {
			return nil, err
		}
	}
	return dup, nil
}

// fieldTypeManagerOf is \Drupal::service('plugin.manager.field.field_type') for the static
// baseFieldDefinitions() of an entity type.
func fieldTypeManagerOf(et EntityTypeInterface) field.FieldTypePluginManagerInterface {
	if s, ok := et.(interface{ Services() *Services }); ok {
		if m, ok := s.Services().Service("plugin.manager.field.field_type").(field.FieldTypePluginManagerInterface); ok {
			return m
		}
	}
	return nil
}

// FieldTypeManagerOf is fieldTypeManagerOf for entity classes in other packages.
func FieldTypeManagerOf(et EntityTypeInterface) field.FieldTypePluginManagerInterface {
	return fieldTypeManagerOf(et)
}

func tm(s string) *stringtranslation.TranslatableMarkup {
	return stringtranslation.NewTranslatableMarkup(s, nil, nil, nil)
}

// ContentEntityBaseFieldDefinitions is ContentEntityBase::baseFieldDefinitions(): the
// fields of the entity keys id, uuid, revision, langcode and bundle.
func ContentEntityBaseFieldDefinitions(et EntityTypeInterface) (*phparray.Array, error) {
	m := fieldTypeManagerOf(et)
	fields := phparray.New()
	if et.HasKey("id") {
		fields.Set(et.Key("id"), field.CreateBaseFieldDefinition(m, "integer").
			SetLabel(tm("ID")).SetReadOnly(true).SetSetting("unsigned", true))
	}
	if et.HasKey("uuid") {
		fields.Set(et.Key("uuid"), field.CreateBaseFieldDefinition(m, "uuid").
			SetLabel(tm("UUID")).SetReadOnly(true))
	}
	if et.HasKey("revision") {
		fields.Set(et.Key("revision"), field.CreateBaseFieldDefinition(m, "integer").
			SetLabel(tm("Revision ID")).SetReadOnly(true).SetSetting("unsigned", true))
	}
	if et.HasKey("langcode") {
		d := field.CreateBaseFieldDefinition(m, "language").
			SetLabel(tm("Language")).
			SetDisplayOptions("view", phparray.Of("region", "hidden")).
			SetDisplayOptions("form", phparray.Of("type", "language_select", "weight", int64(2)))
		if et.IsRevisionable() {
			d.SetRevisionable(true)
		}
		if et.IsTranslatable() {
			d.SetTranslatable(true)
		}
		fields.Set(et.Key("langcode"), d)
	}
	if et.HasKey("bundle") {
		label, _ := et.BundleLabel()
		if b := et.BundleEntityType(); b != "" {
			fields.Set(et.Key("bundle"), field.CreateBaseFieldDefinition(m, "entity_reference").
				SetLabel(label).SetSetting("target_type", b).SetRequired(true).SetReadOnly(true))
		} else {
			fields.Set(et.Key("bundle"), field.CreateBaseFieldDefinition(m, "string").
				SetLabel(label).SetRequired(true).SetReadOnly(true))
		}
	}
	return fields, nil
}

func init() {
	RegisterFieldableClass(ClassContentEntityBase, FieldableClassStatics{
		BaseFieldDefinitions: ContentEntityBaseFieldDefinitions,
		BundleFieldDefinitions: func(EntityTypeInterface, string, *phparray.Array) (*phparray.Array, error) {
			return phparray.New(), nil
		},
	})
}

// revisionStorage is the storage of a revisionable content entity type.
type revisionStorage interface {
	LatestRevisionID(ctx context.Context, entityID any) (any, error)
	LatestTranslationAffectedRevisionID(ctx context.Context, entityID any, langcode string) (any, error)
}

func (c *ContentEntityBase) revisionStorage() (revisionStorage, error) {
	m := c.Services().EntityTypeManager
	if m == nil {
		return nil, Errorf(ErrLogic, "no entity type manager")
	}
	s, err := m.Storage(c.EntityTypeID())
	if err != nil {
		return nil, err
	}
	rs, ok := s.(revisionStorage)
	if !ok {
		return nil, Errorf(ErrLogic, "the %s storage does not support revisions", c.EntityTypeID())
	}
	return rs, nil
}

// IsLatestRevision is isLatestRevision(): the loaded revision is the storage's latest.
func (c *ContentEntityBase) IsLatestRevision(ctx context.Context) (bool, error) {
	s, err := c.revisionStorage()
	if err != nil {
		return false, err
	}
	latest, err := s.LatestRevisionID(ctx, c.ID())
	if err != nil {
		return false, err
	}
	return phparray.LooseEqual(c.LoadedRevisionID(), latest), nil
}

// IsLatestTranslationAffectedRevision is isLatestTranslationAffectedRevision().
func (c *ContentEntityBase) IsLatestTranslationAffectedRevision(ctx context.Context) (bool, error) {
	s, err := c.revisionStorage()
	if err != nil {
		return false, err
	}
	latest, err := s.LatestTranslationAffectedRevisionID(ctx, c.ID(), c.Language().ID())
	if err != nil {
		return false, err
	}
	return phparray.LooseEqual(c.LoadedRevisionID(), latest), nil
}
