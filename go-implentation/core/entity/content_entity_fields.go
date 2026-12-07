package entity

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
)

// This file is the part of ContentEntityBase that works on field item lists: onChange(),
// the magic property access, hasTranslationChanges() and the views of the entity that
// core/field/fieldtype's field types need (they cannot import core/entity).

var _ ChangeNotified = (*ContentEntityBase)(nil)

// The views core/field/fieldtype's ChangedItem and PasswordItem take of their entity.
var _ interface {
	IsNew() bool
	LanguageID() string
	OriginalFieldValue(fieldName, property string) any
	OriginalTranslationFieldValue(langcode, fieldName, property string) (any, bool)
	HasTranslationChanges() bool
	EntityTypeLabel() string
} = (*ContentEntityBase)(nil)

// OnChange is onChange($name): cached entity keys of the changed field are dropped, and a
// change of the langcode field updates the default language.
//
// adapt: PHP throws when the langcode field names a language that already has a
// translation, when a translation's language or the default translation flag is changed;
// typed data change notifications cannot fail in Go. The default translation flag is
// reverted as in PHP; the other two cases are not checked (only the default translation
// exists so far).
func (c *ContentEntityBase) OnChange(name string) {
	// Check if the changed name is the value of any entity keys and if any of those
	// values are currently cached, if so, reset it. Exclude the bundle from that check,
	// as it ready only and must not change, unsetting it could lead to recursions.
	for key, fieldName := range c.et().Keys().All() {
		if fieldName != name {
			continue
		}
		k := phparray.ScalarString(key)
		if k == "bundle" {
			continue
		}
		if v, ok := c.entityKeys[k]; ok && v != nil {
			delete(c.entityKeys, k)
		} else if v, ok := c.translatableEntityKeys[k][c.activeLangcode]; ok && v != nil {
			delete(c.translatableEntityKeys[k], c.activeLangcode)
		}
		// If the revision identifier field is being populated with the original value,
		// we need to make sure the "new revision" flag is reset accordingly.
		if k == "revision" && phparray.LooseEqual(c.RevisionID(), c.loadedRevisionID) && !c.cthis.IsNew() {
			c.newRevision = false
		}
	}

	switch {
	case name == "":
	case name == c.langcodeKey:
		if c.IsDefaultTranslation() {
			// Update the default internal language cache.
			c.setDefaultLangcode()
			c.updateFieldLangcodes(c.defaultLangcode)
		}
	case name == c.defaultLangcodeKey:
		if c.values.Has(c.defaultLangcodeKey) {
			if items, err := c.cthis.Get(c.defaultLangcodeKey); err == nil && items != nil {
				if !phparray.LooseEqual(items.Property("value"), c.IsDefaultTranslation()) {
					_ = items.SetValue(c.IsDefaultTranslation(), false)
				}
			}
		}
	case name == c.revisionTranslationAffectedKey:
		// If the revision translation affected flag is being set then enforce its value.
		c.enforceRevisionTranslationAffected[c.activeLangcode] = true
	}
}

// updateFieldLangcodes is updateFieldLangcodes().
func (c *ContentEntityBase) updateFieldLangcodes(langcode string) {
	for _, byLangcode := range c.fields {
		if items := byLangcode[language.LangcodeDefault]; items != nil {
			items.SetLangcode(langcode)
		}
	}
}

// IsRevisionTranslationAffectedEnforced is isRevisionTranslationAffectedEnforced().
func (c *ContentEntityBase) IsRevisionTranslationAffectedEnforced() bool {
	return c.enforceRevisionTranslationAffected[c.activeLangcode]
}

// SetRevisionTranslationAffectedEnforced is setRevisionTranslationAffectedEnforced().
func (c *ContentEntityBase) SetRevisionTranslationAffectedEnforced(enforced bool) *ContentEntityBase {
	c.enforceRevisionTranslationAffected[c.activeLangcode] = enforced
	return c
}

// FieldValue is `$entity->$name->$property` for a field (__get() of the entity, then of the
// item list): nil for an empty or unknown field.
func (c *ContentEntityBase) FieldValue(fieldName, property string) any {
	if !c.cthis.(FieldableEntityInterface).HasField(fieldName) {
		return nil
	}
	items, err := c.cthis.Get(fieldName)
	if err != nil || items == nil {
		return nil
	}
	return items.Property(property)
}

// SetFieldValue is `$entity->$name = $value` (__set()) for a field: typed data values are
// unwrapped and assigned to the field's item list.
func (c *ContentEntityBase) SetFieldValue(fieldName string, value any) error {
	if td, ok := value.(interface{ Value() any }); ok {
		if _, isEntity := value.(EntityInterface); !isEntity {
			value = td.Value()
		}
	}
	items, err := c.cthis.Get(fieldName)
	if err != nil {
		return err
	}
	return items.SetValue(value, true)
}

// LanguageID is $entity->language()->getId().
func (c *ContentEntityBase) LanguageID() string { return c.Language().ID() }

// EntityTypeLabel is $entity->getEntityType()->getLabel(), as a string.
func (c *ContentEntityBase) EntityTypeLabel() string {
	if et := c.et(); et != nil {
		return ToString(et.Label())
	}
	return ""
}

// OriginalFieldValue is $entity->getOriginal()->$field->$property: nil without an
// original entity.
func (c *ContentEntityBase) OriginalFieldValue(fieldName, property string) any {
	original, ok := c.Original().(ContentEntityInterface)
	if !ok || original == nil {
		return nil
	}
	return original.ContentEntity().FieldValue(fieldName, property)
}

// OriginalTranslationFieldValue is
// $entity->getOriginal()->getTranslation($langcode)->get($field)->$property, with whether
// the original entity exists and has the translation.
func (c *ContentEntityBase) OriginalTranslationFieldValue(langcode, fieldName, property string) (any, bool) {
	original, ok := c.Original().(ContentEntityInterface)
	if !ok || original == nil || !original.ContentEntity().HasTranslation(langcode) {
		return nil, false
	}
	translation, err := original.ContentEntity().Translation(langcode)
	if err != nil {
		return nil, false
	}
	return translation.ContentEntity().FieldValue(fieldName, property), true
}

// fieldsToSkipFromTranslationChangesCheck is
// EntityChangesDetectionTrait::getFieldsToSkipFromTranslationChangesCheck().
func (c *ContentEntityBase) fieldsToSkipFromTranslationChangesCheck() map[string]bool {
	et := c.et()
	skip := map[string]bool{et.Key("revision"): true, et.Key("revision_translation_affected"): true}
	if r, ok := et.(interface{ RevisionMetadataKeys() *phparray.Array }); ok {
		for _, v := range r.RevisionMetadataKeys().Values() {
			skip[phparray.ScalarString(v)] = true
		}
	}
	// Computed fields should be skipped by the check for translation changes.
	for name, d := range c.cthis.FieldDefinitions().All() {
		if fi, ok := d.(fieldInfo); ok && fi.IsComputed() {
			skip[phparray.ScalarString(name)] = true
		}
	}
	delete(skip, "")
	return skip
}

// HasTranslationChanges is hasTranslationChanges(): whether a field of the current
// translation differs from the original entity (loaded unchanged when the entity has no
// original). adapt: PHP takes no context; the storage load uses a background one, and
// only the default translation is compared (translations are not ported yet).
func (c *ContentEntityBase) HasTranslationChanges() bool {
	if c.cthis.IsNew() {
		return true
	}
	original, _ := c.Original().(ContentEntityInterface)
	if original == nil {
		etm := c.Services().EntityTypeManager
		if etm == nil {
			return true
		}
		storage, err := etm.Storage(c.EntityTypeID())
		if err != nil {
			return true
		}
		id := c.OriginalID()
		if id == nil {
			id = c.cthis.ID()
		}
		loaded, err := storage.LoadUnchanged(context.Background(), id)
		if err != nil {
			return true
		}
		if original, _ = loaded.(ContentEntityInterface); original == nil {
			return true
		}
	}
	translation, err := original.ContentEntity().Translation(c.activeLangcode)
	if err != nil {
		return true
	}
	langcode := c.Language().ID()
	skip := c.fieldsToSkipFromTranslationChangesCheck()
	for name := range c.cthis.FieldDefinitions().All() {
		fieldName := phparray.ScalarString(name)
		if skip[fieldName] {
			continue
		}
		items, err := c.cthis.Get(fieldName)
		if err != nil || items == nil {
			continue
		}
		originalItems, err := translation.Get(fieldName)
		if err != nil || originalItems == nil {
			return true
		}
		if items.FilterEmptyItems().HasAffectingChanges(originalItems.FilterEmptyItems(), langcode) {
			return true
		}
	}
	return false
}

// InvokeFieldMethod is ContentEntityStorageBase::invokeFieldMethod() for the default
// translation: method ("preSave", "postSave", "delete" or "deleteRevision") on every
// field item list. For postSave, the result is whether any field asks for a re-save.
func (c *ContentEntityBase) InvokeFieldMethod(method string, update bool) (bool, error) {
	fields, err := c.cthis.(FieldableEntityInterface).Fields(true)
	if err != nil {
		return false, err
	}
	resave := false
	for _, f := range fields.Values() {
		items, ok := f.(field.FieldItemListInterface)
		if !ok || items == nil {
			continue
		}
		switch method {
		case "preSave":
			err = items.PreSave()
		case "postSave":
			var r bool
			r, err = items.PostSave(update)
			resave = resave || r
		case "delete":
			err = items.Delete()
		case "deleteRevision":
			err = items.DeleteRevision()
		default:
			return false, Errorf(ErrInvalidArgument, "Unknown field method %s.", method)
		}
		if err != nil {
			return false, err
		}
	}
	return resave, nil
}

// Label is label(): the label entity key.
func (c *ContentEntityBase) Label() any {
	if c.et().Key("label") != "" {
		return c.entityKey("label")
	}
	return nil
}
