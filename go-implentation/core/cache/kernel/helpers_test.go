package kernel_test

import (
	"context"
	"math"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// kernelServices are the container services the cache kernel tests use.
type kernelServices struct {
	// db is the database service (a fresh test database).
	db *db.Connection
	// requestTime is datetime.time's getRequestTime(): fixed when the kernel boots.
	requestTime int64
	// checksum is cache_tags.invalidator.checksum.
	checksum *cache.DatabaseCacheTagsChecksum
	// invalidator is cache_tags.invalidator (Cache::invalidateTags() calls it).
	invalidator *cache.TagsInvalidatorService
	// cacheFactory is cache_factory with the database backend as default
	// (DatabaseBackendTagTest::register()).
	cacheFactory *cache.CacheFactory
}

var kernel *kernelServices

func (k *kernelServices) RequestTime() int64 { return k.requestTime }

// cacheBin is \Drupal::cache($bin).
func (k *kernelServices) cacheBin(bin string) cache.Backend {
	b, err := k.cacheFactory.Get(bin)
	if err != nil {
		panic(err)
	}
	return b
}

// invalidateTags is Cache::invalidateTags().
func invalidateTags(tags []string) {
	if err := kernel.invalidator.InvalidateTags(context.Background(), tags); err != nil {
		panic(err)
	}
}

// microtime is round(microtime(TRUE), 3).
func microtime() float64 {
	return math.Round(float64(time.Now().UnixMicro())/1000) / 1000
}

// backendOps wraps a backend for test bodies: PHP's methods throw, so errors panic, and a
// miss is nil (PHP's FALSE).
type backendOps struct {
	cache.Backend
}

var ctx = context.Background()

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func (b backendOps) get(cid string, allowInvalid ...bool) *cache.Item {
	it, err := b.Get(ctx, cid, len(allowInvalid) > 0 && allowInvalid[0])
	must(err)
	return it
}

func (b backendOps) set(cid string, data any, expireTags ...any) {
	expire := int64(cache.Permanent)
	var tags []string
	if len(expireTags) > 0 {
		expire = expireTags[0].(int64)
	}
	if len(expireTags) > 1 {
		tags = expireTags[1].([]string)
	}
	must(b.Set(ctx, cid, data, expire, tags))
}

// getMultiple is getMultiple(&$cids): the items, and $cids reduced to the misses.
func (b backendOps) getMultiple(cids *[]string, allowInvalid ...bool) map[string]*cache.Item {
	items, missing, err := b.GetMultiple(ctx, *cids, len(allowInvalid) > 0 && allowInvalid[0])
	must(err)
	*cids = missing
	return items
}

func (b backendOps) delete(cid string)                { must(b.Delete(ctx, cid)) }
func (b backendOps) deleteMultiple(cids []string)     { must(b.DeleteMultiple(ctx, cids)) }
func (b backendOps) deleteAll()                       { must(b.DeleteAll(ctx)) }
func (b backendOps) invalidate(cid string)            { must(b.Invalidate(ctx, cid)) }
func (b backendOps) invalidateMultiple(cids []string) { must(b.InvalidateMultiple(ctx, cids)) }
func (b backendOps) invalidateAll()                   { must(b.InvalidateAll(ctx)) }
func (b backendOps) removeBin()                       { must(b.RemoveBin(ctx)) }
func (b backendOps) garbageCollection()               { must(b.GarbageCollection(ctx)) }

// data is $item->data, failing like PHP on a FALSE item.
func data(it *cache.Item) any {
	if it == nil {
		panic(`Attempt to read property "data" on bool`)
	}
	return it.Data
}
