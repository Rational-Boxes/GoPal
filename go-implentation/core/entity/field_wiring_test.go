package entity_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	_ "github.com/Rational-Boxes/GoPal/go-implentation/core/field/fieldtype"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// Not a ported Drupal test: checks that a content entity's fields are real field item lists
// created by the typed data manager, so `$entity->get('name')->value` works.

const fieldWiringClass = `Drupal\gopal_test\Entity\FieldWiringEntity`

func init() {
	entity.RegisterClass(entity.Class{Name: fieldWiringClass, Parent: entity.ClassContentEntityBase})
}

type fieldWiringEntity struct{ entity.ContentEntityBase }

func newFieldWiring(t *testing.T, values *phparray.Array) *fieldWiringEntity {
	t.Helper()
	tdm := typeddata.NewTypedDataManager([]string{typeddata.CoreNamespace, field.CoreNamespace, entity.TypedDataNamespace}, nil)
	ftm := field.NewFieldTypePluginManager([]string{field.CoreNamespace}, nil, tdm, nil)
	field.AttachFieldItemDeriver(tdm, ftm)

	et, err := entity.NewEntityType(phparray.Of(
		"id", "wiring",
		"class", fieldWiringClass,
		"entity_keys", phparray.Of("id", "id", "uuid", "uuid", "langcode", "langcode", "label", "name"),
	))
	assert.NoError(t, err)
	defs := phparray.Of(
		"id", field.CreateBaseFieldDefinition(ftm, "integer").SetName("id"),
		"uuid", field.CreateBaseFieldDefinition(ftm, "uuid").SetName("uuid"),
		// As in ContentEntityBase::baseFieldDefinitions(), the langcode field is translatable.
		"langcode", field.CreateBaseFieldDefinition(ftm, "language").SetName("langcode").SetTranslatable(true),
		"name", field.CreateBaseFieldDefinition(ftm, "string").SetName("name"),
		"created", field.CreateBaseFieldDefinition(ftm, "created").SetName("created"),
		"changed", field.CreateBaseFieldDefinition(ftm, "changed").SetName("changed"),
		"ref", field.CreateBaseFieldDefinition(ftm, "entity_reference").SetName("ref").SetSetting("target_type", "wiring"),
	)
	for _, d := range defs.Values() {
		d.(*field.BaseFieldDefinition).SetTargetEntityTypeID("wiring")
	}
	etm := &cebManager{id: "wiring", et: et}
	lm := &cebLanguageManager{languages: []*language.Language{language.New(language.Values{ID: "en"}), language.New(language.Values{ID: "de"})}}
	tdm.Languages = lm
	services := &entity.Services{
		EntityTypeManager: etm,
		LanguageManager:   lm,
		Extra: map[string]any{
			"entity_field.manager":            &cebFieldManager{entityTypeID: "wiring", bundle: "wiring", defs: defs},
			"plugin.manager.field.field_type": ftm,
			"typed_data_manager":              tdm,
		},
	}
	tdm.Container = validation.ServiceMap{"entity_type.manager": etm}
	ftm.Container = validation.ServiceMap{"entity_type.manager": etm, "typed_data_manager": tdm}
	e := &fieldWiringEntity{}
	e.InitContent(e, values, "wiring", "", nil, services)
	return e
}

func TestFieldItemListWiring(t *testing.T) {
	e := newFieldWiring(t, phparray.Of("name", phparray.Of(language.LangcodeDefault, "Alice"), "langcode", phparray.Of(language.LangcodeDefault, "en")))

	items, err := e.Get("name")
	assert.NoError(t, err)
	_, isList := items.(*field.FieldItemList)
	assert.Equal(t, true, isList)
	assert.Equal(t, "Alice", e.FieldValue("name", "value"))
	assert.Equal(t, "Alice", items.Property("value"))
	assert.Equal(t, "en", items.Langcode())
	assert.Equal(t, true, e.HasField("name"))
	assert.Equal(t, false, e.HasField("nope"))

	_, err = e.Set("name", "Bob", true)
	assert.NoError(t, err)
	assert.Equal(t, "Bob", e.FieldValue("name", "value"))
	assert.Equal(t, "Bob", phparray.ScalarString(e.Label()))
	assert.NoError(t, e.SetFieldValue("name", phparray.List(phparray.Of("value", "Carol"))))
	assert.Equal(t, "Carol", e.FieldValue("name", "value"))

	fields, err := e.Fields(true)
	assert.NoError(t, err)
	assert.Equal(t, 7, fields.Len())

	// The created default value is the request time; preSave() sets changed.
	created, err := e.Get("created")
	assert.NoError(t, err)
	_, err = created.ApplyDefaultValue(false)
	assert.NoError(t, err)
	assert.Equal(t, true, e.FieldValue("created", "value") != nil)
	assert.Equal(t, true, e.IsNew())
	_, err = e.Set("changed", int64(0), true)
	assert.NoError(t, err)
	_, err = e.InvokeFieldMethod("preSave", false)
	assert.NoError(t, err)
	assert.Equal(t, true, e.FieldValue("changed", "value") != nil)
	assert.Equal(t, "Carol", e.FieldValue("name", "value"))

	// Changing the langcode field updates the entity language.
	_, err = e.Set("langcode", "de", true)
	assert.NoError(t, err)
	assert.Equal(t, "de", e.LanguageID())
	items, _ = e.Get("name")
	assert.Equal(t, "de", items.Langcode())
}

func TestEntityReferenceItemWiring(t *testing.T) {
	e := newFieldWiring(t, phparray.New())
	target := newFieldWiring(t, phparray.Of("name", phparray.Of(language.LangcodeDefault, "Target")))

	ref, err := e.Get("ref")
	assert.NoError(t, err)
	_, isList := ref.(*entity.EntityReferenceFieldItemList)
	assert.Equal(t, true, isList)
	assert.Equal(t, true, ref.IsEmpty())

	// A new entity: the item holds the entity, without a target ID.
	_, err = e.Set("ref", target, true)
	assert.NoError(t, err)
	assert.Equal(t, false, ref.IsEmpty())
	assert.Equal(t, nil, e.FieldValue("ref", "target_id"))
	item, err := ref.Get(0)
	assert.NoError(t, err)
	assert.Equal(t, true, item.(*entity.EntityReferenceItem).HasNewEntity())
	assert.Same(t, any(target), e.FieldValue("ref", "entity"))

	// A target ID: the entity is no longer the new one.
	_, err = e.Set("ref", int64(7), true)
	assert.NoError(t, err)
	assert.Equal(t, any(int64(7)), e.FieldValue("ref", "target_id"))
	assert.Equal(t, false, item.(*entity.EntityReferenceItem).HasNewEntity())
}
