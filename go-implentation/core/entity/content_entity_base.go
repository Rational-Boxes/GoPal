package entity

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
)

// Translation statuses: TranslationStatusInterface::TRANSLATION_*.
const (
	TranslationRemoved  = 0
	TranslationExisting = 1
	TranslationCreated  = 2
)

// ContentEntityInterface is the part of Drupal\Core\Entity\ContentEntityInterface the
// ported content entity code dispatches through: the overridable methods of
// ContentEntityBase that other methods call.
type ContentEntityInterface interface {
	EntityInterface
	ContentEntity() *ContentEntityBase
	// Get is get(): the field's item list in the active language.
	Get(fieldName string) (field.FieldItemListInterface, error)
	// TranslatedField is getTranslatedField() (protected in PHP).
	TranslatedField(name, langcode string) (field.FieldItemListInterface, error)
	// FieldDefinitions is getFieldDefinitions().
	FieldDefinitions() *phparray.Array
	IsNew() bool
}

// FieldDefinitionsLister is the part of EntityFieldManagerInterface content entities use
// (the entity_field.manager service; *EntityFieldManager implements it).
type FieldDefinitionsLister interface {
	FieldDefinitions(ctx context.Context, entityTypeID, bundle string) (*phparray.Array, error)
}

// LanguageLister is LanguageManagerInterface::getLanguages(), which
// language.ManagerInterface does not have yet.
type LanguageLister interface {
	Languages(flags int) []*language.Language
}

type translationData struct {
	status int
	// statusExisted is $translations[$langcode]['status_existed'].
	statusExisted bool
	// entity is the translation object ($translations[$langcode]['entity']).
	entity ContentEntityInterface
}

// contentShared is the state PHP's initializeTranslation() shares by reference between an
// entity and its translation objects; ContentEntityBase embeds a pointer to it, so every
// translation object sees the same values.
type contentShared struct {
	values                 *phparray.Array
	fields                 map[string]map[string]field.FieldItemListInterface
	translations           map[string]*translationData
	translationOrder       []string
	entityKeys             map[string]any
	translatableEntityKeys map[string]map[string]any
	newRevision            bool
	isDefaultRevision      bool
	loadedRevisionID       any
	// enforceRevisionTranslationAffected is keyed by langcode.
	enforceRevisionTranslationAffected map[string]bool
	sharedIsNew                        bool
	sharedOriginal                     EntityInterface
	isSyncing                          bool
}

func newContentShared() *contentShared {
	return &contentShared{
		fields:                             map[string]map[string]field.FieldItemListInterface{},
		translations:                       map[string]*translationData{},
		entityKeys:                         map[string]any{},
		translatableEntityKeys:             map[string]map[string]any{},
		enforceRevisionTranslationAffected: map[string]bool{},
		isDefaultRevision:                  true,
	}
}

// ContentEntityBase is Drupal\Core\Entity\ContentEntityBase. Field values are kept as
// Drupal keeps them: $values[field name][langcode] until a field item list is created,
// then $fields[field name][langcode].
//
// Implemented so far: construction, entity keys, field access through field item lists
// created by the field type manager, revision flags, the default translation, language(),
// validation flags and access(). Other translations, typed data (getTypedData(),
// validate()), onChange(), __clone() and hasTranslationChanges() are still to come.
type ContentEntityBase struct {
	Base

	cthis ContentEntityInterface
	*contentShared

	fieldDefinitions               *phparray.Array
	languages                      map[string]*language.Language
	languageOrder                  []string
	langcodeKey                    string
	defaultLangcodeKey             string
	revisionTranslationAffectedKey string
	activeLangcode                 string
	defaultLangcode                string
	validated                      bool
	validationRequired             bool
	// enforceDefaultTranslation is $enforceDefaultTranslation (nil is NULL).
	enforceDefaultTranslation *bool
}

// InitContent is ContentEntityBase::__construct($values, $entity_type, $bundle,
// $translations) for the outermost value this. An empty bundle is FALSE.
func (c *ContentEntityBase) InitContent(this ContentEntityInterface, values *phparray.Array, entityTypeID, bundle string, translations []string, s *Services) {
	c.Base.Init(this, nil, nil, entityTypeID, s)
	c.cthis = this
	c.activeLangcode = language.LangcodeDefault
	c.contentShared = newContentShared()
	if values == nil {
		values = phparray.New()
	}

	if bundle == "" {
		bundle = entityTypeID
	}
	c.entityKeys["bundle"] = bundle
	et := c.et()
	c.langcodeKey = et.Key("langcode")
	c.defaultLangcodeKey = et.Key("default_langcode")
	c.revisionTranslationAffectedKey = et.Key("revision_translation_affected")

	// Values keyed by a property name set the property (isDefaultRevision …).
	for k, v := range values.All() {
		a, ok := v.(*phparray.Array)
		if !ok || a.Value(language.LangcodeDefault) == nil {
			continue
		}
		c.setProperty(phparray.ScalarString(k), a.Value(language.LangcodeDefault))
	}

	c.values = values.Copy()
	for key, fn := range et.Keys().All() {
		fieldName := phparray.ScalarString(fn)
		fv, ok := c.values.Value(fieldName).(*phparray.Array)
		if !ok {
			continue
		}
		k := phparray.ScalarString(key)
		def, _ := c.FieldDefinition(fieldName).(field.FieldDefinitionInterface)
		if def == nil || !def.IsTranslatable() {
			// Untranslatable fields are stored in an entity key without a langcode.
			switch d := fv.Value(language.LangcodeDefault).(type) {
			case nil:
			case *phparray.Array:
				if first, ok := d.Value(int64(0)).(*phparray.Array); ok && first.Value("value") != nil {
					c.entityKeys[k] = first.Value("value")
				}
			default:
				c.entityKeys[k] = d
			}
			continue
		}
		for langcode, v := range fv.All() {
			lc := phparray.ScalarString(langcode)
			switch d := v.(type) {
			case *phparray.Array:
				if first, ok := d.Value(int64(0)).(*phparray.Array); ok && first.Value("value") != nil {
					c.setTranslatableKey(k, lc, first.Value("value"))
				}
			default:
				c.setTranslatableKey(k, lc, d)
			}
		}
	}

	status := TranslationCreated
	if values.Value(et.Key("id")) != nil {
		status = TranslationExisting
	}
	c.setTranslation(language.LangcodeDefault, status)
	c.setDefaultLangcode()
	for _, langcode := range translations {
		if langcode != c.defaultLangcode && langcode != language.LangcodeDefault {
			c.setTranslation(langcode, status)
		}
	}
	if et.IsRevisionable() {
		c.UpdateLoadedRevisionID()
	}
}

func (c *ContentEntityBase) setTranslation(langcode string, status int) {
	if _, ok := c.translations[langcode]; !ok {
		c.translationOrder = append(c.translationOrder, langcode)
	}
	c.translations[langcode] = &translationData{status: status}
}

func (c *ContentEntityBase) setTranslatableKey(key, langcode string, v any) {
	if c.translatableEntityKeys[key] == nil {
		c.translatableEntityKeys[key] = map[string]any{}
	}
	c.translatableEntityKeys[key][langcode] = v
}

// setProperty is `$this->$key = $value` for the declared properties a value can set.
func (c *ContentEntityBase) setProperty(name string, v any) {
	switch name {
	case "defaultLangcode":
		c.defaultLangcode = phparray.ScalarString(v)
	case "activeLangcode":
		c.activeLangcode = phparray.ScalarString(v)
	case "isDefaultRevision":
		c.isDefaultRevision = phparray.ToBool(v)
	case "newRevision":
		c.newRevision = phparray.ToBool(v)
	case "loadedRevisionId":
		c.loadedRevisionID = v
	case "validated":
		c.validated = phparray.ToBool(v)
	case "validationRequired":
		c.validationRequired = phparray.ToBool(v)
	case "enforceIsNew":
		c.sharedIsNew = phparray.ToBool(v)
	}
}

// ContentEntity returns c.
func (c *ContentEntityBase) ContentEntity() *ContentEntityBase { return c }

func (c *ContentEntityBase) languageManager() language.ManagerInterface {
	return c.Services().LanguageManager
}

// getLanguages is getLanguages(): every language of the site (with the entity's default
// language), in the language manager's order (languageOrder).
func (c *ContentEntityBase) getLanguages() map[string]*language.Language {
	if len(c.languages) == 0 {
		c.languages = map[string]*language.Language{}
		c.languageOrder = nil
		add := func(l *language.Language) {
			if _, ok := c.languages[l.ID()]; !ok {
				c.languageOrder = append(c.languageOrder, l.ID())
			}
			c.languages[l.ID()] = l
		}
		lm := c.languageManager()
		if l, ok := lm.(LanguageLister); ok {
			for _, lang := range l.Languages(language.StateAll) {
				add(lang)
			}
		} else if lm != nil {
			if lang := lm.Language(c.defaultLangcode); lang != nil {
				add(lang)
			}
		}
		if _, ok := c.languages[c.defaultLangcode]; !ok {
			// If the entity references a language that is not or no longer available,
			// we return a mock language object to avoid disrupting the consuming code.
			add(language.New(language.Values{ID: c.defaultLangcode}))
		}
	}
	return c.languages
}

// PostCreate is postCreate().
func (c *ContentEntityBase) PostCreate(context.Context, StorageInterface) error {
	c.newRevision = true
	return nil
}

// SetNewRevision is setNewRevision().
func (c *ContentEntityBase) SetNewRevision(value bool) error {
	et := c.et()
	if !et.HasKey("revision") {
		return Errorf(ErrLogic, "Entity type %s does not support revisions.", c.EntityTypeID())
	}
	if value && !c.newRevision {
		// When saving a new revision, set any existing revision ID to NULL so as to
		// ensure that a new revision will actually be created.
		if _, err := c.Set(et.Key("revision"), nil, true); err != nil {
			return err
		}
	} else if !value && c.newRevision {
		if _, err := c.Set(et.Key("revision"), c.loadedRevisionID, true); err != nil {
			return err
		}
	}
	c.newRevision = value
	return nil
}

// LoadedRevisionID is getLoadedRevisionId().
func (c *ContentEntityBase) LoadedRevisionID() any { return c.loadedRevisionID }

// UpdateLoadedRevisionID is updateLoadedRevisionId().
func (c *ContentEntityBase) UpdateLoadedRevisionID() *ContentEntityBase {
	if id := c.RevisionID(); phparray.ToBool(id) {
		c.loadedRevisionID = id
	}
	return c
}

// IsNewRevision is isNewRevision().
func (c *ContentEntityBase) IsNewRevision() bool {
	return c.newRevision || (c.et().HasKey("revision") && !phparray.ToBool(c.RevisionID()))
}

// IsDefaultRevision is isDefaultRevision($new_value): the current value; a new value is
// stored unless it is FALSE for a new entity.
func (c *ContentEntityBase) IsDefaultRevision(newValue ...bool) bool {
	current := c.isDefaultRevision
	if len(newValue) > 0 && (!c.cthis.IsNew() || newValue[0]) {
		c.isDefaultRevision = newValue[0]
	}
	return current
}

// IsDefaultTranslation is isDefaultTranslation().
func (c *ContentEntityBase) IsDefaultTranslation() bool {
	if c.enforceDefaultTranslation != nil {
		return *c.enforceDefaultTranslation
	}
	return c.activeLangcode == language.LangcodeDefault
}

// RevisionID is getRevisionId().
func (c *ContentEntityBase) RevisionID() any { return c.entityKey("revision") }

// IsTranslatable is isTranslatable(): the bundle is translatable, the entity has a
// language and the site more than one.
func (c *ContentEntityBase) IsTranslatable(ctx context.Context) bool {
	bi := c.Services().BundleInfo
	if bi == nil {
		return false
	}
	bundles, err := bi.BundleInfo(ctx, c.EntityTypeID())
	if err != nil || bundles == nil {
		return false
	}
	info, _ := bundles.Value(c.cthis.Bundle()).(*phparray.Array)
	if info == nil || !phparray.ToBool(info.Value("translatable")) {
		return false
	}
	untranslated, err := c.Untranslated()
	if err != nil || untranslated.Language().IsLocked() {
		return false
	}
	lm := c.languageManager()
	return lm != nil && lm.IsMultilingual()
}

// PreSave is preSave(): an entity requiring validation must have been validated.
func (c *ContentEntityBase) PreSave(ctx context.Context, storage StorageInterface) error {
	if c.validationRequired && !c.validated {
		return Errorf(ErrLogic, "Entity validation is required, but was skipped.")
	}
	c.validated = false
	return c.Base.PreSave(ctx, storage)
}

// PreSaveRevision is preSaveRevision().
func (c *ContentEntityBase) PreSaveRevision(context.Context, StorageInterface, any) error { return nil }

// PostSave is postSave(): saved translations exist, removed ones are dropped, and the new
// revision flag is reset.
func (c *ContentEntityBase) PostSave(ctx context.Context, storage StorageInterface, update bool) error {
	if err := c.Base.PostSave(ctx, storage, update); err != nil {
		return err
	}
	order := c.translationOrder[:0]
	for _, langcode := range c.translationOrder {
		if c.translations[langcode].status == TranslationRemoved {
			delete(c.translations, langcode)
			continue
		}
		c.translations[langcode].status = TranslationExisting
		order = append(order, langcode)
	}
	c.translationOrder = order
	c.newRevision = false
	c.enforceRevisionTranslationAffected = map[string]bool{}
	return nil
}

// MarkValidated records that validate() ran; validate() itself needs the typed data
// validator, which is still to come.
func (c *ContentEntityBase) MarkValidated() { c.validated = true }

// IsValidationRequired is isValidationRequired().
func (c *ContentEntityBase) IsValidationRequired() bool { return c.validationRequired }

// SetValidationRequired is setValidationRequired().
func (c *ContentEntityBase) SetValidationRequired(required bool) *ContentEntityBase {
	c.validationRequired = required
	return c
}

// ID is id().
func (c *ContentEntityBase) ID() any { return c.entityKey("id") }

// Bundle is bundle().
func (c *ContentEntityBase) Bundle() string { return phparray.ScalarString(c.entityKey("bundle")) }

// UUID is uuid().
func (c *ContentEntityBase) UUID() string { return phparray.ScalarString(c.entityKey("uuid")) }

// HasField is hasField().
func (c *ContentEntityBase) HasField(fieldName string) bool {
	return c.FieldDefinition(fieldName) != nil
}

// Get is get().
func (c *ContentEntityBase) Get(fieldName string) (field.FieldItemListInterface, error) {
	if f, ok := c.fields[fieldName][c.activeLangcode]; ok && f != nil {
		return f, nil
	}
	return c.cthis.TranslatedField(fieldName, c.activeLangcode)
}

// TranslatedField is getTranslatedField(): the field item list, created by the field
// type manager on first use.
func (c *ContentEntityBase) TranslatedField(name, langcode string) (field.FieldItemListInterface, error) {
	if t := c.translations[c.activeLangcode]; t != nil && t.status == TranslationRemoved {
		return nil, Errorf(ErrInvalidArgument, "The entity object refers to a removed translation (%s) and cannot be manipulated.", c.activeLangcode)
	}
	if f, ok := c.fields[name][langcode]; ok && f != nil {
		return f, nil
	}
	def, _ := c.FieldDefinition(name).(field.FieldDefinitionInterface)
	if def == nil {
		return nil, Errorf(ErrInvalidArgument, "Field %s is unknown.", name)
	}
	if c.fields[name] == nil {
		c.fields[name] = map[string]field.FieldItemListInterface{}
	}
	isDefault := langcode == language.LangcodeDefault
	if !isDefault && !def.IsTranslatable() {
		// Untranslatable fields are stored under LANGCODE_DEFAULT only.
		f, err := c.TranslatedField(name, language.LangcodeDefault)
		if err != nil {
			return nil, err
		}
		c.fields[name][langcode] = f
		return f, nil
	}
	var value any
	if byLang, ok := c.values.Value(name).(*phparray.Array); ok {
		value = byLang.Value(langcode)
	}
	factory, _ := c.Services().Service("plugin.manager.field.field_type").(field.FieldItemListFactory)
	if factory == nil {
		return nil, Errorf(ErrLogic, "no field type manager to create the %s field", name)
	}
	translation, err := c.Translation(langcode)
	if err != nil {
		return nil, err
	}
	f, err := factory.CreateFieldItemList(translation, name, value)
	if err != nil {
		return nil, err
	}
	fieldLangcode := langcode
	if isDefault {
		fieldLangcode = c.defaultLangcode
		if fieldLangcode == "" {
			fieldLangcode = language.LangcodeNotSpecified
		}
	}
	if f != nil {
		f.SetLangcode(fieldLangcode)
	}
	c.fields[name][langcode] = f
	return f, nil
}

// Set is set(): the value is assigned to the field's item list.
func (c *ContentEntityBase) Set(name string, value any, _ bool) (ContentEntityInterface, error) {
	items, err := c.cthis.Get(name)
	if err != nil {
		return nil, err
	}
	if items != nil {
		if err := items.SetValue(value, true); err != nil {
			return nil, err
		}
	}
	return c.cthis, nil
}

// Fields is getFields(): the item lists by field name, without computed fields unless
// includeComputed.
func (c *ContentEntityBase) Fields(includeComputed bool) (*phparray.Array, error) {
	out := phparray.New()
	for name, d := range c.cthis.FieldDefinitions().All() {
		if !includeComputed {
			if fi, ok := d.(fieldInfo); ok && fi.IsComputed() {
				continue
			}
		}
		items, err := c.cthis.Get(phparray.ScalarString(name))
		if err != nil {
			return nil, err
		}
		out.Set(name, items)
	}
	return out, nil
}

// FieldDefinition is getFieldDefinition(): nil when the field does not exist.
func (c *ContentEntityBase) FieldDefinition(name string) any {
	return c.cthis.FieldDefinitions().Value(name)
}

// FieldDefinitions is getFieldDefinitions(), read once from entity_field.manager.
func (c *ContentEntityBase) FieldDefinitions() *phparray.Array {
	if c.fieldDefinitions == nil {
		// adapt: getFieldDefinitions() has no context; the entity field manager's cache
		// reads use a background one.
		if m, ok := c.Services().Service("entity_field.manager").(FieldDefinitionsLister); ok {
			defs, err := m.FieldDefinitions(context.Background(), c.EntityTypeID(), c.cthis.Bundle())
			if err == nil && defs != nil {
				c.fieldDefinitions = defs
			}
		}
		if c.fieldDefinitions == nil {
			return phparray.New()
		}
	}
	return c.fieldDefinitions
}

// ToArray is toArray(): each field's value.
func (c *ContentEntityBase) ToArray() (*phparray.Array, error) {
	fields, err := c.Fields(true)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	for name, items := range fields.All() {
		if l, ok := items.(field.FieldItemListInterface); ok && l != nil {
			out.Set(name, l.Value())
		} else {
			out.Set(name, nil)
		}
	}
	return out, nil
}

// Language is language().
func (c *ContentEntityBase) Language() *language.Language {
	langcode := c.defaultLangcode
	if c.activeLangcode != language.LangcodeDefault {
		langcode = c.activeLangcode
	}
	if l, ok := c.languages[langcode]; ok {
		return l
	}
	if l := c.getLanguages()[langcode]; l != nil {
		return l
	}
	return language.New(language.Values{ID: langcode})
}

// setDefaultLangcode is setDefaultLangcode().
func (c *ContentEntityBase) setDefaultLangcode() {
	if v, ok := c.translatableEntityKeys["langcode"][c.activeLangcode]; ok && v != nil {
		c.defaultLangcode = phparray.ScalarString(v)
	} else if c.langcodeKey != "" && c.HasField(c.langcodeKey) {
		if items, err := c.cthis.Get(c.langcodeKey); err == nil && items != nil {
			if l, ok := items.Property("language").(*language.Language); ok && l != nil {
				c.defaultLangcode = l.ID()
				c.setTranslatableKey("langcode", c.activeLangcode, c.defaultLangcode)
			}
		}
	}
	if c.defaultLangcode == "" {
		if c.langcodeKey != "" && c.HasField(c.langcodeKey) && c.languageManager() != nil && c.languageManager().DefaultLanguage() != nil {
			c.defaultLangcode = c.languageManager().DefaultLanguage().ID()
		} else {
			c.defaultLangcode = language.LangcodeNotSpecified
		}
	}
	if f := c.fields[c.langcodeKey][language.LangcodeDefault]; f != nil {
		f.SetLangcode(c.defaultLangcode)
	}
}

// Untranslated is getUntranslated().
func (c *ContentEntityBase) Untranslated() (ContentEntityInterface, error) {
	return c.Translation(language.LangcodeDefault)
}

// entityKey is getEntityKey().
func (c *ContentEntityBase) entityKey(key string) any {
	if v, ok := c.entityKeys[key]; ok && v != nil {
		return v
	}
	if v, ok := c.translatableEntityKeys[key][c.activeLangcode]; ok && v != nil {
		return v
	}
	var value any
	et := c.et()
	if !et.HasKey(key) {
		c.entityKeys[key] = nil
		return nil
	}
	fieldName := et.Key(key)
	def, _ := c.FieldDefinition(fieldName).(field.FieldDefinitionInterface)
	if def == nil {
		c.entityKeys[key] = nil
		return nil
	}
	property := def.FieldStorageDefinition().MainPropertyName()
	if items, err := c.cthis.Get(fieldName); err == nil && items != nil {
		value = items.Property(property)
	}
	if def.IsTranslatable() {
		c.setTranslatableKey(key, c.activeLangcode, value)
	} else {
		c.entityKeys[key] = value
	}
	return value
}
