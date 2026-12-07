package fieldtype

import (
	"math/rand/v2"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// LanguageItem is LanguageItem, the "language" field type: a langcode ("value") and the
// computed language object ("language"), kept in sync.
type LanguageItem struct{ field.FieldItemBase }

var _ typeddata.OptionsProviderInterface = (*LanguageItem)(nil)

// SetValue is setValue(): a langcode or language object that is not an array sets the
// language property.
func (i *LanguageItem) SetValue(values any, notify bool) error {
	arr, isArray := values.(*phparray.Array)
	if values != nil && !isArray {
		return i.This().(typeddata.ComplexDataInterface).Set("language", values, notify)
	}
	// Make sure that the value and the language property stay in sync.
	if arr != nil && arr.Value("value") != nil && arr.Value("language") == nil {
		arr = arr.Copy()
		arr.Set("language", arr.Value("value"))
		values = arr
	}
	return i.FieldItemBase.SetValue(values, notify)
}

// ApplyDefaultValue is applyDefaultValue(): the site's default language.
func (i *LanguageItem) ApplyDefaultValue(notify bool) (typeddata.TypedDataInterface, error) {
	// Default to the site's default language. When language module is enabled, this
	// behavior is configurable, see language_field_info_alter().
	if lm := i.languageManager(); lm != nil && lm.DefaultLanguage() != nil {
		if err := i.This().SetValue(phparray.Of("value", lm.DefaultLanguage().ID()), notify); err != nil {
			return nil, err
		}
	}
	return i.This(), nil
}

func (i *LanguageItem) languageManager() language.ManagerInterface {
	if p, ok := i.TypedDataManager().(typeddata.LanguageManagerProvider); ok {
		return p.LanguageManager()
	}
	if lm, ok := field.ServiceOf(i.FieldDefinition(), "language_manager").(language.ManagerInterface); ok {
		return lm
	}
	return nil
}

// OnChange is onChange(): value and language are kept in sync.
func (i *LanguageItem) OnChange(propertyName any, notify bool) {
	switch propertyName {
	case "value":
		_ = i.WritePropertyValue("language", i.Property("value"))
	case "language":
		if p, err := i.Get("language"); err == nil && p != nil {
			if r, ok := p.(typeddata.DataReferenceInterface); ok {
				_ = i.WritePropertyValue("value", r.TargetIdentifier())
			}
		}
	}
	i.FieldItemBase.OnChange(propertyName, notify)
}

// languageLister is getLanguages(LanguageInterface::STATE_ALL).
type languageLister interface {
	Languages(flags int) []*language.Language
}

func (i *LanguageItem) languages() []*language.Language {
	if l, ok := i.languageManager().(languageLister); ok {
		return l.Languages(language.StateAll)
	}
	return nil
}

// PossibleValues is getPossibleValues().
func (i *LanguageItem) PossibleValues(sdk.Account) (*phparray.Array, error) {
	out := phparray.New()
	for _, l := range i.languages() {
		out.Append(l.ID())
	}
	return out, nil
}

// PossibleOptions is getPossibleOptions().
func (i *LanguageItem) PossibleOptions(sdk.Account) (*phparray.Array, error) {
	out := phparray.New()
	for _, l := range i.languages() {
		out.Set(l.ID(), l.Name())
	}
	return out, nil
}

// SettableValues is getSettableValues().
func (i *LanguageItem) SettableValues(account sdk.Account) (*phparray.Array, error) {
	return i.PossibleValues(account)
}

// SettableOptions is getSettableOptions(): PHP returns the possible values, not options.
func (i *LanguageItem) SettableOptions(account sdk.Account) (*phparray.Array, error) {
	return i.PossibleValues(account)
}

// LanguageItemGenerateSampleValue is LanguageItem::generateSampleValue(): a random language
// of the language manager. adapt: PHP calls an AllowedValues callback when the item
// definition has one; callbacks by name are not supported, so the language manager's
// languages are used.
func LanguageItemGenerateSampleValue(definition field.FieldDefinitionInterface) (*phparray.Array, error) {
	var langcodes []string
	if l, ok := field.ServiceOf(definition, "language_manager").(languageLister); ok {
		for _, lang := range l.Languages(language.StateAll) {
			langcodes = append(langcodes, lang.ID())
		}
	}
	if len(langcodes) == 0 {
		return nil, typeddata.Errorf(typeddata.ErrLogic, "no languages to pick a sample language from")
	}
	return phparray.Of("value", langcodes[rand.IntN(len(langcodes))]), nil
}

func init() {
	registerType("id", "language", "label", "Language",
		"description", t("An entity field referencing a language.", nil),
		"default_widget", "language_select", "default_formatter", "language", "no_ui", true,
		"constraints", phparray.Of("ComplexData", phparray.Of("properties", phparray.Of("value", phparray.Of("Length", phparray.Of("max", int64(12)))))),
		"class", ClassLanguageItem)
	registerItem(field.Class{Name: ClassLanguageItem, Parent: field.ClassFieldItemBase,
		PropertyDefinitions: func(storage field.FieldStorageDefinitionInterface) *phparray.Array {
			properties := phparray.Of("value", create("string").label(t("Language code", nil)).required().DataDefinition)
			ref, err := typeddata.CreateDataReferenceDefinition(languageDataManager(storage), "language")
			if err == nil {
				ref.SetLabel(t("Language object", nil))
				ref.SetDescription(t("The referenced language", nil))
				ref.SetComputed(true)
				ref.SetReadOnly(false)
				properties.Set("language", ref)
			}
			return properties
		},
		Schema: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("columns", phparray.Of("value", phparray.Of("type", "varchar_ascii", "length", int64(12))))
		},
		GenerateSampleValue: LanguageItemGenerateSampleValue,
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &LanguageItem{}
		return i, i.InitFieldItem(i, d, n, p)
	}, typeddata.InterfaceOptionsProvider)
}

// languageDataManager is the typed data manager DataReferenceDefinition::create() reads
// the language data type from: the storage definition's, else one over the core data
// types (the "language" definition is the same in every manager).
func languageDataManager(storage field.FieldStorageDefinitionInterface) typeddata.TypedDataManagerInterface {
	if m := field.TypedDataManagerOf(storage); m != nil {
		return m
	}
	return coreTypedData
}

var coreTypedData = typeddata.NewTypedDataManager([]string{typeddata.CoreNamespace}, nil)
