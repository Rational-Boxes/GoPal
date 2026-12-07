package sql

import (
	"context"
	"slices"
	"strconv"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// Service IDs the storage handler reads from entity.Services.Extra.
const (
	ServiceDatabase               = "database"
	ServiceEntityFieldManager     = "entity_field.manager"
	ServiceCacheEntity            = "cache.entity"
	ServiceMemoryCache            = "entity.memory_cache"
	ServiceBundleInfo             = "entity_type.bundle.info"
	ServiceKeyValue               = "keyvalue"
	ServiceDeletedFieldsRepo      = "entity.field.deleted_fields_repository"
	ServiceLastInstalledSchemaRep = "entity.last_installed_schema.repository"
)

func init() {
	entity.RegisterClass(entity.Class{
		Name:   entity.ClassSqlContentEntityStorage,
		Parent: entity.ClassContentEntityStorageBase,
		Handler: func(s *entity.Services, et entity.EntityTypeInterface) (any, error) {
			return CreateInstance(s, et)
		},
	})
}

// Storage is Drupal\Core\Entity\Sql\SqlContentEntityStorage on the uniform layout.
type Storage struct {
	entity.ContentEntityStorageBase

	conn        *db.Connection
	definitions *phparray.Array
	mapping     *TableMapping
	schema      *StorageSchema
	installed   kv.Store
	deleted     *DeletedFieldsRepository

	baseTable, dataTable, revisionTable, revisionDataTable string
	idKey, revisionKey, langcodeKey, uuidKey               string
	temporary                                              bool
}

var _ entity.ContentStorageImplementation = (*Storage)(nil)

// Deps are the constructor arguments of the storage.
type Deps struct {
	Connection         *db.Connection
	EntityFieldManager entity.ContentFieldManager
	Cache              cache.Backend
	MemoryCache        entity.MemoryCacheInterface
	BundleInfo         entity.EntityTypeBundleInfoInterface
	// KeyValue gives the installed storage schema collection (nil: the database).
	KeyValue kv.Factory
	Deleted  *DeletedFieldsRepository
	Services *entity.Services
}

// CreateInstance is createInstance(): the dependencies come from the services.
func CreateInstance(s *entity.Services, et entity.EntityTypeInterface) (*Storage, error) {
	d := Deps{Services: s}
	d.Connection, _ = s.Service(ServiceDatabase).(*db.Connection)
	if d.Connection == nil {
		return nil, entity.Errorf(entity.ErrLogic, "the %s storage needs the database service", et.ID())
	}
	d.EntityFieldManager, _ = s.Service(ServiceEntityFieldManager).(entity.ContentFieldManager)
	d.Cache, _ = s.Service(ServiceCacheEntity).(cache.Backend)
	d.MemoryCache, _ = s.Service(ServiceMemoryCache).(entity.MemoryCacheInterface)
	d.BundleInfo, _ = s.Service(ServiceBundleInfo).(entity.EntityTypeBundleInfoInterface)
	d.KeyValue, _ = s.Service(ServiceKeyValue).(kv.Factory)
	d.Deleted, _ = s.Service(ServiceDeletedFieldsRepo).(*DeletedFieldsRepository)
	return New(context.Background(), et, d)
}

// New is SqlContentEntityStorage::__construct().
func New(ctx context.Context, et entity.EntityTypeInterface, d Deps) (*Storage, error) {
	s := &Storage{conn: d.Connection}
	s.InitContentStorage(s, et, entity.ContentStorageDeps{
		EntityFieldManager: d.EntityFieldManager,
		Cache:              d.Cache,
		MemoryCache:        d.MemoryCache,
		BundleInfo:         d.BundleInfo,
		Services:           d.Services,
	})
	factory := d.KeyValue
	if factory == nil {
		factory = kv.DatabaseFactory{Conn: d.Connection}
	}
	s.installed = factory.Get(InstalledStorageSchemaCollection)
	s.deleted = d.Deleted
	if s.deleted == nil {
		var ftm field.FieldTypePluginManagerInterface
		if d.Services != nil {
			ftm, _ = d.Services.Service("plugin.manager.field.field_type").(field.FieldTypePluginManagerInterface)
		}
		s.deleted = &DeletedFieldsRepository{Store: factory.Get("state"), FieldTypeManager: ftm}
	}
	defs := phparray.New()
	if d.EntityFieldManager != nil {
		var err error
		if defs, err = d.EntityFieldManager.ActiveFieldStorageDefinitions(ctx, et.ID()); err != nil {
			return nil, err
		}
	}
	s.definitions = defs
	s.initTableLayout()
	return s, nil
}

// initTableLayout is initTableLayout().
func (s *Storage) initTableLayout() {
	et := s.EntityType()
	s.idKey = et.Key("id")
	s.revisionKey = et.Key("revision")
	s.langcodeKey = et.Key("langcode")
	s.uuidKey = et.Key("uuid")
	s.mapping = nil
	m := s.TableMapping()
	s.baseTable, s.dataTable = m.BaseTable(), m.DataTable()
	s.revisionTable, s.revisionDataTable = m.RevisionTable(), m.RevisionDataTable()
	s.schema = nil
}

// Connection is the storage's database.
func (s *Storage) Connection() *db.Connection { return s.conn }

// BaseTable is getBaseTable().
func (s *Storage) BaseTable() string { return s.baseTable }

// DataTable is getDataTable(): always set on the uniform layout.
func (s *Storage) DataTable() string { return s.dataTable }

// RevisionTable is getRevisionTable().
func (s *Storage) RevisionTable() string { return s.revisionTable }

// RevisionDataTable is getRevisionDataTable().
func (s *Storage) RevisionDataTable() string { return s.revisionDataTable }

// FieldStorageDefinitions is $fieldStorageDefinitions.
func (s *Storage) FieldStorageDefinitions() *phparray.Array { return s.definitions }

// SetEntityType is setEntityType().
func (s *Storage) SetEntityType(et entity.EntityTypeInterface) error {
	if s.EntityType().ID() != et.ID() {
		return entity.Errorf(entity.ErrEntityStorage, "Unsupported entity type %s", et.ID())
	}
	s.SetEntityTypeDefinition(et)
	s.initTableLayout()
	return nil
}

// SetFieldStorageDefinitions is setFieldStorageDefinitions().
func (s *Storage) SetFieldStorageDefinitions(defs *phparray.Array) {
	s.definitions = defs
	s.mapping = nil
	s.schema = nil
}

// SetTemporary is setTemporary().
func (s *Storage) SetTemporary(temporary bool) { s.temporary = temporary }

// TableMapping is getTableMapping(): extra definitions give a mapping that includes them.
func (s *Storage) TableMapping(extra ...field.FieldStorageDefinitionInterface) *TableMapping {
	if len(extra) == 0 {
		if s.mapping == nil {
			s.mapping = NewTableMapping(s.EntityType(), s.definitions)
		}
		return s.mapping
	}
	defs := s.definitions.Copy()
	for _, d := range extra {
		defs.Set(d.Name(), d)
	}
	return NewTableMapping(s.EntityType(), defs)
}

// StorageSchema is getStorageSchema().
func (s *Storage) StorageSchema() *StorageSchema {
	if s.schema == nil {
		s.schema = NewStorageSchema(s.EntityType(), s.conn, s.definitions, s.installed, s.deleted, s.CountFieldData)
	}
	return s.schema
}

// QueryServiceName is getQueryServiceName().
func (s *Storage) QueryServiceName() string { return "entity.query.sql" }

// Has is has().
func (s *Storage) Has(_ context.Context, _ any, e entity.EntityInterface) (bool, error) {
	return !e.IsNew(), nil
}

func (s *Storage) def(name string) field.FieldStorageDefinitionInterface {
	d, _ := s.definitions.Value(name).(field.FieldStorageDefinitionInterface)
	return d
}

// DoLoadMultiple is doLoadMultiple().
func (s *Storage) DoLoadMultiple(ctx context.Context, ids []any) ([]entity.EntityInterface, error) {
	var fromCache []entity.EntityInterface
	if ids != nil {
		var err error
		rest := slices.Clone(ids)
		if fromCache, err = s.FromPersistentCache(ctx, &rest); err != nil {
			return nil, err
		}
		ids = rest
		if len(ids) == 0 && len(fromCache) > 0 {
			return fromCache, nil
		}
	}
	fromStorage, err := s.fromStorage(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(fromStorage) > 0 {
		if err := s.InvokeStorageLoadHook(ctx, fromStorage); err != nil {
			return nil, err
		}
		if err := s.SetPersistentCache(ctx, fromStorage); err != nil {
			return nil, err
		}
	}
	return append(fromCache, fromStorage...), nil
}

// fromStorage is getFromStorage().
func (s *Storage) fromStorage(ctx context.Context, ids []any) ([]entity.EntityInterface, error) {
	if ids != nil {
		ids = s.CleanIDs(ids, "id")
		if len(ids) == 0 {
			return nil, nil
		}
	}
	q := s.buildQuery(ids, nil)
	records, err := s.fetchRecords(ctx, q, s.idKey)
	if err != nil {
		return nil, err
	}
	return s.mapFromStorageRecords(ctx, records, false)
}

type record struct {
	key    any
	values *phparray.Array
}

func (s *Storage) fetchRecords(ctx context.Context, q *db.Select, key string) ([]record, error) {
	st, err := q.Execute(ctx)
	if err != nil {
		return nil, err
	}
	mode := db.FetchAssociative
	rows, err := st.FetchAll(&mode, 0, nil)
	if err != nil {
		return nil, err
	}
	var out []record
	seen := map[string]bool{}
	for _, r := range rows {
		a, _ := r.(*phparray.Array)
		if a == nil {
			continue
		}
		k := phparray.ScalarString(a.Value(key))
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, record{key: a.Value(key), values: a})
	}
	return out, nil
}

// DoLoadMultipleRevisionsFieldItems is doLoadMultipleRevisionsFieldItems().
func (s *Storage) DoLoadMultipleRevisionsFieldItems(ctx context.Context, revisionIDs []any) ([]entity.EntityInterface, error) {
	revisionIDs = s.CleanIDs(revisionIDs, "revision")
	if len(revisionIDs) == 0 || s.revisionTable == "" {
		return nil, nil
	}
	records, err := s.fetchRecords(ctx, s.buildQuery(nil, revisionIDs), s.revisionKey)
	if err != nil {
		return nil, err
	}
	return s.mapFromStorageRecords(ctx, records, true)
}

// buildQuery is buildQuery(): the base table, joined to the revision table (the default
// revision, or the given revisions).
func (s *Storage) buildQuery(ids, revisionIDs []any) *db.Select {
	q := s.conn.Select(s.baseTable, "base", nil)
	q.AddTag(s.EntityTypeID() + "_load_multiple")
	m := s.TableMapping()
	switch {
	case revisionIDs != nil:
		q.Join(s.revisionTable, "revision", "[revision].["+s.idKey+"] = [base].["+s.idKey+"] AND [revision].["+s.revisionKey+"] IN (:revisionIds[])",
			phparray.Of(":revisionIds[]", phparray.List(revisionIDs...)))
	case s.revisionTable != "":
		q.Join(s.revisionTable, "revision", "[revision].["+s.revisionKey+"] = [base].["+s.revisionKey+"]", nil)
	}
	entityFields := s.fieldColumns(m, s.baseTable)
	if s.revisionTable != "" {
		var revisionFields []string
		for _, c := range s.fieldColumns(m, s.revisionTable) {
			if c != s.idKey {
				revisionFields = append(revisionFields, c)
			}
		}
		entityFields = diff(entityFields, revisionFields)
		q.AddFields("revision", revisionFields...)
		q.AddExpression("CASE [base].["+s.revisionKey+"] WHEN [revision].["+s.revisionKey+"] THEN 1 ELSE 0 END", "isDefaultRevision", nil)
	}
	q.AddFields("base", entityFields...)
	if len(ids) > 0 {
		_, _ = q.Condition("base."+s.idKey, phparray.List(ids...), "IN")
	}
	return q
}

// fieldColumns are the field columns of a table (getAllColumns() without the uniform
// layout's extra columns).
func (s *Storage) fieldColumns(m *TableMapping, table string) []string {
	var out []string
	for _, name := range m.FieldNames(table) {
		cols, err := m.ColumnNames(name)
		if err != nil {
			continue
		}
		for _, c := range cols.Values() {
			out = append(out, phparray.ScalarString(c))
		}
	}
	return unique(out)
}

func (s *Storage) columnValue(d field.FieldStorageDefinitionInterface, property string, v any) any {
	cols, err := d.Columns()
	if err != nil {
		return v
	}
	attrs, _ := cols.Value(property).(*phparray.Array)
	if attrs != nil && phparray.ToBool(attrs.Value("serialize")) && v != nil {
		decoded, err := serialization.ValueDecode([]byte(phparray.ScalarString(v)))
		if err == nil {
			return decoded
		}
	}
	return v
}

func setLang(values *phparray.Array, fieldName, langcode string, v any) {
	byLang, ok := values.Value(fieldName).(*phparray.Array)
	if !ok {
		byLang = phparray.New()
		values.Set(fieldName, byLang)
	}
	byLang.Set(langcode, v)
}

func getLang(values *phparray.Array, fieldName, langcode string) any {
	if byLang, ok := values.Value(fieldName).(*phparray.Array); ok {
		return byLang.Value(langcode)
	}
	return nil
}

// mapFromStorageRecords is mapFromStorageRecords().
func (s *Storage) mapFromStorageRecords(ctx context.Context, records []record, fromRevision bool) ([]entity.EntityInterface, error) {
	if len(records) == 0 {
		return nil, nil
	}
	m := s.TableMapping()
	fieldNames := m.FieldNames(s.baseTable)
	if s.revisionTable != "" {
		fieldNames = unique(append(fieldNames, m.FieldNames(s.revisionTable)...))
	}
	values := make([]*phparray.Array, len(records))
	index := map[string]int{}
	for i, r := range records {
		v := phparray.New()
		rec := r.values.Copy()
		for _, name := range fieldNames {
			d := s.def(name)
			if d == nil {
				continue
			}
			cols, err := m.ColumnNames(name)
			if err != nil {
				return nil, err
			}
			if cols.Len() > 1 {
				item := phparray.New()
				for prop, col := range cols.All() {
					c := phparray.ScalarString(col)
					if rec.Has(c) {
						item.Set(prop, s.columnValue(d, phparray.ScalarString(prop), rec.Value(c)))
						rec.Delete(c)
					}
				}
				setLang(v, name, language.LangcodeDefault, item)
			} else if cols.Len() == 1 {
				prop := phparray.ScalarString(cols.Keys()[0])
				c := phparray.ScalarString(cols.Values()[0])
				if rec.Has(c) {
					setLang(v, name, language.LangcodeDefault, s.columnValue(d, prop, rec.Value(c)))
					rec.Delete(c)
				}
			}
		}
		for k, val := range rec.All() {
			setLang(v, phparray.ScalarString(k), language.LangcodeDefault, val)
		}
		values[i] = v
		index[phparray.ScalarString(r.key)] = i
	}
	translations := make([]map[string]bool, len(records))
	for i := range translations {
		translations[i] = map[string]bool{}
	}
	if err := s.loadFromSharedTables(ctx, records, values, translations, index, fromRevision); err != nil {
		return nil, err
	}
	if err := s.loadFromDedicatedTables(ctx, values, translations, fromRevision); err != nil {
		return nil, err
	}
	bundleKey := s.BundleKey()
	var out []entity.EntityInterface
	for i, v := range values {
		bundle := ""
		if bundleKey != "" {
			bundle = phparray.ScalarString(getLang(v, bundleKey, language.LangcodeDefault))
		}
		class, err := s.EntityClass(bundle)
		if err != nil {
			return nil, err
		}
		var langs []string
		for _, l := range translationOrder(translations[i]) {
			langs = append(langs, l)
		}
		e, err := entity.NewContentEntity(class, v, s.EntityTypeID(), bundle, langs, s.Services())
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// translationOrder returns the translation langcodes, the default translation first and
// the others in the order the rows came (kept by insertion in a slice).
func translationOrder(t map[string]bool) []string {
	var out []string
	if t[language.LangcodeDefault] {
		out = append(out, language.LangcodeDefault)
	}
	keys := make([]string, 0, len(t))
	for k := range t {
		if k != language.LangcodeDefault {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	return append(out, keys...)
}

// loadFromSharedTables is loadFromSharedTables(): the data table rows (one per
// translation); for revisions the revision data table rows, with the non-revisionable
// columns from the data table.
func (s *Storage) loadFromSharedTables(ctx context.Context, records []record, values []*phparray.Array, translations []map[string]bool, index map[string]int, fromRevision bool) error {
	m := s.TableMapping()
	recordKey := s.idKey
	if fromRevision {
		recordKey = s.revisionKey
	}
	table, alias := s.dataTable, "data"
	if s.revisionDataTable != "" {
		table, alias = s.revisionDataTable, "revision"
	}
	keys := make([]any, len(records))
	for i, r := range records {
		keys[i] = r.key
	}
	q := s.conn.Select(table, alias, nil)
	q.AddFields(alias)
	lc, dlc := m.LangcodeColumn(), m.DefaultLangcodeColumn()
	var allFields []string
	if s.revisionDataTable != "" {
		baseFields := diff(m.FieldNames(s.baseTable), []string{s.langcodeKey})
		revisioned := diff(m.FieldNames(s.revisionDataTable), baseFields)
		dataFields := diff(m.FieldNames(s.dataTable), revisioned, baseFields)
		allFields = revisioned
		if len(dataFields) > 0 {
			allFields = append(slices.Clone(revisioned), dataFields...)
			q.LeftJoin(s.dataTable, "data", "([revision].["+s.idKey+"] = [data].["+s.idKey+"] AND [revision].["+lc+"] = [data].["+lc+"])", nil)
			var cols []string
			for _, f := range dataFields {
				c, err := m.ColumnNames(f)
				if err != nil {
					return err
				}
				cols = append(cols, stringsOf(c)...)
			}
			q.AddFields("data", cols...)
		}
		var revisionIDs []any
		for _, v := range values {
			revisionIDs = append(revisionIDs, getLang(v, s.revisionKey, language.LangcodeDefault))
		}
		if _, err := q.Condition("revision."+s.revisionKey, phparray.List(revisionIDs...), "IN"); err != nil {
			return err
		}
		if !fromRevision {
			if _, err := q.Condition("revision."+s.idKey, phparray.List(keys...), "IN"); err != nil {
				return err
			}
		}
	} else {
		allFields = m.FieldNames(s.dataTable)
		if _, err := q.Condition(alias+"."+recordKey, phparray.List(keys...), "IN"); err != nil {
			return err
		}
	}
	q.OrderBy(alias+"."+recordKey, "ASC")
	st, err := q.Execute(ctx)
	if err != nil {
		return err
	}
	mode := db.FetchAssociative
	rows, err := st.FetchAll(&mode, 0, nil)
	if err != nil {
		return err
	}
	for _, r := range rows {
		row, _ := r.(*phparray.Array)
		if row == nil {
			continue
		}
		i, ok := index[phparray.ScalarString(row.Value(recordKey))]
		if !ok {
			continue
		}
		langcode := phparray.ScalarString(row.Value(lc))
		if phparray.ToBool(row.Value(dlc)) {
			langcode = language.LangcodeDefault
		}
		translations[i][langcode] = true
		for _, name := range allFields {
			d := s.def(name)
			if d == nil {
				continue
			}
			cols, err := m.ColumnNames(name)
			if err != nil {
				return err
			}
			if cols.Len() == 1 {
				prop := phparray.ScalarString(cols.Keys()[0])
				setLang(values[i], name, langcode, s.columnValue(d, prop, row.Value(phparray.ScalarString(cols.Values()[0]))))
			} else {
				item := phparray.New()
				for prop, col := range cols.All() {
					item.Set(prop, s.columnValue(d, phparray.ScalarString(prop), row.Value(phparray.ScalarString(col))))
				}
				setLang(values[i], name, langcode, item)
			}
		}
	}
	return nil
}

// loadFromDedicatedTables is loadFromDedicatedTables(): the values of the fields in
// dedicated tables, by delta.
func (s *Storage) loadFromDedicatedTables(ctx context.Context, values []*phparray.Array, translations []map[string]bool, fromRevision bool) error {
	if len(values) == 0 {
		return nil
	}
	m := s.TableMapping()
	bundleKey := s.BundleKey()
	var bundles []string
	byKey := map[string]int{}
	defaultLangcodes := map[int]string{}
	var ids []any
	for i, v := range values {
		bundle := s.EntityTypeID()
		if bundleKey != "" {
			bundle = phparray.ScalarString(getLang(v, bundleKey, language.LangcodeDefault))
		}
		if !slices.Contains(bundles, bundle) {
			bundles = append(bundles, bundle)
		}
		key := getLang(v, s.idKey, language.LangcodeDefault)
		if fromRevision {
			key = getLang(v, s.revisionKey, language.LangcodeDefault)
		}
		ids = append(ids, key)
		byKey[phparray.ScalarString(key)] = i
		if s.langcodeKey != "" {
			if l := getLang(v, s.langcodeKey, language.LangcodeDefault); l != nil {
				defaultLangcodes[i] = phparray.ScalarString(l)
			}
		}
	}
	// Collect the dedicated fields of the bundles.
	definitions := map[string]*phparray.Array{}
	var names []string
	storages := map[string]field.FieldStorageDefinitionInterface{}
	for _, bundle := range bundles {
		var defs *phparray.Array
		if fm := s.EntityFieldManager(); fm != nil {
			var err error
			if defs, err = fm.FieldDefinitions(ctx, s.EntityTypeID(), bundle); err != nil {
				return err
			}
		}
		if defs == nil {
			defs = phparray.New()
		}
		definitions[bundle] = defs
		for name, dv := range defs.All() {
			fd, ok := dv.(field.FieldDefinitionInterface)
			if !ok {
				continue
			}
			sd := fd.FieldStorageDefinition()
			n := phparray.ScalarString(name)
			if sd != nil && m.RequiresDedicatedTableStorage(sd) {
				if _, ok := storages[n]; !ok {
					names = append(names, n)
				}
				storages[n] = sd
			}
		}
	}
	tm := s.TableMapping(func() []field.FieldStorageDefinitionInterface {
		var out []field.FieldStorageDefinitionInterface
		for _, n := range names {
			if s.def(n) == nil {
				out = append(out, storages[n])
			}
		}
		return out
	}()...)
	for _, name := range names {
		sd := storages[name]
		table := tm.DedicatedDataTableName(sd, false)
		if fromRevision {
			table = tm.DedicatedRevisionTableName(sd, false)
		}
		q := s.conn.Select(table, "t", nil)
		q.AddFields("t")
		keyCol := "entity_id"
		if fromRevision {
			keyCol = "revision_id"
		}
		if _, err := q.Condition(keyCol, phparray.List(ids...), "IN"); err != nil {
			return err
		}
		if _, err := q.Condition("deleted", int64(0), "="); err != nil {
			return err
		}
		q.OrderBy("delta", "ASC")
		st, err := q.Execute(ctx)
		if err != nil {
			return err
		}
		mode := db.FetchAssociative
		rows, err := st.FetchAll(&mode, 0, nil)
		if err != nil {
			return err
		}
		cols, err := sd.Columns()
		if err != nil {
			return err
		}
		for _, r := range rows {
			row, _ := r.(*phparray.Array)
			if row == nil {
				continue
			}
			i, ok := byKey[phparray.ScalarString(row.Value(keyCol))]
			if !ok {
				continue
			}
			bundle := phparray.ScalarString(row.Value("bundle"))
			rowLang := phparray.ScalarString(row.Value("langcode"))
			langcode := language.LangcodeDefault
			if d, ok := defaultLangcodes[i]; ok && rowLang != d {
				langcode = rowLang
			} else if !ok && s.langcodeKey == "" && rowLang != language.LangcodeNotSpecified {
				langcode = rowLang
			}
			list, _ := getLang(values[i], name, langcode).(*phparray.Array)
			if list == nil || !list.IsList() {
				list = phparray.New()
				setLang(values[i], name, langcode, list)
			}
			// Ensure that records for non-translatable fields having invalid languages
			// are skipped, and for languages the entity has no translation in.
			translatable := false
			if fd, ok := definitions[bundle].Value(name).(field.FieldDefinitionInterface); ok {
				translatable = fd.IsTranslatable()
			}
			if langcode != language.LangcodeDefault && (!translatable || !translations[i][langcode]) {
				continue
			}
			if sd.Cardinality() != field.CardinalityUnlimited && list.Len() >= sd.Cardinality() {
				continue
			}
			item := phparray.New()
			for col := range cols.All() {
				c := phparray.ScalarString(col)
				cn, err := tm.FieldColumnName(sd, c)
				if err != nil {
					return err
				}
				item.Set(c, s.columnValue(sd, c, row.Value(cn)))
			}
			list.Append(item)
		}
	}
	return nil
}

// DoSaveFieldItems is doSaveFieldItems().
func (s *Storage) DoSaveFieldItems(ctx context.Context, e entity.ContentEntityInterface, names []string) error {
	c := e.ContentEntity()
	fullSave := len(names) == 0
	update := !fullSave || !e.IsNew()
	sharedFields := fullSave
	var dedicated []string
	m := s.TableMapping()
	if !fullSave {
		for _, n := range names {
			d := s.def(n)
			if d == nil {
				continue
			}
			if m.AllowsSharedTableStorage(d) {
				sharedFields = true
			} else if m.RequiresDedicatedTableStorage(d) {
				dedicated = append(dedicated, n)
			}
		}
	}
	untranslated, err := c.Untranslated()
	if err != nil {
		return err
	}
	if sharedFields {
		rec, err := s.mapToStorageRecord(untranslated, s.baseTable)
		if err != nil {
			return err
		}
		if update {
			defaultRevision := c.IsDefaultRevision()
			if defaultRevision {
				id := rec.Value(s.idKey)
				rec.Delete(s.idKey)
				if rec.Len() > 0 {
					u, err := s.conn.Update(s.baseTable, nil).Fields(rec).AddCondition(s.idKey, id, "=")
					if err != nil {
						return err
					}
					if _, err := u.Execute(ctx); err != nil {
						return err
					}
				}
			}
			if s.revisionTable != "" {
				if fullSave {
					rid, err := s.saveRevision(ctx, e)
					if err != nil {
						return err
					}
					if _, err := c.Set(s.revisionKey, rid, true); err != nil {
						return err
					}
				} else {
					rrec, err := s.mapToStorageRecord(untranslated, s.revisionTable)
					if err != nil {
						return err
					}
					rrec.Delete(s.revisionKey)
					if err := c.PreSaveRevision(ctx, s, rrec); err != nil {
						return err
					}
					u, err := s.conn.Update(s.revisionTable, nil).Fields(rrec).AddCondition(s.revisionKey, c.RevisionID(), "=")
					if err != nil {
						return err
					}
					if _, err := u.Execute(ctx); err != nil {
						return err
					}
				}
			}
			if defaultRevision {
				if err := s.saveToSharedTables(ctx, e, s.dataTable, nil); err != nil {
					return err
				}
			}
			if s.revisionDataTable != "" {
				nr := fullSave && c.IsNewRevision()
				if err := s.saveToSharedTables(ctx, e, s.revisionDataTable, &nr); err != nil {
					return err
				}
			}
		} else {
			insertID, err := s.conn.Insert(s.baseTable, nil).Fields(rec, nil).Execute(ctx)
			if err != nil {
				return err
			}
			if !rec.Has(s.idKey) {
				rec.Set(s.idKey, phpString(insertID))
			}
			if _, err := c.Set(s.idKey, rec.Value(s.idKey), true); err != nil {
				return err
			}
			if s.revisionTable != "" {
				if _, err := s.saveRevision(ctx, e); err != nil {
					return err
				}
			}
			if err := s.saveToSharedTables(ctx, e, s.dataTable, nil); err != nil {
				return err
			}
			if s.revisionDataTable != "" {
				if err := s.saveToSharedTables(ctx, e, s.revisionDataTable, nil); err != nil {
					return err
				}
			}
		}
	}
	if fullSave || len(dedicated) > 0 {
		return s.saveToDedicatedTables(ctx, e, update, dedicated)
	}
	return nil
}

// saveToSharedTables is saveToSharedTables(): one row per translation.
func (s *Storage) saveToSharedTables(ctx context.Context, e entity.ContentEntityInterface, table string, newRevision *bool) error {
	c := e.ContentEntity()
	nr := c.IsNewRevision()
	if newRevision != nil {
		nr = *newRevision
	}
	revision := table != s.dataTable
	if !revision || !nr {
		key, value := s.idKey, e.ID()
		if revision {
			key, value = s.revisionKey, c.RevisionID()
		}
		d, err := s.conn.Delete(table, nil).AddCondition(key, value, "=")
		if err != nil {
			return err
		}
		if _, err := d.Execute(ctx); err != nil {
			return err
		}
	}
	var fields []any
	q := s.conn.Insert(table, nil)
	for _, langcode := range c.TranslationLangcodes(true) {
		translation, err := c.Translation(langcode)
		if err != nil {
			return err
		}
		rec, err := s.mapToStorageRecord(translation, table)
		if err != nil {
			return err
		}
		if fields == nil {
			for _, k := range rec.Keys() {
				fields = append(fields, k)
			}
			q.Fields(phparray.List(fields...), nil)
		}
		vals := phparray.New()
		for _, f := range fields {
			vals.Append(rec.Value(phparray.ScalarString(f)))
		}
		q.Values(vals)
	}
	if fields == nil {
		return nil
	}
	_, err := q.Execute(ctx)
	return err
}

// mapToStorageRecord is mapToStorageRecord(): column => value of a table for a
// translation. The uniform layout's extra columns get the translation's langcode and the
// default translation flag.
func (s *Storage) mapToStorageRecord(e entity.ContentEntityInterface, table string) (*phparray.Array, error) {
	rec := phparray.New()
	m := s.TableMapping()
	c := e.ContentEntity()
	for _, name := range m.FieldNames(table) {
		d := s.def(name)
		if d == nil {
			return nil, entity.Errorf(entity.ErrEntityStorage, "Table mapping contains invalid field %s.", name)
		}
		cols, err := m.ColumnNames(name)
		if err != nil {
			return nil, err
		}
		schema, err := d.Schema()
		if err != nil {
			return nil, err
		}
		schemaCols := arrayOf(schema, "columns")
		items, err := c.Get(name)
		if err != nil {
			return nil, err
		}
		for prop, col := range cols.All() {
			p, colName := phparray.ScalarString(prop), phparray.ScalarString(col)
			var value any
			if d.MainPropertyName() == "" && cols.Len() == 1 {
				if items != nil {
					if first, _ := items.First(); first != nil {
						value = first.Value()
					}
				}
				if value == nil {
					value = phparray.New()
				}
			} else if items != nil {
				value = items.Property(p)
			}
			info := arrayOf(schemaCols, p)
			if phparray.ToBool(info.Value("serialize")) {
				encoded, err := serialization.ValueEncode(value)
				if err != nil {
					return nil, err
				}
				value = string(encoded)
			}
			value = CastValue(info, value)
			emptySerial := !phparray.ToBool(value) && s.isColumnSerial(table, colName)
			userZero := s.EntityTypeID() == "user" && value == int64(0)
			if !emptySerial || userZero {
				rec.Set(colName, value)
			}
		}
	}
	for _, extra := range m.ExtraColumns(table) {
		switch extra {
		case ExtraLangcode:
			rec.Set(extra, c.Language().ID())
		case ExtraDefaultLangcode:
			if c.IsDefaultTranslation() {
				rec.Set(extra, int64(1))
			} else {
				rec.Set(extra, int64(0))
			}
		}
	}
	return rec, nil
}

func (s *Storage) isColumnSerial(table, column string) bool {
	switch table {
	case s.baseTable:
		return column == s.idKey
	case s.revisionTable:
		return column == s.revisionKey
	}
	return false
}

// saveRevision is saveRevision(): the revision ID.
func (s *Storage) saveRevision(ctx context.Context, e entity.ContentEntityInterface) (any, error) {
	c := e.ContentEntity()
	untranslated, err := c.Untranslated()
	if err != nil {
		return nil, err
	}
	rec, err := s.mapToStorageRecord(untranslated, s.revisionTable)
	if err != nil {
		return nil, err
	}
	if err := c.PreSaveRevision(ctx, s, rec); err != nil {
		return nil, err
	}
	if c.IsNewRevision() {
		insertID, err := s.conn.Insert(s.revisionTable, nil).Fields(rec, nil).Execute(ctx)
		if err != nil {
			return nil, err
		}
		if !rec.Has(s.revisionKey) {
			rec.Set(s.revisionKey, phpString(insertID))
		}
		if c.IsDefaultRevision() {
			u, err := s.conn.Update(s.baseTable, nil).Fields(phparray.Of(s.revisionKey, rec.Value(s.revisionKey))).AddCondition(s.idKey, rec.Value(s.idKey), "=")
			if err != nil {
				return nil, err
			}
			if _, err := u.Execute(ctx); err != nil {
				return nil, err
			}
		}
		if _, err := c.Set(s.revisionKey, rec.Value(s.revisionKey), true); err != nil {
			return nil, err
		}
	} else {
		rec.Delete(s.revisionKey)
		u, err := s.conn.Update(s.revisionTable, nil).Fields(rec).AddCondition(s.revisionKey, c.RevisionID(), "=")
		if err != nil {
			return nil, err
		}
		if _, err := u.Execute(ctx); err != nil {
			return nil, err
		}
	}
	return c.RevisionID(), nil
}

// saveToDedicatedTables is saveToDedicatedTables(): for each changed field the rows are
// deleted, then inserted by delta.
func (s *Storage) saveToDedicatedTables(ctx context.Context, e entity.ContentEntityInterface, update bool, names []string) error {
	c := e.ContentEntity()
	vid := c.RevisionID()
	id := e.ID()
	bundle := e.Bundle()
	untranslated, err := c.Untranslated()
	if err != nil {
		return err
	}
	defaultLangcode := untranslated.ContentEntity().Language().ID()
	translationLangcodes := c.TranslationLangcodes(true)
	m := s.TableMapping()
	if vid == nil {
		vid = id
	}
	original, _ := e.Original().(entity.ContentEntityInterface)
	defs := e.FieldDefinitions()
	for name, dv := range defs.All() {
		n := phparray.ScalarString(name)
		if len(names) > 0 && !slices.Contains(names, n) {
			continue
		}
		fd, ok := dv.(field.FieldDefinitionInterface)
		if !ok {
			continue
		}
		sd := fd.FieldStorageDefinition()
		if sd == nil || !m.RequiresDedicatedTableStorage(sd) {
			continue
		}
		if !c.IsNewRevision() && original != nil && c.IsDefaultRevision() == original.ContentEntity().IsDefaultRevision() {
			changed, err := s.HasFieldValueChanged(fd, e, original)
			if err != nil {
				return err
			}
			if !changed {
				continue
			}
		}
		tm := m
		if s.def(n) == nil {
			tm = s.TableMapping(sd)
		}
		table := tm.DedicatedDataTableName(sd, false)
		revisionTable := tm.DedicatedRevisionTableName(sd, false)
		revisionable := s.EntityType().IsRevisionable()
		if update {
			if c.IsDefaultRevision() {
				d, err := s.conn.Delete(table, nil).AddCondition("entity_id", id, "=")
				if err != nil {
					return err
				}
				if _, err := d.Execute(ctx); err != nil {
					return err
				}
			}
			if revisionable {
				d, err := s.conn.Delete(revisionTable, nil).AddCondition("entity_id", id, "=")
				if err != nil {
					return err
				}
				if _, err := d.AddCondition("revision_id", vid, "="); err != nil {
					return err
				}
				if _, err := d.Execute(ctx); err != nil {
					return err
				}
			}
		}
		columns := []any{"entity_id", "revision_id", "bundle", "delta", "langcode"}
		cols, err := sd.Columns()
		if err != nil {
			return err
		}
		var props []string
		for col := range cols.All() {
			p := phparray.ScalarString(col)
			cn, err := tm.FieldColumnName(sd, p)
			if err != nil {
				return err
			}
			columns = append(columns, cn)
			props = append(props, p)
		}
		var rows []*phparray.Array
		langcodes := []string{defaultLangcode}
		if fd.IsTranslatable() {
			langcodes = translationLangcodes
		}
		for _, langcode := range langcodes {
			translation, err := c.Translation(langcode)
			if err != nil {
				return err
			}
			items, err := translation.Get(n)
			if err != nil {
				return err
			}
			if items == nil {
				continue
			}
			items.FilterEmptyItems()
			// The langcode column holds the real language, not LANGCODE_DEFAULT.
			rowLang := translation.ContentEntity().Language().ID()
			for delta := 0; delta < items.Count(); delta++ {
				item, err := items.Get(delta)
				if err != nil {
					return err
				}
				fi, _ := item.(field.FieldItemInterface)
				row := phparray.List(id, vid, bundle, int64(delta), rowLang)
				for _, p := range props {
					var value any
					if fi != nil {
						value = fi.Property(p)
					}
					info := arrayOf(cols, p)
					if phparray.ToBool(info.Value("serialize")) {
						encoded, err := serialization.ValueEncode(value)
						if err != nil {
							return err
						}
						value = string(encoded)
					}
					row.Append(CastValue(info, value))
				}
				rows = append(rows, row)
				if sd.Cardinality() != field.CardinalityUnlimited && delta+1 == sd.Cardinality() {
					break
				}
			}
		}
		if len(rows) == 0 {
			continue
		}
		insert := func(t string) error {
			q := s.conn.Insert(t, nil).Fields(phparray.List(columns...), nil)
			for _, r := range rows {
				q.Values(r)
			}
			_, err := q.Execute(ctx)
			return err
		}
		if c.IsDefaultRevision() {
			if err := insert(table); err != nil {
				return err
			}
		}
		if revisionable {
			if err := insert(revisionTable); err != nil {
				return err
			}
		}
	}
	return nil
}

// Save is save(): inside a transaction; a failure is an EntityStorageException.
func (s *Storage) Save(ctx context.Context, e entity.EntityInterface) (int, error) {
	var ret int
	err := s.conn.Tx(ctx, func(ctx context.Context) error {
		var err error
		ret, err = s.ContentEntityStorageBase.Save(ctx, e)
		return err
	})
	if err != nil {
		return 0, wrapStorage(err)
	}
	return ret, nil
}

// Delete is delete(): inside a transaction.
func (s *Storage) Delete(ctx context.Context, entities []entity.EntityInterface) error {
	if len(entities) == 0 {
		return nil
	}
	err := s.conn.Tx(ctx, func(ctx context.Context) error {
		return s.ContentEntityStorageBase.Delete(ctx, entities)
	})
	return wrapStorage(err)
}

// DeleteRevision is deleteRevision(), inside a transaction.
func (s *Storage) DeleteRevision(ctx context.Context, revisionID any) error {
	return wrapStorage(s.conn.Tx(ctx, func(ctx context.Context) error {
		return s.ContentEntityStorageBase.DeleteRevision(ctx, revisionID)
	}))
}

func wrapStorage(err error) error {
	if err == nil {
		return nil
	}
	var se interface{ Is(error) bool }
	if e, ok := err.(interface{ Is(error) bool }); ok {
		se = e
	}
	if se != nil && se.Is(entity.ErrEntityStorage) {
		return err
	}
	return entityStorageError(err, "%s", err.Error())
}

// Restore is restore(): the entity's rows are inserted as they are.
func (s *Storage) Restore(ctx context.Context, e entity.EntityInterface) error {
	ce := e.(entity.ContentEntityInterface)
	c := ce.ContentEntity()
	return wrapStorage(s.conn.Tx(ctx, func(ctx context.Context) error {
		untranslated, err := c.Untranslated()
		if err != nil {
			return err
		}
		if c.IsDefaultRevision() {
			rec, err := s.mapToStorageRecord(untranslated, s.baseTable)
			if err != nil {
				return err
			}
			if _, err := s.conn.Insert(s.baseTable, nil).Fields(rec, nil).Execute(ctx); err != nil {
				return err
			}
			if err := s.saveToSharedTables(ctx, ce, s.dataTable, nil); err != nil {
				return err
			}
		}
		if s.revisionTable != "" {
			rec, err := s.mapToStorageRecord(untranslated, s.revisionTable)
			if err != nil {
				return err
			}
			if _, err := s.conn.Insert(s.revisionTable, nil).Fields(rec, nil).Execute(ctx); err != nil {
				return err
			}
			if s.revisionDataTable != "" {
				if err := s.saveToSharedTables(ctx, ce, s.revisionDataTable, nil); err != nil {
					return err
				}
			}
		}
		return s.saveToDedicatedTables(ctx, ce, false, nil)
	}))
}

func (s *Storage) deleteIn(ctx context.Context, table, column string, ids []any) error {
	d, err := s.conn.Delete(table, nil).AddCondition(column, phparray.List(ids...), "IN")
	if err != nil {
		return err
	}
	_, err = d.Execute(ctx)
	return err
}

// DoDeleteFieldItems is doDeleteFieldItems().
func (s *Storage) DoDeleteFieldItems(ctx context.Context, entities []entity.EntityInterface) error {
	ids := make([]any, len(entities))
	for i, e := range entities {
		ids[i] = e.ID()
	}
	for _, t := range nonEmpty(s.baseTable, s.revisionTable, s.dataTable, s.revisionDataTable) {
		if err := s.deleteIn(ctx, t, s.idKey, ids); err != nil {
			return err
		}
	}
	m := s.TableMapping()
	for _, d := range s.definitionList() {
		if !m.RequiresDedicatedTableStorage(d) {
			continue
		}
		if err := s.deleteIn(ctx, m.DedicatedDataTableName(d, false), "entity_id", ids); err != nil {
			return err
		}
		if s.EntityType().IsRevisionable() {
			if err := s.deleteIn(ctx, m.DedicatedRevisionTableName(d, false), "entity_id", ids); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Storage) definitionList() []field.FieldStorageDefinitionInterface {
	var out []field.FieldStorageDefinitionInterface
	for _, v := range s.definitions.Values() {
		if d, ok := v.(field.FieldStorageDefinitionInterface); ok {
			out = append(out, d)
		}
	}
	return out
}

// DoDeleteRevisionFieldItems is doDeleteRevisionFieldItems().
func (s *Storage) DoDeleteRevisionFieldItems(ctx context.Context, revision entity.ContentEntityInterface) error {
	rid := revision.ContentEntity().RevisionID()
	for _, t := range nonEmpty(s.revisionTable, s.revisionDataTable) {
		d, err := s.conn.Delete(t, nil).AddCondition(s.revisionKey, rid, "=")
		if err != nil {
			return err
		}
		if _, err := d.Execute(ctx); err != nil {
			return err
		}
	}
	if rid == nil {
		return nil
	}
	m := s.TableMapping()
	for _, d := range s.definitionList() {
		if !m.RequiresDedicatedTableStorage(d) {
			continue
		}
		q, err := s.conn.Delete(m.DedicatedRevisionTableName(d, false), nil).AddCondition("entity_id", revision.ID(), "=")
		if err != nil {
			return err
		}
		if _, err := q.AddCondition("revision_id", rid, "="); err != nil {
			return err
		}
		if _, err := q.Execute(ctx); err != nil {
			return err
		}
	}
	return nil
}

// BuildPropertyQuery is buildPropertyQuery(): the default translation unless
// default_langcode is given (NULL: any translation).
func (s *Storage) BuildPropertyQuery(q entity.QueryInterface, values *phparray.Array) {
	values = values.Copy()
	key := s.EntityType().Key("default_langcode")
	if s.TableMapping().HasDefaultLangcodeExtra() {
		key = ""
	}
	if key != "" {
		if !values.Has(key) {
			values.Set(key, int64(1))
		} else if values.Value(key) == nil {
			values.Delete(key)
		}
	}
	s.ContentEntityStorageBase.BuildPropertyQuery(q, values)
}

// CountFieldData is countFieldData().
func (s *Storage) CountFieldData(ctx context.Context, d field.FieldStorageDefinitionInterface, asBool bool) (int64, error) {
	m := s.TableMapping(d)
	var q *db.Select
	switch {
	case m.RequiresDedicatedTableStorage(d):
		table := m.DedicatedDataTableName(d, d.IsDeleted())
		if s.EntityType().IsRevisionable() {
			table = m.DedicatedRevisionTableName(d, d.IsDeleted())
		}
		exists, err := s.conn.Schema().TableExists(ctx, table, true)
		if err != nil || !exists {
			return 0, err
		}
		q = s.conn.Select(table, "t", nil)
		if err := s.notNullAny(q, m, d); err != nil {
			return 0, err
		}
		if !asBool {
			q.AddFields("t", "entity_id").Distinct(true)
		}
	case m.AllowsSharedTableStorage(d):
		table, err := m.FieldTableName(d.Name())
		if err != nil {
			return 0, err
		}
		exists, err := s.conn.Schema().TableExists(ctx, table, true)
		if err != nil || !exists {
			return 0, err
		}
		if ok, err := s.conn.Schema().FieldExists(ctx, table, s.firstColumn(m, d)); err != nil || !ok {
			return 0, err
		}
		q = s.conn.Select(table, "t", nil)
		if err := s.notNullAny(q, m, d); err != nil {
			return 0, err
		}
		if !asBool {
			q.AddFields("t", s.idKey).Distinct(true)
		}
	default:
		return 0, nil
	}
	if asBool {
		q.SetRange(0, 1)
		q.AddExpression("1", "", nil)
	} else {
		q = q.CountQuery()
	}
	st, err := q.Execute(ctx)
	if err != nil {
		return 0, err
	}
	v, ok, err := st.FetchField(0)
	if err != nil || !ok {
		return 0, err
	}
	if asBool {
		if phparray.ToBool(v) {
			return 1, nil
		}
		return 0, nil
	}
	return phparray.ToInt(v), nil
}

func (s *Storage) firstColumn(m *TableMapping, d field.FieldStorageDefinitionInterface) string {
	cols, err := m.ColumnNames(d.Name())
	if err != nil || cols.Len() == 0 {
		return d.Name()
	}
	return phparray.ScalarString(cols.Values()[0])
}

func (s *Storage) notNullAny(q *db.Select, m *TableMapping, d field.FieldStorageDefinitionInterface) error {
	or := q.OrConditionGroup()
	cols, err := d.Columns()
	if err != nil {
		return err
	}
	for col := range cols.All() {
		cn, err := m.FieldColumnName(d, phparray.ScalarString(col))
		if err != nil {
			return err
		}
		or.IsNotNull(cn)
	}
	_, err = q.Condition(or, nil, "")
	return err
}

// OnFieldDefinitionDelete is onFieldDefinitionDelete(): the bundle's rows are marked
// deleted.
func (s *Storage) OnFieldDefinitionDelete(ctx context.Context, fd field.FieldDefinitionInterface) error {
	sd := fd.FieldStorageDefinition()
	m := s.TableMapping(sd)
	if !m.RequiresDedicatedTableStorage(sd) {
		return nil
	}
	tables := []string{m.DedicatedDataTableName(sd, false)}
	if s.EntityType().IsRevisionable() {
		tables = append(tables, m.DedicatedRevisionTableName(sd, false))
	}
	for _, t := range tables {
		u, err := s.conn.Update(t, nil).Fields(phparray.Of("deleted", int64(1))).AddCondition("bundle", fd.TargetBundle(), "=")
		if err != nil {
			return err
		}
		if _, err := u.Execute(ctx); err != nil {
			return err
		}
	}
	return nil
}

// PurgeFieldData is ContentEntityStorageBase::purgeFieldData() with
// readFieldItemsToPurge() and purgeFieldItems(): the items of up to batchSize entities of
// a deleted field are read (rows with deleted = 1), given delete(), and removed; it returns
// the number of entity revisions purged.
func (s *Storage) PurgeFieldData(ctx context.Context, fd field.FieldDefinitionInterface, batchSize int64) (int, error) {
	sd := fd.FieldStorageDefinition()
	m := s.TableMapping(sd)
	table := m.DedicatedDataTableName(sd, sd.IsDeleted())
	exists, err := s.conn.Schema().TableExists(ctx, table, true)
	if err != nil || !exists {
		return 0, err
	}
	q := s.conn.Select(table, "t", nil)
	if err := s.notNullAny(q, m, sd); err != nil {
		return 0, err
	}
	q.Distinct(true).AddFields("t", "entity_id")
	if _, err := q.Condition("bundle", fd.TargetBundle(), "="); err != nil {
		return 0, err
	}
	q.SetRange(0, batchSize)
	st, err := q.Execute(ctx)
	if err != nil {
		return 0, err
	}
	mode := db.FetchAssociative
	rows, err := st.FetchAll(&mode, 0, nil)
	if err != nil {
		return 0, err
	}
	cols, err := sd.Columns()
	if err != nil {
		return 0, err
	}
	type purgeItems struct {
		entity entity.EntityInterface
		values *phparray.Array
	}
	var order []string
	byRevision := map[string]*purgeItems{}
	for _, r := range rows {
		iq := s.conn.Select(table, "t", nil)
		iq.AddFields("t")
		if _, err := iq.Condition("entity_id", r.(*phparray.Array).Value("entity_id"), "="); err != nil {
			return 0, err
		}
		if _, err := iq.Condition("deleted", int64(1), "="); err != nil {
			return 0, err
		}
		iq.OrderBy("delta", "ASC")
		ist, err := iq.Execute(ctx)
		if err != nil {
			return 0, err
		}
		items, err := ist.FetchAll(&mode, 0, nil)
		if err != nil {
			return 0, err
		}
		for _, ir := range items {
			row := ir.(*phparray.Array)
			rev := phparray.ScalarString(row.Value("revision_id"))
			p, ok := byRevision[rev]
			if !ok {
				// _field_create_entity_from_ids().
				values := phparray.Of(s.EntityType().Key("id"), row.Value("entity_id"))
				if k := s.EntityType().Key("revision"); k != "" {
					values.Set(k, row.Value("revision_id"))
				}
				if k := s.EntityType().Key("bundle"); k != "" {
					values.Set(k, row.Value("bundle"))
				}
				e, err := s.This().Create(ctx, values)
				if err != nil {
					return 0, err
				}
				p = &purgeItems{entity: e, values: phparray.New()}
				byRevision[rev] = p
				order = append(order, rev)
			}
			item := phparray.New()
			for col := range cols.All() {
				c := phparray.ScalarString(col)
				cn, err := m.FieldColumnName(sd, c)
				if err != nil {
					return 0, err
				}
				item.Set(c, s.columnValue(sd, c, row.Value(cn)))
			}
			p.values.Append(item)
		}
	}
	var tdm typeddata.TypedDataManagerInterface
	if ftm, ok := s.Services().Service("plugin.manager.field.field_type").(*field.FieldTypePluginManager); ok {
		tdm = ftm.TypedDataManager
	}
	if tdm == nil {
		tdm = field.TypedDataManagerOf(sd)
	}
	revisionTable := m.DedicatedRevisionTableName(sd, sd.IsDeleted())
	for _, rev := range order {
		p := byRevision[rev]
		if tdm != nil {
			adapter, err := p.entity.EntityBase().TypedData()
			if err != nil {
				return 0, err
			}
			parent, _ := adapter.(typeddata.TraversableTypedDataInterface)
			data, err := tdm.Create(fd, p.values, fd.Name(), parent)
			if err != nil {
				return 0, err
			}
			if list, ok := data.(field.FieldItemListInterface); ok {
				if err := list.Delete(); err != nil {
					return 0, err
				}
			}
		}
		// purgeFieldItems().
		revisionID := p.entity.ID()
		if s.EntityType().IsRevisionable() {
			if r, ok := p.entity.(interface{ RevisionID() any }); ok {
				revisionID = r.RevisionID()
			}
		}
		for _, t := range []string{table, revisionTable} {
			if t == revisionTable && !s.EntityType().IsRevisionable() {
				continue
			}
			d, err := s.conn.Delete(t, nil).AddCondition("revision_id", revisionID, "=")
			if err != nil {
				return 0, err
			}
			if _, err := d.AddCondition("deleted", int64(1), "="); err != nil {
				return 0, err
			}
			if _, err := d.Execute(ctx); err != nil {
				return 0, err
			}
		}
	}
	return len(order), nil
}

// FinalizePurge is finalizePurge().
func (s *Storage) FinalizePurge(ctx context.Context, sd field.FieldStorageDefinitionInterface) error {
	return s.StorageSchema().FinalizePurge(ctx, sd)
}

// OnEntityTypeCreate is onEntityTypeCreate(): the entity type's tables are created.
func (s *Storage) OnEntityTypeCreate(ctx context.Context, et entity.EntityTypeInterface) error {
	if err := s.SetEntityType(et); err != nil {
		return err
	}
	return s.StorageSchema().OnEntityTypeCreate(ctx, et, s.definitions)
}

// OnFieldableEntityTypeCreate is onFieldableEntityTypeCreate().
func (s *Storage) OnFieldableEntityTypeCreate(ctx context.Context, et entity.EntityTypeInterface, defs *phparray.Array) error {
	if err := s.SetEntityType(et); err != nil {
		return err
	}
	s.SetFieldStorageDefinitions(defs)
	return s.StorageSchema().OnEntityTypeCreate(ctx, et, defs)
}

// OnEntityTypeUpdate is onEntityTypeUpdate().
func (s *Storage) OnEntityTypeUpdate(ctx context.Context, et, original entity.EntityTypeInterface) error {
	if err := s.SetEntityType(et); err != nil {
		return err
	}
	return s.StorageSchema().OnEntityTypeUpdate(ctx, et, original)
}

// OnEntityTypeDelete is onEntityTypeDelete().
func (s *Storage) OnEntityTypeDelete(ctx context.Context, et entity.EntityTypeInterface) error {
	return s.StorageSchema().OnEntityTypeDelete(ctx, et)
}

// OnFieldStorageDefinitionCreate is onFieldStorageDefinitionCreate().
func (s *Storage) OnFieldStorageDefinitionCreate(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	// If we are adding a field stored in a shared table we need to recompute the table
	// mapping.
	s.definitions.Set(d.Name(), d)
	s.mapping = nil
	return s.StorageSchema().OnFieldStorageDefinitionCreate(ctx, d)
}

// OnFieldStorageDefinitionUpdate is onFieldStorageDefinitionUpdate().
func (s *Storage) OnFieldStorageDefinitionUpdate(ctx context.Context, d, original field.FieldStorageDefinitionInterface) error {
	s.definitions.Set(d.Name(), d)
	s.mapping = nil
	return s.StorageSchema().OnFieldStorageDefinitionUpdate(ctx, d, original)
}

// OnFieldStorageDefinitionDelete is onFieldStorageDefinitionDelete(): the rows of a
// configurable field's dedicated tables are marked deleted, then the schema handler drops
// the field's tables or columns, or, when it has data, keeps them as a deleted field
// (field_deleted_* tables) for field_purge_batch().
func (s *Storage) OnFieldStorageDefinitionDelete(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	m := s.TableMapping(d)
	// Base fields have no deleted state yet (Drupal's @todo): only configurable fields'
	// rows are marked.
	if !d.IsBaseField() && m.RequiresDedicatedTableStorage(d) {
		tables := []string{m.DedicatedDataTableName(d, false)}
		if s.EntityType().IsRevisionable() {
			tables = append(tables, m.DedicatedRevisionTableName(d, false))
		}
		for _, t := range tables {
			exists, err := s.conn.Schema().TableExists(ctx, t, true)
			if err != nil {
				return err
			}
			if !exists {
				continue
			}
			if _, err := s.conn.Update(t, nil).Fields(phparray.Of("deleted", int64(1))).Execute(ctx); err != nil {
				return err
			}
		}
	}
	err := s.StorageSchema().OnFieldStorageDefinitionDelete(ctx, d)
	s.definitions.Delete(d.Name())
	s.mapping = nil
	return err
}

// DeletedFields is the storage's deleted fields repository.
func (s *Storage) DeletedFields() *DeletedFieldsRepository { return s.deleted }

// phpString is PHP's (string) cast of an inserted serial ID (lastInsertId()): the database
// layer returns column values as strings, as PDO does, so loaded and saved IDs agree.
func phpString(v any) any {
	switch n := v.(type) {
	case int64:
		return strconv.FormatInt(n, 10)
	case int:
		return strconv.Itoa(n)
	}
	return v
}
