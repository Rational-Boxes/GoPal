package kernel_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/entitytest"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// Not a ported Drupal test: the shared tables Gopal creates for a node-shaped entity type
// (Node::baseFieldDefinitions() with EditorialContentEntityBase's published, owner and
// revision log fields) are compared with the reference site's node tables, read with
// information_schema (testdata/node_columns_reference.txt). The differences that remain
// are listed: they come from what is not ported yet, not from the decision 10 layout,
// which for a translatable, revisionable type is Drupal's layout.

const classNodeStandIn = `Drupal\node\Entity\Node`

func nodeBaseFields(et entity.EntityTypeInterface) (*phparray.Array, error) {
	fields, err := entity.ContentEntityBaseFieldDefinitions(et)
	if err != nil {
		return nil, err
	}
	m := entity.FieldTypeManagerOf(et)
	bf := func(typ string) *field.BaseFieldDefinition { return field.CreateBaseFieldDefinition(m, typ) }
	// RevisionLogEntityTrait::revisionLogBaseFieldDefinitions().
	fields.Set("revision_timestamp", bf("created").SetRevisionable(true))
	fields.Set("revision_uid", bf("entity_reference").SetSetting("target_type", "user").SetRevisionable(true))
	fields.Set("revision_log", bf("string_long").SetRevisionable(true).SetDefaultValue(""))
	// EntityPublishedTrait and EntityOwnerTrait.
	fields.Set("status", bf("boolean").SetRevisionable(true).SetTranslatable(true).SetDefaultValue(true))
	fields.Set("uid", bf("entity_reference").SetSetting("target_type", "user").SetRevisionable(true).SetTranslatable(true))
	fields.Set("title", bf("string").SetRequired(true).SetTranslatable(true).SetRevisionable(true).SetSetting("max_length", int64(255)))
	fields.Set("created", bf("created").SetRevisionable(true).SetTranslatable(true))
	fields.Set("changed", bf("changed").SetRevisionable(true).SetTranslatable(true))
	fields.Set("promote", bf("boolean").SetRevisionable(true).SetTranslatable(true).SetDefaultValue(false))
	fields.Set("sticky", bf("boolean").SetRevisionable(true).SetTranslatable(true).SetDefaultValue(false))
	// The article recipe's field_tags, as a multi-valued base field (field storage config
	// is not ported); its target is user, whose IDs are integers like taxonomy terms'.
	fields.Set("field_tags", bf("entity_reference").SetSetting("target_type", "user").
		SetCardinality(field.CardinalityUnlimited).SetRevisionable(true).SetTranslatable(true))
	return fields, nil
}

func init() {
	entity.RegisterClass(entity.Class{Name: classNodeStandIn, Parent: entitytest.ClassEntityTest})
	entity.RegisterFieldableClass(classNodeStandIn, entity.FieldableClassStatics{
		BaseFieldDefinitions: nodeBaseFields,
		BundleFieldDefinitions: func(entity.EntityTypeInterface, string, *phparray.Array) (*phparray.Array, error) {
			return phparray.New(), nil
		},
	})
}

func nodeKernel(t *testing.T) *entitytest.Kernel {
	node := entity.MustContentEntityType(phparray.Of(
		"id", "node", "label", "Content", "class", classNodeStandIn, "provider", "node",
		"entity_keys", phparray.Of("id", "nid", "revision", "vid", "bundle", "type", "label", "title",
			"langcode", "langcode", "uuid", "uuid", "status", "status", "published", "status", "uid", "uid", "owner", "uid"),
		"revision_metadata_keys", phparray.Of("revision_user", "revision_uid", "revision_created", "revision_timestamp",
			"revision_log_message", "revision_log"),
		"base_table", "node", "data_table", "node_field_data", "revision_table", "node_revision",
		"revision_data_table", "node_field_revision", "translatable", true,
	))
	k := entitytest.NewKernel(t, node)
	k.InstallEntitySchema("user", "node")
	return k
}

func TestNodeSharedTablesMatchReference(t *testing.T) {
	k := nodeKernel(t)

	rows, err := k.Conn.Query(k.Ctx, `SELECT table_name||'|'||column_name||'|'||data_type||'|'||coalesce(character_maximum_length::text,'')||'|'||is_nullable FROM information_schema.columns WHERE table_schema = current_schema() AND table_name IN ('node','node_field_data','node_revision','node_field_revision') ORDER BY table_name, ordinal_position`, nil, nil)
	assert.NoError(t, err)
	col, err := rows.FetchCol(0)
	assert.NoError(t, err)
	var got []string
	for _, v := range col {
		got = append(got, phparray.ScalarString(v))
	}
	raw, err := os.ReadFile("testdata/node_columns_reference.txt")
	assert.NoError(t, err)
	want := strings.Split(strings.TrimSpace(string(raw)), "\n")

	gotSet, wantSet := map[string]bool{}, map[string]bool{}
	for _, g := range got {
		gotSet[g] = true
	}
	for _, w := range want {
		wantSet[w] = true
	}
	var onlyGopal, onlyDrupal []string
	for _, g := range got {
		if !wantSet[g] {
			onlyGopal = append(onlyGopal, g)
		}
	}
	for _, w := range want {
		if !gotSet[w] {
			onlyDrupal = append(onlyDrupal, w)
		}
	}
	// The bundle is a string base field here: node_type (a config entity type, whose
	// entity_reference target_id is varchar 32) is not ported. NodeStorageSchema, which
	// makes title, created, changed, promote and sticky NOT NULL in node_field_data, is
	// not ported either.
	assert.Equal(t, []string{
		"node|type|character varying|255|NO",
		"node_field_data|type|character varying|255|NO",
		"node_field_data|title|character varying|255|YES",
		"node_field_data|created|integer||YES",
		"node_field_data|changed|integer||YES",
		"node_field_data|promote|smallint||YES",
		"node_field_data|sticky|smallint||YES",
	}, onlyGopal, "columns only Gopal has", got)
	assert.Equal(t, []string{
		"node|type|character varying|32|NO",
		"node_field_data|type|character varying|32|NO",
		"node_field_data|title|character varying|255|NO",
		"node_field_data|created|integer||NO",
		"node_field_data|changed|integer||NO",
		"node_field_data|promote|smallint||NO",
		"node_field_data|sticky|smallint||NO",
	}, onlyDrupal, "columns only Drupal has")
	// Column order is Drupal's too.
	var gotNames, wantNames []string
	for _, g := range got {
		p := strings.Split(g, "|")
		gotNames = append(gotNames, p[0]+"."+p[1])
	}
	for _, w := range want {
		p := strings.Split(w, "|")
		wantNames = append(wantNames, p[0]+"."+p[1])
	}
	assert.Equal(t, wantNames, gotNames, "column order")
}

func TestNodeDedicatedTablesMatchReference(t *testing.T) {
	k := nodeKernel(t)
	got := queryLines(t, k, `SELECT table_name||'|'||column_name||'|'||data_type||'|'||coalesce(character_maximum_length::text,'')||'|'||is_nullable||'|'||coalesce(column_default,'') FROM information_schema.columns WHERE table_schema = current_schema() AND table_name IN ('node__field_tags','node_revision__field_tags') ORDER BY table_name, ordinal_position`)
	assert.Equal(t, readLines(t, "testdata/node_field_tags_reference.txt"), got)
	indexes := queryLines(t, k, `SELECT replace(indexdef, current_schema()||'.', 'public.') FROM pg_indexes WHERE schemaname = current_schema() AND tablename IN ('node__field_tags','node_revision__field_tags') ORDER BY 1`)
	assert.Equal(t, readLines(t, "testdata/node_field_tags_indexes_reference.txt"), indexes)
}

func queryLines(t *testing.T, k *entitytest.Kernel, sql string) []string {
	t.Helper()
	rows, err := k.Conn.Query(k.Ctx, sql, nil, nil)
	assert.NoError(t, err)
	col, err := rows.FetchCol(0)
	assert.NoError(t, err)
	var out []string
	for _, v := range col {
		out = append(out, phparray.ScalarString(v))
	}
	return out
}

func readLines(t *testing.T, path string) []string {
	t.Helper()
	raw, err := os.ReadFile(path)
	assert.NoError(t, err)
	return strings.Split(strings.TrimSpace(string(raw)), "\n")
}

func TestNodeSharedIndexesMatchReference(t *testing.T) {
	k := nodeKernel(t)
	got := queryLines(t, k, `SELECT replace(indexdef, current_schema()||'.', 'public.') FROM pg_indexes WHERE schemaname = current_schema() AND tablename IN ('node','node_field_data','node_revision','node_field_revision') ORDER BY 1`)
	want := readLines(t, "testdata/node_shared_indexes_reference.txt")
	var onlyGopal, onlyDrupal []string
	for _, g := range got {
		if !slices.Contains(want, g) {
			onlyGopal = append(onlyGopal, g)
		}
	}
	for _, w := range want {
		if !slices.Contains(got, w) {
			onlyDrupal = append(onlyDrupal, w)
		}
	}
	slices.Sort(onlyDrupal)
	// NodeStorageSchema's indexes (getEntitySchema()'s frontpage, status_type and
	// title_type; getSharedTableFieldSchema()'s created, changed and node_revision
	// langcode) are not ported, and the string bundle has no target_id index.
	assert.Equal(t, []string(nil), onlyGopal, "indexes only Gopal has")
	assert.Equal(t, []string{
		"CREATE INDEX node__node_field__type__target_id__idx ON public.node USING btree (type)",
		"CREATE INDEX node_field_data__node__frontpage__idx ON public.node_field_data USING btree (promote, status, sticky, created)",
		"CREATE INDEX node_field_data__node__status_type__idx ON public.node_field_data USING btree (status, type, nid)",
		"CREATE INDEX node_field_data__node__title_type__idx ON public.node_field_data USING btree (title, substr((type)::text, 1, 4))",
		"CREATE INDEX node_field_data__node_field__changed__idx ON public.node_field_data USING btree (changed)",
		"CREATE INDEX node_field_data__node_field__created__idx ON public.node_field_data USING btree (created)",
		"CREATE INDEX node_field_data__node_field__type__target_id__idx ON public.node_field_data USING btree (type)",
		"CREATE INDEX node_revision__node_field__langcode__idx ON public.node_revision USING btree (langcode)",
	}, onlyDrupal, "indexes only Drupal has")
}
