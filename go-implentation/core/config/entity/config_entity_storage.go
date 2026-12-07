package entity

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
)

// MaxIDLength is ConfigEntityStorage::MAX_ID_LENGTH.
const MaxIDLength = 166

// ConfigObject is the part of Config and ImmutableConfig the storage uses (*config.Config
// implements it).
type ConfigObject interface {
	Name() string
	Get(key string) any
	Original(key string, applyOverrides bool) any
	IsNew() bool
	SetData(data *phparray.Array) error
	Save(ctx context.Context) error
	Delete(ctx context.Context) error
	CacheContexts() []string
	CacheTags() []string
	CacheMaxAge() int
}

// ConfigFactoryInterface is the part of ConfigFactoryInterface the storage uses.
// FactoryAdapter adapts *config.Factory to it.
type ConfigFactoryInterface interface {
	Get(ctx context.Context, name string) (ConfigObject, error)
	GetEditable(ctx context.Context, name string) (ConfigObject, error)
	// LoadMultiple is loadMultiple(), in the order of the names found.
	LoadMultiple(ctx context.Context, names []string) ([]ConfigObject, error)
	Rename(ctx context.Context, oldName, newName string) error
	ListAll(ctx context.Context, prefix string) ([]string, error)
	CacheKeys() []string
}

// FactoryAdapter adapts *config.Factory to ConfigFactoryInterface.
type FactoryAdapter struct{ *config.Factory }

// Get is get().
func (f FactoryAdapter) Get(ctx context.Context, name string) (ConfigObject, error) {
	return f.Factory.Get(ctx, name)
}

// GetEditable is getEditable().
func (f FactoryAdapter) GetEditable(ctx context.Context, name string) (ConfigObject, error) {
	return f.Factory.GetEditable(ctx, name)
}

// LoadMultiple is loadMultiple().
func (f FactoryAdapter) LoadMultiple(ctx context.Context, names []string) ([]ConfigObject, error) {
	m, err := f.Factory.LoadMultiple(ctx, names)
	if err != nil {
		return nil, err
	}
	out := []ConfigObject{}
	for _, n := range names {
		if c, ok := m[n]; ok {
			out = append(out, c)
		}
	}
	return out, nil
}

// ConfigEntityStorageInterface is Drupal\Core\Config\Entity\ConfigEntityStorageInterface.
type ConfigEntityStorageInterface interface {
	coreentity.StorageInterface
	CreateFromStorageRecord(ctx context.Context, values *phparray.Array) (ConfigEntityInterface, error)
	UpdateFromStorageRecord(ctx context.Context, e ConfigEntityInterface, values *phparray.Array) (ConfigEntityInterface, error)
	LoadOverrideFree(ctx context.Context, id any) (ConfigEntityInterface, error)
	LoadMultipleOverrideFree(ctx context.Context, ids []any) ([]coreentity.EntityInterface, error)
}

// ConfigEntityStorage is Drupal\Core\Config\Entity\ConfigEntityStorage.
type ConfigEntityStorage struct {
	coreentity.StorageBase

	configFactory   ConfigFactoryInterface
	languageManager language.ManagerInterface
	overrideFree    bool
}

var _ ConfigEntityStorageInterface = (*ConfigEntityStorage)(nil)

// NewConfigEntityStorage is `new ConfigEntityStorage($entity_type, $config_factory,
// $uuid_service, $language_manager, $memory_cache)`; services are given to the entities it
// creates.
func NewConfigEntityStorage(entityType coreentity.EntityTypeInterface, configFactory ConfigFactoryInterface, uuidService interface{ Generate() string }, languageManager language.ManagerInterface, memoryCache coreentity.MemoryCacheInterface, services *coreentity.Services) *ConfigEntityStorage {
	s := &ConfigEntityStorage{configFactory: configFactory, languageManager: languageManager}
	s.Init(s, entityType, memoryCache, services)
	s.SetUUIDService(uuidService)
	return s
}

// InitConfigStorage is the constructor for a subclass that embeds ConfigEntityStorage:
// this is the outermost storage, whose MapFromStorageRecords and MapToStorageRecord (when
// it has them) replace ConfigEntityStorage's.
func (s *ConfigEntityStorage) InitConfigStorage(this coreentity.StorageImplementation, entityType coreentity.EntityTypeInterface, configFactory ConfigFactoryInterface, uuidService interface{ Generate() string }, languageManager language.ManagerInterface, memoryCache coreentity.MemoryCacheInterface, services *coreentity.Services) {
	s.configFactory, s.languageManager = configFactory, languageManager
	s.Init(this, entityType, memoryCache, services)
	s.SetUUIDService(uuidService)
}

// ConfigStorageServices are the services ConfigEntityStorage::createInstance() takes from
// the container: the config factory and the entity memory cache.
func ConfigStorageServices(s *coreentity.Services) (ConfigFactoryInterface, coreentity.MemoryCacheInterface, error) {
	cf, _ := s.Service("config.factory").(ConfigFactoryInterface)
	if f, ok := s.Service("config.factory").(*config.Factory); ok {
		cf = FactoryAdapter{f}
	}
	mc, _ := s.Service("entity.memory_cache").(coreentity.MemoryCacheInterface)
	if cf == nil || mc == nil {
		return nil, nil, coreentity.Errorf(coreentity.ErrLogic, "the config.factory and entity.memory_cache services are needed for config entity storage")
	}
	return cf, mc, nil
}

// StorageRecordMapper is mapFromStorageRecords() and mapToStorageRecord() of a config
// entity storage subclass (FieldConfigStorageBase converts field settings).
type StorageRecordMapper interface {
	MapFromStorageRecords(records []*phparray.Array) ([]coreentity.EntityInterface, error)
	MapToStorageRecord(e coreentity.EntityInterface) (*phparray.Array, error)
}

func (s *ConfigEntityStorage) mapFromStorageRecords(records []*phparray.Array) ([]coreentity.EntityInterface, error) {
	if m, ok := s.This().(StorageRecordMapper); ok {
		return m.MapFromStorageRecords(records)
	}
	return s.MapFromStorageRecords(records)
}

func (s *ConfigEntityStorage) mapToStorageRecord(e coreentity.EntityInterface) (*phparray.Array, error) {
	if m, ok := s.This().(StorageRecordMapper); ok {
		return m.MapToStorageRecord(e)
	}
	return s.MapToStorageRecord(e)
}

// MapToStorageRecord is mapToStorageRecord(): the entity's toArray().
func (s *ConfigEntityStorage) MapToStorageRecord(e coreentity.EntityInterface) (*phparray.Array, error) {
	return e.ToArray()
}

// configEntityStorageHandler is ConfigEntityStorage::createInstance().
func configEntityStorageHandler(s *coreentity.Services, et coreentity.EntityTypeInterface) (any, error) {
	cf, _ := s.Service("config.factory").(ConfigFactoryInterface)
	if f, ok := s.Service("config.factory").(*config.Factory); ok {
		cf = FactoryAdapter{f}
	}
	mc, _ := s.Service("entity.memory_cache").(coreentity.MemoryCacheInterface)
	if cf == nil || mc == nil {
		return nil, coreentity.Errorf(coreentity.ErrLogic, "the config.factory and entity.memory_cache services are needed for config entity storage")
	}
	return NewConfigEntityStorage(et, cf, s.UUID, s.LanguageManager, mc, s), nil
}

func (s *ConfigEntityStorage) configEntityType() ConfigEntityTypeInterface {
	ct, _ := s.EntityType().(ConfigEntityTypeInterface)
	return ct
}

// Prefix is getPrefix().
func (s *ConfigEntityStorage) Prefix() string {
	p := ""
	if ct := s.configEntityType(); ct != nil {
		p, _ = ct.ConfigPrefix()
	}
	return p + "."
}

// IDFromConfigName is getIDFromConfigName().
func IDFromConfigName(configName, configPrefix string) string {
	p := configPrefix + "."
	if len(configName) < len(p) {
		return ""
	}
	return configName[len(p):]
}

// DoLoadMultiple is doLoadMultiple().
func (s *ConfigEntityStorage) DoLoadMultiple(ctx context.Context, ids []any) ([]coreentity.EntityInterface, error) {
	prefix := s.Prefix()
	var names []string
	if ids == nil {
		var err error
		if names, err = s.configFactory.ListAll(ctx, prefix); err != nil {
			return nil, err
		}
	} else {
		for _, id := range ids {
			names = append(names, prefix+phparray.ScalarString(id))
		}
	}
	configs, err := s.configFactory.LoadMultiple(ctx, names)
	if err != nil {
		return nil, err
	}
	var records []*phparray.Array
	byID := map[string]ConfigObject{}
	for _, c := range configs {
		id := phparray.ScalarString(c.Get(s.IDKey()))
		var rec any
		if s.overrideFree {
			rec = c.Original("", false)
		} else {
			rec = c.Get("")
		}
		r, _ := rec.(*phparray.Array)
		if r == nil {
			r = phparray.New()
		}
		records = append(records, r)
		byID[id] = c
	}
	entities, err := s.mapFromStorageRecords(records)
	if err != nil {
		return nil, err
	}
	for _, e := range entities {
		c := byID[phparray.ScalarString(e.ID())]
		if c == nil {
			continue
		}
		self := "config:" + c.Name()
		var tags []string
		for _, t := range c.CacheTags() {
			if t != self {
				tags = append(tags, t)
			}
		}
		m := &cache.CacheableMetadata{}
		m.SetCacheContexts(c.CacheContexts())
		m.SetCacheTags(tags)
		m.SetCacheMaxAge(c.CacheMaxAge())
		e.EntityBase().CacheableMetadata.Merge(m)
	}
	return entities, nil
}

// DoCreate is doCreate(): the current language is the default langcode.
func (s *ConfigEntityStorage) DoCreate(ctx context.Context, values *phparray.Array) (coreentity.EntityInterface, error) {
	if k := s.LangcodeKey(); !values.Has(k) && s.languageManager != nil {
		values.Set(k, s.languageManager.CurrentLanguage(language.TypeInterface).ID())
	}
	return s.StorageBase.DoCreate(ctx, values)
}

// DoDelete is doDelete().
func (s *ConfigEntityStorage) DoDelete(ctx context.Context, entities []coreentity.EntityInterface) error {
	for _, e := range entities {
		c, err := s.configFactory.GetEditable(ctx, s.Prefix()+phparray.ScalarString(e.ID()))
		if err != nil {
			return err
		}
		if err := c.Delete(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Save is save(): the entity needs an ID of at most MaxIDLength bytes.
func (s *ConfigEntityStorage) Save(ctx context.Context, e coreentity.EntityInterface) (int, error) {
	id := e.ID()
	if id == nil || id == "" {
		return 0, coreentity.Errorf(coreentity.ErrEntityMalformed, "The entity does not have an ID.")
	}
	if sid := phparray.ScalarString(id); len(sid) > MaxIDLength {
		return 0, coreentity.Errorf(coreentity.ErrConfigEntityIDLength, "Configuration entity ID %s exceeds maximum allowed length of %d characters.", sid, MaxIDLength)
	}
	return s.StorageBase.Save(ctx, e)
}

// DoSave is doSave().
func (s *ConfigEntityStorage) DoSave(ctx context.Context, id any, e coreentity.EntityInterface) (int, error) {
	isNew := e.IsNew()
	prefix := s.Prefix()
	name := prefix + phparray.ScalarString(e.ID())
	if !phparray.Identical(id, e.ID()) {
		if err := s.configFactory.Rename(ctx, prefix+phparray.ScalarString(id), name); err != nil {
			return 0, err
		}
	}
	c, err := s.configFactory.GetEditable(ctx, name)
	if err != nil {
		return 0, err
	}
	record, err := s.mapToStorageRecord(e)
	if err != nil {
		return 0, err
	}
	if err := c.SetData(record); err != nil {
		return 0, err
	}
	if err := c.Save(ctx); err != nil {
		return 0, err
	}
	saved, _ := c.Get("").(*phparray.Array)
	if saved == nil {
		saved = phparray.New()
	}
	data, err := s.mapFromStorageRecords([]*phparray.Array{saved})
	if err != nil {
		return 0, err
	}
	if len(data) > 0 {
		updated, _ := data[0].(ConfigEntityInterface)
		ce, _ := e.(ConfigEntityInterface)
		if updated != nil && ce != nil {
			for _, k := range saved.Keys() {
				p := phparray.ScalarString(k)
				if _, err := ce.Set(p, updated.Get(p)); err != nil {
					return 0, err
				}
			}
		}
	}
	if isNew {
		return coreentity.SavedNew, nil
	}
	return coreentity.SavedUpdated, nil
}

// Has is has().
func (s *ConfigEntityStorage) Has(ctx context.Context, id any, _ coreentity.EntityInterface) (bool, error) {
	c, err := s.configFactory.Get(ctx, s.Prefix()+phparray.ScalarString(id))
	if err != nil {
		return false, err
	}
	return !c.IsNew(), nil
}

// HasData is hasData().
func (s *ConfigEntityStorage) HasData(ctx context.Context) (bool, error) {
	names, err := s.configFactory.ListAll(ctx, s.Prefix())
	return len(names) > 0, err
}

// BuildCacheID is buildCacheId(): the config factory's cache keys are part of it.
func (s *ConfigEntityStorage) BuildCacheID(id any) string {
	keys := ""
	if !s.overrideFree {
		keys = strings.Join(s.configFactory.CacheKeys(), ":")
	}
	return s.StorageBase.BuildCacheID(id) + ":" + keys
}

// ResetCache is resetCache(): config entities are cached as a whole.
func (s *ConfigEntityStorage) ResetCache([]any) {
	if s.EntityType().IsStaticallyCacheable() && s.MemoryCache() != nil {
		_ = s.MemoryCache().InvalidateTags(context.Background(), []string{"entity.memory_cache:" + s.EntityTypeID()})
	}
}

// InvokeHook is invokeHook(): hook_entity_HOOK() also gets the entity type ID.
func (s *ConfigEntityStorage) InvokeHook(ctx context.Context, hookName string, e coreentity.EntityInterface) error {
	mh := s.ModuleHandler()
	if mh == nil {
		return nil
	}
	if _, err := mh.InvokeAll(ctx, s.EntityTypeID()+"_"+hookName, e); err != nil {
		return err
	}
	_, err := mh.InvokeAll(ctx, "entity_"+hookName, e, s.EntityTypeID())
	return err
}

// QueryServiceName is getQueryServiceName().
func (s *ConfigEntityStorage) QueryServiceName() string { return "entity.query.config" }

// CreateFromStorageRecord is createFromStorageRecord().
func (s *ConfigEntityStorage) CreateFromStorageRecord(ctx context.Context, values *phparray.Array) (ConfigEntityInterface, error) {
	return s.doCreateFromStorageRecord(ctx, values, false)
}

func (s *ConfigEntityStorage) doCreateFromStorageRecord(ctx context.Context, values *phparray.Array, syncing bool) (ConfigEntityInterface, error) {
	values = values.Copy()
	if k := s.UUIDKey(); k != "" && values.Value(k) == nil {
		if u := s.Services().UUID; u != nil {
			values.Set(k, u.Generate())
		}
	}
	data, err := s.mapFromStorageRecords([]*phparray.Array{values})
	if err != nil {
		return nil, err
	}
	ce, ok := data[0].(ConfigEntityInterface)
	if !ok {
		return nil, coreentity.Errorf(coreentity.ErrLogic, "%s is not a config entity class", coreentity.ClassOf(data[0]))
	}
	ce.SetOriginal(coreentity.Clone(ce))
	ce.SetSyncing(syncing)
	ce.EnforceIsNew(true)
	if err := ce.PostCreate(ctx, s); err != nil {
		return nil, err
	}
	if err := s.InvokeHook(ctx, "create", ce); err != nil {
		return nil, err
	}
	return ce, nil
}

// UpdateFromStorageRecord is updateFromStorageRecord().
func (s *ConfigEntityStorage) UpdateFromStorageRecord(_ context.Context, e ConfigEntityInterface, values *phparray.Array) (ConfigEntityInterface, error) {
	e.SetOriginal(coreentity.Clone(e))
	data, err := s.mapFromStorageRecords([]*phparray.Array{values})
	if err != nil {
		return nil, err
	}
	updated, _ := data[0].(ConfigEntityInterface)
	idKey := s.EntityType().Key("id")
	var properties []string
	if ct := s.configEntityType(); ct != nil {
		if p := ct.PropertiesToExport(updated.Get(idKey)); p != nil {
			for _, k := range p.Keys() {
				properties = append(properties, phparray.ScalarString(k))
			}
		}
	}
	if len(properties) == 0 {
		for _, k := range values.Keys() {
			properties = append(properties, phparray.ScalarString(k))
		}
	}
	for _, p := range properties {
		if p == s.UUIDKey() {
			continue
		}
		if _, err := e.Set(p, updated.Get(p)); err != nil {
			return nil, err
		}
	}
	return e, nil
}

// LoadOverrideFree is loadOverrideFree().
func (s *ConfigEntityStorage) LoadOverrideFree(ctx context.Context, id any) (ConfigEntityInterface, error) {
	entities, err := s.LoadMultipleOverrideFree(ctx, []any{id})
	if err != nil {
		return nil, err
	}
	e, _ := coreentity.FindByID(entities, id).(ConfigEntityInterface)
	return e, nil
}

// LoadMultipleOverrideFree is loadMultipleOverrideFree().
func (s *ConfigEntityStorage) LoadMultipleOverrideFree(ctx context.Context, ids []any) ([]coreentity.EntityInterface, error) {
	s.overrideFree = true
	defer func() { s.overrideFree = false }()
	return s.LoadMultiple(ctx, ids)
}
