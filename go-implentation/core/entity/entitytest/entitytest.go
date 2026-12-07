// Package entitytest is a minimal, test-only port of Drupal's entity_test module: the
// EntityTest, EntityTestRev, EntityTestMul and EntityTestMulRev content entity types with
// their base fields, a stand-in user entity type, and a kernel (Kernel) that wires the
// entity, field and typed data services over a throwaway PostgreSQL database with SQL
// content entity storage (decision 10). Nothing outside tests may import it.
package entitytest

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// The entity classes.
const (
	ClassEntityTest       = `Drupal\entity_test\Entity\EntityTest`
	ClassEntityTestRev    = `Drupal\entity_test\Entity\EntityTestRev`
	ClassEntityTestMul    = `Drupal\entity_test\Entity\EntityTestMul`
	ClassEntityTestMulRev = `Drupal\entity_test\Entity\EntityTestMulRev`
	// ClassEntityTestStringID is EntityTestStringId: an entity_test with a string ID.
	ClassEntityTestStringID = `Drupal\entity_test\Entity\EntityTestStringId`
	// ClassEntityTestUniqueConstraint is EntityTestUniqueConstraint: an entity_test with
	// multiple-value fields that have the UniqueField constraint.
	ClassEntityTestUniqueConstraint = `Drupal\entity_test\Entity\EntityTestUniqueConstraint`
	// ClassUser is the stand-in for Drupal\user\Entity\User: entity_test's user_id field
	// references the user entity type.
	ClassUser = `Drupal\user\Entity\User`
)

// EntityTest is Drupal\entity_test\Entity\EntityTest (and its subclasses, which add no
// behaviour Gopal needs).
type EntityTest struct {
	entity.ContentEntityBase
}

// AdditionalBaseFields is \Drupal::state()->get($entity_type_id .
// '.additional_base_field_definitions'): base fields tests add to an entity type.
var AdditionalBaseFields = map[string]*phparray.Array{}

func newEntityTest(values *phparray.Array, entityTypeID, bundle string, translations []string, s *entity.Services) entity.EntityInterface {
	e := &EntityTest{}
	e.InitContent(e, values, entityTypeID, bundle, translations, s)
	return e
}

func t(s string) *stringtranslation.TranslatableMarkup {
	return stringtranslation.NewTranslatableMarkup(s, nil, nil, nil)
}

// baseFields is EntityTest::baseFieldDefinitions().
func baseFields(et entity.EntityTypeInterface) (*phparray.Array, error) {
	fields, err := entity.ContentEntityBaseFieldDefinitions(et)
	if err != nil {
		return nil, err
	}
	m := entity.FieldTypeManagerOf(et)
	fields.Set("name", field.CreateBaseFieldDefinition(m, "string").
		SetLabel(t("Name")).
		SetDescription(t("The name of the test entity.")).
		SetTranslatable(true).
		SetSetting("max_length", int64(64)).
		SetDisplayOptions("view", phparray.Of("label", "hidden", "type", "string", "weight", int64(-5))).
		SetDisplayOptions("form", phparray.Of("type", "string_textfield", "weight", int64(-5))))
	fields.Set("created", field.CreateBaseFieldDefinition(m, "created").
		SetLabel(t("Authored on")).
		SetDescription(t("Time the entity was created")).
		SetTranslatable(true))
	fields.Set("user_id", field.CreateBaseFieldDefinition(m, "entity_reference").
		SetLabel(t("User ID")).
		SetDescription(t("The ID of the associated user.")).
		SetSetting("target_type", "user").
		SetSetting("handler", "default").
		SetDefaultValue(phparray.List(phparray.Of("target_id", int64(1)))).
		SetTranslatable(true).
		SetDisplayOptions("form", phparray.Of("type", "entity_reference_autocomplete", "weight", int64(-1),
			"settings", phparray.Of("match_operator", "CONTAINS", "size", "60", "placeholder", ""))))
	if extra := AdditionalBaseFields[et.ID()]; extra != nil {
		for k, v := range extra.All() {
			if !fields.Has(k) {
				fields.Set(k, v)
			}
		}
	}
	return fields, nil
}

func revBaseFields(et entity.EntityTypeInterface) (*phparray.Array, error) {
	fields, err := baseFields(et)
	if err != nil {
		return nil, err
	}
	fields.Value("name").(*field.BaseFieldDefinition).SetRevisionable(true)
	fields.Value("user_id").(*field.BaseFieldDefinition).SetRevisionable(true)
	fields.Set("non_rev_field", field.CreateBaseFieldDefinition(entity.FieldTypeManagerOf(et), "string").
		SetLabel(t("Non Revisionable Field")).
		SetDescription(t("A non-revisionable test field.")).
		SetRevisionable(false).
		SetTranslatable(true).
		SetCardinality(1).
		SetReadOnly(true))
	return fields, nil
}

func mulRevBaseFields(et entity.EntityTypeInterface) (*phparray.Array, error) {
	fields, err := revBaseFields(et)
	if err != nil {
		return nil, err
	}
	fields.Set("non_mul_field", field.CreateBaseFieldDefinition(entity.FieldTypeManagerOf(et), "string").
		SetLabel(t("Non translatable")).
		SetDescription(t("A non-translatable string field")).
		SetRevisionable(true))
	return fields, nil
}

// stringIDBaseFields is EntityTestStringId::baseFieldDefinitions().
func stringIDBaseFields(et entity.EntityTypeInterface) (*phparray.Array, error) {
	fields, err := baseFields(et)
	if err != nil {
		return nil, err
	}
	fields.Set("id", field.CreateBaseFieldDefinition(entity.FieldTypeManagerOf(et), "string").
		SetLabel(t("ID")).
		SetDescription(t("The ID of the test entity.")).
		SetReadOnly(true).
		// In order to work around the InnoDB 191 character limit on utf8mb4 primary
		// keys, we set the character set for the field to ASCII.
		SetSetting("is_ascii", true))
	return fields, nil
}

// uniqueConstraintBaseFields is EntityTestUniqueConstraint::baseFieldDefinitions().
func uniqueConstraintBaseFields(et entity.EntityTypeInterface) (*phparray.Array, error) {
	fields, err := baseFields(et)
	if err != nil {
		return nil, err
	}
	m := entity.FieldTypeManagerOf(et)
	fields.Set("field_test_text", field.CreateBaseFieldDefinition(m, "string").
		SetLabel(t("unique_field_test")).
		SetCardinality(3).
		AddConstraint("UniqueField", nil))
	fields.Set("field_test_reference", field.CreateBaseFieldDefinition(m, "entity_reference").
		SetLabel(t("unique_reference_test")).
		SetCardinality(2).
		AddConstraint("UniqueField", nil).
		SetSetting("target_type", "user"))
	return fields, nil
}

func userBaseFields(et entity.EntityTypeInterface) (*phparray.Array, error) {
	fields, err := entity.ContentEntityBaseFieldDefinitions(et)
	if err != nil {
		return nil, err
	}
	m := entity.FieldTypeManagerOf(et)
	fields.Set("name", field.CreateBaseFieldDefinition(m, "string").SetLabel(t("Name")).SetSetting("max_length", int64(60)))
	return fields, nil
}

func noBundleFields(entity.EntityTypeInterface, string, *phparray.Array) (*phparray.Array, error) {
	return phparray.New(), nil
}

// preCreate is EntityTest::preCreate(): the bundle defaults to the entity type ID.
func preCreate(storage entity.StorageInterface, values *phparray.Array) error {
	if !values.Has("type") {
		values.Set("type", storage.EntityTypeID())
	}
	return nil
}

func init() {
	statics := entity.StaticMethods{PreCreate: preCreate}
	entity.RegisterClass(entity.Class{Name: ClassEntityTest, Parent: entity.ClassContentEntityBase,
		NewContent: newEntityTest, Static: &statics,
		Interfaces: []string{`Drupal\user\EntityOwnerInterface`}})
	entity.RegisterClass(entity.Class{Name: ClassEntityTestRev, Parent: ClassEntityTest})
	entity.RegisterClass(entity.Class{Name: ClassEntityTestMul, Parent: ClassEntityTest})
	entity.RegisterClass(entity.Class{Name: ClassEntityTestMulRev, Parent: ClassEntityTestRev})
	entity.RegisterClass(entity.Class{Name: ClassUser, Parent: entity.ClassContentEntityBase, NewContent: newEntityTest})
	entity.RegisterClass(entity.Class{Name: ClassEntityTestStringID, Parent: ClassEntityTest})
	entity.RegisterClass(entity.Class{Name: ClassEntityTestUniqueConstraint, Parent: ClassEntityTest})
	entity.RegisterFieldableClass(ClassEntityTestUniqueConstraint, entity.FieldableClassStatics{BaseFieldDefinitions: uniqueConstraintBaseFields, BundleFieldDefinitions: noBundleFields})
	entity.RegisterFieldableClass(ClassEntityTestStringID, entity.FieldableClassStatics{BaseFieldDefinitions: stringIDBaseFields, BundleFieldDefinitions: noBundleFields})
	entity.RegisterFieldableClass(ClassEntityTest, entity.FieldableClassStatics{BaseFieldDefinitions: baseFields, BundleFieldDefinitions: noBundleFields})
	entity.RegisterFieldableClass(ClassEntityTestRev, entity.FieldableClassStatics{BaseFieldDefinitions: revBaseFields, BundleFieldDefinitions: noBundleFields})
	entity.RegisterFieldableClass(ClassEntityTestMul, entity.FieldableClassStatics{BaseFieldDefinitions: baseFields, BundleFieldDefinitions: noBundleFields})
	entity.RegisterFieldableClass(ClassEntityTestMulRev, entity.FieldableClassStatics{BaseFieldDefinitions: mulRevBaseFields, BundleFieldDefinitions: noBundleFields})
	entity.RegisterFieldableClass(ClassUser, entity.FieldableClassStatics{BaseFieldDefinitions: userBaseFields, BundleFieldDefinitions: noBundleFields})
}

var testKeys = func(revision bool) *phparray.Array {
	k := phparray.Of("id", "id", "uuid", "uuid")
	if revision {
		k.Set("revision", "revision_id")
	}
	k.Set("bundle", "type")
	k.Set("label", "name")
	k.Set("langcode", "langcode")
	return k
}

// EntityTypeDefinitions returns the entity_test entity types (and the user stand-in) as
// their attributes define them.
func EntityTypeDefinitions() []*entity.ContentEntityType {
	return []*entity.ContentEntityType{
		entity.MustContentEntityType(phparray.Of(
			"id", "entity_test", "label", "Test entity", "class", ClassEntityTest, "provider", "entity_test",
			"persistent_cache", false, "entity_keys", testKeys(false), "base_table", "entity_test",
			"admin_permission", "administer entity_test content",
		)),
		entity.MustContentEntityType(phparray.Of(
			"id", "entity_test_rev", "label", "Test entity - revisions", "class", ClassEntityTestRev, "provider", "entity_test",
			"entity_keys", testKeys(true), "base_table", "entity_test_rev", "revision_table", "entity_test_rev_revision",
			"admin_permission", "administer entity_test content",
		)),
		entity.MustContentEntityType(phparray.Of(
			"id", "entity_test_mul", "label", "Test entity - data table", "class", ClassEntityTestMul, "provider", "entity_test",
			"entity_keys", testKeys(false), "base_table", "entity_test_mul", "data_table", "entity_test_mul_property_data",
			"translatable", true, "admin_permission", "administer entity_test content",
		)),
		entity.MustContentEntityType(phparray.Of(
			"id", "entity_test_mulrev", "label", "Test entity - revisions and data table", "class", ClassEntityTestMulRev, "provider", "entity_test",
			"entity_keys", testKeys(true), "base_table", "entity_test_mulrev", "data_table", "entity_test_mulrev_property_data",
			"revision_table", "entity_test_mulrev_revision", "revision_data_table", "entity_test_mulrev_property_revision",
			"translatable", true, "admin_permission", "administer entity_test content",
		)),
		entity.MustContentEntityType(phparray.Of(
			"id", "entity_test_string_id", "label", "Test entity with string_id", "class", ClassEntityTestStringID, "provider", "entity_test",
			"entity_keys", phparray.Of("id", "id", "uuid", "uuid", "bundle", "type", "label", "name"),
			"base_table", "entity_test_string", "admin_permission", "administer entity_test content",
		)),
		entity.MustContentEntityType(phparray.Of(
			"id", "entity_test_unique_constraint", "label", "unique field entity", "class", ClassEntityTestUniqueConstraint, "provider", "entity_test",
			"entity_keys", phparray.Of("id", "id", "uuid", "uuid"),
			"base_table", "entity_test_unique_constraint", "data_table", "entity_test_unique_constraint_data",
			"admin_permission", "administer entity_test content",
		)),
		entity.MustContentEntityType(phparray.Of(
			"id", "user", "label", "User", "class", ClassUser, "provider", "user",
			"entity_keys", phparray.Of("id", "uid", "uuid", "uuid", "langcode", "langcode", "label", "name"),
			"base_table", "users", "data_table", "users_field_data", "translatable", true,
		)),
	}
}
