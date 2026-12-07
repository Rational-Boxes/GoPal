package sql

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
)

// InstalledStorageSchemaCollection is the key_value collection of the installed storage
// schema (entity.storage_schema.sql).
const InstalledStorageSchemaCollection = "entity.storage_schema.sql"

// fieldError is a FieldException.
func fieldError(format string, args ...any) error {
	return &sqlError{kind: field.ErrField, msg: fmt.Sprintf(format, args...)}
}

// SchemaBuilder computes the Schema API arrays of an entity type's tables: the pure part
// of SqlContentEntityStorageSchema (getEntitySchema(), getSharedTableFieldSchema(),
// getDedicatedTableSchema()).
type SchemaBuilder struct {
	EntityType  entity.EntityTypeInterface
	Definitions *phparray.Array // field name => FieldStorageDefinitionInterface
	// NewField reports whether a field's schema data is not installed yet (initial values
	// apply then); nil: every field is new.
	NewField func(name string) bool
	Mapping  *TableMapping
}

// NewSchemaBuilder returns the builder of an entity type and its field storage definitions.
func NewSchemaBuilder(et entity.EntityTypeInterface, definitions *phparray.Array) *SchemaBuilder {
	return &SchemaBuilder{EntityType: et, Definitions: definitions, Mapping: NewTableMapping(et, definitions)}
}

func (b *SchemaBuilder) def(name string) field.FieldStorageDefinitionInterface {
	d, _ := b.Definitions.Value(name).(field.FieldStorageDefinitionInterface)
	return d
}

func (b *SchemaBuilder) mappingFor(defs ...field.FieldStorageDefinitionInterface) *TableMapping {
	if len(defs) == 0 {
		return b.Mapping
	}
	all := b.Definitions.Copy()
	for _, d := range defs {
		all.Set(d.Name(), d)
	}
	return NewTableMapping(b.EntityType, all)
}

// EntityIndexName is getEntityIndexName().
func (b *SchemaBuilder) EntityIndexName(index string) string {
	return b.EntityType.ID() + "__" + index
}

// FieldIndexName is getFieldIndexName().
func FieldIndexName(d field.FieldStorageDefinitionInterface, index string) string {
	return d.Name() + "_" + index
}

// FieldSchemaIdentifierName is getFieldSchemaIdentifierName().
func FieldSchemaIdentifierName(entityTypeID, fieldName, key string) string {
	realKey := entityTypeID + "_field__" + fieldName
	if key != "" {
		realKey += "__" + key
	}
	if len(realKey) > 48 {
		et := entityTypeID
		if len(et) > 36 {
			et = et[:36]
		}
		realKey = et + "__" + sha256Hex(realKey)[:10]
	}
	return realKey
}

func tableDefaults(schema *phparray.Array) *phparray.Array {
	for _, k := range []string{"fields", "unique keys", "indexes", "foreign keys"} {
		if !schema.Has(k) {
			schema.Set(k, phparray.New())
		}
	}
	return schema
}

// langcodeColumnSchema is the schema of the uniform layout's extra langcode column: the
// language field type's value column.
func langcodeColumnSchema() *phparray.Array {
	return phparray.Of("type", "varchar_ascii", "length", int64(12), "not null", true,
		"default", language.LangcodeNotSpecified)
}

// defaultLangcodeColumnSchema is the schema of the extra default_langcode column.
func defaultLangcodeColumnSchema() *phparray.Array {
	return phparray.Of("type", "int", "size", "tiny", "not null", true, "default", int64(1))
}

func (b *SchemaBuilder) initializeBaseTable() *phparray.Array {
	et := b.EntityType
	id := et.ID()
	schema := phparray.Of(
		"description", fmt.Sprintf("The base table for %s entities.", id),
		"primary key", phparray.List(et.Key("id")),
		"indexes", phparray.New(),
		"foreign keys", phparray.New(),
	)
	if et.HasKey("revision") {
		rk := et.Key("revision")
		schema.Set("unique keys", phparray.Of(b.EntityIndexName(rk), phparray.List(rk)))
		schema.Value("foreign keys").(*phparray.Array).Set(id+"__revision", phparray.Of(
			"table", b.Mapping.RevisionTable(),
			"columns", phparray.Of(rk, rk),
		))
	}
	return tableDefaults(schema)
}

func (b *SchemaBuilder) initializeRevisionTable() *phparray.Array {
	et := b.EntityType
	id, idKey, rk := et.ID(), et.Key("id"), et.Key("revision")
	schema := phparray.Of(
		"description", fmt.Sprintf("The revision table for %s entities.", id),
		"primary key", phparray.List(rk),
		"indexes", phparray.Of(b.EntityIndexName(idKey), phparray.List(idKey)),
		"foreign keys", phparray.Of(id+"__revisioned", phparray.Of(
			"table", b.Mapping.BaseTable(),
			"columns", phparray.Of(idKey, idKey),
		)),
	)
	schema = tableDefaults(schema)
	if b.Mapping.HasLangcodeExtra() {
		schema.Value("fields").(*phparray.Array).Set(ExtraLangcode, langcodeColumnSchema())
	}
	return schema
}

func (b *SchemaBuilder) initializeDataTable() *phparray.Array {
	et := b.EntityType
	id, idKey := et.ID(), et.Key("id")
	lc, dlc := b.Mapping.LangcodeColumn(), b.Mapping.DefaultLangcodeColumn()
	schema := phparray.Of(
		"description", fmt.Sprintf("The data table for %s entities.", id),
		"primary key", phparray.List(idKey, lc),
		"indexes", phparray.Of(id+"__id__default_langcode__langcode", phparray.List(idKey, dlc, lc)),
		"foreign keys", phparray.Of(id, phparray.Of(
			"table", b.Mapping.BaseTable(),
			"columns", phparray.Of(idKey, idKey),
		)),
	)
	if et.HasKey("revision") {
		k := et.Key("revision")
		schema.Value("indexes").(*phparray.Array).Set(b.EntityIndexName(k), phparray.List(k))
	}
	schema = tableDefaults(schema)
	b.addExtraColumns(schema)
	return schema
}

func (b *SchemaBuilder) addExtraColumns(schema *phparray.Array) {
	fields := schema.Value("fields").(*phparray.Array)
	if b.Mapping.HasLangcodeExtra() {
		fields.Set(ExtraLangcode, langcodeColumnSchema())
	}
	if b.Mapping.HasDefaultLangcodeExtra() {
		fields.Set(ExtraDefaultLangcode, defaultLangcodeColumnSchema())
	}
}

func (b *SchemaBuilder) initializeRevisionDataTable() *phparray.Array {
	et := b.EntityType
	id, idKey, rk := et.ID(), et.Key("id"), et.Key("revision")
	lc, dlc := b.Mapping.LangcodeColumn(), b.Mapping.DefaultLangcodeColumn()
	schema := phparray.Of(
		"description", fmt.Sprintf("The revision data table for %s entities.", id),
		"primary key", phparray.List(rk, lc),
		"indexes", phparray.Of(id+"__id__default_langcode__langcode", phparray.List(idKey, dlc, lc)),
		"foreign keys", phparray.Of(
			id, phparray.Of("table", b.Mapping.BaseTable(), "columns", phparray.Of(idKey, idKey)),
			id+"__revision", phparray.Of("table", b.Mapping.RevisionTable(), "columns", phparray.Of(rk, rk)),
		),
	)
	schema = tableDefaults(schema)
	b.addExtraColumns(schema)
	return schema
}

// entitySchema is SqlContentEntityStorageSchema::getEntitySchema() (EntitySchema adds the
// entity type's storage schema hook).
func (b *SchemaBuilder) entitySchema() (*phparray.Array, error) {
	m := b.Mapping
	et := b.EntityType
	schema := phparray.New()
	schema.Set(m.BaseTable(), b.initializeBaseTable())
	if m.RevisionTable() != "" {
		schema.Set(m.RevisionTable(), b.initializeRevisionTable())
	}
	schema.Set(m.DataTable(), b.initializeDataTable())
	if m.RevisionDataTable() != "" {
		schema.Set(m.RevisionDataTable(), b.initializeRevisionDataTable())
	}
	dedicated := m.DedicatedTableNames()
	for _, table := range m.TableNames() {
		if slices.Contains(dedicated, table) {
			continue
		}
		ts, _ := schema.Value(table).(*phparray.Array)
		if ts == nil {
			ts = phparray.New()
			schema.Set(table, ts)
		}
		for _, name := range m.FieldNames(table) {
			d := b.def(name)
			if d == nil {
				return nil, fieldError("Field storage definition for '%s' could not be found.", name)
			}
			if !m.AllowsSharedTableStorage(d) {
				continue
			}
			cols, err := m.ColumnNames(name)
			if err != nil {
				return nil, err
			}
			fs, err := b.SharedTableFieldSchema(d, table, cols)
			if err != nil {
				return nil, err
			}
			mergeRecursive(ts, fs)
		}
	}
	// processDataTable(), processRevisionDataTable().
	for _, t := range nonEmpty(m.DataTable(), m.RevisionDataTable()) {
		fields := schema.Value(t).(*phparray.Array).Value("fields").(*phparray.Array)
		if f, ok := fields.Value(m.DefaultLangcodeColumn()).(*phparray.Array); ok {
			f.Set("not null", true)
		}
	}
	if entity.IsSubclassOf(et.Class(), entity.ClassEntityPublishedInterface) || entity.IsA(et.Class(), entity.ClassEntityPublishedInterface) {
		pk := et.Key("published")
		if d := b.def(pk); pk != "" && d != nil && !d.HasCustomStorage() {
			table, err := m.FieldTableName(pk)
			if err != nil {
				return nil, err
			}
			idKey := et.Key("id")
			key, columns := pk, phparray.List(pk, idKey)
			if bk := et.Key("bundle"); bk != "" {
				key, columns = pk+"_"+bk, phparray.List(pk, bk, idKey)
			}
			ts := schema.Value(table).(*phparray.Array)
			tableDefaults(ts)
			ts.Value("indexes").(*phparray.Array).Set(b.EntityIndexName(key), columns)
		}
	}
	return schema, nil
}

// mergeRecursive is array_merge_recursive() for the string-keyed schema arrays.
func mergeRecursive(dst, src *phparray.Array) {
	for k, v := range src.All() {
		existing, ok := dst.Value(k).(*phparray.Array)
		sv, sok := v.(*phparray.Array)
		if ok && sok {
			mergeRecursive(existing, sv)
			continue
		}
		dst.Set(k, v)
	}
}

func arrayOf(a *phparray.Array, key string) *phparray.Array {
	v, _ := a.Value(key).(*phparray.Array)
	if v == nil {
		return phparray.New()
	}
	return v
}

// sharedTableFieldSchema is SqlContentEntityStorageSchema::getSharedTableFieldSchema().
func (b *SchemaBuilder) sharedTableFieldSchema(d field.FieldStorageDefinitionInterface, table string, columnMapping *phparray.Array) (*phparray.Array, error) {
	m := b.mappingFor(d)
	fieldSchema, err := d.Schema()
	if err != nil {
		return nil, err
	}
	columns := arrayOf(fieldSchema, "columns")
	for _, k := range columns.Keys() {
		if slices.Contains(m.ReservedColumns(), phparray.ScalarString(k)) {
			return nil, fieldError("Reserved field column names on %s", d.Name())
		}
	}
	name := d.Name()
	et := b.EntityType
	var initial *phparray.Array
	var initialFromField *phparray.Array
	isNew := b.NewField == nil || b.NewField(name)
	if bd, ok := d.(*field.BaseFieldDefinition); ok && isNew && m.AllowsSharedTableStorage(d) {
		iv, err := bd.InitialValue()
		if err != nil {
			return nil, err
		}
		if iv != nil && iv.Len() > 0 {
			initial, _ = iv.Values()[0].(*phparray.Array)
		}
		if from := bd.InitialValueFromField(); from != "" {
			other := b.def(from)
			if other == nil {
				return nil, fieldError("Invalid initial value definition on %s: The field %s does not exist.", name, from)
			}
			if other.Type() != d.Type() {
				return nil, fieldError("Invalid initial value definition on %s: The field types do not match.", name)
			}
			if !m.AllowsSharedTableStorage(other) {
				return nil, fieldError("Invalid initial value definition on %s: Both fields have to be stored in the shared entity tables.", name)
			}
			if initialFromField, err = m.ColumnNames(from); err != nil {
				return nil, err
			}
		}
	}
	notNull := map[string]bool{}
	for k, v := range et.Keys().All() {
		key := phparray.ScalarString(k)
		if key == "label" || key == "revision_translation_affected" {
			continue
		}
		if table == m.BaseTable() && key == "revision" {
			continue
		}
		if f := phparray.ScalarString(v); f != "" {
			notNull[f] = true
		}
	}
	fields := phparray.New()
	for prop, col := range columnMapping.All() {
		p, c := phparray.ScalarString(prop), phparray.ScalarString(col)
		cs, _ := columns.Value(p).(*phparray.Array)
		if cs == nil {
			cs = phparray.New()
		}
		cs = cs.Copy()
		cs.Set("not null", notNull[name])
		if initial != nil && initial.Value(p) != nil {
			cs.Set("initial", CastValue(cs, initial.Value(p)))
		}
		if initialFromField != nil {
			cs.Set("initial_from_field", initialFromField.Value(p))
		}
		fields.Set(c, cs)
	}
	schema := phparray.Of("fields", fields)
	if ix := arrayOf(fieldSchema, "indexes"); ix.Len() > 0 {
		schema.Set("indexes", b.fieldSchemaData(name, ix, columnMapping))
	}
	if uk := arrayOf(fieldSchema, "unique keys"); uk.Len() > 0 {
		schema.Set("unique keys", b.fieldSchemaData(name, uk, columnMapping))
	}
	if fk := arrayOf(fieldSchema, "foreign keys"); fk.Len() > 0 {
		out := phparray.New()
		for spec, sv := range fk.All() {
			s, _ := sv.(*phparray.Array)
			if s == nil {
				continue
			}
			cols := phparray.New()
			for c, ref := range arrayOf(s, "columns").All() {
				cols.Set(phparray.ScalarString(columnMapping.Value(phparray.ScalarString(c))), ref)
			}
			out.Set(fmt.Sprintf("%s_field__%s__%s", et.ID(), name, phparray.ScalarString(spec)),
				phparray.Of("table", s.Value("table"), "columns", cols))
		}
		schema.Set("foreign keys", out)
	}
	if (table == m.BaseTable() && name == et.Key("id")) || (table == m.RevisionTable() && name == et.Key("revision")) {
		f := fields.Value(name).(*phparray.Array)
		if f.Value("type") == "int" {
			f.Set("type", "serial")
		}
		f.Set("not null", true)
		f.Delete("default")
	}
	return schema, nil
}

func (b *SchemaBuilder) fieldSchemaData(fieldName string, data, columnMapping *phparray.Array) *phparray.Array {
	out := phparray.New()
	for key, cv := range data.All() {
		realKey := FieldSchemaIdentifierName(b.EntityType.ID(), fieldName, phparray.ScalarString(key))
		list := phparray.New()
		cols, _ := cv.(*phparray.Array)
		for _, c := range cols.Values() {
			if pair, ok := c.(*phparray.Array); ok {
				vals := pair.Values()
				list.Append(phparray.List(columnMapping.Value(phparray.ScalarString(vals[0])), vals[1]))
			} else {
				list.Append(columnMapping.Value(phparray.ScalarString(c)))
			}
		}
		out.Set(realKey, list)
	}
	return out
}

// dedicatedTableSchema is SqlContentEntityStorageSchema::getDedicatedTableSchema().
func (b *SchemaBuilder) dedicatedTableSchema(d field.FieldStorageDefinitionInterface) (*phparray.Array, error) {
	et := b.EntityType
	target := d.TargetEntityTypeID()
	idSchema := phparray.Of("type", "varchar_ascii", "length", int64(128), "not null", true, "description", "The entity id this data is attached to")
	if idDef := b.def(et.Key("id")); idDef != nil && idDef.Type() == "integer" {
		idSchema = phparray.Of("type", "int", "unsigned", true, "not null", true, "description", "The entity id this data is attached to")
	}
	var revisionIDSchema *phparray.Array
	switch rd := b.def(et.Key("revision")); {
	case !et.IsRevisionable():
		revisionIDSchema = idSchema.Copy()
		revisionIDSchema.Set("description", "The entity revision id this data is attached to, which for an unversioned entity type is the same as the entity id")
	case rd != nil && rd.Type() == "integer":
		revisionIDSchema = phparray.Of("type", "int", "unsigned", true, "not null", true, "description", "The entity revision id this data is attached to")
	default:
		revisionIDSchema = phparray.Of("type", "varchar", "length", int64(128), "not null", true, "description", "The entity revision id this data is attached to")
	}
	dataSchema := phparray.Of(
		"description", fmt.Sprintf("Data storage for %s field %s.", target, d.Name()),
		"fields", phparray.Of(
			"bundle", phparray.Of("type", "varchar_ascii", "length", int64(128), "not null", true, "default", "", "description", "The field instance bundle to which this row belongs, used when deleting a field instance"),
			"deleted", phparray.Of("type", "int", "size", "tiny", "not null", true, "default", int64(0), "description", "A boolean indicating whether this data item has been deleted"),
			"entity_id", idSchema,
			"revision_id", revisionIDSchema,
			"langcode", phparray.Of("type", "varchar_ascii", "length", int64(32), "not null", true, "default", "", "description", "The language code for this data item."),
			"delta", phparray.Of("type", "int", "unsigned", true, "not null", true, "description", "The sequence number for this data item, used for multi-value fields"),
		),
		"primary key", phparray.List("entity_id", "deleted", "delta", "langcode"),
		"indexes", phparray.Of("bundle", phparray.List("bundle"), "revision_id", phparray.List("revision_id")),
	)
	schema, err := d.Schema()
	if err != nil {
		return nil, err
	}
	properties := d.PropertyDefinitions()
	m := b.mappingFor(d)
	columns := arrayOf(schema, "columns")
	for _, k := range columns.Keys() {
		if slices.Contains(m.ReservedColumns(), phparray.ScalarString(k)) {
			return nil, fieldError("Reserved field column names on %s", d.Name())
		}
	}
	fields := dataSchema.Value("fields").(*phparray.Array)
	for col, attrs := range columns.All() {
		c := phparray.ScalarString(col)
		realName, err := m.FieldColumnName(d, c)
		if err != nil {
			return nil, err
		}
		a, _ := attrs.(*phparray.Array)
		if a == nil {
			a = phparray.New()
		}
		a = a.Copy()
		if p, ok := properties.Value(c).(interface{ IsRequired() bool }); ok && properties.Has(c) {
			a.Set("not null", p.IsRequired())
		}
		fields.Set(realName, a)
	}
	colName := func(c any) any {
		n, _ := m.FieldColumnName(d, phparray.ScalarString(c))
		return n
	}
	for _, key := range []string{"indexes", "unique keys"} {
		for name, cols := range arrayOf(schema, key).All() {
			list := phparray.New()
			for _, c := range cols.(*phparray.Array).Values() {
				if pair, ok := c.(*phparray.Array); ok {
					vals := pair.Values()
					list.Append(phparray.List(colName(vals[0]), vals[1]))
				} else {
					list.Append(colName(c))
				}
			}
			if list.Len() == 0 {
				// $data_schema[$key][$real_name][] = ... only creates the entry for a
				// column: an index with no columns is left out.
				continue
			}
			target, _ := dataSchema.Value(key).(*phparray.Array)
			if target == nil {
				target = phparray.New()
				dataSchema.Set(key, target)
			}
			target.Set(FieldIndexName(d, phparray.ScalarString(name)), list)
		}
	}
	for spec, sv := range arrayOf(schema, "foreign keys").All() {
		s, _ := sv.(*phparray.Array)
		if s == nil {
			continue
		}
		fks, _ := dataSchema.Value("foreign keys").(*phparray.Array)
		if fks == nil {
			fks = phparray.New()
			dataSchema.Set("foreign keys", fks)
		}
		cols := phparray.New()
		for c, ref := range arrayOf(s, "columns").All() {
			cols.Set(phparray.ScalarString(colName(c)), ref)
		}
		fks.Set(FieldIndexName(d, phparray.ScalarString(spec)), phparray.Of("table", s.Value("table"), "columns", cols))
	}
	out := phparray.Of(m.DedicatedDataTableName(d, false), dataSchema)
	if et.IsRevisionable() {
		rev := deepCopy(dataSchema)
		rev.Set("description", fmt.Sprintf("Revision archive storage for %s field %s.", target, d.Name()))
		rev.Set("primary key", phparray.List("entity_id", "revision_id", "deleted", "delta", "langcode"))
		r := rev.Value("fields").(*phparray.Array).Value("revision_id").(*phparray.Array)
		r.Set("not null", true)
		r.Set("description", "The entity revision id this data is attached to")
		out.Set(m.DedicatedRevisionTableName(d, false), rev)
	}
	return out, nil
}

func deepCopy(a *phparray.Array) *phparray.Array {
	out := phparray.New()
	for k, v := range a.All() {
		if c, ok := v.(*phparray.Array); ok {
			v = deepCopy(c)
		}
		out.Set(k, v)
	}
	return out
}

// CastValue is SqlContentEntityStorageSchema::castValue().
func CastValue(info *phparray.Array, value any) any {
	if value != nil || phparray.ToBool(info.Value("not null")) {
		switch info.Value("type") {
		case "int", "serial":
			return phparray.ToInt(value)
		case "float":
			switch v := value.(type) {
			case float64:
				return v
			case int64:
				return float64(v)
			default:
				f, _ := strconv.ParseFloat(phparray.ScalarString(v), 64)
				return f
			}
		}
		return phparray.ScalarString(value)
	}
	return value
}

// StorageSchema is SqlContentEntityStorageSchema: it creates, changes and drops an entity
// type's tables when the entity type or its field storage definitions change.
type StorageSchema struct {
	entityType  entity.EntityTypeInterface
	conn        *db.Connection
	definitions *phparray.Array
	installed   kv.Store
	deleted     *DeletedFieldsRepository
	// counter is the storage's countFieldData().
	counter func(ctx context.Context, d field.FieldStorageDefinitionInterface, asBool bool) (int64, error)
	schema  *phparray.Array
}

// NewStorageSchema is `new SqlContentEntityStorageSchema(...)`. definitions are the
// entity type's field storage definitions (the active ones).
func NewStorageSchema(et entity.EntityTypeInterface, conn *db.Connection, definitions *phparray.Array, installed kv.Store, deleted *DeletedFieldsRepository,
	counter func(ctx context.Context, d field.FieldStorageDefinitionInterface, asBool bool) (int64, error)) *StorageSchema {
	if definitions == nil {
		definitions = phparray.New()
	}
	return &StorageSchema{entityType: et, conn: conn, definitions: definitions, installed: installed, deleted: deleted, counter: counter}
}

func (s *StorageSchema) builder(ctx context.Context) *SchemaBuilder {
	b := NewSchemaBuilder(s.entityType, s.definitions)
	b.NewField = func(name string) bool {
		d, _ := s.definitions.Value(name).(field.FieldStorageDefinitionInterface)
		if d == nil {
			return true
		}
		data, _ := s.loadFieldSchemaData(ctx, d)
		return data == nil || data.Len() == 0
	}
	return b
}

func (s *StorageSchema) checkEntityType(et entity.EntityTypeInterface) error {
	if et.ID() != s.entityType.ID() {
		return entityStorageError(nil, "Unsupported entity type %s", et.ID())
	}
	return nil
}

// EntitySchema is getEntitySchema() (reset recomputes it).
func (s *StorageSchema) EntitySchema(ctx context.Context, reset bool) (*phparray.Array, error) {
	if s.schema == nil || reset {
		schema, err := s.builder(ctx).EntitySchema()
		if err != nil {
			return nil, err
		}
		s.schema = schema
	}
	return s.schema, nil
}

// OnEntityTypeCreate is onEntityTypeCreate() (onFieldableEntityTypeCreate()).
func (s *StorageSchema) OnEntityTypeCreate(ctx context.Context, et entity.EntityTypeInterface, definitions *phparray.Array) error {
	s.entityType = et
	if definitions != nil {
		s.definitions = definitions
	}
	schemaHandler := s.conn.Schema()
	schema, err := s.EntitySchema(ctx, true)
	if err != nil {
		return err
	}
	for name, ts := range schema.All() {
		n := phparray.ScalarString(name)
		exists, err := schemaHandler.TableExists(ctx, n, true)
		if err != nil {
			return err
		}
		if !exists {
			if err := schemaHandler.CreateTable(ctx, n, ts.(*phparray.Array)); err != nil {
				return err
			}
		}
	}
	m := NewTableMapping(s.entityType, s.definitions)
	for _, d := range s.definitionList() {
		switch {
		case m.RequiresDedicatedTableStorage(d):
			if err := s.createDedicatedTableSchema(ctx, d, false); err != nil {
				return err
			}
		case m.AllowsSharedTableStorage(d):
			if err := s.createSharedTableSchema(ctx, d, true); err != nil {
				return err
			}
		}
	}
	if err := s.recordLongNames(ctx, m); err != nil {
		return err
	}
	return s.saveEntitySchemaData(ctx, schema)
}

func (s *StorageSchema) definitionList() []field.FieldStorageDefinitionInterface {
	var out []field.FieldStorageDefinitionInterface
	for _, v := range s.definitions.Values() {
		if d, ok := v.(field.FieldStorageDefinitionInterface); ok {
			out = append(out, d)
		}
	}
	return out
}

// OnEntityTypeUpdate is onEntityTypeUpdate(): only index changes are supported outside a
// batch (a change of the shared table structure needs updateFieldableEntityType()).
func (s *StorageSchema) OnEntityTypeUpdate(ctx context.Context, et, original entity.EntityTypeInterface) error {
	if err := s.checkEntityType(et); err != nil {
		return err
	}
	if err := s.checkEntityType(original); err != nil {
		return err
	}
	if !RequiresEntityStorageSchemaChanges(et, original) {
		return nil
	}
	if HasSharedTableStructureChange(et, original) {
		return entityStorageError(nil, "It is not possible to change the entity type schema outside of a batch context. Use EntityDefinitionUpdateManagerInterface::updateFieldableEntityType() instead.")
	}
	s.entityType = et
	data, err := s.loadEntitySchemaData(ctx)
	if err != nil {
		return err
	}
	if err := s.deleteEntitySchemaIndexes(ctx, data, nil); err != nil {
		return err
	}
	schema, err := s.EntitySchema(ctx, true)
	if err != nil {
		return err
	}
	if err := s.createEntitySchemaIndexes(ctx, schema, nil); err != nil {
		return err
	}
	return s.saveEntitySchemaData(ctx, schema)
}

// RequiresEntityStorageSchemaChanges is requiresEntityStorageSchemaChanges().
func RequiresEntityStorageSchemaChanges(et, original entity.EntityTypeInterface) bool {
	return HasSharedTableStructureChange(et, original) || et.Class() != original.Class() ||
		phparray.ScalarString(et.HandlerClass("storage", "")) != phparray.ScalarString(original.HandlerClass("storage", ""))
}

// HasSharedTableStructureChange is hasSharedTableStructureChange() (with
// hasSharedTableNameChanges()).
func HasSharedTableStructureChange(et, original entity.EntityTypeInterface) bool {
	if et.IsRevisionable() != original.IsRevisionable() || et.IsTranslatable() != original.IsTranslatable() {
		return true
	}
	return et.BaseTable() != original.BaseTable() || et.DataTable() != original.DataTable() ||
		et.RevisionTable() != original.RevisionTable() || et.RevisionDataTable() != original.RevisionDataTable()
}

// OnEntityTypeDelete is onEntityTypeDelete(): every table of the entity type is dropped.
func (s *StorageSchema) OnEntityTypeDelete(ctx context.Context, et entity.EntityTypeInterface) error {
	if err := s.checkEntityType(et); err != nil {
		return err
	}
	m := NewTableMapping(et, s.definitions)
	tables := m.TableNames()
	for _, d := range s.definitionList() {
		if m.RequiresDedicatedTableStorage(d) {
			tables = append(tables, m.DedicatedDataTableName(d, false))
			if et.IsRevisionable() {
				tables = append(tables, m.DedicatedRevisionTableName(d, false))
			}
		}
	}
	for _, t := range unique(append(m.SharedTableNames(), tables...)) {
		exists, err := s.conn.Schema().TableExists(ctx, t, true)
		if err != nil {
			return err
		}
		if exists {
			if _, err := s.conn.Schema().DropTable(ctx, t); err != nil {
				return err
			}
		}
	}
	for _, d := range s.definitionList() {
		if err := s.deleteFieldSchemaData(ctx, d); err != nil {
			return err
		}
	}
	if err := s.forgetLongNames(ctx, et.ID()); err != nil {
		return err
	}
	return s.installed.Delete(ctx, et.ID()+".entity_schema_data")
}

// OnFieldStorageDefinitionCreate is onFieldStorageDefinitionCreate().
func (s *StorageSchema) OnFieldStorageDefinitionCreate(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	s.definitions.Set(d.Name(), d)
	s.schema = nil
	return s.performFieldSchemaOperation(ctx, "create", d, nil)
}

// OnFieldStorageDefinitionUpdate is onFieldStorageDefinitionUpdate().
func (s *StorageSchema) OnFieldStorageDefinitionUpdate(ctx context.Context, d, original field.FieldStorageDefinitionInterface) error {
	s.definitions.Set(d.Name(), d)
	s.schema = nil
	return s.performFieldSchemaOperation(ctx, "update", d, original)
}

// OnFieldStorageDefinitionDelete is onFieldStorageDefinitionDelete(): without data the
// tables or columns are dropped; with data the field becomes a deleted field, its dedicated
// tables renamed to field_deleted_* (shared columns are copied into new deleted dedicated
// tables), to be purged later.
func (s *StorageSchema) OnFieldStorageDefinitionDelete(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	defer func() { s.definitions.Delete(d.Name()); s.schema = nil }()
	if s.counter != nil {
		n, err := s.counter(ctx, d, true)
		if err != nil {
			return err
		}
		if n == 0 {
			return s.performFieldSchemaOperation(ctx, "delete", d, nil)
		}
	} else {
		return s.performFieldSchemaOperation(ctx, "delete", d, nil)
	}
	if d.HasCustomStorage() {
		return nil
	}
	m := s.mapping(d)
	schemaHandler := s.conn.Schema()
	if m.RequiresDedicatedTableStorage(d) {
		if err := schemaHandler.RenameTable(ctx, m.DedicatedDataTableName(d, false), m.DedicatedDataTableName(d, true)); err != nil {
			return err
		}
		if s.entityType.IsRevisionable() {
			if err := schemaHandler.RenameTable(ctx, m.DedicatedRevisionTableName(d, false), m.DedicatedRevisionTableName(d, true)); err != nil {
				return err
			}
		}
		return nil
	}
	// A shared field with data: its values move into deleted dedicated tables.
	fieldTable, err := m.FieldTableName(d.Name())
	if err != nil {
		return err
	}
	sharedColumns, err := m.ColumnNames(d.Name())
	if err != nil {
		return err
	}
	deletedDef := AsDeleted(d)
	dm := s.mapping(deletedDef)
	builder := NewSchemaBuilder(s.entityType, s.definitions)
	dedicatedSchema, err := builder.DedicatedTableSchema(deletedDef)
	if err != nil {
		return err
	}
	dedicatedColumns, err := dm.ColumnNames(deletedDef.Name())
	if err != nil {
		return err
	}
	nameMap := map[string]string{dm.DedicatedDataTableName(deletedDef, false): dm.DedicatedDataTableName(deletedDef, true)}
	dedicatedTable := dm.DedicatedDataTableName(deletedDef, true)
	var dedicatedRevisionTable string
	if s.entityType.IsRevisionable() {
		dedicatedRevisionTable = dm.DedicatedRevisionTableName(deletedDef, true)
		nameMap[dm.DedicatedRevisionTableName(deletedDef, false)] = dedicatedRevisionTable
	}
	for name, ts := range dedicatedSchema.All() {
		target := nameMap[phparray.ScalarString(name)]
		exists, err := schemaHandler.TableExists(ctx, target, true)
		if err != nil {
			return err
		}
		if exists {
			return entityStorageError(nil, "The field %s has already been deleted and it is in the process of being purged.", d.Name())
		}
		if err := schemaHandler.CreateTable(ctx, target, ts.(*phparray.Array)); err != nil {
			return err
		}
	}
	err = s.conn.Tx(ctx, func(ctx context.Context) error {
		sel, err := s.selectForFieldStorageDeletion(fieldTable, sharedColumns, dedicatedColumns, "")
		if err != nil {
			return err
		}
		if _, err := s.conn.Insert(dedicatedTable, nil).From(sel).Execute(ctx); err != nil {
			return err
		}
		if dedicatedRevisionTable != "" {
			revisionTable := m.DataTable()
			if d.IsRevisionable() {
				revisionTable = m.RevisionDataTable()
			}
			sel, err := s.selectForFieldStorageDeletion(revisionTable, sharedColumns, dedicatedColumns, fieldTable)
			if err != nil {
				return err
			}
			if _, err := s.conn.Insert(dedicatedRevisionTable, nil).From(sel).Execute(ctx); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.deleteSharedTableSchema(ctx, d)
}

// FinalizePurge is finalizePurge(): the deleted field's tables are dropped.
func (s *StorageSchema) FinalizePurge(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	return s.performFieldSchemaOperation(ctx, "delete", d, nil)
}

func (s *StorageSchema) selectForFieldStorageDeletion(table string, sharedColumns, dedicatedColumns *phparray.Array, baseTable string) (*db.Select, error) {
	et := s.entityType
	sel := s.conn.Select(table, "entity_table", nil)
	idKey := et.Key("id")
	if bundle := et.Key("bundle"); bundle != "" {
		if baseTable != "" && baseTable != table {
			cond := fmt.Sprintf("[entity_table].[%s] = [%%alias].[%s]", idKey, idKey)
			lc := s.mapping().LangcodeColumn()
			cond += fmt.Sprintf(" AND [entity_table].[%s] = [%%alias].[%s]", lc, lc)
			alias := sel.Join(baseTable, "base_table", cond, nil)
			sel.AddField(alias, bundle, "bundle")
		} else {
			sel.AddField("entity_table", bundle, "bundle")
		}
	} else {
		sel.AddExpression(":bundle", "bundle", phparray.Of(":bundle", et.ID()))
	}
	sel.AddExpression(":deleted", "deleted", phparray.Of(":deleted", int64(1)))
	sel.AddField("entity_table", idKey, "entity_id")
	if et.IsRevisionable() {
		sel.AddField("entity_table", et.Key("revision"), "revision_id")
	} else {
		sel.AddField("entity_table", idKey, "revision_id")
	}
	sel.AddField("entity_table", s.mapping().LangcodeColumn(), "langcode")
	sel.AddExpression(":delta", "delta", phparray.Of(":delta", int64(0)))
	or := sel.OrConditionGroup()
	for prop, col := range sharedColumns.All() {
		c := phparray.ScalarString(col)
		sel.AddField("entity_table", c, phparray.ScalarString(dedicatedColumns.Value(phparray.ScalarString(prop))))
		or.IsNotNull("entity_table." + c)
	}
	if _, err := sel.Condition(or, nil, ""); err != nil {
		return nil, err
	}
	sel.ForUpdate(true)
	return sel, nil
}

func (s *StorageSchema) mapping(extra ...field.FieldStorageDefinitionInterface) *TableMapping {
	all := s.definitions.Copy()
	for _, d := range extra {
		all.Set(d.Name(), d)
	}
	return NewTableMapping(s.entityType, all)
}

func (s *StorageSchema) performFieldSchemaOperation(ctx context.Context, op string, d, original field.FieldStorageDefinitionInterface) error {
	m := s.mapping(d)
	switch {
	case m.RequiresDedicatedTableStorage(d):
		switch op {
		case "create":
			if err := s.createDedicatedTableSchema(ctx, d, false); err != nil {
				return err
			}
			return s.recordLongNames(ctx, m)
		case "update":
			return s.updateDedicatedTableSchema(ctx, d, original)
		case "delete":
			return s.deleteDedicatedTableSchema(ctx, d)
		}
	case m.AllowsSharedTableStorage(d):
		switch op {
		case "create":
			return s.createSharedTableSchema(ctx, d, false)
		case "update":
			return s.updateSharedTableSchema(ctx, d, original)
		case "delete":
			return s.deleteSharedTableSchema(ctx, d)
		}
	}
	return nil
}

func (s *StorageSchema) createDedicatedTableSchema(ctx context.Context, d field.FieldStorageDefinitionInterface, onlySave bool) error {
	b := NewSchemaBuilder(s.entityType, s.definitions)
	schema, err := b.DedicatedTableSchema(d)
	if err != nil {
		return err
	}
	if !onlySave {
		for name, ts := range schema.All() {
			n := phparray.ScalarString(name)
			exists, err := s.conn.Schema().TableExists(ctx, n, true)
			if err != nil {
				return err
			}
			if !exists {
				if err := s.conn.Schema().CreateTable(ctx, n, ts.(*phparray.Array)); err != nil {
					return err
				}
			}
		}
	}
	return s.saveFieldSchemaData(ctx, d, schema)
}

func (s *StorageSchema) sharedTablesOf(m *TableMapping, fieldName string) []string {
	var out []string
	dedicated := m.DedicatedTableNames()
	for _, t := range m.TableNames() {
		if !slices.Contains(dedicated, t) && slices.Contains(m.FieldNames(t), fieldName) {
			out = append(out, t)
		}
	}
	return out
}

func (s *StorageSchema) createSharedTableSchema(ctx context.Context, d field.FieldStorageDefinitionInterface, onlySave bool) error {
	name := d.Name()
	m := s.mapping(d)
	columnNames, err := m.ColumnNames(name)
	if err != nil {
		return err
	}
	b := s.builder(ctx)
	b.Mapping = m
	schemaHandler := s.conn.Schema()
	schema := phparray.New()
	for _, table := range s.sharedTablesOf(m, name) {
		ts, err := b.SharedTableFieldSchema(d, table, columnNames)
		if err != nil {
			return err
		}
		schema.Set(table, ts)
		if onlySave {
			continue
		}
		entitySchema, err := s.EntitySchema(ctx, true)
		if err != nil {
			return err
		}
		for col, spec := range arrayOf(ts, "fields").All() {
			c := phparray.ScalarString(col)
			newKeys := phparray.New()
			if es, ok := entitySchema.Value(table).(*phparray.Array); ok {
				if pk, ok := es.Value("primary key").(*phparray.Array); ok {
					for _, v := range columnNames.Values() {
						if slices.Contains(stringsOf(pk), phparray.ScalarString(v)) {
							newKeys.Set("primary key", pk)
							break
						}
					}
				}
			}
			exists, err := schemaHandler.FieldExists(ctx, table, c)
			if err != nil {
				return err
			}
			if !exists {
				if err := schemaHandler.AddField(ctx, table, c, spec.(*phparray.Array), newKeys); err != nil {
					return err
				}
			}
		}
		for idx, spec := range arrayOf(ts, "indexes").All() {
			if err := s.addIndex(ctx, table, phparray.ScalarString(idx), spec.(*phparray.Array), ts); err != nil {
				return err
			}
		}
		for idx, spec := range arrayOf(ts, "unique keys").All() {
			if err := schemaHandler.AddUniqueKey(ctx, table, phparray.ScalarString(idx), spec.(*phparray.Array)); err != nil {
				return err
			}
		}
	}
	if err := s.saveFieldSchemaData(ctx, d, schema); err != nil {
		return err
	}
	if !onlySave {
		entitySchema, err := s.EntitySchema(ctx, true)
		if err != nil {
			return err
		}
		if err := s.createEntitySchemaIndexes(ctx, entitySchema, d); err != nil {
			return err
		}
		return s.saveEntitySchemaData(ctx, entitySchema)
	}
	return nil
}

func stringsOf(a *phparray.Array) []string {
	var out []string
	for _, v := range a.Values() {
		if p, ok := v.(*phparray.Array); ok && p.Len() > 0 {
			v = p.Values()[0]
		}
		out = append(out, phparray.ScalarString(v))
	}
	return out
}

func (s *StorageSchema) deleteDedicatedTableSchema(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	m := s.mapping(d)
	tables := []string{m.DedicatedDataTableName(d, d.IsDeleted())}
	if s.entityType.IsRevisionable() {
		tables = append(tables, m.DedicatedRevisionTableName(d, d.IsDeleted()))
	}
	for _, t := range tables {
		exists, err := s.conn.Schema().TableExists(ctx, t, true)
		if err != nil {
			return err
		}
		if exists {
			if _, err := s.conn.Schema().DropTable(ctx, t); err != nil {
				return err
			}
		}
	}
	return s.deleteFieldSchemaData(ctx, d)
}

func (s *StorageSchema) deleteSharedTableSchema(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	data, err := s.loadEntitySchemaData(ctx)
	if err != nil {
		return err
	}
	if err := s.deleteEntitySchemaIndexes(ctx, data, d); err != nil {
		return err
	}
	name := d.Name()
	m := s.mapping(d)
	columnNames, err := m.ColumnNames(name)
	if err != nil {
		return err
	}
	b := s.builder(ctx)
	b.Mapping = m
	schemaHandler := s.conn.Schema()
	for _, table := range s.sharedTablesOf(m, name) {
		ts, err := b.SharedTableFieldSchema(d, table, columnNames)
		if err != nil {
			return err
		}
		for idx := range arrayOf(ts, "indexes").All() {
			if _, err := schemaHandler.DropIndex(ctx, table, phparray.ScalarString(idx)); err != nil {
				return err
			}
		}
		for idx := range arrayOf(ts, "unique keys").All() {
			if _, err := schemaHandler.DropUniqueKey(ctx, table, phparray.ScalarString(idx)); err != nil {
				return err
			}
		}
		for _, c := range columnNames.Values() {
			if _, err := schemaHandler.DropField(ctx, table, phparray.ScalarString(c)); err != nil {
				return err
			}
		}
	}
	return s.deleteFieldSchemaData(ctx, d)
}

// updateDedicatedTableSchema is updateDedicatedTableSchema(): without data the tables are
// recreated; with data only index changes are applied (column changes are refused).
func (s *StorageSchema) updateDedicatedTableSchema(ctx context.Context, d, original field.FieldStorageDefinitionInterface) error {
	n := int64(0)
	if s.counter != nil {
		var err error
		if n, err = s.counter(ctx, original, true); err != nil {
			return err
		}
	}
	if n == 0 {
		// There is no data. Re-create the tables completely.
		if err := s.deleteDedicatedTableSchema(ctx, original); err != nil {
			return err
		}
		return s.createDedicatedTableSchema(ctx, d, false)
	}
	changed, err := s.hasColumnChanges(ctx, d, original)
	if err != nil {
		return err
	}
	if changed {
		return entityStorageError(nil, "The SQL storage cannot change the schema for an existing field (%s in %s entity) with data.", d.Name(), s.entityType.ID())
	}
	// There is data, so there are no column changes. Drop all the prior indexes and
	// create all the new ones, except for all the priors that exist unchanged.
	m := s.mapping(d)
	b := NewSchemaBuilder(s.entityType, s.definitions)
	actual, err := b.DedicatedTableSchema(d)
	if err != nil {
		return err
	}
	installed, err := s.loadFieldSchemaData(ctx, original)
	if err != nil {
		return err
	}
	tables := []string{m.DedicatedDataTableName(d, false)}
	if s.entityType.IsRevisionable() {
		tables = append(tables, m.DedicatedRevisionTableName(d, false))
	}
	for _, t := range tables {
		at, _ := actual.Value(t).(*phparray.Array)
		it, _ := installed.Value(t).(*phparray.Array)
		if at == nil {
			continue
		}
		if it != nil {
			for name := range arrayOf(it, "indexes").All() {
				if _, err := s.conn.Schema().DropIndex(ctx, t, phparray.ScalarString(name)); err != nil {
					return err
				}
			}
		}
		for name, spec := range arrayOf(at, "indexes").All() {
			if err := s.conn.Schema().AddIndex(ctx, t, phparray.ScalarString(name), spec.(*phparray.Array), at); err != nil {
				return err
			}
		}
	}
	return s.saveFieldSchemaData(ctx, d, actual)
}

// updateSharedTableSchema is updateSharedTableSchema().
func (s *StorageSchema) updateSharedTableSchema(ctx context.Context, d, original field.FieldStorageDefinitionInterface) error {
	n := int64(0)
	if s.counter != nil {
		var err error
		if n, err = s.counter(ctx, original, true); err != nil {
			return err
		}
	}
	if n == 0 {
		// There is no data. Re-create the field columns.
		if err := s.deleteSharedTableSchema(ctx, original); err != nil {
			return err
		}
		return s.createSharedTableSchema(ctx, d, false)
	}
	changed, err := s.hasColumnChanges(ctx, d, original)
	if err != nil {
		return err
	}
	if changed {
		return entityStorageError(nil, "The SQL storage cannot change the schema for an existing field (%s in %s entity) with data.", d.Name(), s.entityType.ID())
	}
	m := s.mapping(d)
	columnNames, err := m.ColumnNames(d.Name())
	if err != nil {
		return err
	}
	b := s.builder(ctx)
	b.Mapping = m
	installed, err := s.loadFieldSchemaData(ctx, original)
	if err != nil {
		return err
	}
	schema := phparray.New()
	for _, table := range s.sharedTablesOf(m, d.Name()) {
		ts, err := b.SharedTableFieldSchema(d, table, columnNames)
		if err != nil {
			return err
		}
		schema.Set(table, ts)
		if it, ok := installed.Value(table).(*phparray.Array); ok {
			for name := range arrayOf(it, "indexes").All() {
				if _, err := s.conn.Schema().DropIndex(ctx, table, phparray.ScalarString(name)); err != nil {
					return err
				}
			}
		}
		for name, spec := range arrayOf(ts, "indexes").All() {
			if err := s.addIndex(ctx, table, phparray.ScalarString(name), spec.(*phparray.Array), ts); err != nil {
				return err
			}
		}
	}
	return s.saveFieldSchemaData(ctx, d, schema)
}

// hasColumnChanges is hasColumnChanges().
func (s *StorageSchema) hasColumnChanges(ctx context.Context, d, original field.FieldStorageDefinitionInterface) (bool, error) {
	a, err := d.Columns()
	if err != nil {
		return false, err
	}
	b, err := original.Columns()
	if err != nil {
		return false, err
	}
	if !phparray.LooseEqual(a, b) {
		return true, nil
	}
	if d.HasCustomStorage() {
		return false, nil
	}
	m, mo := s.mapping(d), s.mapping(original)
	if m.RequiresDedicatedTableStorage(d) != mo.RequiresDedicatedTableStorage(original) {
		return true, nil
	}
	return false, nil
}

func (s *StorageSchema) addIndex(ctx context.Context, table, name string, spec, schema *phparray.Array) error {
	if _, err := s.conn.Schema().DropIndex(ctx, table, name); err != nil {
		return err
	}
	return s.conn.Schema().AddIndex(ctx, table, name, spec, schema)
}

// entitySchemaData is getEntitySchemaData(): the indexes and unique keys of the shared
// tables that do not belong to a field.
func (s *StorageSchema) entitySchemaData(schema *phparray.Array) *phparray.Array {
	id := s.entityType.ID()
	m := s.mapping()
	identifiers := map[string]bool{}
	for _, d := range s.definitionList() {
		if !m.AllowsSharedTableStorage(d) {
			continue
		}
		identifiers[FieldSchemaIdentifierName(id, d.Name(), "")] = true
		if cols, err := d.Columns(); err == nil {
			for _, k := range cols.Keys() {
				identifiers[FieldSchemaIdentifierName(id, d.Name(), phparray.ScalarString(k))] = true
			}
		}
	}
	out := phparray.New()
	for table, tv := range schema.All() {
		ts := tv.(*phparray.Array)
		data := phparray.New()
		for k, v := range ts.All() {
			key := phparray.ScalarString(k)
			if key == "description" || key == "fields" || key == "foreign keys" {
				continue
			}
			if key == "indexes" || key == "unique keys" {
				filtered := phparray.New()
				for name, spec := range v.(*phparray.Array).All() {
					if !identifiers[phparray.ScalarString(name)] {
						filtered.Set(name, spec)
					}
				}
				v = filtered
			}
			if phparray.ToBool(v) {
				data.Set(key, v)
			}
		}
		out.Set(table, data)
	}
	return out
}

func (s *StorageSchema) createEntitySchemaIndexes(ctx context.Context, entitySchema *phparray.Array, d field.FieldStorageDefinitionInterface) error {
	var columnNames []string
	if d != nil {
		cols, err := s.mapping(d).ColumnNames(d.Name())
		if err != nil {
			return err
		}
		columnNames = stringsOf(cols)
	}
	for table, sv := range s.entitySchemaData(entitySchema).All() {
		t := phparray.ScalarString(table)
		schema := sv.(*phparray.Array).Copy()
		if es, ok := entitySchema.Value(t).(*phparray.Array); ok {
			schema.Set("fields", es.Value("fields"))
		}
		for _, key := range []string{"indexes", "unique keys"} {
			for name, spec := range arrayOf(schema, key).All() {
				specColumns := stringsOf(spec.(*phparray.Array))
				create := false
				if d == nil || intersects(specColumns, columnNames) {
					create = true
					for _, c := range specColumns {
						exists, err := s.conn.Schema().FieldExists(ctx, t, c)
						if err != nil {
							return err
						}
						if !exists {
							create = false
							break
						}
					}
				}
				if !create {
					continue
				}
				n := phparray.ScalarString(name)
				if key == "indexes" {
					if err := s.addIndex(ctx, t, n, spec.(*phparray.Array), schema); err != nil {
						return err
					}
				} else {
					if _, err := s.conn.Schema().DropUniqueKey(ctx, t, n); err != nil {
						return err
					}
					if err := s.conn.Schema().AddUniqueKey(ctx, t, n, spec.(*phparray.Array)); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func (s *StorageSchema) deleteEntitySchemaIndexes(ctx context.Context, data *phparray.Array, d field.FieldStorageDefinitionInterface) error {
	var columnNames []string
	if d != nil {
		cols, err := s.mapping(d).ColumnNames(d.Name())
		if err != nil {
			return err
		}
		columnNames = stringsOf(cols)
	}
	for table, sv := range data.All() {
		t := phparray.ScalarString(table)
		for _, key := range []string{"indexes", "unique keys"} {
			for name, spec := range arrayOf(sv.(*phparray.Array), key).All() {
				if d != nil && !intersects(stringsOf(spec.(*phparray.Array)), columnNames) {
					continue
				}
				n := phparray.ScalarString(name)
				var err error
				if key == "indexes" {
					_, err = s.conn.Schema().DropIndex(ctx, t, n)
				} else {
					_, err = s.conn.Schema().DropUniqueKey(ctx, t, n)
				}
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func intersects(a, b []string) bool {
	for _, x := range a {
		if slices.Contains(b, x) {
			return true
		}
	}
	return false
}

func (s *StorageSchema) loadEntitySchemaData(ctx context.Context) (*phparray.Array, error) {
	v, err := s.installed.Get(ctx, s.entityType.ID()+".entity_schema_data")
	if err != nil {
		return nil, err
	}
	if a, ok := v.(*phparray.Array); ok {
		return a, nil
	}
	return phparray.New(), nil
}

func (s *StorageSchema) saveEntitySchemaData(ctx context.Context, schema *phparray.Array) error {
	return s.installed.Set(ctx, s.entityType.ID()+".entity_schema_data", s.entitySchemaData(schema))
}

func fieldSchemaKey(d field.FieldStorageDefinitionInterface) string {
	return d.TargetEntityTypeID() + ".field_schema_data." + d.Name()
}

func (s *StorageSchema) loadFieldSchemaData(ctx context.Context, d field.FieldStorageDefinitionInterface) (*phparray.Array, error) {
	v, err := s.installed.Get(ctx, fieldSchemaKey(d))
	if err != nil {
		return nil, err
	}
	if a, ok := v.(*phparray.Array); ok {
		return a, nil
	}
	return phparray.New(), nil
}

func (s *StorageSchema) saveFieldSchemaData(ctx context.Context, d field.FieldStorageDefinitionInterface, schema *phparray.Array) error {
	// processFieldStorageSchema(): initial values are not kept.
	schema = deepCopy(schema)
	for _, ts := range schema.Values() {
		for _, f := range arrayOf(ts.(*phparray.Array), "fields").Values() {
			if fa, ok := f.(*phparray.Array); ok {
				fa.Delete("initial")
				fa.Delete("initial_from_field")
			}
		}
	}
	return s.installed.Set(ctx, fieldSchemaKey(d), schema)
}

func (s *StorageSchema) deleteFieldSchemaData(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	return s.installed.Delete(ctx, fieldSchemaKey(d))
}

// FieldSchemaData returns the installed schema data of a field (loadFieldSchemaData()).
func (s *StorageSchema) FieldSchemaData(ctx context.Context, d field.FieldStorageDefinitionInterface) (*phparray.Array, error) {
	return s.loadFieldSchemaData(ctx, d)
}

// LongNamesCollection is the key_value collection of the gopal_schema record: logical
// table name => actual table name of the field tables decision 10 shortened.
const LongNamesCollection = "gopal_schema"

func (s *StorageSchema) longNames() kv.Store {
	return kv.NewDatabaseStore(s.conn, LongNamesCollection)
}

func (s *StorageSchema) recordLongNames(ctx context.Context, m *TableMapping) error {
	names := m.LongTableNames()
	if len(names) == 0 {
		return nil
	}
	data := map[string]any{}
	for logical, actual := range names {
		data[logical] = actual
	}
	return s.longNames().SetMultiple(ctx, data)
}

func (s *StorageSchema) forgetLongNames(ctx context.Context, entityTypeID string) error {
	all, err := s.longNames().GetAll(ctx)
	if err != nil {
		return err
	}
	var keys []string
	for k := range all {
		if len(k) > len(entityTypeID) && k[:len(entityTypeID)] == entityTypeID && (k[len(entityTypeID):][:2] == "__" || len(k) > len(entityTypeID)+11 && k[len(entityTypeID):len(entityTypeID)+11] == "_revision__") {
			keys = append(keys, k)
		}
	}
	return s.longNames().DeleteMultiple(ctx, keys)
}
