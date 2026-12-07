package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/entitytest"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	fieldmodule "github.com/Rational-Boxes/GoPal/go-implentation/modules/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// Not a ported Drupal test: the article recipe's field_tags created as Drupal creates it,
// a FieldStorageConfig (entity_reference, unlimited) and a FieldConfig on the article
// bundle, on a node-shaped type without the base-field stand-in of field_tags. The field
// module's storage reaction must give the reference site's node__field_tags and
// node_revision__field_tags tables and indexes exactly. node__body cannot be compared yet:
// its text_with_summary type belongs to the text module, which is not ported.

const classNodeWithoutTags = `Drupal\gopal_test\NodeWithoutTags`

func init() {
	entity.RegisterClass(entity.Class{Name: classNodeWithoutTags, Parent: entitytest.ClassEntityTest})
	entity.RegisterFieldableClass(classNodeWithoutTags, entity.FieldableClassStatics{
		BaseFieldDefinitions: func(et entity.EntityTypeInterface) (*phparray.Array, error) {
			fields, err := nodeBaseFields(et)
			if err != nil {
				return nil, err
			}
			fields.Delete("field_tags")
			return fields, nil
		},
		BundleFieldDefinitions: func(entity.EntityTypeInterface, string, *phparray.Array) (*phparray.Array, error) {
			return phparray.New(), nil
		},
	})
}

func TestNodeFieldTagsFromFieldStorageConfig(t *testing.T) {
	node := entity.MustContentEntityType(phparray.Of(
		"id", "node", "label", "Content", "class", classNodeWithoutTags, "provider", "node",
		"entity_keys", phparray.Of("id", "nid", "revision", "vid", "bundle", "type", "label", "title",
			"langcode", "langcode", "uuid", "uuid", "status", "status", "published", "status", "uid", "uid", "owner", "uid"),
		"revision_metadata_keys", phparray.Of("revision_user", "revision_uid", "revision_created", "revision_timestamp",
			"revision_log_message", "revision_log"),
		"base_table", "node", "data_table", "node_field_data", "revision_table", "node_revision",
		"revision_data_table", "node_field_revision", "translatable", true,
	))
	storageType, err := fieldmodule.FieldStorageConfigEntityType()
	assert.NoError(t, err)
	configType, err := fieldmodule.FieldConfigEntityType()
	assert.NoError(t, err)
	k := entitytest.NewKernel(t, node, storageType, configType)
	k.Modules.Implement((&fieldmodule.Hooks{EntityTypes: k.EntityTypes}).Implementations()...)
	k.InstallEntitySchema("user", "node")

	storages, err := k.EntityTypes.Storage("field_storage_config")
	assert.NoError(t, err)
	fs, err := storages.Create(k.Ctx, phparray.Of("field_name", "field_tags", "entity_type", "node", "type", "entity_reference",
		"cardinality", int64(field.CardinalityUnlimited), "settings", phparray.Of("target_type", "user")))
	assert.NoError(t, err)
	_, err = fs.Save(k.Ctx)
	assert.NoError(t, err)
	fields, err := k.EntityTypes.Storage("field_config")
	assert.NoError(t, err)
	fc, err := fields.Create(k.Ctx, phparray.Of("field_storage", fs, "bundle", "article", "label", "Tags"))
	assert.NoError(t, err)
	_, err = fc.Save(k.Ctx)
	assert.NoError(t, err)

	got := queryLines(t, k, `SELECT table_name||'|'||column_name||'|'||data_type||'|'||coalesce(character_maximum_length::text,'')||'|'||is_nullable||'|'||coalesce(column_default,'') FROM information_schema.columns WHERE table_schema = current_schema() AND table_name IN ('node__field_tags','node_revision__field_tags') ORDER BY table_name, ordinal_position`)
	assert.Equal(t, readLines(t, "testdata/node_field_tags_reference.txt"), got)
	indexes := queryLines(t, k, `SELECT replace(indexdef, current_schema()||'.', 'public.') FROM pg_indexes WHERE schemaname = current_schema() AND tablename IN ('node__field_tags','node_revision__field_tags') ORDER BY 1`)
	assert.Equal(t, readLines(t, "testdata/node_field_tags_indexes_reference.txt"), indexes)
}
