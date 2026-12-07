package site

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/uuid"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	cfgentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	cfgquery "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity/query"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/query"
	entitysql "github.com/Rational-Boxes/GoPal/go-implentation/core/entity/sql"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	fieldentity "github.com/Rational-Boxes/GoPal/go-implentation/core/field/entity"
	_ "github.com/Rational-Boxes/GoPal/go-implentation/core/field/fieldtype"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/hook"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	_ "github.com/Rational-Boxes/GoPal/go-implentation/core/validation/constraint"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// This file is the container wiring of the Entity API (Stage 3): entity_type.manager over
// the entity types of the installed host modules (user: user and user_role),
// entity_field.manager, entity_type.bundle.info, typed_data_manager,
// plugin.manager.field.field_type, validation.constraint, the SQL content entity storage
// (decision 10) with entity.query.sql, the config entity storage with
// entity.query.config, the last installed schema repository and the entity definition
// update manager, and the user module's services (user.data, the session repository).
//
// adapt: Drupal's container lives for one request; Gopal's services live as long as the
// site and serve concurrent requests. entity.memory_cache is therefore a cache that keeps
// nothing (user.NullMemoryCache): no entity object is shared between requests, and a load
// that misses no static cache reads the persistent cache (cache_entity), which holds
// values (decision 3). The storage handlers and the field definitions are built when the
// services are, so that requests only read the managers' caches.

// hostEntityTypes are core's entity types (base_field_override, which
// EntityFieldManager loads) and those of the host's modules (user: user and user_role).
func hostEntityTypes() []entity.EntityTypeInterface {
	bfo, err := fieldentity.BaseFieldOverrideEntityType()
	if err != nil {
		panic(err)
	}
	return []entity.EntityTypeInterface{bfo, user.EntityTypeDefinition(), user.RoleEntityTypeDefinition()}
}

// entityServices are a site's Entity API services.
type entityServices struct {
	Conn        *db.Connection
	TypedData   *typeddata.TypedDataManager
	FieldTypes  *field.FieldTypePluginManager
	Types       *entity.EntityTypeManager
	Fields      *entity.EntityFieldManager
	BundleInfo  *entity.EntityTypeBundleInfo
	Services    *entity.Services
	Installed   *entitysql.LastInstalledSchemaRepository
	Updates     *entitysql.DefinitionUpdateManager
	Modules     *entityModuleHandler
	Languages   *languageManager
	UserData    *user.UserData
	KeyValue    kv.Factory
	Invalidator cache.TagsInvalidator
}

// entityServiceDeps are what the entity services are built over.
type entityServiceDeps struct {
	Conn *db.Connection
	// Config is config.factory.
	Config *config.Factory
	// Invalidator is cache_tags.invalidator; Checksum the database checksum service.
	Invalidator *cache.TagsInvalidatorService
	Checksum    *cache.DatabaseCacheTagsChecksum
	// CacheEntity is the cache.entity bin (nil: a database bin).
	CacheEntity cache.Backend
	// Modules are the installed modules (moduleExists()).
	Modules func() []string
	// Registrations are the sdk modules' registrations, whose hook implementations with a
	// bridge the entity system invokes.
	Registrations func() *sdk.Registrations
	// Permissions is user.permissions.
	Permissions user.PermissionHandler
}

// staticDiscovery is the entity type discovery: the host modules' entity types.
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

// requestClock is datetime.time for the field types (created, changed).
type requestClock struct{}

func (requestClock) RequestTime() int64 { return time.Now().Unix() }

// newEntityServices builds the Entity API services.
func newEntityServices(d entityServiceDeps) *entityServices {
	e := &entityServices{Conn: d.Conn}
	namespaces := []string{typeddata.CoreNamespace, field.CoreNamespace, entity.TypedDataNamespace, user.CoreValidationNamespace, user.Namespace}
	e.TypedData = typeddata.NewTypedDataManager(namespaces, nil)
	e.TypedData.SetValidationConstraintManager(validation.NewConstraintManager(namespaces, nil))
	e.FieldTypes = field.NewFieldTypePluginManager([]string{field.CoreNamespace}, nil, e.TypedData, nil)
	field.AttachFieldItemDeriver(e.TypedData, e.FieldTypes)
	e.Languages = &languageManager{}
	e.TypedData.Languages = e.Languages
	e.Modules = &entityModuleHandler{modules: d.Modules, registrations: d.Registrations, listeners: map[string][]hostListener{}}
	e.KeyValue = kv.DatabaseFactory{Conn: d.Conn}
	checksum := d.Checksum
	if checksum == nil {
		checksum = cache.NewDatabaseCacheTagsChecksum(d.Conn)
	}
	invalidator := d.Invalidator
	if invalidator == nil {
		invalidator = &cache.TagsInvalidatorService{}
		invalidator.AddInvalidator(checksum)
	}
	e.Invalidator = invalidator
	cacheEntity := d.CacheEntity
	if cacheEntity == nil {
		cacheEntity = cache.NewDatabaseBackend(d.Conn, checksum, "entity", requestClock{}, nil)
		invalidator.AddBin(cacheEntity)
	}
	e.Installed = entitysql.NewLastInstalledSchemaRepository(e.KeyValue.Get(entitysql.InstalledDefinitionsCollection), e.FieldTypes)

	defs := phparray.New()
	for _, et := range hostEntityTypes() {
		defs.Set(et.ID(), et)
	}
	e.Services = &entity.Services{
		UUID:                 uuid.Random{},
		LanguageManager:      e.Languages,
		ModuleHandler:        e.Modules,
		CacheTagsInvalidator: invalidator,
	}
	e.Types = entity.NewEntityTypeManager(entity.EntityTypeManagerDeps{
		Discovery:     &staticDiscovery{defs: defs},
		ModuleHandler: e.Modules,
		LastInstalled: e.Installed,
		Services:      e.Services,
	})
	e.Types.UseCaches(false)
	e.BundleInfo = entity.NewEntityTypeBundleInfo(e.Types, e.Languages, e.Modules, e.TypedData, nil, invalidator)
	e.BundleInfo.UseCaches = false
	e.Services.BundleInfo = e.BundleInfo
	e.Fields = entity.NewEntityFieldManager(entity.EntityFieldManagerDeps{
		EntityTypeManager:    e.Types,
		BundleInfo:           e.BundleInfo,
		TypedDataManager:     e.TypedData,
		LanguageManager:      e.Languages,
		ModuleHandler:        e.Modules,
		LastInstalledSchema:  e.Installed,
		FieldTypeManager:     e.FieldTypes,
		Services:             e.Services,
		CacheTagsInvalidator: invalidator,
	})
	sqlQueries := &query.Factory{Connection: d.Conn, Env: &query.Env{EntityTypeManager: e.Types, FieldManager: e.Fields, ModuleHandler: e.Modules}}
	e.UserData = &user.UserData{Connection: d.Conn}
	configManager := cfgentity.NewEntityConfigManager(&config.ConfigManager{
		EntityTypes: &cfgentity.EntityTypes{Manager: e.Types},
		Factory:     d.Config,
	}, e.Types)
	e.Services.Extra = map[string]any{
		entitysql.ServiceDatabase:           d.Conn,
		entitysql.ServiceEntityFieldManager: e.Fields,
		entitysql.ServiceCacheEntity:        cacheEntity,
		entitysql.ServiceMemoryCache:        user.NullMemoryCache,
		entitysql.ServiceBundleInfo:         e.BundleInfo,
		entitysql.ServiceKeyValue:           e.KeyValue,
		"entity.query.sql":                  sqlQueries,
		"entity.query.config":               cfgquery.NewQueryFactory(cfgentity.FactoryAdapter{Factory: d.Config}, e.KeyValue, configManager),
		"config.factory":                    d.Config,
		"config.manager":                    configManager,
		"plugin.manager.field.field_type":   e.FieldTypes,
		"typed_data_manager":                e.TypedData,
		"entity_type.manager":               e.Types,
		user.ServiceUserData:                e.UserData,
		user.ServiceSessionRepository:       sessionRepository{conn: d.Conn},
		user.ServicePermissions:             d.Permissions,
	}
	if d.Config != nil {
		e.Services.Extra[user.ServiceConfigFactory] = configValues{d.Config}
		// ConfigStorageServices wants config.factory as the factory itself.
		e.Services.Extra["config.factory"] = d.Config
	}
	deleted := &entitysql.DeletedFieldsRepository{Store: e.KeyValue.Get("state"), FieldTypeManager: e.FieldTypes, Services: e.Services}
	e.Services.Extra[entitysql.ServiceDeletedFieldsRepo] = deleted
	container := validation.ServiceMap{
		"entity_type.manager": e.Types, "entity_field.manager": e.Fields, "typed_data_manager": e.TypedData,
		"password": password.PHPPassword{}, "datetime.time": requestClock{}, "uuid": uuid.Random{}, "language_manager": e.Languages,
	}
	e.TypedData.Container = container
	e.FieldTypes.Container = container
	e.Services.EntityTypeManager = e.Types
	e.Services.Extra["entity.repository"] = entity.NewEntityRepository(e.Types, e.Languages, nil)
	e.Updates = &entitysql.DefinitionUpdateManager{
		EntityTypes: e.Types,
		Fields:      e.Fields,
		Installed:   e.Installed,
		Deleted:     deleted,
		ClearCaches: func(ctx context.Context) error {
			if err := e.Fields.ClearCachedFieldDefinitions(ctx); err != nil {
				return err
			}
			e.Types.ClearCachedDefinitions()
			return nil
		},
	}
	e.registerUserHooks()
	return e
}

// users is the user storage (UserStorage).
func (e *entityServices) users() (*user.UserStorage, error) {
	s, err := e.Types.Storage("user")
	if err != nil {
		return nil, err
	}
	us, ok := s.(*user.UserStorage)
	if !ok {
		return nil, fmt.Errorf("site: the user storage is a %T", s)
	}
	return us, nil
}

// roles is the user_role storage (RoleStorage).
func (e *entityServices) roles() (*user.RoleStorage, error) {
	s, err := e.Types.Storage("user_role")
	if err != nil {
		return nil, err
	}
	rs, ok := s.(*user.RoleStorage)
	if !ok {
		return nil, fmt.Errorf("site: the user_role storage is a %T", s)
	}
	return rs, nil
}

// accessHandler is getAccessControlHandler($entity_type_id).
//
// adapt: a new handler for each check. Drupal's handler lives for one request and keeps
// its results in a static cache, which Gopal's long-lived services cannot share between
// concurrent requests.
func (e *entityServices) accessHandler(entityTypeID string) (entityAccessHandler, error) {
	et, err := e.Types.Definition(entityTypeID, true)
	if err != nil {
		return nil, err
	}
	h, err := e.Types.CreateHandlerInstance(et.HandlerClass("access", ""), et)
	if err != nil {
		return nil, err
	}
	ah, ok := h.(entityAccessHandler)
	if !ok {
		return nil, fmt.Errorf("site: the %s access control handler is a %T", entityTypeID, h)
	}
	return ah, nil
}

// entityAccessHandler is the part of EntityAccessControlHandlerInterface the site uses.
type entityAccessHandler interface {
	Access(ctx context.Context, e entity.EntityInterface, operation string, account sdk.Account) (access.Result, error)
}

// accounts is the user storage as the user module's forms use it.
func (e *entityServices) accounts() (*user.AccountStorage, error) {
	users, err := e.users()
	if err != nil {
		return nil, err
	}
	roles, err := e.roles()
	if err != nil {
		return nil, err
	}
	return &user.AccountStorage{Users: users, Roles: roles}, nil
}

// warm builds the storage handlers and the user field definitions, so that requests only
// read the managers' caches.
func (e *entityServices) warm(ctx context.Context) error {
	if _, err := e.accounts(); err != nil {
		return err
	}
	if _, err := e.Fields.FieldDefinitions(ctx, "user", "user"); err != nil {
		return err
	}
	_, err := e.Fields.FieldStorageDefinitions(ctx, "user")
	return err
}

// entityTypeInstaller is entity.definition_update_manager as module_installer calls it.
//
// adapt: an entity type whose definition is installed already is left alone. Drupal's
// installer never meets one; Gopal does when a module list from before core.extension is
// installed (InstallWith), whose user tables upgradeLegacyUserStorage has adopted.
type entityTypeInstaller struct{ cs *ConfigServices }

func (i entityTypeInstaller) InstallModuleEntityTypes(ctx context.Context, module string, providersToInstall []string) error {
	e := i.cs.entities()
	for _, et := range e.Types.Definitions() {
		if et.Provider() != module {
			continue
		}
		installed, err := e.Installed.LastInstalledDefinition(ctx, et.ID())
		if err != nil {
			return err
		}
		if installed != nil {
			return nil
		}
	}
	return e.Updates.InstallModuleEntityTypes(ctx, module, providersToInstall)
}

func (i entityTypeInstaller) UninstallModuleEntityTypes(ctx context.Context, module string) error {
	return i.cs.entities().Updates.UninstallModuleEntityTypes(ctx, module)
}

// --- The module handler of the entity system ---

// hostListener is a host module's hook implementation, given the invocation's context.
type hostListener struct {
	module string
	fn     func(ctx context.Context, args ...any) (any, error)
}

// entityModuleHandler is module_handler as the entity system invokes it: the host
// modules' implementations (UserHooks) and the sdk modules' implementations of hooks
// with a bridge (sdk/hook_bridge.go).
type entityModuleHandler struct {
	modules       func() []string
	registrations func() *sdk.Registrations
	listeners     map[string][]hostListener
}

func (m *entityModuleHandler) on(module, hookName string, fn func(ctx context.Context, args ...any) (any, error)) {
	m.listeners[hookName] = append(m.listeners[hookName], hostListener{module: module, fn: fn})
}

type boundListener struct {
	module string
	fn     hook.Listener
}

func (m *entityModuleHandler) implementations(ctx context.Context, hookName string) []boundListener {
	var out []boundListener
	for _, l := range m.listeners[hookName] {
		l := l
		out = append(out, boundListener{l.module, func(args ...any) (any, error) { return l.fn(ctx, args...) }})
	}
	if m.registrations != nil && sdk.HasBridge(hookName) {
		if regs := m.registrations(); regs != nil {
			for _, impl := range regs.Hooks {
				if impl.Hook == hookName {
					out = append(out, boundListener{impl.Module, sdk.Listener(ctx, impl)})
				}
			}
		}
	}
	return out
}

// ModuleExists is moduleExists().
func (m *entityModuleHandler) ModuleExists(module string) bool {
	if _, ok := hostModules[module]; ok {
		// The host's modules are always there (they cannot be uninstalled).
		return true
	}
	if m.modules == nil {
		return false
	}
	return slices.Contains(m.modules(), module)
}

// InvokeAll is invokeAll(): array results are merged, others appended.
func (m *entityModuleHandler) InvokeAll(ctx context.Context, hookName string, args ...any) (*phparray.Array, error) {
	out := phparray.New()
	for _, l := range m.implementations(ctx, hookName) {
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
func (m *entityModuleHandler) InvokeAllWith(ctx context.Context, hookName string, callback func(l hook.Listener, module string) error) error {
	for _, l := range m.implementations(ctx, hookName) {
		if err := callback(l.fn, l.module); err != nil {
			return err
		}
	}
	return nil
}

// Alter is alter($type, $data, $context1, $context2).
func (m *entityModuleHandler) Alter(ctx context.Context, kind string, data, context1, context2 any) error {
	for _, l := range m.implementations(ctx, kind+"_alter") {
		if _, err := l.fn(data, context1, context2); err != nil {
			return err
		}
	}
	return nil
}

// registerUserHooks registers the user module's entity hooks (UserHooks).
func (e *entityServices) registerUserHooks() {
	// userRoleDelete(): delete role references for all users.
	//
	// adapt: the user_add_role_action/user_remove_role_action actions of the role are not
	// deleted: Gopal has no action config entities (system.action), and so
	// userRoleInsert() adds none either.
	e.Modules.on("user", "user_role_delete", func(ctx context.Context, args ...any) (any, error) {
		role, ok := args[0].(*user.Role)
		if !ok {
			return nil, nil
		}
		users, err := e.users()
		if err != nil {
			return nil, err
		}
		return nil, users.DeleteRoleReferences(ctx, []string{role.RoleID()})
	})
}

// --- Services the user entity reaches through \Drupal ---

// sessionRepository is UserSessionRepositoryInterface over the sessions table.
type sessionRepository struct{ conn *db.Connection }

// DeleteAll is deleteAll($uid).
func (r sessionRepository) DeleteAll(ctx context.Context, uid int64) error {
	_, err := r.conn.Query(ctx, "DELETE FROM {sessions} WHERE uid = :uid", phparray.Of(":uid", uid), nil)
	return err
}

// configValues is config.factory as the user entity reads it.
type configValues struct{ f *config.Factory }

// ConfigValue is \Drupal::config($name)->get($key).
func (c configValues) ConfigValue(ctx context.Context, name, key string) any {
	cfg, err := c.f.Get(ctx, name)
	if err != nil || cfg == nil {
		return nil
	}
	return cfg.Get(key)
}

// languageManager is Drupal's LanguageManager for a monolingual site: English, and the
// locked "Not specified" and "Not applicable" languages.
type languageManager struct{}

func (languageManager) english() *language.Language {
	return language.New(language.Values{ID: "en", Name: "English"})
}

func (languageManager) locked() []*language.Language {
	return []*language.Language{
		language.New(language.Values{ID: language.LangcodeNotSpecified, Name: "Not specified", Locked: true, Weight: 1000}),
		language.New(language.Values{ID: language.LangcodeNotApplicable, Name: "Not applicable", Locked: true, Weight: 1001}),
	}
}

// Languages is getLanguages($flags).
func (m languageManager) Languages(flags int) []*language.Language {
	var out []*language.Language
	if flags&language.StateConfigurable != 0 {
		out = append(out, m.english())
	}
	if flags&language.StateLocked != 0 {
		out = append(out, m.locked()...)
	}
	return out
}

// Language is getLanguage().
func (m languageManager) Language(langcode string) *language.Language {
	for _, l := range m.Languages(language.StateAll) {
		if l.ID() == langcode {
			return l
		}
	}
	return nil
}

// CurrentLanguage is getCurrentLanguage().
func (m languageManager) CurrentLanguage(string) *language.Language { return m.english() }

// DefaultLanguage is getDefaultLanguage().
func (m languageManager) DefaultLanguage() *language.Language { return m.english() }

// IsMultilingual is isMultilingual().
func (languageManager) IsMultilingual() bool { return false }

// FallbackCandidates is getFallbackCandidates(): a monolingual site has the one candidate.
func (languageManager) FallbackCandidates(*phparray.Array) *phparray.Array {
	return phparray.List(language.LangcodeDefault)
}

// sitePermissions is user.permissions over the modules' static permissions.
type sitePermissions struct{ list func() []Permission }

// Permissions is getPermissions().
func (p sitePermissions) Permissions(context.Context) (*phparray.Array, error) {
	out := phparray.New()
	if p.list == nil {
		return out, nil
	}
	for _, perm := range p.list() {
		out.Set(perm.Name, phparray.Of("title", perm.Title, "description", perm.Description, "provider", perm.Provider, "restrict access", perm.RestrictAccess))
	}
	return out, nil
}

// buildEntities builds the Entity API services of the site over its database, with the
// site's cache services, and the user storage (Site.Users).
func (s *Site) buildEntities(ctx context.Context) error {
	s.buildCaches()
	if s.configs == nil {
		s.configs = NewConfigServices(s.cfg.DB, ModuleSource{DrupalRoot: s.cfg.DrupalRoot, PluginDir: s.cfg.PluginDir, HostABI: s.cfg.HostABI})
	}
	s.configs.entityDeps = entityServiceDeps{
		Invalidator: s.caches.invalidator,
		Checksum:    s.caches.checksum,
		CacheEntity: s.caches.bin("entity"),
		Modules: func() []string {
			names := make([]string, 0, len(s.modules))
			for _, m := range s.modules {
				names = append(names, m.Name)
			}
			return names
		},
		Registrations: func() *sdk.Registrations { return s.Registrations },
		Permissions:   sitePermissions{list: func() []Permission { return s.Permissions }},
	}
	s.entities = s.configs.entities()
	if s.Loggers != nil {
		s.entities.Services.Extra[user.ServiceLoggerChannel] = s.logger("user")
	}
	if err := s.entities.warm(ctx); err != nil {
		return err
	}
	var err error
	s.Users, err = s.entities.accounts()
	return err
}
