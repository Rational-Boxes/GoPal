package keyvaluestore

import (
	"context"
	"sort"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
)

// ClassKeyValueEntityStorage is the PHP class name of KeyValueEntityStorage.
const ClassKeyValueEntityStorage = entity.ClassKeyValueEntityStorage

// MaxIDLength is KeyValueEntityStorage::MAX_ID_LENGTH.
const MaxIDLength = 128

func init() {
	// entity registers the class name for its class hierarchy; this adds the constructor
	// the entity type manager uses for the storage handler.
	entity.RegisterClass(entity.Class{
		Name:   ClassKeyValueEntityStorage,
		Parent: entity.ClassEntityStorageBase,
		Handler: func(s *entity.Services, entityType entity.EntityTypeInterface) (any, error) {
			return CreateInstance(entityType, s)
		},
	})
}

// UUIDGenerator is UuidInterface as the storage uses it.
type UUIDGenerator interface {
	Generate() string
}

// FieldableEntity is the part of FieldableEntityInterface doCreate() uses: iterating
// the entity's fields (`foreach ($entity as $name => $field)`), assigning a field
// (`$entity->$name = $value`) and applying a field's default value
// (`$entity->get($name)->applyDefaultValue()`). Fieldable entity classes implement it.
type FieldableEntity interface {
	entity.EntityInterface
	FieldNames() []string
	SetFieldValue(name string, value any) error
	ApplyFieldDefaultValue(name string) error
}

// KeyValueEntityStorage is Drupal\Core\Entity\KeyValueStore\KeyValueEntityStorage: an
// entity storage on a key-value store collection.
type KeyValueEntityStorage struct {
	entity.StorageBase

	keyValueStore   kv.Store
	uuidService     UUIDGenerator
	languageManager language.ManagerInterface
}

// New is KeyValueEntityStorage::__construct(). services are what the storage gives the
// entities it creates (PHP's \Drupal container) and its module handler.
func New(entityType entity.EntityTypeInterface, keyValueStore kv.Store, uuidService UUIDGenerator, languageManager language.ManagerInterface, memoryCache entity.MemoryCacheInterface, services *entity.Services) *KeyValueEntityStorage {
	s := &KeyValueEntityStorage{}
	s.InitKeyValue(s, entityType, keyValueStore, uuidService, languageManager, memoryCache, services)
	return s
}

// InitKeyValue is the constructor for a storage that embeds KeyValueEntityStorage; this
// is the outermost storage value.
func (s *KeyValueEntityStorage) InitKeyValue(this entity.StorageImplementation, entityType entity.EntityTypeInterface, keyValueStore kv.Store, uuidService UUIDGenerator, languageManager language.ManagerInterface, memoryCache entity.MemoryCacheInterface, services *entity.Services) {
	s.Init(this, entityType, memoryCache, services)
	s.keyValueStore = keyValueStore
	s.uuidService = uuidService
	if uuidService != nil {
		s.SetUUIDService(uuidService)
	}
	s.languageManager = languageManager
}

// CreateInstance is createInstance(): the store is the "entity_storage__<entity type ID>"
// collection of the "keyvalue" service (services.Extra), the memory cache the
// "entity.memory_cache" service.
func CreateInstance(entityType entity.EntityTypeInterface, services *entity.Services) (*KeyValueEntityStorage, error) {
	f, ok := services.Service("keyvalue").(kv.Factory)
	if !ok {
		return nil, entity.Errorf(entity.ErrLogic, "the keyvalue service is not available")
	}
	mc, _ := services.Service("entity.memory_cache").(entity.MemoryCacheInterface)
	var u UUIDGenerator
	if services.UUID != nil {
		u = services.UUID
	}
	return New(entityType, f.Get("entity_storage__"+entityType.ID()), u, services.LanguageManager, mc, services), nil
}

// KeyValueStore returns the storage's key-value store.
func (s *KeyValueEntityStorage) KeyValueStore() kv.Store { return s.keyValueStore }

// DoCreate is doCreate().
func (s *KeyValueEntityStorage) DoCreate(_ context.Context, values *phparray.Array) (entity.EntityInterface, error) {
	if values == nil {
		values = phparray.New()
	}
	langcodeKey := s.EntityType().Key("langcode")
	if !values.Has(langcodeKey) {
		var id any
		if s.languageManager != nil {
			if l := s.languageManager.DefaultLanguage(); l != nil {
				id = l.ID()
			}
		}
		values.Set(langcodeKey, id)
	}
	class, err := s.This().EntityClass("")
	if err != nil {
		return nil, err
	}
	e, err := entity.NewEntity(class, values, s.EntityTypeID(), s.Services())
	if err != nil {
		return nil, err
	}
	if f, ok := e.(FieldableEntity); ok && entity.IsA(class, entity.ClassFieldableEntityInterface) {
		values = values.Copy()
		for _, name := range f.FieldNames() {
			if v := values.Value(name); v != nil {
				if err := f.SetFieldValue(name, v); err != nil {
					return nil, err
				}
			} else if !values.Has(name) {
				if err := f.ApplyFieldDefaultValue(name); err != nil {
					return nil, err
				}
			}
			values.Delete(name)
		}
	}
	return e, nil
}

// DoLoadMultiple is doLoadMultiple(): nil or empty ids loads every entity.
func (s *KeyValueEntityStorage) DoLoadMultiple(ctx context.Context, ids []any) ([]entity.EntityInterface, error) {
	var (
		records map[string]any
		order   []string
		err     error
	)
	if len(ids) == 0 {
		records, err = s.keyValueStore.GetAll(ctx)
		if k, ok := s.keyValueStore.(interface{ Keys() []string }); ok {
			order = k.Keys()
		}
	} else {
		keys := make([]string, len(ids))
		for i, id := range ids {
			keys[i] = phparray.ScalarString(id)
		}
		records, err = s.keyValueStore.GetMultiple(ctx, keys)
		order = keys
	}
	if err != nil {
		return nil, err
	}
	return s.MapFromStorageRecords(ctx, orderedRecords(records, order))
}

// orderedRecords lists records in the store's key order: the keys of order first, then
// any others sorted (Go maps keep no order).
func orderedRecords(records map[string]any, order []string) []any {
	out := make([]any, 0, len(records))
	seen := map[string]bool{}
	for _, k := range order {
		if v, ok := records[k]; ok && !seen[k] {
			seen[k] = true
			out = append(out, v)
		}
	}
	var rest []string
	for k := range records {
		if !seen[k] {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	for _, k := range rest {
		out = append(out, records[k])
	}
	return out
}

// MapFromStorageRecords is mapFromStorageRecords(): an entity per record, keyed (and
// deduplicated) by entity ID.
func (s *KeyValueEntityStorage) MapFromStorageRecords(ctx context.Context, records []any) ([]entity.EntityInterface, error) {
	var out []entity.EntityInterface
	for _, r := range records {
		values, err := recordValues(r)
		if err != nil {
			return nil, err
		}
		e, err := s.This().DoCreate(ctx, values)
		if err != nil {
			return nil, err
		}
		key := phparray.ScalarString(e.ID())
		replaced := false
		for i, o := range out {
			if phparray.ScalarString(o.ID()) == key {
				out[i] = e
				replaced = true
				break
			}
		}
		if !replaced {
			out = append(out, e)
		}
	}
	return out, nil
}

// recordValues is a stored record as entity values.
func recordValues(r any) (*phparray.Array, error) {
	switch v := r.(type) {
	case *phparray.Array:
		return v.Copy(), nil
	case map[string]any:
		a := phparray.New()
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			a.Set(k, v[k])
		}
		return a, nil
	case nil:
		return phparray.New(), nil
	}
	return nil, entity.Errorf(entity.ErrEntityStorage, "the key-value entity record is a %T, not an array", r)
}

// DoDelete is doDelete().
func (s *KeyValueEntityStorage) DoDelete(ctx context.Context, entities []entity.EntityInterface) error {
	ids := make([]string, len(entities))
	for i, e := range entities {
		ids[i] = phparray.ScalarString(e.ID())
	}
	return s.keyValueStore.DeleteMultiple(ctx, ids)
}

// Save is save(): the entity must have an ID of at most MaxIDLength bytes.
func (s *KeyValueEntityStorage) Save(ctx context.Context, e entity.EntityInterface) (int, error) {
	id := e.ID()
	if id == nil || id == "" {
		return 0, entity.Errorf(entity.ErrEntityMalformed, "The entity does not have an ID.")
	}
	if str := phparray.ScalarString(e.ID()); len(str) > MaxIDLength {
		return 0, entity.Errorf(entity.ErrConfigEntityIDLength, "Entity ID %s exceeds maximum allowed length of %d characters.", str, MaxIDLength)
	}
	return s.StorageBase.Save(ctx, e)
}

// DoSave is doSave(): the entity's array is stored under its ID; a renamed entity's old
// key is deleted.
func (s *KeyValueEntityStorage) DoSave(ctx context.Context, id any, e entity.EntityInterface) (int, error) {
	isNew := e.IsNew()
	values, err := e.ToArray()
	if err != nil {
		return 0, err
	}
	if err := s.keyValueStore.Set(ctx, phparray.ScalarString(e.ID()), values); err != nil {
		return 0, err
	}
	has, err := s.This().Has(ctx, id, e)
	if err != nil {
		return 0, err
	}
	if has && !phparray.Identical(id, e.ID()) {
		if err := s.keyValueStore.Delete(ctx, phparray.ScalarString(id)); err != nil {
			return 0, err
		}
	}
	if isNew {
		return entity.SavedNew, nil
	}
	return entity.SavedUpdated, nil
}

// Has is has().
func (s *KeyValueEntityStorage) Has(ctx context.Context, id any, _ entity.EntityInterface) (bool, error) {
	return s.keyValueStore.Has(ctx, phparray.ScalarString(id))
}

// HasData is hasData().
func (s *KeyValueEntityStorage) HasData(ctx context.Context) (bool, error) {
	all, err := s.keyValueStore.GetAll(ctx)
	if err != nil {
		return false, err
	}
	return len(all) > 0, nil
}

// QueryServiceName is getQueryServiceName().
func (s *KeyValueEntityStorage) QueryServiceName() string { return "entity.query.keyvalue" }
