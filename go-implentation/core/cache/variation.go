package cache

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
)

// ErrIncompleteVariation is the \LogicException set() throws when the item's cache contexts
// lack some of the initial ones.
var ErrIncompleteVariation = errors.New("incomplete variation cache contexts")

// CacheRedirect is Drupal\Core\Cache\CacheRedirect: stored in place of an item, it says which
// further cache contexts the item varies by.
type CacheRedirect struct {
	contexts []string
}

var _ Dependency = CacheRedirect{}

// NewCacheRedirect is `new CacheRedirect($cacheability)`: only the contexts are kept.
func NewCacheRedirect(d Dependency) CacheRedirect {
	return CacheRedirect{contexts: append([]string{}, d.CacheContexts()...)}
}

func (r CacheRedirect) CacheContexts() []string { return r.contexts }
func (r CacheRedirect) CacheTags() []string     { return []string{} }
func (r CacheRedirect) CacheMaxAge() int        { return Permanent }

// chainEntry is one step of a redirect chain: a cid and what it holds (nil: PHP FALSE).
type chainEntry struct {
	cid  string
	item *Item
}

// chain is an ordered cid => item array.
type chain []chainEntry

func (c chain) has(cid string) bool {
	for _, e := range c {
		if e.cid == cid {
			return true
		}
	}
	return false
}

// set is $chain[$cid] = $item: replaced in place, or appended.
func (c chain) set(cid string, it *Item) chain {
	for i, e := range c {
		if e.cid == cid {
			c[i].item = it
			return c
		}
	}
	return append(c, chainEntry{cid, it})
}

func (c chain) last() *Item {
	if len(c) == 0 {
		return nil
	}
	return c[len(c)-1].item
}

func redirectOf(it *Item) (CacheRedirect, bool) {
	if it == nil {
		return CacheRedirect{}, false
	}
	r, ok := it.Data.(CacheRedirect)
	return r, ok
}

// VariationItem is one entry of GetMultiple: the keys and the initial cacheability.
type VariationItem struct {
	Keys         []string
	Cacheability Dependency
}

// VariationCache is Drupal\Core\Cache\VariationCache: a cache whose items vary by cache
// contexts that are only known once the item is built. It stores CacheRedirects from the
// initial contexts to the complete ones. A VariationCache belongs to one request (its redirect
// chain cache, like PHP's, is per instance) and is not safe for concurrent use.
type VariationCache struct {
	time     RequestTimer
	backend  Backend
	contexts ContextsManager
	// Warn receives PHP's E_USER_WARNING about overwriting a redirect with an incompatible
	// one (Drupal 12 makes it an error). Nil logs it with slog.
	Warn func(msg string)

	redirectChainCache map[string]chain
}

// NewVariationCache is `new VariationCache($request_stack, $cache_backend, $contexts_manager)`;
// time gives the request time, as PHP reads it from the main request.
func NewVariationCache(time RequestTimer, backend Backend, contexts ContextsManager) *VariationCache {
	return &VariationCache{time: time, backend: backend, contexts: contexts, redirectChainCache: map[string]chain{}}
}

// Get is get(): the item, or nil.
func (v *VariationCache) Get(ctx context.Context, keys []string, initial Dependency) (*Item, error) {
	ch, err := v.getRedirectChain(ctx, keys, initial)
	if err != nil {
		return nil, err
	}
	return ch.last(), nil
}

// GetMultiple is getMultiple(): the items found, by index into items.
func (v *VariationCache) GetMultiple(ctx context.Context, items []VariationItem) (map[int]*Item, error) {
	type info struct {
		index   int
		keys    []string
		initial string
	}
	cidMap := map[string]info{}
	var order []string
	add := func(m map[string]info, ord *[]string, cid string, in info) {
		if _, ok := m[cid]; !ok {
			*ord = append(*ord, cid)
		}
		m[cid] = in
	}
	for index, it := range items {
		var cid, initialCID string
		ch, err := v.validatedCachedRedirectChain(ctx, it.Keys, it.Cacheability)
		if err != nil {
			return nil, err
		}
		if len(ch) > 0 {
			last := ch.last()
			if last == nil {
				continue
			}
			initialCID = ch[0].cid
			r, _ := redirectOf(last)
			if cid, err = v.cacheIDFast(ctx, it.Keys, r); err != nil {
				return nil, err
			}
		} else {
			if cid, err = v.cacheIDFast(ctx, it.Keys, it.Cacheability); err != nil {
				return nil, err
			}
			initialCID = cid
		}
		add(cidMap, &order, cid, info{index, it.Keys, initialCID})
	}
	results := map[int]*Item{}
	for len(cidMap) > 0 {
		newMap := map[string]info{}
		var newOrder []string
		found, missing, err := v.backend.GetMultiple(ctx, order, false)
		if err != nil {
			return nil, err
		}
		for _, cid := range order {
			result, ok := found[cid]
			if !ok {
				continue
			}
			in := cidMap[cid]
			if r, isRedirect := redirectOf(result); isRedirect {
				redirectCID, err := v.cacheIDFast(ctx, in.keys, r)
				if err != nil {
					return nil, err
				}
				add(newMap, &newOrder, redirectCID, in)
				v.redirectChainCache[in.initial] = v.redirectChainCache[in.initial].set(cid, result)
				continue
			}
			results[in.index] = result
		}
		// The cids that did not get a hit are recorded as misses in their chains.
		for _, cid := range missing {
			in := cidMap[cid]
			v.redirectChainCache[in.initial] = v.redirectChainCache[in.initial].set(cid, nil)
		}
		cidMap, order = newMap, newOrder
	}
	return results, nil
}

// Set is set(). The item's cacheability must hold all initial contexts; a max-age of 0 is not
// cached.
func (v *VariationCache) Set(ctx context.Context, keys []string, data any, cacheability, initial Dependency) error {
	initialContexts := initial.CacheContexts()
	contexts := cacheability.CacheContexts()
	if missing := diff(initialContexts, contexts); len(missing) > 0 {
		return fmt.Errorf("%w: The complete set of cache contexts for a variation cache item must contain all of the initial cache contexts, missing: %s.", ErrIncompleteVariation, strings.Join(missing, ", "))
	}
	if cacheability.CacheMaxAge() == 0 {
		return nil
	}
	optimized := CreateFromObject(cacheability)
	cid, optimized, err := v.cacheID(ctx, keys, optimized)
	if err != nil {
		return err
	}
	ch, err := v.getRedirectChain(ctx, keys, initial)
	if err != nil {
		return err
	}
	if !ch.has(cid) {
		previous := initialContexts
		var chainCID string
		for _, e := range ch {
			chainCID = e.cid
			r, ok := redirectOf(e.item)
			if !ok {
				continue
			}
			resultContexts := r.CacheContexts()
			if len(diff(resultContexts, contexts)) > 0 {
				common := intersect(resultContexts, contexts)
				if len(diff(common.values(), previous)) == 0 {
					v.warn(fmt.Sprintf(`Trying to overwrite a cache redirect for "%s" with one that has nothing in common, old one at address "%s" was pointing to "%s", new one points to "%s".`,
						chainCID,
						strings.Join(previous, ", "),
						strings.Join(diff(resultContexts, previous), ", "),
						strings.Join(diff(contexts, previous), ", ")))
				}
				if !common.equals(contexts) {
					commonCacheability := NewCacheableMetadata().SetCacheContexts(common.values())
					if err := v.backend.Set(ctx, chainCID, NewCacheRedirect(commonCacheability), Permanent, nil); err != nil {
						return err
					}
					if chainCID, err = v.cacheIDFast(ctx, keys, commonCacheability); err != nil {
						return err
					}
				}
				break
			}
			previous = resultContexts
		}
		if err := v.backend.Set(ctx, chainCID, NewCacheRedirect(cacheability), Permanent, nil); err != nil {
			return err
		}
	}
	initialCID, err := v.cacheIDFast(ctx, keys, initial)
	if err != nil {
		return err
	}
	delete(v.redirectChainCache, initialCID)
	return v.backend.Set(ctx, cid, data, v.maxAgeToExpire(cacheability.CacheMaxAge()), optimized.CacheTags())
}

// Delete is delete().
func (v *VariationCache) Delete(ctx context.Context, keys []string, initial Dependency) error {
	return v.onLast(ctx, keys, initial, v.backend.Delete)
}

// Invalidate is invalidate().
func (v *VariationCache) Invalidate(ctx context.Context, keys []string, initial Dependency) error {
	return v.onLast(ctx, keys, initial, v.backend.Invalidate)
}

func (v *VariationCache) onLast(ctx context.Context, keys []string, initial Dependency, f func(context.Context, string) error) error {
	ch, err := v.getRedirectChain(ctx, keys, initial)
	if err != nil || ch.last() == nil {
		return err
	}
	initialCID, err := v.cacheIDFast(ctx, keys, initial)
	if err != nil {
		return err
	}
	delete(v.redirectChainCache, initialCID)
	return f(ctx, ch[len(ch)-1].cid)
}

// Reset is reset().
func (v *VariationCache) Reset() { v.redirectChainCache = map[string]chain{} }

func (v *VariationCache) warn(msg string) {
	if v.Warn != nil {
		v.Warn(msg)
		return
	}
	slog.Warn(msg)
}

// getRedirectChain is getRedirectChain().
func (v *VariationCache) getRedirectChain(ctx context.Context, keys []string, initial Dependency) (chain, error) {
	ch, err := v.validatedCachedRedirectChain(ctx, keys, initial)
	if err != nil {
		return nil, err
	}
	var initialCID string
	var result *Item
	if len(ch) == 0 {
		cid, err := v.cacheIDFast(ctx, keys, initial)
		if err != nil {
			return nil, err
		}
		initialCID = cid
		if result, err = v.backend.Get(ctx, cid, false); err != nil {
			return nil, err
		}
		ch = ch.set(cid, result)
	} else {
		initialCID = ch[0].cid
		result = ch.last()
	}
	for {
		r, ok := redirectOf(result)
		if !ok {
			break
		}
		cid, err := v.cacheIDFast(ctx, keys, r)
		if err != nil {
			return nil, err
		}
		if result, err = v.backend.Get(ctx, cid, false); err != nil {
			return nil, err
		}
		ch = ch.set(cid, result)
	}
	toCache := slices.Clone(ch)
	if result != nil {
		toCache = toCache[:len(toCache)-1]
	}
	v.redirectChainCache[initialCID] = toCache
	return ch, nil
}

// validatedCachedRedirectChain is getValidatedCachedRedirectChain(): the cached chain up to
// the first redirect whose target is not in it.
func (v *VariationCache) validatedCachedRedirectChain(ctx context.Context, keys []string, initial Dependency) (chain, error) {
	cid, err := v.cacheIDFast(ctx, keys, initial)
	if err != nil {
		return nil, err
	}
	cached, ok := v.redirectChainCache[cid]
	if !ok {
		return nil, nil
	}
	var valid chain
	for i, e := range cached {
		if r, isRedirect := redirectOf(e.item); isRedirect {
			next, err := v.cacheIDFast(ctx, keys, r)
			if err != nil {
				return nil, err
			}
			if !cached.has(next) && i != len(cached)-1 {
				break
			}
		}
		valid = append(valid, e)
	}
	return valid, nil
}

// maxAgeToExpire is maxAgeToExpire().
func (v *VariationCache) maxAgeToExpire(maxAge int) int64 {
	if maxAge != Permanent {
		return v.time.RequestTime() + int64(maxAge)
	}
	return Permanent
}

// cacheID is createCacheId(): the cid, and the metadata merged with the context keys'
// cacheability.
func (v *VariationCache) cacheID(ctx context.Context, keys []string, m *CacheableMetadata) (string, *CacheableMetadata, error) {
	if contexts := m.CacheContexts(); len(contexts) > 0 {
		ck, err := v.contexts.ConvertTokensToKeys(ctx, contexts)
		if err != nil {
			return "", nil, err
		}
		keys = append(slices.Clone(keys), ck.Keys()...)
		m = m.Merge(&ck.CacheableMetadata)
	}
	return strings.Join(keys, ":"), m, nil
}

// cacheIDFast is createCacheIdFast().
func (v *VariationCache) cacheIDFast(ctx context.Context, keys []string, d Dependency) (string, error) {
	if contexts := d.CacheContexts(); len(contexts) > 0 {
		ck, err := v.contexts.ConvertTokensToKeys(ctx, contexts)
		if err != nil {
			return "", err
		}
		keys = append(slices.Clone(keys), ck.Keys()...)
	}
	return strings.Join(keys, ":"), nil
}

// diff is array_diff(): the values of a not in b, in order.
func diff(a, b []string) []string {
	var out []string
	for _, s := range a {
		if !slices.Contains(b, s) {
			out = append(out, s)
		}
	}
	return out
}

// indexed is a PHP list after array_intersect(): values with their original keys.
type indexed []struct {
	i int
	v string
}

// intersect is array_intersect(): the values of a also in b, keeping a's keys.
func intersect(a, b []string) indexed {
	var out indexed
	for i, s := range a {
		if slices.Contains(b, s) {
			out = append(out, struct {
				i int
				v string
			}{i, s})
		}
	}
	return out
}

func (x indexed) values() []string {
	out := make([]string, len(x))
	for i, e := range x {
		out[i] = e.v
	}
	return out
}

// equals is PHP's == between x and a list: the same keys with equal values.
func (x indexed) equals(list []string) bool {
	if len(x) != len(list) {
		return false
	}
	for _, e := range x {
		if e.i >= len(list) || list[e.i] != e.v {
			return false
		}
	}
	return true
}
