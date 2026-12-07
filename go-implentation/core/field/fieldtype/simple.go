package fieldtype

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/uuid"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// EmailMaxLength is Drupal\Core\Render\Element\Email::EMAIL_MAX_LENGTH.
const EmailMaxLength = 254

// BooleanItem is BooleanItem, the "boolean" field type.
type BooleanItem struct{ field.FieldItemBase }

var _ typeddata.OptionsProviderInterface = (*BooleanItem)(nil)

// PossibleValues is getPossibleValues().
func (i *BooleanItem) PossibleValues(sdk.Account) (*phparray.Array, error) {
	return phparray.List(int64(0), int64(1)), nil
}

// PossibleOptions is getPossibleOptions().
func (i *BooleanItem) PossibleOptions(sdk.Account) (*phparray.Array, error) {
	return phparray.Of(int64(0), i.Setting("off_label"), int64(1), i.Setting("on_label")), nil
}

// SettableValues is getSettableValues().
func (i *BooleanItem) SettableValues(sdk.Account) (*phparray.Array, error) {
	return phparray.List(int64(0), int64(1)), nil
}

// SettableOptions is getSettableOptions().
func (i *BooleanItem) SettableOptions(account sdk.Account) (*phparray.Array, error) {
	return i.This().(typeddata.OptionsProviderInterface).PossibleOptions(account)
}

// EmailItem is EmailItem, the "email" field type.
type EmailItem struct{ field.FieldItemBase }

// Constraints is getConstraints(): a Length constraint of EmailMaxLength.
func (i *EmailItem) Constraints() ([]*validation.Constraint, error) {
	constraints, err := i.FieldItemBase.Constraints()
	if err != nil {
		return nil, err
	}
	var label any
	if d := i.FieldDefinition(); d != nil {
		label = d.Label()
	}
	c, err := propertyConstraint(i.This(), "value", "Length", phparray.Of(
		"max", int64(EmailMaxLength),
		"maxMessage", t("%name: the email address can not be longer than @max characters.", render.Args{"%name": label, "@max": int64(EmailMaxLength)}),
	))
	if err != nil {
		return nil, err
	}
	return append(constraints, c), nil
}

// IsEmpty is isEmpty().
func (i *EmailItem) IsEmpty() bool {
	v := i.Property("value")
	return v == nil || v == ""
}

// URIItem is UriItem, the "uri" field type.
type URIItem struct{ StringItem }

// IsEmpty is isEmpty().
func (i *URIItem) IsEmpty() bool {
	if values, ok := i.Value().(*phparray.Array); !ok || values.Value("value") == nil || values.Value("value") == "" {
		return true
	}
	return i.StringItem.IsEmpty()
}

// URIItemGenerateSampleValue is UriItem::generateSampleValue().
func URIItemGenerateSampleValue(definition field.FieldDefinitionInterface) (*phparray.Array, error) {
	random := utility.NewRandom()
	maxLength := phparray.ToInt(definition.Setting("max_length"))
	minLength := min(int64(10), maxLength)
	// The random value is generated multiple times to create a slight preference towards
	// values that are closer to the minimum length of the string. For values larger than
	// 255 (which is the default maximum value), the bias towards minimum length is
	// increased. This is because the default maximum length of 2048 is very long for the
	// majority of URIs.
	length := mtRand(minLength, mtRand(minLength, mtRand(minLength, maxLength)))
	value := random.Word(int(length))
	// Prefix the value with "http://", making sure the length is still below the maximum.
	suffixLength := maxLength - 7
	return phparray.Of("value", "http://"+mbSubstr(value, int(suffixLength))), nil
}

// mbSubstr is mb_substr($s, 0, $length).
func mbSubstr(s string, length int) string {
	if length < 0 {
		n := utf8.RuneCountInString(s) + length
		if n <= 0 {
			return ""
		}
		length = n
	}
	r := []rune(s)
	if length > len(r) {
		length = len(r)
	}
	return string(r[:length])
}

// TimestampItem is TimestampItem, the "timestamp" field type.
type TimestampItem struct{ field.FieldItemBase }

// CreatedItem is CreatedItem, the "created" field type: the request time by default.
type CreatedItem struct{ TimestampItem }

// ApplyDefaultValue is applyDefaultValue().
func (i *CreatedItem) ApplyDefaultValue(notify bool) (typeddata.TypedDataInterface, error) {
	if _, err := i.TimestampItem.ApplyDefaultValue(notify); err != nil {
		return nil, err
	}
	// Created fields default to the current timestamp.
	if err := i.This().SetValue(phparray.Of("value", requestTime(i)), notify); err != nil {
		return nil, err
	}
	return i.This(), nil
}

// ChangedItem is ChangedItem, the "changed" field type: the request time when the entity
// is saved with changes.
type ChangedItem struct{ CreatedItem }

// changedEntity is what ChangedItem::preSave() asks of the entity.
type changedEntity interface {
	IsNew() bool
	LanguageID() string
	OriginalTranslationFieldValue(langcode, fieldName, property string) (any, bool)
	HasTranslationChanges() bool
}

// PreSave is preSave(): the request time when there is no value, or when the value is the
// original one and the translation has changes.
func (i *ChangedItem) PreSave() error {
	if err := i.CreatedItem.PreSave(); err != nil {
		return err
	}
	// Set the timestamp to request time if it is not set.
	if !phparray.ToBool(i.Property("value")) {
		return i.SetProperty("value", requestTime(i))
	}
	// On an existing entity translation, the changed timestamp will only be set to the
	// request time automatically if at least one other field value of the entity has
	// changed. This detection does not run on new entities and will be turned off if the
	// changed timestamp is set manually before save, for example during migrations or by
	// using \Drupal\content_translation\ContentTranslationMetadataWrapperInterface::setChangedTime().
	entity := i.Entity()
	if s, ok := entity.(interface{ IsSyncing() bool }); ok && s.IsSyncing() {
		return nil
	}
	e, ok := entity.(changedEntity)
	if !ok || e.IsNew() {
		return nil
	}
	var name string
	if d := i.FieldDefinition(); d != nil {
		name = d.Name()
	}
	original, ok := e.OriginalTranslationFieldValue(e.LanguageID(), name, "value")
	if ok && phparray.LooseEqual(i.Property("value"), original) && e.HasTranslationChanges() {
		return i.SetProperty("value", requestTime(i))
	}
	return nil
}

// UUIDItem is UuidItem, the "uuid" field type: a generated UUID by default.
type UUIDItem struct{ StringItem }

// ApplyDefaultValue is applyDefaultValue().
func (i *UUIDItem) ApplyDefaultValue(notify bool) (typeddata.TypedDataInterface, error) {
	// Default to one field item with a generated UUID.
	g, ok := field.ServiceOf(i.FieldDefinition(), "uuid").(uuid.Generator)
	if !ok {
		g = uuid.Random{}
	}
	if err := i.This().SetValue(phparray.Of("value", g.Generate()), notify); err != nil {
		return nil, err
	}
	return i.This(), nil
}

// MapItem is MapItem, the "map" field type: an arbitrary array of values.
type MapItem struct{ field.FieldItemBase }

// ToArray is toArray().
func (i *MapItem) ToArray() (*phparray.Array, error) {
	v, _ := i.This().Value().(*phparray.Array)
	if v == nil {
		v = phparray.New()
	}
	return v, nil
}

// SetValue is setValue(): an array, a MapItem's values; serialized strings are not
// supported (adapt: PHP unserialize()s them, Gopal has no PHP serialization).
func (i *MapItem) SetValue(values any, notify bool) error {
	i.SetRawValues(phparray.New())
	if values == nil {
		return nil
	}
	arr, ok := values.(*phparray.Array)
	if !ok {
		m, isMap := values.(*MapItem)
		if !isMap {
			return typeddata.Errorf(typeddata.ErrInvalidArgument, "serialized map values are not supported")
		}
		arr, _ = m.Value().(*phparray.Array)
		if arr == nil {
			arr = phparray.New()
		}
	}
	i.SetRawValues(arr)
	if notify && i.Parent() != nil {
		i.Parent().OnChange(i.Name(), true)
	}
	return nil
}

// Property is __get(): a missing value is an empty array, which is stored.
func (i *MapItem) Property(name string) any {
	v := i.RawValues()
	if v == nil {
		v = phparray.New()
		i.SetRawValues(v)
	}
	if v.Value(name) == nil {
		v.Set(name, phparray.New())
	}
	return v.Value(name)
}

// SetProperty is __set(): NULL removes the value.
func (i *MapItem) SetProperty(name string, value any) error {
	v := i.RawValues()
	if v == nil {
		v = phparray.New()
		i.SetRawValues(v)
	}
	if value != nil {
		v.Set(name, value)
	} else {
		v.Delete(name)
	}
	return nil
}

// IsEmpty is isEmpty().
func (i *MapItem) IsEmpty() bool { return !phparray.ToBool(i.RawValues()) }

// PasswordItem is PasswordItem, the "password" field type: the value is hashed on save.
type PasswordItem struct{ StringItem }

// passwordEntity is what PasswordItem::preSave() asks of the entity.
type passwordEntity interface {
	IsNew() bool
	// OriginalFieldValue is $entity->getOriginal()->{$field}->value.
	OriginalFieldValue(fieldName, property string) any
}

// passwordHasher is the password service.
type passwordHasher interface {
	Hash(password string) (string, bool)
}

// PreSave is preSave(): a pre-hashed value is kept, an empty value on an existing entity
// keeps the original hash, and other values are hashed.
func (i *PasswordItem) PreSave() error {
	if err := i.StringItem.PreSave(); err != nil {
		return err
	}
	e, _ := i.Entity().(passwordEntity)
	var name string
	if d := i.FieldDefinition(); d != nil {
		name = d.Name()
	}
	original := func() any {
		if e == nil {
			return nil
		}
		return e.OriginalFieldValue(name, "value")
	}
	isNew := e == nil || e.IsNew()
	value := i.Property("value")
	switch {
	case phparray.ToBool(i.Property("pre_hashed")):
		// Reset the pre_hashed value since it has now been used.
		if err := i.SetProperty("pre_hashed", false); err != nil {
			return err
		}
	case !isNew && !phparray.ToBool(value):
		// If we are updating an existing user and the password field is empty, the hash
		// from the original entity is kept.
		if err := i.SetProperty("value", original()); err != nil {
			return err
		}
	case isNew || (len(strings.TrimSpace(phparray.ScalarString(value))) > 0 && !phparray.LooseEqual(value, original())):
		// Allow alternate password hashing schemes.
		hasher, ok := field.ServiceOf(i.FieldDefinition(), "password").(passwordHasher)
		if !ok {
			return typeddata.Errorf(typeddata.ErrLogic, "no password service to hash the %s password", name)
		}
		hash, ok := hasher.Hash(strings.TrimSpace(phparray.ScalarString(value)))
		if err := i.SetProperty("value", hash); err != nil {
			return err
		}
		// Abort if the hashing failed and returned FALSE.
		if !ok || hash == "" {
			label := ""
			if et, ok := i.Entity().(interface{ EntityTypeLabel() string }); ok {
				label = et.EntityTypeLabel()
			}
			return typeddata.Errorf(ErrEntityMalformed, "Failed to hash the %s password.", label)
		}
	}
	// Ensure that the existing password is unset to minimise risks of it getting
	// serialized and stored somewhere.
	return i.SetProperty("existing", nil)
}

// IsEmpty is isEmpty().
func (i *PasswordItem) IsEmpty() bool {
	this := i.This().(typeddata.ComplexDataInterface)
	return valueOf(this, "value") == nil && valueOf(this, "existing") == nil
}

// ErrEntityMalformed is EntityMalformedException.
var ErrEntityMalformed = errors.New("entity malformed")

func init() {
	registerType("id", "boolean", "label", "Boolean",
		"description", t("True or false value", nil),
		"default_widget", "boolean_checkbox", "default_formatter", "boolean",
		"class", ClassBooleanItem)
	registerItem(field.Class{Name: ClassBooleanItem, Parent: field.ClassFieldItemBase,
		DefaultFieldSettings: func() *phparray.Array {
			return merge(phparray.Of("on_label", t("On", nil), "off_label", t("Off", nil)), parent(field.ClassFieldItemBase).DefaultFieldSettings())
		},
		PropertyDefinitions: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("value", create("boolean").label(t("Boolean value", nil)).required().DataDefinition)
		},
		Schema: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("columns", phparray.Of("value", phparray.Of("type", "int", "size", "tiny")))
		},
		GenerateSampleValue: func(field.FieldDefinitionInterface) (*phparray.Array, error) {
			return phparray.Of("value", mtRand(0, 1)), nil
		},
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &BooleanItem{}
		return i, i.InitFieldItem(i, d, n, p)
	}, typeddata.InterfaceOptionsProvider)

	registerType("id", "email", "label", "Email",
		"description", t("An email address, optionally displayed as an email link", nil),
		"default_widget", "email_default", "default_formatter", "basic_string",
		"class", ClassEmailItem)
	registerItem(field.Class{Name: ClassEmailItem, Parent: field.ClassFieldItemBase,
		PropertyDefinitions: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("value", create("email").label(t("Email", nil)).required().DataDefinition)
		},
		Schema: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("columns", phparray.Of("value", phparray.Of("type", "varchar", "length", int64(EmailMaxLength))))
		},
		GenerateSampleValue: func(field.FieldDefinitionInterface) (*phparray.Array, error) {
			name, err := utility.NewRandom().Name(8, false)
			if err != nil {
				return nil, err
			}
			return phparray.Of("value", name+"@example.com"), nil
		},
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &EmailItem{}
		return i, i.InitFieldItem(i, d, n, p)
	})

	registerType("id", "uri", "label", "URI",
		"description", t("An entity field containing a URI.", nil),
		"default_widget", "uri", "default_formatter", "uri_link", "no_ui", true,
		"class", ClassURIItem)
	registerItem(field.Class{Name: ClassURIItem, Parent: ClassStringItem,
		DefaultStorageSettings: func() *phparray.Array {
			s := parent(ClassStringItem).DefaultStorageSettings()
			s.Delete("is_ascii")
			s.Set("max_length", int64(2048))
			return s
		},
		PropertyDefinitions: func(storage field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("value", create("uri").label(t("URI value", nil)).
				setting("case_sensitive", storage.Setting("case_sensitive")).required().DataDefinition)
		},
		Schema: func(storage field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("columns", phparray.Of("value", phparray.Of(
				"type", "varchar",
				"length", phparray.ToInt(storage.Setting("max_length")),
				"binary", storage.Setting("case_sensitive"),
			)))
		},
		GenerateSampleValue: URIItemGenerateSampleValue,
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &URIItem{}
		return i, i.InitFieldItem(i, d, n, p)
	})

	registerType("id", "timestamp", "label", "Timestamp",
		"description", descriptions("Date and time stored in seconds since January 1, 1970 (UTC)", "Allowed values: 1901-12-13 to 2038-01-19 03:14:07 UTC", "Compact and efficient for storage, sorting and calculations", "Example: 979536485"),
		"category", "date_time", "default_widget", "datetime_timestamp", "default_formatter", "timestamp",
		"constraints", complexDataRange(),
		"class", ClassTimestampItem)
	registerItem(field.Class{Name: ClassTimestampItem, Parent: field.ClassFieldItemBase,
		PropertyDefinitions: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("value", create("timestamp").label(t("Timestamp value", nil)).required().DataDefinition)
		},
		Schema: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("columns", phparray.Of("value", phparray.Of("type", "int")))
		},
		GenerateSampleValue: func(d field.FieldDefinitionInterface) (*phparray.Array, error) {
			// Pick a random timestamp in the past year.
			var now int64
			if t, ok := field.ServiceOf(d, "datetime.time").(interface{ RequestTime() int64 }); ok {
				now = t.RequestTime()
			}
			return phparray.Of("value", now-mtRand(0, 86400*365)), nil
		},
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &TimestampItem{}
		return i, i.InitFieldItem(i, d, n, p)
	})

	registerType("id", "created", "label", "Created",
		"description", t("An entity field containing a UNIX timestamp of when the entity has been created.", nil),
		"default_widget", "datetime_timestamp", "default_formatter", "timestamp", "no_ui", true,
		"constraints", complexDataRange(),
		"class", ClassCreatedItem)
	registerItem(field.Class{Name: ClassCreatedItem, Parent: ClassTimestampItem},
		func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			i := &CreatedItem{}
			return i, i.InitFieldItem(i, d, n, p)
		})

	registerType("id", "changed", "label", "Last changed",
		"description", t("An entity field containing a UNIX timestamp of when the entity has been last updated.", nil),
		"default_widget", "datetime_timestamp", "default_formatter", "timestamp", "no_ui", true,
		"list_class", field.ClassChangedFieldItemList,
		"constraints", complexDataRange(),
		"class", ClassChangedItem)
	registerItem(field.Class{Name: ClassChangedItem, Parent: ClassCreatedItem},
		func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			i := &ChangedItem{}
			return i, i.InitFieldItem(i, d, n, p)
		})

	registerType("id", "uuid", "label", "UUID",
		"description", t("An entity field containing a UUID.", nil),
		"default_formatter", "string", "no_ui", true,
		"constraints", phparray.Of("ComplexData", phparray.Of("properties", phparray.Of("value", phparray.Of("Uuid", phparray.New())))),
		"class", ClassUUIDItem)
	registerItem(field.Class{Name: ClassUUIDItem, Parent: ClassStringItem,
		DefaultStorageSettings: func() *phparray.Array {
			return merge(phparray.Of("max_length", int64(128), "is_ascii", true), parent(ClassStringItem).DefaultStorageSettings())
		},
		Schema: func(storage field.FieldStorageDefinitionInterface) *phparray.Array {
			schema := parent(ClassStringItem).Schema(storage)
			unique, _ := schema.Value("unique keys").(*phparray.Array)
			if unique == nil {
				unique = phparray.New()
				schema.Set("unique keys", unique)
			}
			unique.Set("value", phparray.List("value"))
			return schema
		},
		GenerateSampleValue: func(d field.FieldDefinitionInterface) (*phparray.Array, error) {
			g, ok := field.ServiceOf(d, "uuid").(uuid.Generator)
			if !ok {
				g = uuid.Random{}
			}
			return phparray.Of("value", g.Generate()), nil
		},
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &UUIDItem{}
		return i, i.InitFieldItem(i, d, n, p)
	})

	registerType("id", "map", "label", "Map",
		"description", t("An entity field for storing a serialized array of values.", nil),
		"no_ui", true, "list_class", field.ClassMapFieldItemList,
		"class", ClassMapItem)
	registerItem(field.Class{Name: ClassMapItem, Parent: field.ClassFieldItemBase,
		MainPropertyName: func() string { return "" },
		PropertyDefinitions: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.New()
		},
		Schema: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of("columns", phparray.Of("value", phparray.Of("type", "blob", "size", "big", "serialize", true)))
		},
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &MapItem{}
		return i, i.InitFieldItem(i, d, n, p)
	})

	registerType("id", "password", "label", "Password",
		"description", t("An entity field containing a password value.", nil),
		"no_ui", true,
		"class", ClassPasswordItem)
	registerItem(field.Class{Name: ClassPasswordItem, Parent: ClassStringItem,
		PropertyDefinitions: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of(
				"value", create("string").label(t("The hashed password", nil)).setting("case_sensitive", true).DataDefinition,
				"existing", create("string").label(t("Existing password", nil)).DataDefinition,
				"pre_hashed", create("boolean").label(t("Determines if a password needs hashing", nil)).DataDefinition,
			)
		},
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &PasswordItem{}
		return i, i.InitFieldItem(i, d, n, p)
	})
}
