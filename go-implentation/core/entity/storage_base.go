package entity

import (
	"context"
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/hook"
)

// HookInvoker is the part of the module handler storages use to run hooks with arguments
// passed by reference (hook_entity_load()).
type HookInvoker interface {
	InvokeAllWith(ctx context.Context, hookName string, callback func(l hook.Listener, module string) error) error
}

// MemoryCacheInterface is Drupal\Core\Cache\MemoryCache\MemoryCacheInterface as storages
// use it (*cache.MemoryCache implements it).
type MemoryCacheInterface interface {
	Get(ctx context.Context, cid string, allowInvalid bool) (*cache.Item, error)
	Set(ctx context.Context, cid string, data any, expire int64, tags []string) error
	Delete(ctx context.Context, cid string) error
	InvalidateTags(ctx context.Context, tags []string) error
}

// StorageImplementation is what a concrete storage provides to StorageBase: the abstract
// methods of EntityStorageBase, and the overridable ones StorageBase implements by default.
type StorageImplementation interface {
	StorageInterface
	// DoLoadMultiple is doLoadMultiple(): nil ids loads every entity.
	DoLoadMultiple(ctx context.Context, ids []any) ([]EntityInterface, error)
	// Has is has().
	Has(ctx context.Context, id any, e EntityInterface) (bool, error)
	// DoDelete is doDelete().
	DoDelete(ctx context.Context, entities []EntityInterface) error
	// DoSave is doSave().
	DoSave(ctx context.Context, id any, e EntityInterface) (int, error)
	// QueryServiceName is getQueryServiceName().
	QueryServiceName() string

	DoCreate(ctx context.Context, values *phparray.Array) (EntityInterface, error)
	PreLoad(ctx context.Context, ids *[]any) ([]EntityInterface, error)
	PostLoad(ctx context.Context, entities []EntityInterface) error
	DoPreSave(ctx context.Context, e EntityInterface) (any, error)
	DoPostSave(ctx context.Context, e EntityInterface, update bool) error
	InvokeHook(ctx context.Context, hookName string, e EntityInterface) error
}

// StorageBase is Drupal\Core\Entity\EntityStorageBase.
type StorageBase struct {
	this StorageImplementation

	entityTypeID       string
	entityType         EntityTypeInterface
	idKey              string
	uuidKey            string
	langcodeKey        string
	uuidService        interface{ Generate() string }
	baseEntityClass    string
	memoryCache        MemoryCacheInterface
	memoryCacheTag     string
	uuidMemoryCacheTag string
	services           *Services
	moduleHandler      ModuleHandler
}

// Init is EntityStorageBase::__construct() for the outermost storage value this.
func (s *StorageBase) Init(this StorageImplementation, entityType EntityTypeInterface, memoryCache MemoryCacheInterface, services *Services) {
	s.this = this
	s.entityTypeID = entityType.ID()
	s.entityType = entityType
	s.baseEntityClass = entityType.Class()
	s.idKey = entityType.Key("id")
	s.uuidKey = entityType.Key("uuid")
	s.langcodeKey = entityType.Key("langcode")
	s.memoryCache = memoryCache
	s.memoryCacheTag = "entity.memory_cache:" + s.entityTypeID
	s.uuidMemoryCacheTag = "entity.memory_cache:uuid:" + s.entityTypeID
	if services == nil {
		services = &Services{}
	}
	s.services = services
	s.moduleHandler = services.ModuleHandler
}

// This returns the outermost storage value.
func (s *StorageBase) This() StorageImplementation { return s.this }

// Services returns the services given to the entities this storage creates.
func (s *StorageBase) Services() *Services { return s.services }

// SetUUIDService sets the UUID service (the subclass constructors' $uuid_service).
func (s *StorageBase) SetUUIDService(u interface{ Generate() string }) { s.uuidService = u }

// SetModuleHandler is EntityHandlerBase::setModuleHandler().
func (s *StorageBase) SetModuleHandler(m ModuleHandler) { s.moduleHandler = m }

// ModuleHandler is EntityHandlerBase::moduleHandler().
func (s *StorageBase) ModuleHandler() ModuleHandler { return s.moduleHandler }

// IDKey, UUIDKey and LangcodeKey are the entity keys the storage was built with.
func (s *StorageBase) IDKey() string       { return s.idKey }
func (s *StorageBase) UUIDKey() string     { return s.uuidKey }
func (s *StorageBase) LangcodeKey() string { return s.langcodeKey }

// MemoryCache returns the storage's memory cache.
func (s *StorageBase) MemoryCache() MemoryCacheInterface { return s.memoryCache }

// EntityClass is getEntityClass().
func (s *StorageBase) EntityClass(string) (string, error) { return s.baseEntityClass, nil }

// EntityTypeID is getEntityTypeId().
func (s *StorageBase) EntityTypeID() string { return s.entityTypeID }

// EntityType is getEntityType().
func (s *StorageBase) EntityType() EntityTypeInterface { return s.entityType }

// BuildCacheID is buildCacheId().
func (s *StorageBase) BuildCacheID(id any) string {
	return fmt.Sprintf("values:%s:%s", s.entityTypeID, phparray.ScalarString(id))
}

// cacheID calls the outermost storage's buildCacheId().
func (s *StorageBase) cacheID(id any) string {
	if b, ok := s.this.(interface{ BuildCacheID(any) string }); ok {
		return b.BuildCacheID(id)
	}
	return s.BuildCacheID(id)
}

// LoadUnchanged is loadUnchanged().
func (s *StorageBase) LoadUnchanged(ctx context.Context, id any) (EntityInterface, error) {
	s.this.ResetCache([]any{id})
	return s.this.Load(ctx, id)
}

// ResetCache is resetCache(): nil ids resets everything.
func (s *StorageBase) ResetCache(ids []any) {
	ctx := context.Background()
	if s.memoryCache == nil {
		return
	}
	if s.entityType.IsStaticallyCacheable() && ids != nil {
		_ = s.memoryCache.InvalidateTags(ctx, []string{s.uuidMemoryCacheTag})
		for _, id := range ids {
			_ = s.memoryCache.Delete(ctx, s.cacheID(id))
		}
		return
	}
	_ = s.memoryCache.InvalidateTags(ctx, []string{s.memoryCacheTag, s.uuidMemoryCacheTag})
}

// FromStaticCache is getFromStaticCache().
func (s *StorageBase) FromStaticCache(ctx context.Context, ids []any) []EntityInterface {
	var out []EntityInterface
	if s.memoryCache == nil {
		return out
	}
	for _, id := range ids {
		if it, _ := s.memoryCache.Get(ctx, s.cacheID(id), false); it != nil {
			if e, ok := it.Data.(EntityInterface); ok {
				out = append(out, e)
			}
		}
	}
	return out
}

// SetStaticCache is setStaticCache().
func (s *StorageBase) SetStaticCache(ctx context.Context, entities []EntityInterface) {
	if s.memoryCache == nil || !s.entityType.IsStaticallyCacheable() {
		return
	}
	hasUUID := s.entityType.HasKey("uuid")
	for _, e := range entities {
		_ = s.memoryCache.Set(ctx, s.cacheID(e.ID()), e, cache.Permanent, []string{s.memoryCacheTag})
		if hasUUID {
			_ = s.memoryCache.Set(ctx, fmt.Sprintf("uuid_lookup:%s:%s", s.entityTypeID, e.UUID()), []any{e.ID()}, cache.Permanent, []string{s.uuidMemoryCacheTag})
		}
	}
}

// setStaticCache calls the outermost storage's setStaticCache().
func (s *StorageBase) setStaticCache(ctx context.Context, entities []EntityInterface) {
	if o, ok := s.this.(interface {
		SetStaticCache(context.Context, []EntityInterface)
	}); ok {
		o.SetStaticCache(ctx, entities)
		return
	}
	s.SetStaticCache(ctx, entities)
}

// InvokeHook is invokeHook(): hook_ENTITY_TYPE_HOOK() then hook_entity_HOOK().
func (s *StorageBase) InvokeHook(ctx context.Context, hookName string, e EntityInterface) error {
	if s.moduleHandler == nil {
		return nil
	}
	if _, err := s.moduleHandler.InvokeAll(ctx, s.entityTypeID+"_"+hookName, e); err != nil {
		return err
	}
	_, err := s.moduleHandler.InvokeAll(ctx, "entity_"+hookName, e)
	return err
}

// Create is create().
func (s *StorageBase) Create(ctx context.Context, values *phparray.Array) (EntityInterface, error) {
	if values == nil {
		values = phparray.New()
	}
	class, err := s.this.EntityClass("")
	if err != nil {
		return nil, err
	}
	if err := Static(class).PreCreate(s.this, values); err != nil {
		return nil, err
	}
	if s.uuidKey != "" && s.uuidService != nil && values.Value(s.uuidKey) == nil {
		values.Set(s.uuidKey, s.uuidService.Generate())
	}
	e, err := s.this.DoCreate(ctx, values)
	if err != nil {
		return nil, err
	}
	e.EnforceIsNew(true)
	if err := e.PostCreate(ctx, s.this); err != nil {
		return nil, err
	}
	if err := s.this.InvokeHook(ctx, "create", e); err != nil {
		return nil, err
	}
	return e, nil
}

// DoCreate is doCreate(): `new $entity_class($values, $entity_type_id)`.
func (s *StorageBase) DoCreate(_ context.Context, values *phparray.Array) (EntityInterface, error) {
	class, err := s.this.EntityClass("")
	if err != nil {
		return nil, err
	}
	return NewEntity(class, values, s.entityTypeID, s.services)
}

// NewContentEntity is `new $class($values, $entity_type_id, $bundle, $translations)` for a
// registered content entity class; classes without a content constructor get NewEntity.
func NewContentEntity(class string, values *phparray.Array, entityTypeID, bundle string, translations []string, s *Services) (EntityInterface, error) {
	c := LookupClass(class)
	if c == nil {
		return nil, Errorf(ErrLogic, `Class "%s" not found`, class)
	}
	if c.Abstract {
		return nil, Errorf(ErrLogic, "Cannot instantiate abstract class %s", c.Name)
	}
	ctor := contentConstructor(class)
	if ctor == nil {
		return NewEntity(class, values, entityTypeID, s)
	}
	e := ctor(values, entityTypeID, bundle, translations, s)
	e.EntityBase().class = c.Name
	return e, nil
}

// NewEntity is `new $class($values, $entity_type_id)` for a registered entity class.
func NewEntity(class string, values *phparray.Array, entityTypeID string, s *Services) (EntityInterface, error) {
	c := LookupClass(class)
	if c == nil {
		return nil, Errorf(ErrLogic, `Class "%s" not found`, class)
	}
	if c.Abstract {
		return nil, Errorf(ErrLogic, "Cannot instantiate abstract class %s", c.Name)
	}
	ctor := constructor(class)
	if ctor == nil {
		return nil, Errorf(ErrLogic, "Class %s has no Go constructor", c.Name)
	}
	e, err := ctor(values, entityTypeID, s)
	if err != nil {
		return nil, err
	}
	e.EntityBase().class = c.Name
	return e, nil
}

// Load is load().
func (s *StorageBase) Load(ctx context.Context, id any) (EntityInterface, error) {
	if id == nil {
		return nil, Errorf(ErrLogic, `Cannot load the "%s" entity with NULL ID.`, s.entityTypeID)
	}
	entities, err := s.this.LoadMultiple(ctx, []any{id})
	if err != nil {
		return nil, err
	}
	return FindByID(entities, id), nil
}

// FindByID returns the entity with the given ID (PHP's $entities[$id]), or nil.
func FindByID(entities []EntityInterface, id any) EntityInterface {
	k, _ := phparray.NormalizeKey(id)
	for _, e := range entities {
		if ek, _ := phparray.NormalizeKey(e.ID()); ek == k {
			return e
		}
	}
	return nil
}

// idSet is an ordered set of entity IDs as PHP array keys.
func idKey(id any) any {
	k, _ := phparray.NormalizeKey(id)
	return k
}

// without is array_diff($ids, array_keys($entities)).
func without(ids []any, entities []EntityInterface) []any {
	have := map[any]bool{}
	for _, e := range entities {
		have[idKey(e.ID())] = true
	}
	out := []any{}
	for _, id := range ids {
		if !have[idKey(id)] {
			out = append(out, id)
		}
	}
	return out
}

// addMissing is `$entities += $more` on lists keyed by ID.
func addMissing(entities, more []EntityInterface) []EntityInterface {
	have := map[any]bool{}
	for _, e := range entities {
		have[idKey(e.ID())] = true
	}
	for _, e := range more {
		if k := idKey(e.ID()); !have[k] {
			have[k] = true
			entities = append(entities, e)
		}
	}
	return entities
}

// LoadMultiple is loadMultiple(): nil ids loads every entity. PHP's Fiber-based batching
// has no Go counterpart.
func (s *StorageBase) LoadMultiple(ctx context.Context, ids []any) ([]EntityInterface, error) {
	var entities []EntityInterface
	requested := ids
	if len(ids) > 0 && s.entityType.IsStaticallyCacheable() {
		entities = addMissing(entities, s.FromStaticCache(ctx, ids))
		ids = without(ids, entities)
	}
	if ids == nil || len(ids) > 0 {
		pre, err := s.this.PreLoad(ctx, &ids)
		if err != nil {
			return nil, err
		}
		if len(pre) > 0 {
			entities = addMissing(entities, pre)
			if ids != nil {
				ids = without(ids, entities)
			}
			s.setStaticCache(ctx, pre)
		}
	}
	if ids == nil || len(ids) > 0 {
		queried, err := s.this.DoLoadMultiple(ctx, ids)
		if err != nil {
			return nil, err
		}
		if len(queried) > 0 {
			if err := s.this.PostLoad(ctx, queried); err != nil {
				return nil, err
			}
			entities = addMissing(entities, queried)
			s.setStaticCache(ctx, queried)
		}
	}
	if len(requested) > 0 {
		// Return the entities in the order of the requested IDs, dropping duplicates and
		// missing ones (array_flip()).
		ordered := []EntityInterface{}
		seen := map[any]bool{}
		for _, id := range requested {
			k := idKey(id)
			if seen[k] {
				continue
			}
			seen[k] = true
			if e := FindByID(entities, id); e != nil {
				ordered = append(ordered, e)
			}
		}
		entities = ordered
	}
	if entities == nil {
		entities = []EntityInterface{}
	}
	return entities, nil
}

// PreLoad is preLoad().
func (s *StorageBase) PreLoad(context.Context, *[]any) ([]EntityInterface, error) { return nil, nil }

// entitiesByClass is getEntitiesByClass().
func entitiesByClass(entities []EntityInterface) ([]string, map[string][]EntityInterface) {
	var order []string
	by := map[string][]EntityInterface{}
	for _, e := range entities {
		c := ClassOf(e)
		if _, ok := by[c]; !ok {
			order = append(order, c)
		}
		by[c] = append(by[c], e)
	}
	return order, by
}

// ClassOf is get_class($entity): the class the entity was created as.
func ClassOf(e EntityInterface) string { return e.EntityBase().class }

// PostLoad is postLoad(): the classes' postLoad(), then hook_entity_load() and
// hook_ENTITY_TYPE_load().
func (s *StorageBase) PostLoad(ctx context.Context, entities []EntityInterface) error {
	order, by := entitiesByClass(entities)
	for _, class := range order {
		if err := Static(class).PostLoad(s.this, by[class]); err != nil {
			return err
		}
	}
	if hi, ok := s.moduleHandler.(HookInvoker); ok {
		if err := hi.InvokeAllWith(ctx, "entity_load", func(l hook.Listener, _ string) error {
			_, err := l(entities, s.entityTypeID)
			return err
		}); err != nil {
			return err
		}
		return hi.InvokeAllWith(ctx, s.entityTypeID+"_load", func(l hook.Listener, _ string) error {
			_, err := l(entities)
			return err
		})
	}
	return nil
}

// MapFromStorageRecords is mapFromStorageRecords().
func (s *StorageBase) MapFromStorageRecords(records []*phparray.Array) ([]EntityInterface, error) {
	var out []EntityInterface
	for _, r := range records {
		class, err := s.this.EntityClass("")
		if err != nil {
			return nil, err
		}
		e, err := NewEntity(class, r, s.entityTypeID, s.services)
		if err != nil {
			return nil, err
		}
		if e.ID() == nil {
			return nil, Errorf(ErrEntityMalformed, "The entity does not have an ID.")
		}
		out = addMissing(out, []EntityInterface{e})
	}
	return out, nil
}

// Delete is delete().
func (s *StorageBase) Delete(ctx context.Context, entities []EntityInterface) error {
	if len(entities) == 0 {
		return nil
	}
	order, by := entitiesByClass(entities)
	for _, class := range order {
		items := by[class]
		st := Static(class)
		if err := st.CallPreDelete(ctx, s.this, items); err != nil {
			return err
		}
		for _, e := range items {
			if err := s.this.InvokeHook(ctx, "predelete", e); err != nil {
				return err
			}
		}
		if err := s.this.DoDelete(ctx, items); err != nil {
			return err
		}
		ids := make([]any, len(items))
		for i, e := range items {
			ids[i] = e.ID()
		}
		s.this.ResetCache(ids)
		if err := st.CallPostDelete(ctx, s.this, items); err != nil {
			return err
		}
		for _, e := range items {
			if err := s.this.InvokeHook(ctx, "delete", e); err != nil {
				return err
			}
		}
	}
	return nil
}

// Save is save().
func (s *StorageBase) Save(ctx context.Context, e EntityInterface) (int, error) {
	isNew := e.IsNew()
	id, err := s.this.DoPreSave(ctx, e)
	if err != nil {
		return 0, err
	}
	ret, err := s.this.DoSave(ctx, id, e)
	if err != nil {
		return 0, err
	}
	if err := s.this.DoPostSave(ctx, e, !isNew); err != nil {
		return 0, err
	}
	return ret, nil
}

// DoPreSave is doPreSave().
func (s *StorageBase) DoPreSave(ctx context.Context, e EntityInterface) (any, error) {
	id := e.ID()
	if o := e.OriginalID(); o != nil {
		id = o
	}
	exists, err := s.this.Has(ctx, id, e)
	if err != nil {
		return nil, err
	}
	if exists && e.IsNew() {
		return nil, Errorf(ErrEntityStorage, "'%s' entity with ID '%s' already exists.", s.entityTypeID, phparray.ScalarString(id))
	}
	if exists && e.Original() == nil {
		orig, err := s.this.LoadUnchanged(ctx, id)
		if err != nil {
			return nil, err
		}
		e.SetOriginal(orig)
	}
	if err := e.PreSave(ctx, s.this); err != nil {
		return nil, err
	}
	if err := s.this.InvokeHook(ctx, "presave", e); err != nil {
		return nil, err
	}
	return id, nil
}

// DoPostSave is doPostSave().
func (s *StorageBase) DoPostSave(ctx context.Context, e EntityInterface, update bool) error {
	s.this.ResetCache([]any{e.ID()})
	e.EnforceIsNew(false)
	if err := e.PostSave(ctx, s.this, update); err != nil {
		return err
	}
	h := "insert"
	if update {
		h = "update"
	}
	if err := s.this.InvokeHook(ctx, h, e); err != nil {
		return err
	}
	e.SetOriginalID(e.ID())
	e.SetOriginal(nil)
	return nil
}

// Restore is restore().
func (s *StorageBase) Restore(ctx context.Context, e EntityInterface) error {
	_, err := s.this.DoSave(ctx, e.ID(), e)
	return err
}

// BuildPropertyQuery is buildPropertyQuery().
func (s *StorageBase) BuildPropertyQuery(q QueryInterface, values *phparray.Array) {
	for k, v := range values.All() {
		list, ok := v.(*phparray.Array)
		if !ok {
			list = phparray.List(v)
		}
		q.Condition(phparray.ScalarString(k), list, "IN", "")
	}
}

// LoadByProperties is loadByProperties().
func (s *StorageBase) LoadByProperties(ctx context.Context, values *phparray.Array) ([]EntityInterface, error) {
	if values == nil {
		values = phparray.New()
	}
	cid := ""
	if s.memoryCache != nil && s.entityType.IsStaticallyCacheable() && values.Len() == 1 {
		if u, ok := values.Value("uuid").(string); ok {
			cid = fmt.Sprintf("uuid_lookup:%s:%s", s.entityTypeID, u)
			if it, _ := s.memoryCache.Get(ctx, cid, false); it != nil {
				if ids, ok := it.Data.([]any); ok && ids != nil {
					return s.this.LoadMultiple(ctx, ids)
				}
				if a, ok := it.Data.(*phparray.Array); ok && a != nil {
					return s.this.LoadMultiple(ctx, a.Values())
				}
				return []EntityInterface{}, nil
			}
		}
	}
	q, err := s.this.Query("AND")
	if err != nil {
		return nil, err
	}
	q.AccessCheck(false)
	if bp, ok := s.this.(interface {
		BuildPropertyQuery(QueryInterface, *phparray.Array)
	}); ok {
		bp.BuildPropertyQuery(q, values)
	} else {
		s.BuildPropertyQuery(q, values)
	}
	res, err := q.Execute(ctx)
	if err != nil {
		return nil, err
	}
	result, _ := res.(*phparray.Array)
	if cid != "" {
		_ = s.memoryCache.Set(ctx, cid, result, cache.Permanent, []string{s.uuidMemoryCacheTag})
	}
	if !phparray.ToBool(result) {
		return []EntityInterface{}, nil
	}
	return s.this.LoadMultiple(ctx, result.Values())
}

// HasData is hasData().
func (s *StorageBase) HasData(ctx context.Context) (bool, error) {
	q, err := s.this.Query("AND")
	if err != nil {
		return false, err
	}
	zero, one := 0, 1
	res, err := q.AccessCheck(false).Range(&zero, &one).Execute(ctx)
	if err != nil {
		return false, err
	}
	return phparray.ToBool(res), nil
}

// queryFactory returns the entity query factory service of the storage.
func (s *StorageBase) queryFactory() (QueryFactoryInterface, error) {
	name := s.this.QueryServiceName()
	f, ok := s.services.Service(name).(QueryFactoryInterface)
	if !ok {
		return nil, Errorf(ErrLogic, "the entity query service %s is not available", name)
	}
	return f, nil
}

// Query is getQuery().
func (s *StorageBase) Query(conjunction string) (QueryInterface, error) {
	f, err := s.queryFactory()
	if err != nil {
		return nil, err
	}
	return f.Get(s.entityType, conjunction)
}

// AggregateQuery is getAggregateQuery().
func (s *StorageBase) AggregateQuery(conjunction string) (QueryInterface, error) {
	f, err := s.queryFactory()
	if err != nil {
		return nil, err
	}
	return f.GetAggregate(s.entityType, conjunction)
}
