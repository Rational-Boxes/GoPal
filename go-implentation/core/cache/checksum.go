package cache

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// InvalidChecksumWhileInTransaction is
// CacheTagsChecksumInterface::INVALID_CHECKSUM_WHILE_IN_TRANSACTION.
const InvalidChecksumWhileInTransaction int64 = -1

// TagsChecksumProvider is CacheTagsChecksumInterface: the checksum of a set of cache tags,
// which changes when one of them is invalidated.
type TagsChecksumProvider interface {
	TagsChecksum
	// GetCurrentChecksum is getCurrentChecksum().
	GetCurrentChecksum(ctx context.Context, tags []string) (int64, error)
	// IsValid is isValid(): whether checksum, stored with an item, is still the checksum
	// of tags.
	IsValid(ctx context.Context, checksum string, tags []string) (bool, error)
}

// TagsChecksumPreloader is CacheTagsChecksumPreloadInterface.
type TagsChecksumPreloader interface {
	RegisterCacheTagsForPreload(tags []string)
}

// TagsChecksumStorage is the abstract part of CacheTagsChecksumTrait: where the tag
// invalidation counters are kept.
type TagsChecksumStorage interface {
	// GetTagInvalidationCounts is getTagInvalidationCounts(): the counter of each stored
	// tag of tags.
	GetTagInvalidationCounts(ctx context.Context, tags []string) (map[string]int64, error)
	// DatabaseConnection is getDatabaseConnection().
	DatabaseConnection() *db.Connection
	// DoInvalidateTags is doInvalidateTags(): increments the counters of tags.
	DoInvalidateTags(ctx context.Context, tags []string) error
}

// TagsChecksumTrait is CacheTagsChecksumTrait over a TagsChecksumStorage.
//
// Deviation: PHP keeps $delayedTags on the (per-request) service. Gopal's service lives as
// long as the site, so the delayed tags are kept per transaction manager (the request's
// transaction stack, carried by ctx), and the post-transaction callback forgets them. The
// static caches ($tagCache, $invalidatedTags) are shared and guarded by a mutex; a site calls
// Reset() when a request starts, as each PHP request starts with an empty service.
type TagsChecksumTrait struct {
	Storage TagsChecksumStorage

	mu              sync.Mutex
	invalidatedTags map[string]bool
	delayedTags     map[*db.TransactionManager][]string
	tagCache        map[string]int64
	preloadTags     []string
}

func (t *TagsChecksumTrait) init() {
	if t.tagCache == nil {
		t.tagCache = map[string]int64{}
		t.invalidatedTags = map[string]bool{}
		t.delayedTags = map[*db.TransactionManager][]string{}
	}
}

// delayed is $this->delayedTags for the transaction stack of ctx (the caller holds mu).
func (t *TagsChecksumTrait) delayed(ctx context.Context) []string {
	conn := t.Storage.DatabaseConnection()
	if conn == nil || len(t.delayedTags) == 0 {
		return nil
	}
	return t.delayedTags[conn.TransactionManager(ctx)]
}

// rootTransactionEndCallback is rootTransactionEndCallback().
func (t *TagsChecksumTrait) rootTransactionEndCallback(manager *db.TransactionManager) func(ctx context.Context, success bool) {
	return func(ctx context.Context, success bool) {
		t.mu.Lock()
		tags := t.delayedTags[manager]
		delete(t.delayedTags, manager)
		t.mu.Unlock()
		if success {
			// PHP lets an exception escape the callback; the callback has no error result,
			// so a failure is dropped (the next invalidation of the tags still counts).
			_ = t.Storage.DoInvalidateTags(ctx, tags)
		}
	}
}

// InvalidateTags is invalidateTags(): tags invalidated earlier in the request (and not
// read since) are skipped; in a transaction the rest are delayed to its end.
func (t *TagsChecksumTrait) InvalidateTags(ctx context.Context, tags []string) error {
	t.mu.Lock()
	t.init()
	var pending []string
	for _, tag := range tags {
		if t.invalidatedTags[tag] {
			continue
		}
		t.invalidatedTags[tag] = true
		delete(t.tagCache, tag)
		pending = append(pending, tag)
	}
	if len(pending) == 0 {
		t.mu.Unlock()
		return nil
	}
	conn := t.Storage.DatabaseConnection()
	if conn != nil && conn.InTransaction(ctx) {
		manager := conn.TransactionManager(ctx)
		if len(t.delayedTags[manager]) == 0 {
			if err := manager.AddPostTransactionCallback(t.rootTransactionEndCallback(manager)); err != nil {
				t.mu.Unlock()
				return err
			}
		}
		t.delayedTags[manager] = MergeTags(t.delayedTags[manager], pending)
		t.mu.Unlock()
		return nil
	}
	t.mu.Unlock()
	return t.Storage.DoInvalidateTags(ctx, pending)
}

func intersects(tags, other []string) bool {
	for _, tag := range tags {
		if slices.Contains(other, tag) {
			return true
		}
	}
	return false
}

// GetCurrentChecksum is getCurrentChecksum().
func (t *TagsChecksumTrait) GetCurrentChecksum(ctx context.Context, tags []string) (int64, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.init()
	// Any cache writes in this request containing cache tags whose invalidation has been
	// delayed due to an in-progress transaction must not be read by any other request, so
	// use a nonsensical checksum which will cause any written cache items to be ignored.
	if intersects(tags, t.delayed(ctx)) {
		return InvalidChecksumWhileInTransaction, nil
	}
	// Remove tags that were already invalidated during this request from the static caches
	// so that another invalidation can occur later in the same request.
	for _, tag := range tags {
		delete(t.invalidatedTags, tag)
	}
	return t.calculateChecksum(ctx, tags)
}

// IsValid is isValid().
func (t *TagsChecksumTrait) IsValid(ctx context.Context, checksum string, tags []string) (bool, error) {
	// If there are no cache tags, then there is no cache tag to validate, hence it's always
	// valid.
	if len(tags) == 0 {
		return true, nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.init()
	// Any cache reads in this request involving cache tags whose invalidation has been
	// delayed due to an in-progress transaction are not allowed to use data stored in
	// cache; it must be assumed to be stale.
	if intersects(tags, t.delayed(ctx)) {
		return false, nil
	}
	current, err := t.calculateChecksum(ctx, tags)
	if err != nil {
		return false, err
	}
	return looseEqualsInt(checksum, current), nil
}

// looseEqualsInt is PHP's $checksum == $int for the string read from the checksum column.
func looseEqualsInt(checksum string, n int64) bool {
	if i, err := strconv.ParseInt(checksum, 10, 64); err == nil {
		return i == n
	}
	return phparray.LooseEqual(checksum, n)
}

// calculateChecksum is calculateChecksum() (the caller holds mu).
func (t *TagsChecksumTrait) calculateChecksum(ctx context.Context, tags []string) (int64, error) {
	var checksum int64
	// If there are no cache tags, then there is no cache tag to checksum, so return early.
	if len(tags) == 0 {
		return checksum, nil
	}
	// If there are registered preload tags, add them to the tags list then reset the list.
	tagsWithPreload := tags
	if len(t.preloadTags) > 0 {
		tagsWithPreload = slices.Compact(MergeTags(tags, t.preloadTags))
		t.preloadTags = nil
	}
	var queryTags []string
	for _, tag := range tagsWithPreload {
		if _, ok := t.tagCache[tag]; !ok && !slices.Contains(queryTags, tag) {
			queryTags = append(queryTags, tag)
		}
	}
	if len(queryTags) > 0 {
		counts, err := t.Storage.GetTagInvalidationCounts(ctx, queryTags)
		if err != nil {
			return 0, err
		}
		// Fill static cache with zeros for tags not found in the storage.
		for _, tag := range queryTags {
			t.tagCache[tag] = counts[tag]
		}
	}
	for _, tag := range tags {
		checksum += t.tagCache[tag]
	}
	return checksum, nil
}

// Reset is reset().
func (t *TagsChecksumTrait) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.tagCache = map[string]int64{}
	t.invalidatedTags = map[string]bool{}
	if t.delayedTags == nil {
		t.delayedTags = map[*db.TransactionManager][]string{}
	}
}

// RegisterCacheTagsForPreload is registerCacheTagsForPreload().
func (t *TagsChecksumTrait) RegisterCacheTagsForPreload(tags []string) {
	if len(tags) == 0 {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.init()
	// Don't preload delayed tags that are awaiting invalidation. (PHP diffs against the
	// delayed tags of the request; Gopal's are per transaction, and a preload registered
	// outside a transaction context has none.)
	t.preloadTags = append(t.preloadTags, tags...)
}

// DatabaseCacheTagsChecksum is Drupal\Core\Cache\DatabaseCacheTagsChecksum, the
// cache_tags.invalidator.checksum service: tag invalidation counters in the cachetags
// table.
type DatabaseCacheTagsChecksum struct {
	TagsChecksumTrait
	connection *db.Connection
}

var (
	_ TagsChecksumProvider  = (*DatabaseCacheTagsChecksum)(nil)
	_ TagsChecksumPreloader = (*DatabaseCacheTagsChecksum)(nil)
	_ TagsInvalidator       = (*DatabaseCacheTagsChecksum)(nil)
	_ TagsPurger            = (*DatabaseCacheTagsChecksum)(nil)
	_ TagsChecksumStorage   = (*DatabaseCacheTagsChecksum)(nil)
)

// NewDatabaseCacheTagsChecksum is `new DatabaseCacheTagsChecksum($connection)`.
func NewDatabaseCacheTagsChecksum(connection *db.Connection) *DatabaseCacheTagsChecksum {
	c := &DatabaseCacheTagsChecksum{connection: connection}
	c.Storage = c
	return c
}

// DoInvalidateTags is doInvalidateTags(): a merge per tag that inserts 1 or adds 1.
func (c *DatabaseCacheTagsChecksum) DoInvalidateTags(ctx context.Context, tags []string) error {
	err := func() error {
		for _, tag := range tags {
			q := c.connection.Merge("cachetags", nil).
				InsertFields(phparray.Of("invalidations", int64(1)), nil).
				Expression("invalidations", "[invalidations] + 1", nil)
			if _, err := q.Key("tag", tag); err != nil {
				return err
			}
			if _, err := q.Execute(ctx); err != nil {
				return err
			}
		}
		return nil
	}()
	if err != nil {
		// Create the cache table, which will be empty. This fixes cases during core install
		// where cache tags are invalidated before the table is created.
		if !c.ensureTableExists(ctx) {
			return err
		}
	}
	return nil
}

// GetTagInvalidationCounts is getTagInvalidationCounts().
func (c *DatabaseCacheTagsChecksum) GetTagInvalidationCounts(ctx context.Context, tags []string) (map[string]int64, error) {
	counts, err := func() (map[string]int64, error) {
		st, err := c.connection.Query(ctx, "SELECT [tag], [invalidations] FROM {cachetags} WHERE [tag] IN ( :tags[] )",
			phparray.Of(":tags[]", stringsArray(tags)), nil)
		if err != nil {
			return nil, err
		}
		keyed, err := st.FetchAllKeyed(0, 1)
		if err != nil {
			return nil, err
		}
		out := map[string]int64{}
		for k, v := range keyed.All() {
			out[phparray.ScalarString(k)] = phparray.ToInt(v)
		}
		return out, nil
	}()
	if err != nil {
		// If the table does not exist yet, create.
		if !c.ensureTableExists(ctx) {
			return nil, err
		}
		return map[string]int64{}, nil
	}
	return counts, nil
}

// Purge is purge(): empties the cachetags table.
func (c *DatabaseCacheTagsChecksum) Purge(ctx context.Context) error {
	if _, err := c.connection.Truncate("cachetags", nil).Execute(ctx); err != nil {
		// If the table does not exist yet, there is nothing to purge.
		if !c.ensureTableExists(ctx) {
			return err
		}
	}
	c.Reset()
	return nil
}

// ensureTableExists is ensureTableExists(): creates the cachetags table. An error saying
// it exists already (another process created it) counts as success.
func (c *DatabaseCacheTagsChecksum) ensureTableExists(ctx context.Context) bool {
	if err := c.connection.Schema().CreateTable(ctx, "cachetags", CacheTagsSchemaDefinition()); err != nil {
		return isDatabaseException(err)
	}
	return true
}

// CacheTagsSchemaDefinition is DatabaseCacheTagsChecksum::schemaDefinition().
func CacheTagsSchemaDefinition() *phparray.Array {
	return phparray.Of(
		"description", "Cache table for tracking cache tag invalidations.",
		"fields", phparray.Of(
			"tag", phparray.Of(
				"description", "Namespace-prefixed tag string.",
				"type", "varchar_ascii",
				"length", int64(255),
				"not null", true,
				"default", "",
			),
			"invalidations", phparray.Of(
				"description", "Number incremented when the tag is invalidated.",
				"type", "int",
				"not null", true,
				"default", int64(0),
			),
		),
		"primary key", phparray.List("tag"),
	)
}

// DatabaseConnection is getDatabaseConnection().
func (c *DatabaseCacheTagsChecksum) DatabaseConnection() *db.Connection { return c.connection }

// isDatabaseException reports whether err is a DatabaseException in PHP: a schema
// exception or a wrapped client error.
func isDatabaseException(err error) bool {
	return errors.Is(err, db.ErrSchema) || errors.Is(err, db.ErrDatabase) ||
		errors.Is(err, db.ErrIntegrityConstraintViolation)
}

func stringsArray(list []string) *phparray.Array {
	out := phparray.New()
	for _, s := range list {
		out.Append(s)
	}
	return out
}
