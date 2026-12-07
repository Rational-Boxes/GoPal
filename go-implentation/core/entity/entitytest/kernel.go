package entitytest

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/uuid"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/query"
	entitysql "github.com/Rational-Boxes/GoPal/go-implentation/core/entity/sql"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	_ "github.com/Rational-Boxes/GoPal/go-implentation/core/field/fieldtype"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/hook"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	_ "github.com/Rational-Boxes/GoPal/go-implentation/core/validation/constraint"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// ModuleHandler is the module handler of a test kernel: hook implementations are
// registered by tests (the PHP test modules' hook classes), in module order.
type ModuleHandler struct {
	Modules   []string
	listeners map[string][]moduleListener
	ctxs      []context.Context
}

// Ctx is the context of the hook invocation in progress: hook.Listener takes no context,
// but an implementation that saves entities must join the caller's transaction.
func (m *ModuleHandler) Ctx() context.Context {
	if len(m.ctxs) == 0 {
		return context.Background()
	}
	return m.ctxs[len(m.ctxs)-1]
}

func (m *ModuleHandler) enter(ctx context.Context) func() {
	m.ctxs = append(m.ctxs, ctx)
	return func() { m.ctxs = m.ctxs[:len(m.ctxs)-1] }
}

type moduleListener struct {
	module string
	fn     hook.Listener
}

// On registers a hook implementation of a module.
func (m *ModuleHandler) On(module, hookName string, fn hook.Listener) {
	if m.listeners == nil {
		m.listeners = map[string][]moduleListener{}
	}
	m.listeners[hookName] = append(m.listeners[hookName], moduleListener{module, fn})
	for _, mod := range m.Modules {
		if mod == module {
			return
		}
	}
	m.Modules = append(m.Modules, module)
}

// ModuleExists is moduleExists().
func (m *ModuleHandler) ModuleExists(module string) bool {
	for _, mod := range m.Modules {
		if mod == module {
			return true
		}
	}
	return false
}

// InvokeAll is invokeAll(): array results are merged, others appended.
func (m *ModuleHandler) InvokeAll(ctx context.Context, hookName string, args ...any) (*phparray.Array, error) {
	defer m.enter(ctx)()
	out := phparray.New()
	for _, l := range m.listeners[hookName] {
		r, err := l.fn(args...)
		if err != nil {
			return nil, err
		}
		switch v := r.(type) {
		case nil:
		case *phparray.Array:
			for k, x := range v.All() {
				if phparray.IsNumeric(k) {
					out.Append(x)
				} else {
					out.Set(k, x)
				}
			}
		default:
			out.Append(v)
		}
	}
	return out, nil
}

// InvokeAllWith is invokeAllWith().
func (m *ModuleHandler) InvokeAllWith(ctx context.Context, hookName string, callback func(l hook.Listener, module string) error) error {
	defer m.enter(ctx)()
	for _, l := range m.listeners[hookName] {
		if err := callback(l.fn, l.module); err != nil {
			return err
		}
	}
	return nil
}

// Alter is alter($type, $data, $context1, $context2).
func (m *ModuleHandler) Alter(ctx context.Context, kind string, data, context1, context2 any) error {
	defer m.enter(ctx)()
	for _, l := range m.listeners[kind+"_alter"] {
		if _, err := l.fn(data, context1, context2); err != nil {
			return err
		}
	}
	return nil
}

// LanguageManager is a language manager with configurable languages (the language
// module's ConfigurableLanguage entities) and the locked und and zxx languages.
type LanguageManager struct {
	languages []*language.Language
}

// NewLanguageManager returns the manager with English as the default language.
func NewLanguageManager() *LanguageManager {
	return &LanguageManager{languages: []*language.Language{language.New(language.Values{ID: "en", Name: "English"})}}
}

// Add is ConfigurableLanguage::createFromLangcode($langcode)->save().
func (m *LanguageManager) Add(langcode string) {
	for _, l := range m.languages {
		if l.ID() == langcode {
			return
		}
	}
	m.languages = append(m.languages, language.New(language.Values{ID: langcode, Name: langcode, Weight: len(m.languages)}))
}

func (m *LanguageManager) locked() []*language.Language {
	return []*language.Language{
		language.New(language.Values{ID: language.LangcodeNotSpecified, Name: "Not specified", Locked: true, Weight: 1000}),
		language.New(language.Values{ID: language.LangcodeNotApplicable, Name: "Not applicable", Locked: true, Weight: 1001}),
	}
}

// Languages is getLanguages($flags).
func (m *LanguageManager) Languages(flags int) []*language.Language {
	var out []*language.Language
	if flags&language.StateConfigurable != 0 {
		out = append(out, m.languages...)
	}
	if flags&language.StateLocked != 0 {
		out = append(out, m.locked()...)
	}
	return out
}

// Language is getLanguage().
func (m *LanguageManager) Language(langcode string) *language.Language {
	for _, l := range m.Languages(language.StateAll) {
		if l.ID() == langcode {
			return l
		}
	}
	return nil
}

// CurrentLanguage is getCurrentLanguage().
func (m *LanguageManager) CurrentLanguage(string) *language.Language { return m.languages[0] }

// DefaultLanguage is getDefaultLanguage().
func (m *LanguageManager) DefaultLanguage() *language.Language { return m.languages[0] }

// IsMultilingual is isMultilingual().
func (m *LanguageManager) IsMultilingual() bool { return len(m.languages) > 1 }

type staticDiscovery struct{ defs *phparray.Array }

func (d *staticDiscovery) Definition(id string, exceptionOnInvalid bool) (any, error) {
	if v := d.defs.Value(id); v != nil {
		return v, nil
	}
	if exceptionOnInvalid {
		return nil, &discovery.PluginNotFoundError{PluginID: id}
	}
	return nil, nil
}
func (d *staticDiscovery) Definitions() *phparray.Array { return d.defs }
func (d *staticDiscovery) HasDefinition(id string) bool { return d.defs.Has(id) }

// Kernel is a KernelTestBase with entity_test enabled: the entity, field and typed data
// services over a fresh PostgreSQL database, SQL content entity storage and the SQL entity
// query.
type Kernel struct {
	T           testing.TB
	Ctx         context.Context
	Conn        *db.Connection
	TypedData   *typeddata.TypedDataManager
	FieldTypes  *field.FieldTypePluginManager
	EntityTypes *entity.EntityTypeManager
	Fields      *entity.EntityFieldManager
	BundleInfo  *entity.EntityTypeBundleInfo
	Modules     *ModuleHandler
	Languages   *LanguageManager
	Services    *entity.Services
	Installed   *entitysql.LastInstalledSchemaRepository
	Updates     *entitysql.DefinitionUpdateManager
	Invalidator *cache.TagsInvalidatorService
	KeyValue    kv.Factory
	MemoryCache *cache.MemoryCache
	CacheEntity cache.Backend
	Repository  *entity.EntityRepository
	// State is the state service as far as entity_test's hooks use it.
	State     map[string]any
	discovery *staticDiscovery
	now       int64
}

// RequestTime is the time service's getRequestTime().
func (k *Kernel) RequestTime() int64 { return k.now }

// NewKernel boots a kernel with the entity_test entity types (and extra ones) defined. No
// entity schema is installed: call InstallEntitySchema().
func NewKernel(t testing.TB, extra ...entity.EntityTypeInterface) *Kernel {
	t.Helper()
	conn := pgtest.Open(t)
	k := &Kernel{T: t, Ctx: context.Background(), Conn: conn, now: time.Now().Unix()}
	namespaces := []string{typeddata.CoreNamespace, field.CoreNamespace, entity.TypedDataNamespace, `Drupal\Core\Validation`}
	k.TypedData = typeddata.NewTypedDataManager(namespaces, nil)
	k.TypedData.SetValidationConstraintManager(validation.NewConstraintManager(namespaces, nil))
	k.FieldTypes = field.NewFieldTypePluginManager([]string{field.CoreNamespace}, nil, k.TypedData, nil)
	field.AttachFieldItemDeriver(k.TypedData, k.FieldTypes)
	k.Modules = &ModuleHandler{Modules: []string{"system", "user", "entity_test", "field"}}
	k.Languages = NewLanguageManager()
	k.TypedData.Languages = k.Languages

	checksum := cache.NewDatabaseCacheTagsChecksum(conn)
	k.Invalidator = &cache.TagsInvalidatorService{}
	k.Invalidator.AddInvalidator(checksum)
	k.KeyValue = kv.DatabaseFactory{Conn: conn}
	k.MemoryCache = cache.NewMemoryCache(k)
	k.Invalidator.AddBin(k.MemoryCache)
	k.CacheEntity = cache.NewDatabaseBackend(conn, checksum, "entity", k, nil)
	k.Installed = entitysql.NewLastInstalledSchemaRepository(k.KeyValue.Get(entitysql.InstalledDefinitionsCollection), k.FieldTypes)

	k.discovery = &staticDiscovery{defs: phparray.New()}
	for _, et := range EntityTypeDefinitions() {
		k.discovery.defs.Set(et.ID(), et)
	}
	for _, et := range extra {
		k.discovery.defs.Set(et.ID(), et)
	}
	k.Services = &entity.Services{
		UUID:                 uuid.Random{},
		LanguageManager:      k.Languages,
		ModuleHandler:        k.Modules,
		CacheTagsInvalidator: k.Invalidator,
	}
	k.State = map[string]any{}
	k.EntityTypes = entity.NewEntityTypeManager(entity.EntityTypeManagerDeps{
		Discovery:     k.discovery,
		ModuleHandler: k.Modules,
		LastInstalled: k.Installed,
		Services:      k.Services,
	})
	k.EntityTypes.UseCaches(false)
	k.BundleInfo = entity.NewEntityTypeBundleInfo(k.EntityTypes, k.Languages, k.Modules, k.TypedData, nil, k.Invalidator)
	k.BundleInfo.UseCaches = false
	k.Services.BundleInfo = k.BundleInfo
	k.Fields = entity.NewEntityFieldManager(entity.EntityFieldManagerDeps{
		EntityTypeManager:      k.EntityTypes,
		BundleInfo:             k.BundleInfo,
		TypedDataManager:       k.TypedData,
		LanguageManager:        k.Languages,
		ModuleHandler:          k.Modules,
		LastInstalledSchema:    k.Installed,
		FieldTypeManager:       k.FieldTypes,
		Services:               k.Services,
		CacheTagsInvalidator:   k.Invalidator,
		DisableCachesByDefault: true,
	})
	factory := &query.Factory{Connection: conn, Env: &query.Env{EntityTypeManager: k.EntityTypes, FieldManager: k.Fields, ModuleHandler: k.Modules}}
	k.Services.Extra = map[string]any{
		entitysql.ServiceDatabase:           conn,
		entitysql.ServiceEntityFieldManager: k.Fields,
		entitysql.ServiceCacheEntity:        k.CacheEntity,
		entitysql.ServiceMemoryCache:        k.MemoryCache,
		entitysql.ServiceBundleInfo:         k.BundleInfo,
		entitysql.ServiceKeyValue:           k.KeyValue,
		"entity.query.sql":                  factory,
		"plugin.manager.field.field_type":   k.FieldTypes,
		"typed_data_manager":                k.TypedData,
		"entity_type.manager":               k.EntityTypes,
	}
	k.Services.Extra[entitysql.ServiceDeletedFieldsRepo] = &entitysql.DeletedFieldsRepository{Store: k.KeyValue.Get("state"), FieldTypeManager: k.FieldTypes}
	k.TypedData.Container = validation.ServiceMap{"entity_type.manager": k.EntityTypes, "entity_field.manager": k.Fields, "typed_data_manager": k.TypedData}
	k.FieldTypes.Container = validation.ServiceMap{"entity_type.manager": k.EntityTypes, "typed_data_manager": k.TypedData, "entity_field.manager": k.Fields}
	k.Services.EntityTypeManager = k.EntityTypes
	k.registerEntityTestHooks()
	k.Repository = entity.NewEntityRepository(k.EntityTypes, nil, nil)
	k.Services.Extra["entity.repository"] = k.Repository
	k.Updates = &entitysql.DefinitionUpdateManager{
		EntityTypes: k.EntityTypes,
		Fields:      k.Fields,
		Installed:   k.Installed,
		Deleted:     k.Services.Extra[entitysql.ServiceDeletedFieldsRepo].(*entitysql.DeletedFieldsRepository),
		ClearCaches: func(ctx context.Context) error {
			k.ResetCaches()
			return nil
		},
	}
	return k
}

// ResetCaches clears the field definitions and the cached storage handlers (a container
// rebuild).
func (k *Kernel) ResetCaches() {
	_ = k.Fields.ClearCachedFieldDefinitions(k.Ctx)
	k.EntityTypes.ClearCachedDefinitions()
	k.MemoryCache.Reset()
}

// InstallEntitySchema is KernelTestBase::installEntitySchema(): the entity type's tables
// are created through the entity definition update manager.
func (k *Kernel) InstallEntitySchema(entityTypeIDs ...string) {
	k.T.Helper()
	for _, id := range entityTypeIDs {
		et, err := k.EntityTypes.Definition(id, true)
		if err != nil {
			k.T.Fatal(err)
		}
		if err := k.Updates.InstallEntityType(k.Ctx, et); err != nil {
			k.T.Fatalf("installEntitySchema(%s): %v", id, err)
		}
	}
}

// Storage is $this->container->get('entity_type.manager')->getStorage($id).
func (k *Kernel) Storage(entityTypeID string) *entitysql.Storage {
	k.T.Helper()
	s, err := k.EntityTypes.Storage(entityTypeID)
	if err != nil {
		k.T.Fatal(err)
	}
	st, ok := s.(*entitysql.Storage)
	if !ok {
		k.T.Fatalf("%s storage is %T", entityTypeID, s)
	}
	return st
}

// Create is $storage->create($values).
func (k *Kernel) Create(entityTypeID string, values *phparray.Array) entity.ContentEntityInterface {
	k.T.Helper()
	e, err := k.Storage(entityTypeID).Create(k.Ctx, values)
	if err != nil {
		k.T.Fatal(err)
	}
	return e.(entity.ContentEntityInterface)
}

// Save is $entity->save().
func (k *Kernel) Save(e entity.EntityInterface) int {
	k.T.Helper()
	r, err := k.Storage(e.EntityTypeID()).Save(k.Ctx, e)
	if err != nil {
		k.T.Fatal(err)
	}
	return r
}

// Load is $storage->load($id) (nil when missing).
func (k *Kernel) Load(entityTypeID string, id any) entity.ContentEntityInterface {
	k.T.Helper()
	e, err := k.Storage(entityTypeID).Load(k.Ctx, id)
	if err != nil {
		k.T.Fatal(err)
	}
	if e == nil {
		return nil
	}
	return e.(entity.ContentEntityInterface)
}

// Query is $storage->getQuery($conjunction).
func (k *Kernel) Query(entityTypeID, conjunction string) *query.Query {
	k.T.Helper()
	q, err := k.Storage(entityTypeID).Query(conjunction)
	if err != nil {
		k.T.Fatal(err)
	}
	return q.(*query.Query)
}

// AggregateQuery is $storage->getAggregateQuery($conjunction).
func (k *Kernel) AggregateQuery(entityTypeID, conjunction string) *query.Query {
	k.T.Helper()
	q, err := k.Storage(entityTypeID).AggregateQuery(conjunction)
	if err != nil {
		k.T.Fatal(err)
	}
	return q.(*query.Query)
}

// TableNames lists the tables of the database (Schema::findTables('%')), sorted.
func (k *Kernel) TableNames() []string {
	k.T.Helper()
	found, err := k.Conn.Schema().FindTables(k.Ctx, "%")
	if err != nil {
		k.T.Fatal(err)
	}
	var out []string
	for _, v := range found.Values() {
		out = append(out, phparray.ScalarString(v))
	}
	sort.Strings(out)
	return out
}

// registerEntityTestHooks registers the entity_test hook implementations (EntityTestHooks)
// that the ported tests rely on.
func (k *Kernel) registerEntityTestHooks() {
	// entityTestInsert(): hook_ENTITY_TYPE_insert() for entity_test.
	k.Modules.On("entity_test", "entity_test_insert", func(args ...any) (any, error) {
		if e, ok := args[0].(entity.ContentEntityInterface); ok && phparray.LooseEqual(e.ContentEntity().FieldValue("name", "value"), "fail_insert") {
			return nil, errors.New("Test exception rollback.")
		}
		return nil, nil
	})
	// entityInsert(): hook_entity_insert().
	k.Modules.On("entity_test", "entity_insert", func(args ...any) (any, error) {
		e, ok := args[0].(entity.ContentEntityInterface)
		if ok && e.EntityTypeID() == "entity_test_mulrev" && phparray.LooseEqual(e.Label(), "EntityLoadedRevisionTest") {
			if err := e.ContentEntity().SetNewRevision(false); err != nil {
				return nil, err
			}
			if _, err := e.Save(k.Modules.Ctx()); err != nil {
				return nil, err
			}
		}
		return nil, nil
	})
	// entityUpdate(): hook_entity_update().
	k.Modules.On("entity_test", "entity_update", func(args ...any) (any, error) {
		if e, ok := args[0].(entity.ContentEntityInterface); ok {
			k.State["entity_test.loadedRevisionId"] = e.ContentEntity().LoadedRevisionID()
		}
		return nil, nil
	})
}

// ApplyEntityUpdates is EntityDefinitionTestTrait::applyEntityUpdates($entity_type_id):
// every pending definition change (of one entity type, when given) is applied.
func (k *Kernel) ApplyEntityUpdates(entityTypeID string) {
	k.T.Helper()
	complete, err := k.Updates.ChangeList(k.Ctx)
	if err != nil {
		k.T.Fatal(err)
	}
	if complete.Len() > 0 {
		k.ResetCaches()
	}
	for id, v := range complete.All() {
		typeID := phparray.ScalarString(id)
		if entityTypeID != "" && typeID != entityTypeID {
			continue
		}
		changes := v.(*phparray.Array)
		if op := changes.Value("entity_type"); op != nil {
			et, _ := k.EntityTypes.Definition(typeID, false)
			switch phparray.ToInt(op) {
			case entitysql.DefinitionCreated:
				err = k.Updates.InstallEntityType(k.Ctx, et)
			case entitysql.DefinitionUpdated:
				err = k.Updates.UpdateEntityType(k.Ctx, et)
			}
			if err != nil {
				k.T.Fatal(err)
			}
		}
		fieldChanges, _ := changes.Value("field_storage_definitions").(*phparray.Array)
		if fieldChanges == nil {
			continue
		}
		current, err := k.Fields.FieldStorageDefinitions(k.Ctx, typeID)
		if err != nil {
			k.T.Fatal(err)
		}
		original, err := k.Installed.LastInstalledFieldStorageDefinitions(k.Ctx, typeID)
		if err != nil {
			k.T.Fatal(err)
		}
		for name, op := range fieldChanges.All() {
			fieldName := phparray.ScalarString(name)
			d, _ := current.Value(fieldName).(field.FieldStorageDefinitionInterface)
			o, _ := original.Value(fieldName).(field.FieldStorageDefinitionInterface)
			switch phparray.ToInt(op) {
			case entitysql.DefinitionCreated:
				err = k.Updates.InstallFieldStorageDefinition(k.Ctx, fieldName, typeID, d.Provider(), d)
			case entitysql.DefinitionUpdated:
				err = k.Updates.UpdateFieldStorageDefinition(k.Ctx, d)
			case entitysql.DefinitionDeleted:
				err = k.Updates.UninstallFieldStorageDefinition(k.Ctx, o)
			}
			if err != nil {
				k.T.Fatal(err)
			}
		}
	}
}
