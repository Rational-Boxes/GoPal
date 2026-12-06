package cache

import (
	"context"
	"slices"
)

// ContextCacheKeys is Drupal\Core\Cache\Context\ContextCacheKeys: the cache keys a set of
// cache contexts resolves to for the current request, with the cacheability of that
// resolution. It lives here, not in cachecontext, so VariationCache can use it without an
// import cycle.
type ContextCacheKeys struct {
	CacheableMetadata
	keys []string
}

// NewContextCacheKeys is `new ContextCacheKeys($keys)`: the keys are sorted.
func NewContextCacheKeys(keys []string) *ContextCacheKeys {
	k := slices.Clone(keys)
	slices.Sort(k)
	if k == nil {
		k = []string{}
	}
	return &ContextCacheKeys{keys: k}
}

// Keys is getKeys().
func (k *ContextCacheKeys) Keys() []string { return k.keys }

// MergeMetadata is merge() on a ContextCacheKeys: the keys with both cacheabilities.
func (k *ContextCacheKeys) MergeMetadata(other *CacheableMetadata) *ContextCacheKeys {
	return &ContextCacheKeys{CacheableMetadata: *k.CacheableMetadata.Merge(other), keys: k.keys}
}

// ContextsManager is the part of CacheContextsManager that VariationCache uses (the
// cachecontext.Manager implements it).
type ContextsManager interface {
	ConvertTokensToKeys(ctx context.Context, tokens []string) (*ContextCacheKeys, error)
}
