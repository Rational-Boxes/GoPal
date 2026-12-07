package site

import (
	"errors"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// The cache services (Drupal\Core\Cache): cache_tags.invalidator.checksum (the cachetags
// table), cache_tags.invalidator, cache.backend.database and cache_factory. Every bin the
// site uses is a cache_<bin> table, created when it is first written (Drupal creates bins
// lazily, so `gopal install` does not create them).
//
// Deviation: Drupal's container, and so the checksum service's static caches, live for one
// request. Gopal's services live as long as the site, so ServeHTTP resets the checksum
// service when a request starts (resetCacheTags), and an invalidation made by another
// process (`gopal module install`) is seen by the next request.

// siteCaches are the site's cache services.
type siteCaches struct {
	checksum    *cache.DatabaseCacheTagsChecksum
	invalidator *cache.TagsInvalidatorService
	factory     *cache.CacheFactory
	// bins are the bins made, for Cache::getBins().
	mu   sync.Mutex
	bins map[string]cache.Backend
}

// cacheClock is datetime.time's getRequestTime() for the cache bins.
type cacheClock struct{}

func (cacheClock) RequestTime() int64 { return time.Now().Unix() }

// newSiteCaches builds the cache services over conn.
func newSiteCaches(conn *db.Connection) *siteCaches {
	c := &siteCaches{checksum: cache.NewDatabaseCacheTagsChecksum(conn), invalidator: &cache.TagsInvalidatorService{}}
	c.invalidator.AddInvalidator(c.checksum)
	database := &cache.DatabaseBackendFactory{Connection: conn, Checksum: c.checksum, Time: cacheClock{}}
	c.factory = &cache.CacheFactory{Lookup: func(service string) (cache.Factory, error) {
		if service == cache.DefaultBackendService {
			return database.Factory(), nil
		}
		return nil, errors.New("site: unknown cache backend service " + service)
	}}
	return c
}

// bin is the cache.<name> service.
func (c *siteCaches) bin(name string) cache.Backend {
	b, err := c.factory.Get(name)
	if err != nil {
		panic(err) // the factory only knows cache.backend.database, which cannot fail
	}
	c.invalidator.AddBin(b)
	c.mu.Lock()
	if c.bins == nil {
		c.bins = map[string]cache.Backend{}
	}
	c.bins[name] = b
	c.mu.Unlock()
	return b
}

// allBins is Cache::getBins(): the bins made so far, by name.
func (c *siteCaches) allBins() []cache.Backend {
	c.mu.Lock()
	defer c.mu.Unlock()
	names := slices.Sorted(maps.Keys(c.bins))
	out := make([]cache.Backend, 0, len(names))
	for _, n := range names {
		out = append(out, c.bins[n])
	}
	return out
}

// buildCaches wires the cache services (nothing without a database).
func (s *Site) buildCaches() {
	if s.cfg.DB != nil && s.caches == nil {
		s.caches = newSiteCaches(s.cfg.DB)
	}
}

// resetCacheTags is the start of a request for the cache services: the checksum service
// forgets the counters and invalidations of earlier requests.
func (s *Site) resetCacheTags() {
	if s.caches != nil {
		s.caches.checksum.Reset()
	}
}
