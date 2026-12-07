package entity

import (
	"context"
	"reflect"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// EntityInterface is Drupal\Core\Entity\EntityInterface. IDs are PHP values: nil (NULL), a
// string or an int64.
type EntityInterface interface {
	// EntityBase returns the embedded Base.
	EntityBase() *Base
	ID() any
	// UUID is uuid(); "" is NULL.
	UUID() string
	IsNew() bool
	EnforceIsNew(value bool) EntityInterface
	EntityTypeID() string
	Bundle() string
	// Label is label(): a string, translatable markup, or nil.
	Label() any
	// EntityType is getEntityType(): nil if the entity type manager does not know it.
	EntityType() EntityTypeInterface
	Language() *language.Language
	Access(ctx context.Context, operation string, account sdk.Account) (access.Result, error)
	HasLinkTemplate(rel string) bool
	Save(ctx context.Context) (int, error)
	Delete(ctx context.Context) error
	CreateDuplicate(ctx context.Context) (EntityInterface, error)
	PreSave(ctx context.Context, storage StorageInterface) error
	PostSave(ctx context.Context, storage StorageInterface, update bool) error
	PostCreate(ctx context.Context, storage StorageInterface) error
	ReferencedEntities() []EntityInterface
	// OriginalID is getOriginalId().
	OriginalID() any
	SetOriginalID(id any) EntityInterface
	ToArray() (*phparray.Array, error)
	CacheContexts() []string
	CacheTags() []string
	CacheMaxAge() int
	CacheTagsToInvalidate() []string
	ListCacheTagsToInvalidate() []string
	// InvalidateTagsOnSave is the protected invalidateTagsOnSave().
	InvalidateTagsOnSave(ctx context.Context, update bool) error
	ConfigDependencyKey() string
	ConfigDependencyName() string
	ConfigTarget() string
	Original() EntityInterface
	SetOriginal(original EntityInterface) EntityInterface
}

// Base is Drupal\Core\Entity\EntityBase, embedded by every entity class. Its dynamic
// properties (`$this->$key`) are an ordered property bag.
type Base struct {
	cache.CacheableMetadata

	this         EntityInterface
	class        string
	services     *Services
	entityTypeID string
	enforceIsNew bool
	props        *phparray.Array
	original     EntityInterface
	// typedData is the cached getTypedData() object.
	typedData typeddata.TypedDataInterface
}

// Init is EntityBase::__construct($values, $entity_type) for the outermost value this:
// the class's declared property defaults, then each value as a property.
func (b *Base) Init(this EntityInterface, defaults, values *phparray.Array, entityTypeID string, s *Services) {
	b.this = this
	b.services = s
	b.entityTypeID = entityTypeID
	if b.props == nil {
		b.props = phparray.New()
	}
	if defaults != nil {
		for k, v := range defaults.Copy().All() {
			b.props.Set(k, v)
		}
	}
	if values != nil {
		for k, v := range values.All() {
			if a, ok := v.(*phparray.Array); ok {
				v = a.Copy()
			}
			b.props.Set(phparray.ScalarString(k), v)
		}
	}
}

// NewBase returns an initialised Base that is its own outermost value (for tests and
// classes without methods of their own).
func NewBase(values *phparray.Array, entityTypeID string, s *Services) *Base {
	b := &Base{}
	b.Init(b, nil, values, entityTypeID, s)
	return b
}

// EntityBase returns b.
func (b *Base) EntityBase() *Base { return b }

// SetClass records the PHP class the entity is an instance of (get_class()); NewEntity
// does this for registered classes.
func (b *Base) SetClass(class string) { b.class = normalizeClass(class) }

// This returns the outermost value b is embedded in.
func (b *Base) This() EntityInterface { return b.this }

// Services returns the entity's services.
func (b *Base) Services() *Services {
	if b.services == nil {
		return &Services{}
	}
	return b.services
}

// SetServices replaces the entity's services.
func (b *Base) SetServices(s *Services) { b.services = s }

// Property is `$this->$name ?? NULL` (__get()).
func (b *Base) Property(name string) any {
	if b.props == nil {
		return nil
	}
	return b.props.Value(name)
}

// SetProperty is `$this->$name = $value` (__set()).
func (b *Base) SetProperty(name string, value any) {
	if b.props == nil {
		b.props = phparray.New()
	}
	b.props.Set(name, value)
}

// HasProperty is isset($this->$name).
func (b *Base) HasProperty(name string) bool { return b.Property(name) != nil }

// UnsetProperty is unset($this->$name).
func (b *Base) UnsetProperty(name string) {
	if b.props != nil {
		b.props.Delete(name)
	}
}

// Properties returns the property bag itself (get_object_vars() of the dynamic part).
func (b *Base) Properties() *phparray.Array {
	if b.props == nil {
		b.props = phparray.New()
	}
	return b.props
}

// ID is id().
func (b *Base) ID() any { return b.Property("id") }

// UUID is uuid().
func (b *Base) UUID() string { return ToString(b.Property("uuid")) }

// IsNew is isNew().
func (b *Base) IsNew() bool { return b.enforceIsNew || !phparray.ToBool(b.this.ID()) }

// EnforcedIsNew returns the enforceIsNew flag.
func (b *Base) EnforcedIsNew() bool { return b.enforceIsNew }

// EnforceIsNew is enforceIsNew().
func (b *Base) EnforceIsNew(value bool) EntityInterface {
	b.enforceIsNew = value
	return b.this
}

// EntityTypeID is getEntityTypeId().
func (b *Base) EntityTypeID() string { return b.entityTypeID }

// Bundle is bundle(): the entity type ID.
func (b *Base) Bundle() string { return b.entityTypeID }

// EntityType is getEntityType().
func (b *Base) EntityType() EntityTypeInterface {
	m := b.Services().EntityTypeManager
	if m == nil {
		return nil
	}
	def, err := m.Definition(b.this.EntityTypeID(), true)
	if err != nil {
		return nil
	}
	return def
}

// et is getEntityType() for internal use: an empty entity type when there is none, so
// key lookups find nothing.
func (b *Base) et() EntityTypeInterface {
	if def := b.this.EntityType(); def != nil {
		return def
	}
	t, _ := NewEntityType(phparray.Of("id", b.entityTypeID))
	if t == nil {
		t, _ = NewEntityType(phparray.New())
	}
	return t
}

// Label is label().
func (b *Base) Label() any {
	if key := b.et().Key("label"); key != "" {
		if v := b.Property(key); v != nil {
			return v
		}
	}
	return nil
}

// HasLinkTemplate is hasLinkTemplate().
func (b *Base) HasLinkTemplate(rel string) bool {
	v, ok := b.et().LinkTemplates().Get(rel)
	return ok && v != nil
}

// Access is access().
func (b *Base) Access(ctx context.Context, operation string, account sdk.Account) (access.Result, error) {
	m := b.Services().EntityTypeManager
	if m == nil {
		return nil, Errorf(ErrLogic, "no entity type manager")
	}
	h, err := m.AccessControlHandler(b.entityTypeID)
	if err != nil {
		return nil, err
	}
	if operation == "create" {
		return h.CreateAccess(ctx, b.this.Bundle(), account, phparray.New())
	}
	return h.Access(ctx, b.this, operation, account)
}

// Language is language().
func (b *Base) Language() *language.Language {
	if key := b.et().Key("langcode"); key != "" {
		langcode := ToString(b.Property(key))
		if lm := b.Services().LanguageManager; lm != nil {
			if l := lm.Language(langcode); l != nil {
				return l
			}
		}
	}
	langcode := language.LangcodeNotSpecified
	if v := b.Property("langcode"); phparray.ToBool(v) {
		langcode = ToString(v)
	}
	return language.New(language.Values{ID: langcode})
}

// Save is save().
func (b *Base) Save(ctx context.Context) (int, error) {
	m := b.Services().EntityTypeManager
	if m == nil {
		return 0, Errorf(ErrLogic, "no entity type manager")
	}
	s, err := m.Storage(b.entityTypeID)
	if err != nil {
		return 0, err
	}
	return s.Save(ctx, b.this)
}

// Delete is delete().
func (b *Base) Delete(ctx context.Context) error {
	if b.this.IsNew() {
		return nil
	}
	m := b.Services().EntityTypeManager
	if m == nil {
		return Errorf(ErrLogic, "no entity type manager")
	}
	s, err := m.Storage(b.entityTypeID)
	if err != nil {
		return err
	}
	return s.Delete(ctx, []EntityInterface{b.this})
}

// CreateDuplicate is createDuplicate().
func (b *Base) CreateDuplicate(ctx context.Context) (EntityInterface, error) {
	dup := Clone(b.this)
	et := b.et()
	db := dup.EntityBase()
	db.SetProperty(et.Key("id"), nil)
	dup.EnforceIsNew(true)
	if et.HasKey("uuid") {
		var u string
		if g := b.Services().UUID; g != nil {
			u = g.Generate()
		}
		db.SetProperty(et.Key("uuid"), u)
	}
	if mh := b.Services().ModuleHandler; mh != nil {
		if _, err := mh.InvokeAll(ctx, b.this.EntityTypeID()+"_duplicate", dup, b.this); err != nil {
			return nil, err
		}
		if _, err := mh.InvokeAll(ctx, "entity_duplicate", dup, b.this); err != nil {
			return nil, err
		}
	}
	return dup, nil
}

// Cloner is implemented by entity classes with reference-typed state of their own; it is
// PHP's __clone(), called on the copy.
type Cloner interface {
	PostClone()
}

// Clone is PHP's `clone $entity`: a copy of the outermost value, with its own property bag
// and cacheability.
func Clone(e EntityInterface) EntityInterface {
	dup := cloneValue(e)
	if dup == e {
		return e
	}
	db := dup.EntityBase()
	db.this = dup
	db.props = db.props.Copy()
	db.typedData = nil
	db.CacheableMetadata = cache.CacheableMetadata{}
	db.CacheableMetadata.Merge(&e.EntityBase().CacheableMetadata)
	if c, ok := dup.(Cloner); ok {
		c.PostClone()
	}
	return dup
}

// cloneValue copies the outermost value of an entity (a pointer to a struct).
func cloneValue(e EntityInterface) EntityInterface {
	v := reflect.ValueOf(e)
	if v.Kind() != reflect.Pointer {
		return e
	}
	cp := reflect.New(v.Elem().Type())
	cp.Elem().Set(v.Elem())
	return cp.Interface().(EntityInterface)
}

// PreSave is preSave(): a bundle entity's ID may not exceed BundleMaxLength.
func (b *Base) PreSave(_ context.Context, _ StorageInterface) error {
	if b.et().BundleOf() != "" {
		id := ToString(b.this.ID())
		if utf8.RuneCountInString(id) > BundleMaxLength {
			return Errorf(ErrConfigEntityIDLength, "Attempt to create a bundle with an ID longer than %d characters: %s.", BundleMaxLength, id)
		}
	}
	return nil
}

// PostSave is postSave().
func (b *Base) PostSave(ctx context.Context, _ StorageInterface, update bool) error {
	return b.this.InvalidateTagsOnSave(ctx, update)
}

// PostCreate is postCreate().
func (b *Base) PostCreate(context.Context, StorageInterface) error { return nil }

// ReferencedEntities is referencedEntities().
func (b *Base) ReferencedEntities() []EntityInterface { return []EntityInterface{} }

// ListCacheTagsToInvalidate is getListCacheTagsToInvalidate().
func (b *Base) ListCacheTagsToInvalidate() []string {
	et := b.et()
	tags := et.ListCacheTags()
	if et.HasKey("bundle") {
		tags = cache.MergeTags(tags, et.BundleListCacheTags(b.this.Bundle()))
	}
	return tags
}

// CacheTagsToInvalidate is getCacheTagsToInvalidate().
func (b *Base) CacheTagsToInvalidate() []string {
	if b.this.IsNew() {
		return []string{}
	}
	return []string{b.entityTypeID + ":" + ToString(b.this.ID())}
}

// CacheTags is getCacheTags().
func (b *Base) CacheTags() []string {
	if own := b.CacheableMetadata.CacheTags(); len(own) > 0 {
		return cache.MergeTags(b.this.CacheTagsToInvalidate(), own)
	}
	return b.this.CacheTagsToInvalidate()
}

// InvalidateTags is Cache::invalidateTags() through the entity's services.
func InvalidateTags(ctx context.Context, s *Services, tags []string) error {
	if s == nil || s.CacheTagsInvalidator == nil {
		return nil
	}
	return s.CacheTagsInvalidator.InvalidateTags(ctx, tags)
}

// InvalidateTagsOnSave is invalidateTagsOnSave().
func (b *Base) InvalidateTagsOnSave(ctx context.Context, update bool) error {
	tags := b.this.ListCacheTagsToInvalidate()
	if b.this.HasLinkTemplate("canonical") {
		tags = cache.MergeTags(tags, []string{"4xx-response"})
	}
	if update {
		tags = cache.MergeTags(tags, b.this.CacheTagsToInvalidate())
	}
	return InvalidateTags(ctx, b.Services(), tags)
}

// storageServices returns the services of a storage that has them.
func storageServices(storage StorageInterface) *Services {
	if s, ok := storage.(interface{ Services() *Services }); ok {
		return s.Services()
	}
	return nil
}

// BasePostDelete is EntityBase::postDelete(): invalidateTagsOnDelete().
func BasePostDelete(storage StorageInterface, entities []EntityInterface) error {
	s := storageServices(storage)
	if s == nil && len(entities) > 0 {
		s = entities[0].EntityBase().Services()
	}
	tags := storage.EntityType().ListCacheTags()
	for _, e := range entities {
		tags = cache.MergeTags(tags, e.CacheTagsToInvalidate())
		tags = cache.MergeTags(tags, e.ListCacheTagsToInvalidate())
	}
	return InvalidateTags(context.Background(), s, tags)
}

// OriginalID is getOriginalId().
func (b *Base) OriginalID() any { return nil }

// SetOriginalID is setOriginalId().
func (b *Base) SetOriginalID(id any) EntityInterface {
	if id != nil {
		b.this.EnforceIsNew(false)
	}
	return b.this
}

// ToArray is toArray().
func (b *Base) ToArray() (*phparray.Array, error) { return phparray.New(), nil }

// ConfigDependencyKey is getConfigDependencyKey().
func (b *Base) ConfigDependencyKey() string { return b.et().ConfigDependencyKey() }

// ConfigDependencyName is getConfigDependencyName().
func (b *Base) ConfigDependencyName() string {
	return b.this.EntityTypeID() + ":" + b.this.Bundle() + ":" + b.this.UUID()
}

// ConfigTarget is getConfigTarget().
func (b *Base) ConfigTarget() string { return b.this.UUID() }

// Original is getOriginal().
func (b *Base) Original() EntityInterface { return b.original }

// SetOriginal is setOriginal().
func (b *Base) SetOriginal(original EntityInterface) EntityInterface {
	b.original = original
	return b.this
}

// storageForClass is the storage lookup of EntityBase's static load(), loadMultiple() and
// create(): the entity type is found from the class through the entity type repository.
func storageForClass(s *Services, class string) (StorageInterface, error) {
	if s == nil || s.EntityTypeRepository == nil || s.EntityTypeManager == nil {
		return nil, Errorf(ErrLogic, "the entity_type.repository and entity_type.manager services are needed")
	}
	id, err := s.EntityTypeRepository.EntityTypeFromClass(class)
	if err != nil {
		return nil, err
	}
	return s.EntityTypeManager.Storage(id)
}

// LoadByClass is `$class::load($id)` (EntityBase::load()).
func LoadByClass(ctx context.Context, s *Services, class string, id any) (EntityInterface, error) {
	storage, err := storageForClass(s, class)
	if err != nil {
		return nil, err
	}
	return storage.Load(ctx, id)
}

// LoadMultipleByClass is `$class::loadMultiple($ids)` (EntityBase::loadMultiple()).
func LoadMultipleByClass(ctx context.Context, s *Services, class string, ids []any) ([]EntityInterface, error) {
	storage, err := storageForClass(s, class)
	if err != nil {
		return nil, err
	}
	return storage.LoadMultiple(ctx, ids)
}

// CreateByClass is `$class::create($values)` (EntityBase::create()).
func CreateByClass(ctx context.Context, s *Services, class string, values *phparray.Array) (EntityInterface, error) {
	storage, err := storageForClass(s, class)
	if err != nil {
		return nil, err
	}
	return storage.Create(ctx, values)
}
