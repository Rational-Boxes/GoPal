package entity

import (
	"context"
	"sort"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	cplugin "github.com/Rational-Boxes/GoPal/go-implentation/component/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/plugin"
)

// ConfigEntityInterface is Drupal\Core\Config\Entity\ConfigEntityInterface (with
// ThirdPartySettingsInterface and SynchronizableInterface).
type ConfigEntityInterface interface {
	coreentity.EntityInterface
	ConfigEntity() *ConfigEntityBase
	// Get is get().
	Get(property string) any
	// Set is set(): a plugin collection stored under the property is reconfigured.
	Set(property string, value any) (ConfigEntityInterface, error)
	Enable() ConfigEntityInterface
	Disable() ConfigEntityInterface
	SetStatus(status bool) ConfigEntityInterface
	Status() bool
	SetSyncing(syncing bool) ConfigEntityInterface
	IsSyncing() bool
	SetUninstalling(uninstalling bool)
	IsUninstalling() bool
	// CalculateDependencies is calculateDependencies().
	CalculateDependencies(ctx context.Context) (ConfigEntityInterface, error)
	// Dependencies is getDependencies().
	Dependencies() *phparray.Array
	// OnDependencyRemoval is onDependencyRemoval().
	OnDependencyRemoval(ctx context.Context, dependencies *phparray.Array) (bool, error)
	IsInstallable() bool
	TrustData() ConfigEntityInterface
	HasTrustedData() bool
	ThirdPartySetting(module, key string, def any) any
	SetThirdPartySetting(module, key string, value any) ConfigEntityInterface
	ThirdPartySettings(module string) *phparray.Array
	UnsetThirdPartySetting(module, key string) ConfigEntityInterface
	ThirdPartyProviders() []string
}

// PluginCollection is one entry of getPluginCollections(): the configuration property
// (or list key) and the collection.
type PluginCollection struct {
	Key        any
	Collection cplugin.LazyPluginCollectionInterface
}

// EntityWithPluginCollectionInterface is EntityWithPluginCollectionInterface.
type EntityWithPluginCollectionInterface interface {
	PluginCollections() []PluginCollection
}

// ConfigManagerInterface is the part of ConfigManagerInterface config entities use.
type ConfigManagerInterface interface {
	// ConfigEntitiesToChangeOnDependencyRemoval is
	// getConfigEntitiesToChangeOnDependencyRemoval(): the 'update' and 'delete' lists.
	ConfigEntitiesToChangeOnDependencyRemoval(ctx context.Context, typ string, names []string, dryRun bool) (update, del []ConfigEntityInterface, err error)
}

// ConfigEntityBase is Drupal\Core\Config\Entity\ConfigEntityBase. Its declared properties
// (status, uuid, langcode, third_party_settings, _core, dependencies) live in the property
// bag with the dynamic ones, as get() and set() treat them alike.
type ConfigEntityBase struct {
	coreentity.Base

	cthis          ConfigEntityInterface
	originalID     any
	isUninstalling bool
	trustedData    bool
	syncing        bool
}

// ConfigEntityDefaults are ConfigEntityBase's declared property defaults.
func ConfigEntityDefaults() *phparray.Array {
	return phparray.Of("status", true, "langcode", "en", "third_party_settings", phparray.New(),
		"_core", phparray.New(), "dependencies", phparray.New())
}

// InitConfig is ConfigEntityBase::__construct() for the outermost value this. defaults are
// a subclass's declared property defaults, applied over ConfigEntityBase's.
func (c *ConfigEntityBase) InitConfig(this ConfigEntityInterface, defaults, values *phparray.Array, entityTypeID string, s *coreentity.Services) {
	c.cthis = this
	all := ConfigEntityDefaults()
	if defaults != nil {
		for k, v := range defaults.All() {
			all.Set(k, v)
		}
	}
	c.Init(this, all, values, entityTypeID, s)
	if id := this.ID(); id != nil && id != "" {
		this.SetOriginalID(id)
	}
}

// InitWithoutConstructor sets up a ConfigEntityBase as PHP's
// getMockBuilder()->disableOriginalConstructor() leaves an object: the declared property
// defaults are set, but no constructor runs.
func (c *ConfigEntityBase) InitWithoutConstructor(this ConfigEntityInterface, defaults *phparray.Array, entityTypeID string, s *coreentity.Services) {
	c.cthis = this
	all := ConfigEntityDefaults()
	if defaults != nil {
		for k, v := range defaults.All() {
			all.Set(k, v)
		}
	}
	c.Init(this, all, nil, entityTypeID, s)
}

// This returns the outermost config entity value.
func (c *ConfigEntityBase) ConfigThis() ConfigEntityInterface { return c.cthis }

// StubConfigEntity is a ConfigEntityBase with no methods of its own, PHP's
// `new class extends ConfigEntityBase {}` (tests use it).
type StubConfigEntity struct{ ConfigEntityBase }

// NewStubConfigEntity creates a StubConfigEntity.
func NewStubConfigEntity(values *phparray.Array, entityTypeID string, s *coreentity.Services) *StubConfigEntity {
	e := &StubConfigEntity{}
	e.InitConfig(e, nil, values, entityTypeID, s)
	return e
}

// ConfigEntity returns c.
func (c *ConfigEntityBase) ConfigEntity() *ConfigEntityBase { return c }

// PostClone keeps the copy's outermost value (PHP __clone()).
func (c *ConfigEntityBase) PostClone() {
	if this, ok := c.This().(ConfigEntityInterface); ok {
		c.cthis = this
	}
}

// OriginalID is getOriginalId().
func (c *ConfigEntityBase) OriginalID() any { return c.originalID }

// SetOriginalID is setOriginalId().
func (c *ConfigEntityBase) SetOriginalID(id any) coreentity.EntityInterface {
	c.originalID = id
	return c.cthis
}

// IsNew is isNew().
func (c *ConfigEntityBase) IsNew() bool { return c.EnforcedIsNew() }

// Get is get().
func (c *ConfigEntityBase) Get(property string) any { return c.Property(property) }

// Set is set().
func (c *ConfigEntityBase) Set(property string, value any) (ConfigEntityInterface, error) {
	if pc, ok := c.cthis.(EntityWithPluginCollectionInterface); ok && !c.cthis.IsSyncing() {
		for _, col := range pc.PluginCollections() {
			if phparray.ScalarString(col.Key) == property {
				conf, _ := value.(*phparray.Array)
				if conf == nil {
					conf = phparray.New()
				}
				if err := col.Collection.SetConfiguration(conf); err != nil {
					return c.cthis, err
				}
			}
		}
	}
	c.SetProperty(property, value)
	return c.cthis, nil
}

// Enable is enable().
func (c *ConfigEntityBase) Enable() ConfigEntityInterface { return c.cthis.SetStatus(true) }

// Disable is disable().
func (c *ConfigEntityBase) Disable() ConfigEntityInterface { return c.cthis.SetStatus(false) }

// SetStatus is setStatus().
func (c *ConfigEntityBase) SetStatus(status bool) ConfigEntityInterface {
	c.SetProperty("status", status)
	return c.cthis
}

// Status is status().
func (c *ConfigEntityBase) Status() bool { return phparray.ToBool(c.Property("status")) }

// SetSyncing is setSyncing().
func (c *ConfigEntityBase) SetSyncing(syncing bool) ConfigEntityInterface {
	c.syncing = syncing
	return c.cthis
}

// IsSyncing is isSyncing().
func (c *ConfigEntityBase) IsSyncing() bool { return c.syncing }

// SetUninstalling is setUninstalling().
func (c *ConfigEntityBase) SetUninstalling(uninstalling bool) { c.isUninstalling = uninstalling }

// IsUninstalling is isUninstalling().
func (c *ConfigEntityBase) IsUninstalling() bool { return c.isUninstalling }

// CreateDuplicate is createDuplicate(): the copy has no original ID.
func (c *ConfigEntityBase) CreateDuplicate(ctx context.Context) (coreentity.EntityInterface, error) {
	dup, err := c.Base.CreateDuplicate(ctx)
	if err != nil {
		return nil, err
	}
	dup.SetOriginalID(nil)
	return dup, nil
}

// Weight is `$entity->weight ?? 0`.
func Weight(e ConfigEntityInterface) any {
	if w := e.Get("weight"); w != nil {
		return w
	}
	return int64(0)
}

// Sort is ConfigEntityBase::sort(): by weight, then by label (natural, case-insensitive).
func Sort(a, b ConfigEntityInterface) int {
	aw, bw := Weight(a), Weight(b)
	if phparray.LooseEqual(aw, bw) {
		return phparray.NatCompare(coreentity.ToString(a.Label()), coreentity.ToString(b.Label()), true)
	}
	return phparray.Compare(aw, bw)
}

// ToArray is toArray(): the properties named by config_export.
func (c *ConfigEntityBase) ToArray() (*phparray.Array, error) {
	properties := phparray.New()
	et := c.cthis.EntityType()
	if et == nil {
		return nil, coreentity.Errorf(coreentity.ErrLogic, "the entity type %s is unknown", c.EntityTypeID())
	}
	idKey := et.Key("id")
	var names *phparray.Array
	if ct, ok := et.(ConfigEntityTypeInterface); ok {
		names = ct.PropertiesToExport(c.cthis.ID())
	}
	if names == nil || names.Len() == 0 {
		return nil, config.Errorf(schema.ErrSchemaIncomplete, "Entity type '%s' is missing 'config_export' definition in its annotation", et.Class())
	}
	for k, v := range names.All() {
		name, export := phparray.ScalarString(k), v
		if phparray.LooseEqual(name, idKey) {
			properties.Set(export, c.cthis.ID())
		} else {
			properties.Set(export, c.cthis.Get(name))
		}
	}
	if !phparray.ToBool(c.Property("third_party_settings")) {
		properties.Delete("third_party_settings")
	}
	if !phparray.ToBool(c.Property("_core")) {
		properties.Delete("_core")
	}
	return properties, nil
}

// QueryCondition is the entity query a config entity's preSave() runs.
func uuidMatches(ctx context.Context, storage coreentity.StorageInterface, uuid any) (*phparray.Array, error) {
	q, err := storage.Query("AND")
	if err != nil {
		return nil, err
	}
	res, err := q.Condition("uuid", uuid, "", "").Execute(ctx)
	if err != nil {
		return nil, err
	}
	a, _ := res.(*phparray.Array)
	if a == nil {
		a = phparray.New()
	}
	return a, nil
}

// PreSave is preSave().
func (c *ConfigEntityBase) PreSave(ctx context.Context, storage coreentity.StorageInterface) error {
	if err := c.Base.PreSave(ctx, storage); err != nil {
		return err
	}
	if pc, ok := c.cthis.(EntityWithPluginCollectionInterface); ok && !c.cthis.IsSyncing() {
		for _, col := range pc.PluginCollections() {
			conf, err := col.Collection.Configuration()
			if err != nil {
				return err
			}
			if _, err := c.cthis.Set(phparray.ScalarString(col.Key), conf); err != nil {
				return err
			}
		}
	}
	var uuid any
	if u := c.cthis.UUID(); u != "" {
		uuid = u
	}
	matching, err := uuidMatches(ctx, storage, uuid)
	if err != nil {
		return err
	}
	if vals := matching.Values(); len(vals) > 0 {
		matched := vals[0]
		if phparray.ToBool(matched) && !phparray.LooseEqual(matched, c.cthis.ID()) && !phparray.LooseEqual(matched, c.cthis.OriginalID()) {
			return config.Errorf(config.ErrConfigDuplicateUUID, "Attempt to save a configuration entity '%s' with UUID '%s' when this UUID is already used for '%s'",
				coreentity.ToString(c.cthis.ID()), c.cthis.UUID(), coreentity.ToString(matched))
		}
	}
	if !c.cthis.IsNew() {
		original, err := storage.LoadUnchanged(ctx, c.cthis.OriginalID())
		if err != nil {
			return err
		}
		if original != nil && original.UUID() != c.cthis.UUID() {
			return config.Errorf(config.ErrConfigDuplicateUUID, "Attempt to save a configuration entity '%s' with UUID '%s' when this entity already exists with UUID '%s'",
				coreentity.ToString(c.cthis.ID()), c.cthis.UUID(), original.UUID())
		}
	}
	if !c.cthis.IsSyncing() {
		if _, err := c.cthis.CalculateDependencies(ctx); err != nil {
			return err
		}
		if c.trustedData {
			c.SetProperty("dependencies", sortDependencyTypes(c.depsArray()))
		}
	}
	return nil
}

// sortDependencyTypes is preSave()'s $dependency_sort.
func sortDependencyTypes(deps *phparray.Array) *phparray.Array {
	out := phparray.New()
	for _, k := range []string{"config", "content", "module", "theme", "enforced"} {
		if v, ok := deps.Get(k); ok {
			if k == "enforced" {
				if e, ok := v.(*phparray.Array); ok {
					v = sortDependencyTypes(e)
				}
			}
			out.Set(k, v)
		}
	}
	for k, v := range deps.All() {
		if !out.Has(k) {
			out.Set(k, v)
		}
	}
	return out
}

func (c *ConfigEntityBase) depsArray() *phparray.Array {
	d, ok := c.Property("dependencies").(*phparray.Array)
	if !ok || d == nil {
		d = phparray.New()
		c.SetProperty("dependencies", d)
	}
	return d
}

// CalculateDependencies is calculateDependencies().
func (c *ConfigEntityBase) CalculateDependencies(ctx context.Context) (ConfigEntityInterface, error) {
	deps := phparray.New()
	if e, ok := c.depsArray().Get("enforced"); ok {
		deps.Set("enforced", e)
	}
	c.SetProperty("dependencies", deps)
	if pc, ok := c.cthis.(EntityWithPluginCollectionInterface); ok {
		for _, col := range pc.PluginCollections() {
			instances, err := col.Collection.Instances()
			if err != nil {
				return nil, err
			}
			for _, in := range instances {
				if err := c.CalculatePluginDependencies(ctx, in.Plugin); err != nil {
					return nil, err
				}
			}
		}
	}
	for _, provider := range c.cthis.ThirdPartyProviders() {
		c.AddDependency("module", provider)
	}
	return c.cthis, nil
}

// CalculatePluginDependencies is PluginDependencyTrait::calculatePluginDependencies().
func (c *ConfigEntityBase) CalculatePluginDependencies(ctx context.Context, instance any) error {
	insp, ok := instance.(cplugin.Inspection)
	if !ok {
		return nil
	}
	s := c.Services()
	var themes plugin.ThemeExister
	if s.ThemeHandler != nil {
		themes = s.ThemeHandler
	}
	var modules plugin.ModuleExister
	if s.ModuleHandler != nil {
		modules = s.ModuleHandler
	}
	deps, err := plugin.PluginDependencies(ctx, insp, modules, themes)
	if err != nil {
		return err
	}
	c.AddDependencies(deps)
	return nil
}

// AddDependencies is DependencyTrait::addDependencies().
func (c *ConfigEntityBase) AddDependencies(dependencies *phparray.Array) {
	for k, list := range dependencies.All() {
		l, ok := list.(*phparray.Array)
		if !ok {
			continue
		}
		for _, name := range l.Values() {
			c.AddDependency(phparray.ScalarString(k), phparray.ScalarString(name))
		}
	}
}

// AddDependency is the protected addDependency(): the entity type's provider and core
// are never module dependencies.
func (c *ConfigEntityBase) AddDependency(typ, name string) ConfigEntityInterface {
	if typ == "module" {
		if et := c.cthis.EntityType(); (et != nil && name == et.Provider()) || name == "core" {
			return c.cthis
		}
	}
	c.SetProperty("dependencies", AddDependency(c.depsArray(), typ, name))
	return c.cthis
}

// AddDependency is DependencyTrait::addDependency() on a dependencies array.
func AddDependency(deps *phparray.Array, typ, name string) *phparray.Array {
	list, _ := deps.Value(typ).(*phparray.Array)
	if !phparray.ToBool(list) {
		deps.Set(typ, phparray.List(name))
		if deps.Len() > 1 {
			deps = phparray.Ksort(deps)
		}
		return deps
	}
	for _, v := range list.Values() {
		if phparray.LooseEqual(v, name) {
			return deps
		}
	}
	vals := append(list.Values(), name)
	sort.SliceStable(vals, func(i, j int) bool { return phparray.Compare(vals[i], vals[j]) < 0 })
	deps.Set(typ, phparray.List(vals...))
	return deps
}

// Dependencies is getDependencies(): enforced dependencies merged in.
func (c *ConfigEntityBase) Dependencies() *phparray.Array {
	deps := c.depsArray().Copy()
	if enforced, ok := deps.Value("enforced").(*phparray.Array); ok {
		deps.Delete("enforced")
		deps = utility.MergeDeep(deps, enforced)
	}
	return deps
}

// ConfigDependencyName is getConfigDependencyName().
func (c *ConfigEntityBase) ConfigDependencyName() string {
	prefix := ""
	if ct, ok := c.cthis.EntityType().(ConfigEntityTypeInterface); ok {
		prefix, _ = ct.ConfigPrefix()
	}
	return prefix + "." + coreentity.ToString(c.cthis.ID())
}

// ConfigTarget is getConfigTarget().
func (c *ConfigEntityBase) ConfigTarget() string { return coreentity.ToString(c.cthis.ID()) }

// CacheTagsToInvalidate is getCacheTagsToInvalidate().
func (c *ConfigEntityBase) CacheTagsToInvalidate() []string {
	return []string{"config:" + c.cthis.ConfigDependencyName()}
}

// OnDependencyRemoval is onDependencyRemoval().
func (c *ConfigEntityBase) OnDependencyRemoval(_ context.Context, dependencies *phparray.Array) (bool, error) {
	changed := false
	if tps, ok := c.Property("third_party_settings").(*phparray.Array); ok && tps.Len() > 0 {
		old := tps.Len()
		removed, _ := dependencies.Value("module").(*phparray.Array)
		out := phparray.New()
		for k, v := range tps.All() {
			drop := false
			if removed != nil {
				for _, m := range removed.Values() {
					if phparray.ScalarString(m) == phparray.ScalarString(k) {
						drop = true
					}
				}
			}
			if !drop {
				out.Set(k, v)
			}
		}
		c.SetProperty("third_party_settings", out)
		changed = old != out.Len()
	}
	if pc, ok := c.cthis.(EntityWithPluginCollectionInterface); ok {
		for _, col := range pc.PluginCollections() {
			instances, err := col.Collection.Instances()
			if err != nil {
				return false, err
			}
			for _, in := range instances {
				r, ok := in.Plugin.(plugin.RemovableDependentPlugin)
				if !ok {
					continue
				}
				switch r.OnCollectionDependencyRemoval(dependencies) {
				case plugin.Remove:
					col.Collection.RemoveInstanceID(in.ID)
					changed = true
				case plugin.Changed:
					changed = true
				}
			}
		}
	}
	return changed, nil
}

// InvalidateTagsOnSave is invalidateTagsOnSave(): only the list cache tags.
func (c *ConfigEntityBase) InvalidateTagsOnSave(ctx context.Context, _ bool) error {
	return coreentity.InvalidateTags(ctx, c.Services(), c.cthis.ListCacheTagsToInvalidate())
}

// ConfigEntityPostDelete is ConfigEntityBase::postDelete() with its
// invalidateTagsOnDelete(), for subclasses' parent:: calls.
func ConfigEntityPostDelete(ctx context.Context, storage coreentity.StorageInterface, entities []coreentity.EntityInterface) error {
	tags := storage.EntityType().ListCacheTags()
	var s *coreentity.Services
	if ss, ok := storage.(interface{ Services() *coreentity.Services }); ok {
		s = ss.Services()
	}
	for _, e := range entities {
		if s == nil {
			s = e.EntityBase().Services()
		}
		tags = cache.MergeTags(tags, e.ListCacheTagsToInvalidate())
	}
	return coreentity.InvalidateTags(ctx, s, tags)
}

// ConfigEntityPreDelete is ConfigEntityBase::preDelete(): dependent config entities are
// updated or deleted, with the delete() call's context (what it saves and deletes joins
// the caller's transaction). Subclasses call it as parent::preDelete().
func ConfigEntityPreDelete(ctx context.Context, storage coreentity.StorageInterface, entities []coreentity.EntityInterface) error {
	for _, e := range entities {
		ce, ok := e.(ConfigEntityInterface)
		if !ok {
			continue
		}
		if ce.IsUninstalling() || ce.IsSyncing() {
			break
		}
		cm, _ := e.EntityBase().Services().Service("config.manager").(ConfigManagerInterface)
		if cm == nil {
			return coreentity.Errorf(coreentity.ErrNotImplemented, "the config.manager service is not available")
		}
		update, del, err := cm.ConfigEntitiesToChangeOnDependencyRemoval(ctx, "config", []string{ce.ConfigDependencyName()}, false)
		if err != nil {
			return err
		}
		for _, d := range update {
			if _, err := d.Save(ctx); err != nil {
				return err
			}
		}
		for _, d := range del {
			if err := d.Delete(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

// SetThirdPartySetting is setThirdPartySetting().
func (c *ConfigEntityBase) SetThirdPartySetting(module, key string, value any) ConfigEntityInterface {
	tps, ok := c.Property("third_party_settings").(*phparray.Array)
	if !ok {
		tps = phparray.New()
		c.SetProperty("third_party_settings", tps)
	}
	m, ok := tps.Value(module).(*phparray.Array)
	if !ok {
		m = phparray.New()
		tps.Set(module, m)
	}
	m.Set(key, value)
	return c.cthis
}

// ThirdPartySetting is getThirdPartySetting().
func (c *ConfigEntityBase) ThirdPartySetting(module, key string, def any) any {
	if tps, ok := c.Property("third_party_settings").(*phparray.Array); ok {
		if m, ok := tps.Value(module).(*phparray.Array); ok {
			if v := m.Value(key); v != nil {
				return v
			}
		}
	}
	return def
}

// ThirdPartySettings is getThirdPartySettings().
func (c *ConfigEntityBase) ThirdPartySettings(module string) *phparray.Array {
	if tps, ok := c.Property("third_party_settings").(*phparray.Array); ok {
		if m, ok := tps.Value(module).(*phparray.Array); ok {
			return m
		}
	}
	return phparray.New()
}

// UnsetThirdPartySetting is unsetThirdPartySetting().
func (c *ConfigEntityBase) UnsetThirdPartySetting(module, key string) ConfigEntityInterface {
	tps, ok := c.Property("third_party_settings").(*phparray.Array)
	if !ok {
		return c.cthis
	}
	if m, ok := tps.Value(module).(*phparray.Array); ok {
		m.Delete(key)
		if m.Len() == 0 {
			tps.Delete(module)
		}
	}
	return c.cthis
}

// ThirdPartyProviders is getThirdPartyProviders().
func (c *ConfigEntityBase) ThirdPartyProviders() []string {
	out := []string{}
	if tps, ok := c.Property("third_party_settings").(*phparray.Array); ok {
		for _, k := range tps.Keys() {
			out = append(out, phparray.ScalarString(k))
		}
	}
	return out
}

// IsInstallable is isInstallable().
func (c *ConfigEntityBase) IsInstallable() bool { return true }

// TrustData is the deprecated trustData().
func (c *ConfigEntityBase) TrustData() ConfigEntityInterface {
	c.trustedData = true
	return c.cthis
}

// HasTrustedData is hasTrustedData().
func (c *ConfigEntityBase) HasTrustedData() bool { return c.trustedData }

// Save is save(): trusted data is reset afterwards.
func (c *ConfigEntityBase) Save(ctx context.Context) (int, error) {
	ret, err := c.Base.Save(ctx)
	c.trustedData = false
	return ret, err
}
