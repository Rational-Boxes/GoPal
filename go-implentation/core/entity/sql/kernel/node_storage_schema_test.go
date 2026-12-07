package kernel_test

import (
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/entitytest"
	entitysql "github.com/Rational-Boxes/GoPal/go-implentation/core/entity/sql"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// Not a ported Drupal test: the per-entity-type storage schema hook
// (entitysql.RegisterStorageSchema, the storage_schema handler) with NodeStorageSchema's
// overrides, written as the node module will register them. The node-shaped type's shared
// table indexes then match the reference site's but for the two the stand-in cannot have.

const classNodeStorageSchemaStandIn = `Drupal\node\NodeStorageSchema`

func init() {
	entitysql.RegisterStorageSchema(classNodeStorageSchemaStandIn, entitysql.StorageSchemaHooks{
		// NodeStorageSchema::getEntitySchema().
		EntitySchema: func(b *entitysql.SchemaBuilder, schema *phparray.Array) error {
			dataTable := b.DataTable()
			if dataTable == "" {
				return nil
			}
			table, _ := schema.Value(dataTable).(*phparray.Array)
			if table == nil {
				return nil
			}
			indexes, _ := table.Value("indexes").(*phparray.Array)
			if indexes == nil {
				indexes = phparray.New()
				table.Set("indexes", indexes)
			}
			for k, v := range phparray.Of(
				"node__frontpage", phparray.List("promote", "status", "sticky", "created"),
				"node__title_type", phparray.List("title", phparray.List("type", int64(4))),
			).All() {
				if !indexes.Has(k) {
					indexes.Set(k, v)
				}
			}
			return nil
		},
		// NodeStorageSchema::getSharedTableFieldSchema().
		SharedTableFieldSchema: func(b *entitysql.SchemaBuilder, d field.FieldStorageDefinitionInterface, table string, _, schema *phparray.Array) error {
			name := d.Name()
			if table == "node_revision" {
				switch name {
				case "langcode":
					b.AddSharedTableFieldIndex(d, schema, true, 0)
				case "revision_uid":
					b.AddSharedTableFieldForeignKey(d, schema, "users", "uid")
				}
			}
			if table == "node_field_data" {
				switch name {
				case "promote", "status", "sticky", "title":
					if fields, ok := schema.Value("fields").(*phparray.Array); ok {
						if f, ok := fields.Value(name).(*phparray.Array); ok {
							f.Set("not null", true)
						}
					}
				case "changed", "created":
					b.AddSharedTableFieldIndex(d, schema, true, 0)
				}
			}
			return nil
		},
	})
}

func nodeKernelWithStorageSchema(t *testing.T) *entitytest.Kernel {
	node := entity.MustContentEntityType(phparray.Of(
		"id", "node", "label", "Content", "class", classNodeStandIn, "provider", "node",
		"handlers", phparray.Of("storage_schema", classNodeStorageSchemaStandIn),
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

func TestNodeStorageSchemaHook(t *testing.T) {
	k := nodeKernelWithStorageSchema(t)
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
	assert.Equal(t, []string(nil), onlyGopal, "indexes only Gopal has")
	// What remains is not the hook's: the stand-in's bundle is a string field, not an
	// entity reference to node_type (no target_id index), and node__status_type comes
	// from the node module's update functions, not from NodeStorageSchema.
	assert.Equal(t, []string{
		"CREATE INDEX node__node_field__type__target_id__idx ON public.node USING btree (type)",
		"CREATE INDEX node_field_data__node__status_type__idx ON public.node_field_data USING btree (status, type, nid)",
		"CREATE INDEX node_field_data__node_field__type__target_id__idx ON public.node_field_data USING btree (type)",
	}, onlyDrupal, "indexes only Drupal has")

	// The not null columns of NodeStorageSchema::getSharedTableFieldSchema().
	nullable := queryLines(t, k, `SELECT column_name||'|'||is_nullable FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'node_field_data' AND column_name IN ('promote','status','sticky','title','changed','created') ORDER BY column_name`)
	assert.Equal(t, []string{"changed|NO", "created|NO", "promote|NO", "status|NO", "sticky|NO", "title|NO"}, nullable)
}
