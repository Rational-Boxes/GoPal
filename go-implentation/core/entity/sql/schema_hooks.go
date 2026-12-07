package sql

import (
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
)

// ClassSqlContentEntityStorageSchema is the default storage schema handler class.
const ClassSqlContentEntityStorageSchema = `Drupal\Core\Entity\Sql\SqlContentEntityStorageSchema`

// StorageSchemaHooks are the overrides of a SqlContentEntityStorageSchema subclass
// (NodeStorageSchema, UserStorageSchema, TermStorageSchema, …), the entity type's
// storage_schema handler. Each receives what the parent method returned and changes it in
// place, as the PHP overrides do after calling parent::. Nil hooks change nothing.
type StorageSchemaHooks struct {
	// EntitySchema is getEntitySchema(): schema is table => Schema API array of the shared
	// tables (NodeStorageSchema adds node__frontpage and node__title_type to the data
	// table).
	EntitySchema func(b *SchemaBuilder, schema *phparray.Array) error
	// SharedTableFieldSchema is getSharedTableFieldSchema(): the Schema API array of one
	// field in one shared table (fields, indexes, unique keys, foreign keys).
	SharedTableFieldSchema func(b *SchemaBuilder, d field.FieldStorageDefinitionInterface, table string, columnMapping, schema *phparray.Array) error
	// DedicatedTableSchema is getDedicatedTableSchema(): table => Schema API array of a
	// field's dedicated tables.
	DedicatedTableSchema func(b *SchemaBuilder, d field.FieldStorageDefinitionInterface, schema *phparray.Array) error
}

var (
	schemaHooksMu sync.RWMutex
	schemaHooks   = map[string]StorageSchemaHooks{}
)

// RegisterStorageSchema registers the overrides of a storage schema handler class. An
// entity type uses them when its handlers name the class as storage_schema:
//
//	entity_keys …, "handlers", phparray.Of("storage", sql.ClassSqlContentEntityStorage,
//	    "storage_schema", `Drupal\node\NodeStorageSchema`)
//
// The class is also registered as an entity handler class (a subclass of
// SqlContentEntityStorageSchema) when it is not yet, so that getHandlerClass() finds it.
func RegisterStorageSchema(class string, h StorageSchemaHooks) {
	if len(class) > 0 && class[0] == '\\' {
		class = class[1:]
	}
	if !entity.ClassExists(class) {
		entity.RegisterClass(entity.Class{Name: class, Parent: ClassSqlContentEntityStorageSchema})
	}
	schemaHooksMu.Lock()
	defer schemaHooksMu.Unlock()
	schemaHooks[class] = h
}

func init() {
	entity.RegisterClass(entity.Class{Name: ClassSqlContentEntityStorageSchema})
}

func (b *SchemaBuilder) hooks() StorageSchemaHooks {
	class := b.EntityType.HandlerClass("storage_schema", "")
	if len(class) > 0 && class[0] == '\\' {
		class = class[1:]
	}
	schemaHooksMu.RLock()
	defer schemaHooksMu.RUnlock()
	return schemaHooks[class]
}

// EntitySchema is getEntitySchema(): table => Schema API array of the shared tables, in
// the order base, revision, data, revision data, with the storage schema handler's
// changes.
func (b *SchemaBuilder) EntitySchema() (*phparray.Array, error) {
	schema, err := b.entitySchema()
	if err != nil {
		return nil, err
	}
	if h := b.hooks().EntitySchema; h != nil {
		if err := h(b, schema); err != nil {
			return nil, err
		}
	}
	return schema, nil
}

// SharedTableFieldSchema is getSharedTableFieldSchema(), with the storage schema handler's
// changes.
func (b *SchemaBuilder) SharedTableFieldSchema(d field.FieldStorageDefinitionInterface, table string, columnMapping *phparray.Array) (*phparray.Array, error) {
	schema, err := b.sharedTableFieldSchema(d, table, columnMapping)
	if err != nil {
		return nil, err
	}
	if h := b.hooks().SharedTableFieldSchema; h != nil {
		if err := h(b, d, table, columnMapping, schema); err != nil {
			return nil, err
		}
	}
	return schema, nil
}

// DedicatedTableSchema is getDedicatedTableSchema(): the data table and, for revisionable
// entity types, the revision table of a field, with the storage schema handler's changes.
func (b *SchemaBuilder) DedicatedTableSchema(d field.FieldStorageDefinitionInterface) (*phparray.Array, error) {
	schema, err := b.dedicatedTableSchema(d)
	if err != nil {
		return nil, err
	}
	if h := b.hooks().DedicatedTableSchema; h != nil {
		if err := h(b, d, schema); err != nil {
			return nil, err
		}
	}
	return schema, nil
}

func tableSection(schema *phparray.Array, key string) *phparray.Array {
	v, _ := schema.Value(key).(*phparray.Array)
	if v == nil {
		v = phparray.New()
		schema.Set(key, v)
	}
	return v
}

func setNotNull(schema *phparray.Array, column string) {
	if f, ok := tableSection(schema, "fields").Value(column).(*phparray.Array); ok {
		f.Set("not null", true)
	}
}

// AddSharedTableFieldIndex is addSharedTableFieldIndex(): an index on the field's column
// (with a prefix length when size > 0), optionally making the column NOT NULL.
func (b *SchemaBuilder) AddSharedTableFieldIndex(d field.FieldStorageDefinitionInterface, schema *phparray.Array, notNull bool, size int64) {
	name := d.Name()
	var col any = name
	if size > 0 {
		col = phparray.List(name, size)
	}
	tableSection(schema, "indexes").Set(FieldSchemaIdentifierName(d.TargetEntityTypeID(), name, ""), phparray.List(col))
	if notNull {
		setNotNull(schema, name)
	}
}

// AddSharedTableFieldUniqueKey is addSharedTableFieldUniqueKey().
func (b *SchemaBuilder) AddSharedTableFieldUniqueKey(d field.FieldStorageDefinitionInterface, schema *phparray.Array, notNull bool) {
	name := d.Name()
	tableSection(schema, "unique keys").Set(FieldSchemaIdentifierName(d.TargetEntityTypeID(), name, ""), phparray.List(name))
	if notNull {
		setNotNull(schema, name)
	}
}

// AddSharedTableFieldForeignKey is addSharedTableFieldForeignKey().
func (b *SchemaBuilder) AddSharedTableFieldForeignKey(d field.FieldStorageDefinitionInterface, schema *phparray.Array, foreignTable, foreignColumn string) {
	name := d.Name()
	tableSection(schema, "foreign keys").Set(FieldSchemaIdentifierName(d.TargetEntityTypeID(), name, foreignTable),
		phparray.Of("table", foreignTable, "columns", phparray.Of(name, foreignColumn)))
}

// DataTable is the data table of the builder's mapping (the storage's getDataTable(),
// which PHP overrides read).
func (b *SchemaBuilder) DataTable() string { return b.Mapping.DataTable() }
