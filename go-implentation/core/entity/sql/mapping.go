// Package sql is SQL content entity storage on Gopal's uniform table layout (decision 10,
// design-documents/04-data-layer.md §3): the table mapping (DefaultTableMapping), the
// storage schema (SqlContentEntityStorageSchema), the storage
// (SqlContentEntityStorage), the last installed definitions and a minimal
// EntityDefinitionUpdateManager.
package sql

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"slices"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
)

// Delta is TableMappingInterface::DELTA, the property name of a dedicated table's delta.
const Delta = "delta"

// DefaultMaxIdentifierLength is PostgreSQL's identifier limit (63 bytes), the dialect
// limit of decision 10's long table name rule.
const DefaultMaxIdentifierLength = 63

// Extra columns of the uniform layout's shared tables when the entity type lacks the
// field: an entity type without a langcode key still has a langcode column (holding
// LANGCODE_NOT_SPECIFIED), and a non-translatable one a default_langcode column (holding 1).
const (
	ExtraLangcode        = "langcode"
	ExtraDefaultLangcode = "default_langcode"
)

// DedicatedExtraColumns are the extra columns of every dedicated field table.
var DedicatedExtraColumns = []string{"bundle", "deleted", "entity_id", "revision_id", "langcode", "delta"}

// TableMapping is Drupal\Core\Entity\Sql\DefaultTableMapping on the uniform layout: a pure
// function of the entity type and its field storage definitions. Every content entity type
// has a base table and a data table (one row per entity and translation); revisionable
// types also have a revision table and a revision data table. Single-value base fields
// are columns of the shared tables, every other field has dedicated tables.
type TableMapping struct {
	entityType  entity.EntityTypeInterface
	definitions *phparray.Array // field name => field.FieldStorageDefinitionInterface
	prefix      string
	maxLength   int

	baseTable, dataTable, revisionTable, revisionDataTable string

	tables       []string            // table order (setFieldNames() order)
	fieldNames   map[string][]string // table => field names
	extraColumns map[string][]string // table => extra columns
	columns      map[string]*phparray.Array
}

// Options are the optional arguments of NewTableMapping.
type Options struct {
	// Prefix is $prefix (temporary tables of entity type updates).
	Prefix string
	// MaxIdentifierLength is the dialect's table name limit (0: 63).
	MaxIdentifierLength int
}

// NewTableMapping is DefaultTableMapping::create() on the uniform layout. definitions is
// field name => FieldStorageDefinitionInterface.
func NewTableMapping(et entity.EntityTypeInterface, definitions *phparray.Array, opts ...Options) *TableMapping {
	var o Options
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.MaxIdentifierLength <= 0 {
		o.MaxIdentifierLength = DefaultMaxIdentifierLength
	}
	if definitions == nil {
		definitions = phparray.New()
	}
	m := &TableMapping{
		entityType:   et,
		definitions:  definitions,
		prefix:       o.Prefix,
		maxLength:    o.MaxIdentifierLength,
		fieldNames:   map[string][]string{},
		extraColumns: map[string][]string{},
		columns:      map[string]*phparray.Array{},
	}
	id := et.ID()
	m.baseTable = o.Prefix + or(et.BaseTable(), id)
	m.dataTable = o.Prefix + or(et.DataTable(), id+"_field_data")
	if et.IsRevisionable() {
		m.revisionTable = o.Prefix + or(et.RevisionTable(), id+"_revision")
		m.revisionDataTable = o.Prefix + or(et.RevisionDataTable(), id+"_field_revision")
	}

	idKey, revisionKey, langcodeKey := et.Key("id"), et.Key("revision"), et.Key("langcode")
	uuidKey := et.Key("uuid")
	keyFields := unique(nonEmpty(idKey, revisionKey, et.Key("bundle"), uuidKey, langcodeKey))

	var shared, revisionable []string
	for _, k := range definitions.Keys() {
		name := phparray.ScalarString(k)
		d := m.definition(name)
		if d != nil && m.AllowsSharedTableStorage(d) {
			shared = append(shared, name)
			if d.IsRevisionable() {
				revisionable = append(revisionable, name)
			}
		}
	}
	all := append(slices.Clone(keyFields), diff(shared, keyFields)...)

	var metadata []string
	if et.IsRevisionable() {
		for _, v := range entity.RevisionMetadataKeysOf(et).Values() {
			n := phparray.ScalarString(v)
			if definitions.Has(n) {
				metadata = append(metadata, n)
			}
		}
	}

	m.setFieldNames(m.baseTable, keyFields)
	m.setFieldNames(m.dataTable, unique(append([]string{idKey}, diff(all, []string{uuidKey}, metadata)...)))
	if et.IsRevisionable() {
		m.setFieldNames(m.revisionTable, append(nonEmpty(idKey, revisionKey, langcodeKey), metadata...))
		m.setFieldNames(m.revisionDataTable, append(nonEmpty(idKey, revisionKey, langcodeKey), diff(revisionable, metadata, []string{langcodeKey})...))
	}

	// The uniform layout's columns for what the entity type lacks.
	var dataExtra, revisionDataExtra, revisionExtra []string
	if langcodeKey == "" {
		dataExtra = append(dataExtra, ExtraLangcode)
		revisionDataExtra = append(revisionDataExtra, ExtraLangcode)
		revisionExtra = append(revisionExtra, ExtraLangcode)
	}
	if !m.hasDefaultLangcodeField() {
		dataExtra = append(dataExtra, ExtraDefaultLangcode)
		revisionDataExtra = append(revisionDataExtra, ExtraDefaultLangcode)
	}
	if len(dataExtra) > 0 {
		m.extraColumns[m.dataTable] = dataExtra
	}
	if et.IsRevisionable() {
		if len(revisionExtra) > 0 {
			m.extraColumns[m.revisionTable] = revisionExtra
		}
		if len(revisionDataExtra) > 0 {
			m.extraColumns[m.revisionDataTable] = revisionDataExtra
		}
	}

	for _, k := range definitions.Keys() {
		name := phparray.ScalarString(k)
		d := m.definition(name)
		if d == nil || !m.RequiresDedicatedTableStorage(d) {
			continue
		}
		tables := []string{m.DedicatedDataTableName(d, false)}
		if et.IsRevisionable() && d.IsRevisionable() {
			tables = append(tables, m.DedicatedRevisionTableName(d, false))
		}
		for _, t := range tables {
			m.setFieldNames(t, []string{name})
			m.extraColumns[t] = slices.Clone(DedicatedExtraColumns)
		}
	}
	return m
}

func (m *TableMapping) hasDefaultLangcodeField() bool {
	k := m.entityType.Key("default_langcode")
	return k != "" && m.definitions.Has(k)
}

// DefaultLangcodeColumn is the data table's default_langcode column: the entity key's
// field, or the extra column.
func (m *TableMapping) DefaultLangcodeColumn() string {
	if m.hasDefaultLangcodeField() {
		return m.entityType.Key("default_langcode")
	}
	return ExtraDefaultLangcode
}

// LangcodeColumn is the shared tables' langcode column: the langcode key's field, or the
// extra column.
func (m *TableMapping) LangcodeColumn() string {
	if k := m.entityType.Key("langcode"); k != "" {
		return k
	}
	return ExtraLangcode
}

// HasDefaultLangcodeExtra reports whether default_langcode is an extra column.
func (m *TableMapping) HasDefaultLangcodeExtra() bool { return !m.hasDefaultLangcodeField() }

// HasLangcodeExtra reports whether langcode is an extra column.
func (m *TableMapping) HasLangcodeExtra() bool { return m.entityType.Key("langcode") == "" }

func (m *TableMapping) definition(name string) field.FieldStorageDefinitionInterface {
	d, _ := m.definitions.Value(name).(field.FieldStorageDefinitionInterface)
	return d
}

// EntityType is the mapped entity type.
func (m *TableMapping) EntityType() entity.EntityTypeInterface { return m.entityType }

// FieldStorageDefinitions is $fieldStorageDefinitions.
func (m *TableMapping) FieldStorageDefinitions() *phparray.Array { return m.definitions }

// BaseTable is getBaseTable().
func (m *TableMapping) BaseTable() string { return m.baseTable }

// DataTable is getDataTable(): always set on the uniform layout.
func (m *TableMapping) DataTable() string { return m.dataTable }

// RevisionTable is getRevisionTable() ("" for non-revisionable types).
func (m *TableMapping) RevisionTable() string { return m.revisionTable }

// RevisionDataTable is getRevisionDataTable() ("" for non-revisionable types).
func (m *TableMapping) RevisionDataTable() string { return m.revisionDataTable }

// SharedTableNames are the base, data, revision and revision data tables that exist.
func (m *TableMapping) SharedTableNames() []string {
	return nonEmpty(m.baseTable, m.dataTable, m.revisionTable, m.revisionDataTable)
}

func (m *TableMapping) setFieldNames(table string, names []string) {
	if _, ok := m.fieldNames[table]; !ok {
		m.tables = append(m.tables, table)
	}
	m.fieldNames[table] = names
}

// TableNames is getTableNames().
func (m *TableMapping) TableNames() []string { return slices.Clone(m.tables) }

// FieldNames is getFieldNames().
func (m *TableMapping) FieldNames(table string) []string { return slices.Clone(m.fieldNames[table]) }

// ExtraColumns is getExtraColumns().
func (m *TableMapping) ExtraColumns(table string) []string {
	return slices.Clone(m.extraColumns[table])
}

// AllColumns is getAllColumns(): the field columns and the extra columns of a table.
func (m *TableMapping) AllColumns(table string) ([]string, error) {
	var out []string
	for _, name := range m.fieldNames[table] {
		cols, err := m.ColumnNames(name)
		if err != nil {
			return nil, err
		}
		for _, c := range cols.Values() {
			out = append(out, phparray.ScalarString(c))
		}
	}
	out = append(out, m.extraColumns[table]...)
	return unique(out), nil
}

// ColumnNames is getColumnNames(): property => column of a field.
func (m *TableMapping) ColumnNames(fieldName string) (*phparray.Array, error) {
	if c, ok := m.columns[fieldName]; ok {
		return c, nil
	}
	out := phparray.New()
	d := m.definition(fieldName)
	if d != nil {
		cols, err := d.Columns()
		if err != nil {
			return nil, err
		}
		for _, prop := range cols.Keys() {
			p := phparray.ScalarString(prop)
			name, err := m.FieldColumnName(d, p)
			if err != nil {
				return nil, err
			}
			out.Set(p, name)
		}
	}
	m.columns[fieldName] = out
	return out, nil
}

// FieldColumnName is getFieldColumnName().
func (m *TableMapping) FieldColumnName(d field.FieldStorageDefinitionInterface, property string) (string, error) {
	if d.HasCustomStorage() {
		return "", storageError("Column information not available for the '%s' field.", d.Name())
	}
	name := d.Name()
	switch {
	case m.AllowsSharedTableStorage(d):
		cols, err := d.Columns()
		if err != nil {
			return "", err
		}
		if cols.Len() == 1 {
			return name, nil
		}
		return name + "__" + property, nil
	case m.RequiresDedicatedTableStorage(d):
		if property == Delta {
			return "delta", nil
		}
		if slices.Contains(m.ReservedColumns(), property) {
			return property, nil
		}
		return name + "_" + property, nil
	}
	return "", storageError("Column information not available for the '%s' field.", name)
}

// ReservedColumns is getReservedColumns().
func (m *TableMapping) ReservedColumns() []string { return []string{"deleted"} }

// AllowsSharedTableStorage is allowsSharedTableStorage().
func (m *TableMapping) AllowsSharedTableStorage(d field.FieldStorageDefinitionInterface) bool {
	return !d.HasCustomStorage() && d.IsBaseField() && !d.IsMultiple() && !d.IsDeleted()
}

// RequiresDedicatedTableStorage is requiresDedicatedTableStorage().
func (m *TableMapping) RequiresDedicatedTableStorage(d field.FieldStorageDefinitionInterface) bool {
	return !d.HasCustomStorage() && !m.AllowsSharedTableStorage(d)
}

// DedicatedTableNames is getDedicatedTableNames().
func (m *TableMapping) DedicatedTableNames() []string {
	var out []string
	for _, t := range m.tables {
		for _, name := range m.fieldNames[t] {
			if d := m.definition(name); d != nil && m.RequiresDedicatedTableStorage(d) {
				out = append(out, t)
				break
			}
		}
	}
	return out
}

// FieldTableName is getFieldTableName(): the table that stores the field (the data table
// for shared fields, as every shared field is a data table column on the uniform layout,
// except uuid and the revision metadata).
func (m *TableMapping) FieldTableName(fieldName string) (string, error) {
	if d := m.definition(fieldName); d != nil && m.RequiresDedicatedTableStorage(d) {
		return m.DedicatedDataTableName(d, false), nil
	}
	// Drupal's order: the data table wins over the base table.
	for _, t := range nonEmpty(m.dataTable, m.baseTable, m.revisionDataTable, m.revisionTable) {
		if slices.Contains(m.fieldNames[t], fieldName) {
			return t, nil
		}
	}
	for _, t := range m.tables {
		if slices.Contains(m.fieldNames[t], fieldName) {
			return t, nil
		}
	}
	return "", storageError("Table information not available for the '%s' field.", fieldName)
}

// AllFieldTableNames is getAllFieldTableNames().
func (m *TableMapping) AllFieldTableNames(fieldName string) []string {
	var out []string
	for _, t := range m.tables {
		if slices.Contains(m.fieldNames[t], fieldName) {
			out = append(out, t)
		}
	}
	return out
}

// DedicatedDataTableName is getDedicatedDataTableName().
func (m *TableMapping) DedicatedDataTableName(d field.FieldStorageDefinitionInterface, deleted bool) string {
	if deleted {
		// When a field is a deleted, the table is renamed to
		// {field_deleted_data_FIELD_STORAGE_DEFINITION_HASH}.
		return m.prefix + "field_deleted_data_" + sha256Hex(d.UniqueStorageIdentifier())[:10]
	}
	return m.generateFieldTableName(d, false)
}

// DedicatedRevisionTableName is getDedicatedRevisionTableName().
func (m *TableMapping) DedicatedRevisionTableName(d field.FieldStorageDefinitionInterface, deleted bool) string {
	if deleted {
		return m.prefix + "field_deleted_revision_" + sha256Hex(d.UniqueStorageIdentifier())[:10]
	}
	return m.generateFieldTableName(d, true)
}

// generateFieldTableName is generateFieldTableName() under decision 10: {t}__{field} and
// {t}_revision__{field}; a name over the dialect limit becomes
// {t}__{field[:n]}_{sha1(unique storage id)[:8]}. Drupal hashes names over 48 characters
// instead.
func (m *TableMapping) generateFieldTableName(d field.FieldStorageDefinitionInterface, revision bool) string {
	separator := "__"
	if revision {
		separator = "_revision__"
	}
	head := m.prefix + d.TargetEntityTypeID() + separator
	name := head + d.Name()
	if len(name) <= m.maxLength {
		return name
	}
	sum := sha1.Sum([]byte(d.UniqueStorageIdentifier()))
	hash := hex.EncodeToString(sum[:])[:8]
	n := m.maxLength - len(head) - 1 - len(hash)
	if n < 1 {
		head = head[:max(0, m.maxLength-len(hash)-1-1)]
		n = 1
	}
	return head + d.Name()[:min(n, len(d.Name()))] + "_" + hash
}

// LongTableNames returns logical name => table for the field tables whose names were
// shortened (the gopal_schema record).
func (m *TableMapping) LongTableNames() map[string]string {
	out := map[string]string{}
	for _, k := range m.definitions.Keys() {
		d := m.definition(phparray.ScalarString(k))
		if d == nil || !m.RequiresDedicatedTableStorage(d) {
			continue
		}
		for _, rev := range []bool{false, true} {
			sep := "__"
			if rev {
				sep = "_revision__"
			}
			logical := m.prefix + d.TargetEntityTypeID() + sep + d.Name()
			if actual := m.generateFieldTableName(d, rev); actual != logical {
				out[logical] = actual
			}
		}
	}
	return out
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func or(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func nonEmpty(values ...string) []string {
	var out []string
	for _, v := range values {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

func unique(values []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// diff is array_values(array_diff($a, ...$others)).
func diff(a []string, others ...[]string) []string {
	var out []string
	for _, v := range a {
		skip := false
		for _, o := range others {
			if slices.Contains(o, v) {
				skip = true
				break
			}
		}
		if !skip {
			out = append(out, v)
		}
	}
	return out
}
