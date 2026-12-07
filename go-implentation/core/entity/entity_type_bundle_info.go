package entity

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
)

// Alterer is ModuleHandlerInterface::alter() (*extension.ModuleHandler implements it).
// Arrays are passed as *phparray.Array, which alter hooks change in place.
type Alterer interface {
	Alter(ctx context.Context, kind string, data, context1, context2 any) error
}

// AlteringModuleHandler is a module handler that invokes and alters
// (*extension.ModuleHandler implements it).
type AlteringModuleHandler interface {
	ModuleHandler
	Alterer
}

// CachedDefinitionsClearer is a plugin manager's clearCachedDefinitions() (the typed data
// manager's, for bundle info).
type CachedDefinitionsClearer interface {
	ClearCachedDefinitions()
}

// CacheBackend is the part of CacheBackendInterface UseCacheBackendTrait uses.
type CacheBackend interface {
	Get(ctx context.Context, cid string, allowInvalid bool) (*cache.Item, error)
	Set(ctx context.Context, cid string, data any, expire int64, tags []string) error
}

// EntityTypeBundleInfo is Drupal\Core\Entity\EntityTypeBundleInfo.
type EntityTypeBundleInfo struct {
	bundleInfo        *phparray.Array
	entityTypeManager EntityTypeManagerInterface
	languageManager   language.ManagerInterface
	moduleHandler     AlteringModuleHandler
	typedDataManager  CachedDefinitionsClearer
	cacheBackend      CacheBackend
	invalidator       cache.TagsInvalidator
	// UseCaches is UseCacheBackendTrait::$useCaches.
	UseCaches bool
}

var _ EntityTypeBundleInfoInterface = (*EntityTypeBundleInfo)(nil)

// NewEntityTypeBundleInfo is `new EntityTypeBundleInfo(...)`. PHP reads the cache tags
// invalidator from the container for Cache::invalidateTags(); Go takes it here.
func NewEntityTypeBundleInfo(m EntityTypeManagerInterface, lm language.ManagerInterface, mh AlteringModuleHandler, typedData CachedDefinitionsClearer, cacheBackend CacheBackend, invalidator cache.TagsInvalidator) *EntityTypeBundleInfo {
	return &EntityTypeBundleInfo{entityTypeManager: m, languageManager: lm, moduleHandler: mh,
		typedDataManager: typedData, cacheBackend: cacheBackend, invalidator: invalidator, UseCaches: true}
}

func (b *EntityTypeBundleInfo) cacheGet(ctx context.Context, cid string) (*cache.Item, error) {
	if b.cacheBackend == nil || !b.UseCaches {
		return nil, nil
	}
	return b.cacheBackend.Get(ctx, cid, false)
}

func (b *EntityTypeBundleInfo) cacheSet(ctx context.Context, cid string, data any, tags []string) error {
	if b.cacheBackend == nil || !b.UseCaches {
		return nil
	}
	return b.cacheBackend.Set(ctx, cid, data, cache.Permanent, tags)
}

// BundleInfo is getBundleInfo(). PHP's deprecated non-string ID cannot occur in Go.
func (b *EntityTypeBundleInfo) BundleInfo(ctx context.Context, entityTypeID string) (*phparray.Array, error) {
	all, err := b.AllBundleInfo(ctx)
	if err != nil {
		return nil, err
	}
	if v, ok := all.Value(entityTypeID).(*phparray.Array); ok {
		return v, nil
	}
	return phparray.New(), nil
}

// BundleLabels is getBundleLabels().
func (b *EntityTypeBundleInfo) BundleLabels(ctx context.Context, entityTypeID string) (*phparray.Array, error) {
	info, err := b.BundleInfo(ctx, entityTypeID)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	for k, v := range info.All() {
		var label any
		if a, ok := v.(*phparray.Array); ok {
			label = a.Value("label")
		}
		out.Set(k, label)
	}
	return out, nil
}

func subArray(a *phparray.Array, key any) *phparray.Array {
	s, ok := a.Value(key).(*phparray.Array)
	if !ok {
		s = phparray.New()
		a.Set(key, s)
	}
	return s
}

// AllBundleInfo is getAllBundleInfo().
func (b *EntityTypeBundleInfo) AllBundleInfo(ctx context.Context) (*phparray.Array, error) {
	if phparray.ToBool(b.bundleInfo) {
		return b.bundleInfo, nil
	}
	langcode := ""
	if b.languageManager != nil {
		if l := b.languageManager.CurrentLanguage(language.TypeInterface); l != nil {
			langcode = l.ID()
		}
	}
	cid := "entity_bundle_info:" + langcode
	it, err := b.cacheGet(ctx, cid)
	if err != nil {
		return nil, err
	}
	if it != nil {
		data, _ := it.Data.(*phparray.Array)
		if data == nil {
			data = phparray.New()
		}
		b.bundleInfo = data
		return b.bundleInfo, nil
	}
	info := phparray.New()
	if b.moduleHandler != nil {
		if info, err = b.moduleHandler.InvokeAll(ctx, "entity_bundle_info"); err != nil {
			return nil, err
		}
		if info == nil {
			info = phparray.New()
		}
	}
	for _, et := range b.entityTypeManager.Definitions() {
		typ := et.ID()
		bundleEntityType := et.BundleEntityType()
		if bundleEntityType != "" {
			storage, err := b.entityTypeManager.Storage(bundleEntityType)
			if err != nil {
				return nil, err
			}
			entities, err := storage.LoadMultiple(ctx, nil)
			if err != nil {
				return nil, err
			}
			for _, e := range entities {
				subArray(subArray(info, typ), e.ID()).Set("label", e.Label())
			}
		} else if !info.Has(typ) || info.Value(typ) == nil {
			subArray(subArray(info, typ), typ).Set("label", et.Label())
		}
		attr, ok := et.Get("entity_type_bundle_info").(*phparray.Array)
		if !ok {
			continue
		}
		for bundle, v := range attr.All() {
			bi, _ := v.(*phparray.Array)
			if bi == nil {
				bi = phparray.New()
			}
			if bundleEntityType != "" {
				if t, ok := info.Value(typ).(*phparray.Array); !ok || t.Value(bundle) == nil {
					continue
				}
			}
			cur := subArray(subArray(info, typ), bundle)
			cur.Set("class", bi.Value("class"))
			merged := phparray.New()
			for _, k := range []string{"label", "translatable"} {
				if v := bi.Value(k); v != nil {
					merged.Set(k, v)
				}
			}
			for k, v := range cur.All() {
				if !merged.Has(k) {
					merged.Set(k, v)
				}
			}
			if merged.Value("label") == nil {
				merged.Set("label", bundle)
			}
			subArray(info, typ).Set(bundle, merged)
		}
	}
	if b.moduleHandler != nil {
		if err := b.moduleHandler.Alter(ctx, "entity_bundle_info", info, nil, nil); err != nil {
			return nil, err
		}
	}
	b.bundleInfo = info
	if err := b.cacheSet(ctx, cid, info, []string{"entity_types", "entity_bundles"}); err != nil {
		return nil, err
	}
	return b.bundleInfo, nil
}

// ClearCachedBundles is clearCachedBundles().
func (b *EntityTypeBundleInfo) ClearCachedBundles() {
	b.bundleInfo = phparray.New()
	if b.invalidator != nil {
		// The interface method takes no context (as in PHP).
		_ = b.invalidator.InvalidateTags(context.Background(), []string{"entity_bundles"})
	}
	if b.typedDataManager != nil {
		b.typedDataManager.ClearCachedDefinitions()
	}
}
