package cache

import (
	"context"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// DatabaseBackend constants (DatabaseBackend::DEFAULT_MAX_ROWS, MAXIMUM_NONE,
// MAX_ITEMS_PER_CACHE_SET).
const (
	// DatabaseDefaultMaxRows is the number of rows a bin table keeps by default.
	DatabaseDefaultMaxRows int64 = 5000
	// DatabaseMaximumNone allows an infinite number of rows.
	DatabaseMaximumNone int64 = -1
	// DatabaseMaxItemsPerCacheSet is the chunk size of setMultiple() inserts.
	DatabaseMaxItemsPerCacheSet = 100
)

// SettingsGetter is Settings::get().
type SettingsGetter interface {
	Get(name string, def any) any
}

// DatabaseBackend is Drupal\Core\Cache\DatabaseBackend: a bin stored in the cache_<bin>
// table, created when first needed.
//
// Data that is not a string is stored encoded by Serializer (ValueSerializer: Gopal's JSON
// encoding, not PHP's serialize(); see decision 3) with serialized = 1; a string is stored
// as it is, with serialized = 0, as Drupal does. Like PHP, which catches the exceptions, a
// read of a missing table is a miss and a write creates the table; an item whose data cannot
// be decoded (written by another encoding) is a miss, as unserialize() failing returns FALSE.
type DatabaseBackend struct {
	connection *db.Connection
	checksum   TagsChecksumProvider
	time       RequestTimer
	bin        string
	maxRows    int64
	// Serializer encodes non-string data; NewDatabaseBackend sets ValueSerializer.
	Serializer Serializer
	// Now is microtime(TRUE); nil is the system clock.
	Now func() time.Time
}

var _ Backend = (*DatabaseBackend)(nil)

// NewDatabaseBackend is new DatabaseBackend($connection, $checksum_provider, $bin,
// $serializer, $time, $max_rows). A nil maxRows is DatabaseDefaultMaxRows. The serializer is
// the Serializer field (ValueSerializer by default).
func NewDatabaseBackend(connection *db.Connection, checksum TagsChecksumProvider, bin string, time RequestTimer, maxRows *int64) *DatabaseBackend {
	b := &DatabaseBackend{
		connection: connection,
		checksum:   checksum,
		time:       time,
		// All cache tables should be prefixed with 'cache_'.
		bin:        "cache_" + bin,
		maxRows:    DatabaseDefaultMaxRows,
		Serializer: ValueSerializer{},
	}
	if maxRows != nil {
		b.maxRows = *maxRows
	}
	return b
}

// MaxRows is getMaxRows(): the maximum number of rows the bin table keeps.
func (b *DatabaseBackend) MaxRows() int64 { return b.maxRows }

// Table is the bin's table name ("cache_" + bin).
func (b *DatabaseBackend) Table() string { return b.bin }

// Get is get().
func (b *DatabaseBackend) Get(ctx context.Context, cid string, allowInvalid bool) (*Item, error) {
	items, _, err := b.GetMultiple(ctx, []string{cid}, allowInvalid)
	if err != nil {
		return nil, err
	}
	return items[cid], nil
}

// GetMultiple is getMultiple().
func (b *DatabaseBackend) GetMultiple(ctx context.Context, cids []string, allowInvalid bool) (map[string]*Item, []string, error) {
	cidMapping := map[string]string{}
	normalized := phparray.New()
	for _, cid := range cids {
		n := normalizeCid(cid)
		if _, ok := cidMapping[n]; !ok {
			normalized.Append(n)
		}
		cidMapping[n] = cid
	}
	var rows []*phparray.Array
	if normalized.Len() > 0 {
		st, err := b.connection.Query(ctx, "SELECT [cid], [data], [created], [expire], [serialized], [tags], [checksum] FROM {"+
			b.connection.EscapeTable(b.bin)+"} WHERE [cid] IN ( :cids[] ) ORDER BY [cid]", phparray.Of(":cids[]", normalized), nil)
		if err == nil {
			for {
				row, ok, ferr := st.FetchAssoc()
				if ferr != nil || !ok {
					break
				}
				rows = append(rows, row)
			}
		}
		// An error (no table yet): nothing to do.
	}
	// Before checking the validity of each item individually, register the cache tags for
	// all returned cache items for preloading.
	if p, ok := b.checksum.(TagsChecksumPreloader); ok {
		var preload []string
		for _, row := range rows {
			if tags := phparray.ScalarString(row.Value("tags")); tags != "" {
				preload = append(preload, strings.Split(tags, " ")...)
			}
		}
		p.RegisterCacheTagsForPreload(preload)
	}
	cache := map[string]*Item{}
	for _, row := range rows {
		// Map the cache ID back to the original.
		cid := cidMapping[phparray.ScalarString(row.Value("cid"))]
		item, err := b.prepareItem(ctx, cid, row, allowInvalid)
		if err != nil {
			return nil, nil, err
		}
		if item != nil {
			cache[cid] = item
		}
	}
	var missing []string
	for _, cid := range cids {
		if _, ok := cache[cid]; !ok {
			missing = append(missing, cid)
		}
	}
	return cache, missing, nil
}

// prepareItem is prepareItem(): the item of a row, or nil if it is invalid (and invalid
// items are not allowed).
func (b *DatabaseBackend) prepareItem(ctx context.Context, cid string, row *phparray.Array, allowInvalid bool) (*Item, error) {
	data := row.Value("data")
	if data == nil {
		return nil, nil
	}
	item := &Item{
		CID:     cid,
		Created: numericFloat(row.Value("created")),
		Expire:  phparray.ToInt(row.Value("expire")),
		Tags:    []string{},
	}
	if tags := phparray.ScalarString(row.Value("tags")); tags != "" {
		item.Tags = strings.Split(tags, " ")
	}
	// Check expire time.
	item.Valid = item.Expire == Permanent || item.Expire >= b.time.RequestTime()
	// Check if invalidateTags() has been called with any of the item's tags.
	valid, err := b.checksum.IsValid(ctx, phparray.ScalarString(row.Value("checksum")), item.Tags)
	if err != nil {
		return nil, err
	}
	if !valid {
		item.Valid = false
	}
	if !allowInvalid && !item.Valid {
		return nil, nil
	}
	raw := phparray.ScalarString(data)
	// Unserialize and return the cached data.
	if phparray.ToBool(row.Value("serialized")) {
		decoded, err := b.Serializer.Decode([]byte(raw))
		if err != nil {
			return nil, nil
		}
		item.Data = decoded
	} else {
		item.Data = raw
	}
	return item, nil
}

// Set is set().
func (b *DatabaseBackend) Set(ctx context.Context, cid string, data any, expire int64, tags []string) error {
	return b.SetMultiple(ctx, []SetItem{{CID: cid, Data: data, Expire: expire, Tags: tags}})
}

// SetMultiple is setMultiple(): when the write fails and the bin table did not exist, it
// is created and the write is tried again.
func (b *DatabaseBackend) SetMultiple(ctx context.Context, items []SetItem) error {
	err := b.doSetMultiple(ctx, items)
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrUnserializable) {
		return err
	}
	// If there was an exception, try to create the bins.
	if !b.ensureBinExists(ctx) {
		// If the exception happened for other reason than the missing bin table,
		// propagate the exception.
		return err
	}
	// Now that the bin has been created, try again.
	return b.doSetMultiple(ctx, items)
}

// microtime is round(microtime(TRUE), 3).
func (b *DatabaseBackend) microtime() float64 {
	now := time.Now()
	if b.Now != nil {
		now = b.Now()
	}
	return math.Round(float64(now.UnixMicro())/1000) / 1000
}

// doSetMultiple is doSetMultiple(): an upsert per chunk of MAX_ITEMS_PER_CACHE_SET items.
// PHP keys $items by cid, so a cid given twice is written once, with its last value, at
// its first position.
func (b *DatabaseBackend) doSetMultiple(ctx context.Context, items []SetItem) error {
	var order []string
	byCID := map[string]SetItem{}
	for _, it := range items {
		if _, ok := byCID[it.CID]; !ok {
			order = append(order, it.CID)
		}
		byCID[it.CID] = it
	}
	for chunk := range slices.Chunk(order, DatabaseMaxItemsPerCacheSet) {
		var values []*phparray.Array
		for _, cid := range chunk {
			item := byCID[cid]
			// The tags are stored unique and sorted, so that they are stored consistently.
			tags := sortedUnique(item.Tags)
			checksum, err := b.checksum.GetCurrentChecksum(ctx, tags)
			if err != nil {
				return err
			}
			// Avoid useless writes.
			if checksum == InvalidChecksumWhileInTransaction {
				continue
			}
			var data string
			serialized := int64(0)
			if s, ok := item.Data.(string); ok {
				data = s
			} else {
				encoded, err := b.Serializer.Encode(item.Data)
				if err != nil {
					return err
				}
				data, serialized = string(encoded), 1
			}
			values = append(values, phparray.List(
				normalizeCid(cid),
				item.Expire,
				b.microtime(),
				strings.Join(tags, " "),
				strconv.FormatInt(checksum, 10),
				data,
				serialized,
			))
		}
		// If all items were useless writes, we may end up with zero writes.
		if len(values) == 0 {
			return nil
		}
		// Use an upsert query which is atomic and optimized for multiple-row merges.
		q := b.connection.Upsert(b.bin, nil).SetKey("cid").
			Fields(phparray.List("cid", "expire", "created", "tags", "checksum", "data", "serialized"), nil)
		for _, v := range values {
			q.Values(v)
		}
		if _, err := q.Execute(ctx); err != nil {
			return err
		}
	}
	return nil
}

func normalizedList(cids []string) []any {
	out := make([]any, 0, len(cids))
	for _, cid := range cids {
		out = append(out, normalizeCid(cid))
	}
	return out
}

// Delete is delete().
func (b *DatabaseBackend) Delete(ctx context.Context, cid string) error {
	return b.DeleteMultiple(ctx, []string{cid})
}

// DeleteMultiple is deleteMultiple(): in chunks of 1000; a missing table is created
// (empty).
func (b *DatabaseBackend) DeleteMultiple(ctx context.Context, cids []string) error {
	err := func() error {
		// Delete in chunks when a large array is passed.
		for chunk := range slices.Chunk(normalizedList(cids), 1000) {
			q, err := b.connection.Delete(b.bin, nil).AddCondition("cid", phparray.List(chunk...), "IN")
			if err != nil {
				return err
			}
			if _, err := q.Execute(ctx); err != nil {
				return err
			}
		}
		return nil
	}()
	if err != nil {
		// Create the cache table, which will be empty.
		if !b.ensureBinExists(ctx) {
			return b.catchException(ctx, err)
		}
	}
	return nil
}

// DeleteAll is deleteAll(): truncates the table, or creates it (empty).
func (b *DatabaseBackend) DeleteAll(ctx context.Context) error {
	if _, err := b.connection.Truncate(b.bin, nil).Execute(ctx); err != nil {
		if !b.ensureBinExists(ctx) {
			return b.catchException(ctx, err)
		}
	}
	return nil
}

// Invalidate is invalidate().
func (b *DatabaseBackend) Invalidate(ctx context.Context, cid string) error {
	return b.InvalidateMultiple(ctx, []string{cid})
}

// InvalidateMultiple is invalidateMultiple(): the items expire a second before the request
// time.
func (b *DatabaseBackend) InvalidateMultiple(ctx context.Context, cids []string) error {
	requestTime := b.time.RequestTime()
	for chunk := range slices.Chunk(normalizedList(cids), 1000) {
		q, err := b.connection.Update(b.bin, nil).
			Fields(phparray.Of("expire", requestTime-1)).
			AddCondition("cid", phparray.List(chunk...), "IN")
		if err == nil {
			_, err = q.Execute(ctx)
		}
		if err != nil {
			return b.catchException(ctx, err)
		}
	}
	return nil
}

// InvalidateAll is invalidateAll() (deprecated in Drupal 11.2).
func (b *DatabaseBackend) InvalidateAll(ctx context.Context) error {
	_, err := b.connection.Update(b.bin, nil).Fields(phparray.Of("expire", b.time.RequestTime()-1)).Execute(ctx)
	if err != nil {
		return b.catchException(ctx, err)
	}
	return nil
}

// GarbageCollection is garbageCollection(): keeps the newest MaxRows rows (unless
// DatabaseMaximumNone) and deletes expired items. Errors are ignored: a missing table has
// no garbage, and the next run cleans up otherwise.
func (b *DatabaseBackend) GarbageCollection(ctx context.Context) error {
	_ = func() error {
		// Bounded size cache bin, using FIFO.
		if b.maxRows != DatabaseMaximumNone {
			st, err := b.connection.QueryRange(ctx, "SELECT [created] FROM {"+b.connection.EscapeTable(b.bin)+"} ORDER BY [created] DESC", b.maxRows, 1, nil, nil)
			if err != nil {
				return err
			}
			first, _, err := st.FetchField(0)
			if err != nil {
				return err
			}
			if phparray.ToBool(first) {
				q, err := b.connection.Delete(b.bin, nil).AddCondition("created", first, "<=")
				if err != nil {
					return err
				}
				if _, err := q.Execute(ctx); err != nil {
					return err
				}
			}
		}
		q, err := b.connection.Delete(b.bin, nil).AddCondition("expire", int64(Permanent), "<>")
		if err == nil {
			q, err = q.AddCondition("expire", b.time.RequestTime(), "<")
		}
		if err != nil {
			return err
		}
		_, err = q.Execute(ctx)
		return err
	}()
	return nil
}

// RemoveBin is removeBin(): drops the table.
func (b *DatabaseBackend) RemoveBin(ctx context.Context) error {
	if _, err := b.connection.Schema().DropTable(ctx, b.bin); err != nil {
		return b.catchException(ctx, err)
	}
	return nil
}

// EnsureBinExists is ensureBinExists(): creates the table when it is missing and reports
// whether it did (or another process did meanwhile).
func (b *DatabaseBackend) EnsureBinExists(ctx context.Context) bool { return b.ensureBinExists(ctx) }

func (b *DatabaseBackend) ensureBinExists(ctx context.Context) bool {
	schema := b.connection.Schema()
	exists, err := schema.TableExists(ctx, b.bin, true)
	if err == nil && !exists {
		err = schema.CreateTable(ctx, b.bin, b.SchemaDefinition())
		if err == nil {
			return true
		}
	}
	// If another process has already created the cache table, attempting to recreate it
	// will throw an exception. In this case just catch the exception and do nothing.
	if err != nil && isDatabaseException(err) {
		return true
	}
	return false
}

// catchException is catchException(): err is returned only if the bin table exists (else
// the failure was the missing table, which is not an error).
func (b *DatabaseBackend) catchException(ctx context.Context, err error) error {
	exists, terr := b.connection.Schema().TableExists(ctx, b.bin, true)
	if terr != nil {
		return errors.Join(err, terr)
	}
	if exists {
		return err
	}
	return nil
}

// normalizeCid is normalizeCid(): a US-ASCII cid of at most 255 bytes without a trailing
// space is kept; a longer ASCII one is cut and suffixed with its hash; any other is its
// hash.
func normalizeCid(cid string) string {
	ascii := true
	for i := 0; i < len(cid); i++ {
		if cid[i] >= 0x80 {
			ascii = false
			break
		}
	}
	if len(cid) <= 255 && ascii && !strings.HasSuffix(cid, " ") {
		return cid
	}
	// Return a string that uses as much as possible of the original cache ID with the hash
	// appended.
	hash := utility.HashBase64(cid)
	if !ascii {
		return hash
	}
	if keep := 255 - len(hash); len(cid) > keep {
		cid = cid[:keep]
	}
	return cid + hash
}

// SchemaDefinition is schemaDefinition(): the cache_<bin> table.
func (b *DatabaseBackend) SchemaDefinition() *phparray.Array { return DatabaseBinSchemaDefinition() }

// DatabaseBinSchemaDefinition is DatabaseBackend::schemaDefinition().
func DatabaseBinSchemaDefinition() *phparray.Array {
	return phparray.Of(
		"description", "Storage for the cache API.",
		"fields", phparray.Of(
			"cid", phparray.Of(
				"description", "Primary Key: Unique cache ID.",
				"type", "varchar_ascii",
				"length", int64(255),
				"not null", true,
				"default", "",
				"binary", true,
			),
			"data", phparray.Of(
				"description", "A collection of data to cache.",
				"type", "blob",
				"not null", false,
				"size", "big",
			),
			"expire", phparray.Of(
				"description", "A Unix timestamp indicating when the cache entry should expire, or "+strconv.Itoa(Permanent)+" for never.",
				"type", "int",
				"not null", true,
				"default", int64(0),
				"size", "big",
			),
			"created", phparray.Of(
				"description", "A timestamp with millisecond precision indicating when the cache entry was created.",
				"type", "numeric",
				"precision", int64(14),
				"scale", int64(3),
				"not null", true,
				"default", int64(0),
			),
			"serialized", phparray.Of(
				"description", "A flag to indicate whether content is serialized (1) or not (0).",
				"type", "int",
				"size", "small",
				"not null", true,
				"default", int64(0),
			),
			"tags", phparray.Of(
				"description", "Space-separated list of cache tags for this entry.",
				"type", "text",
				"size", "big",
				"not null", false,
			),
			"checksum", phparray.Of(
				"description", "The tag invalidation checksum when this entry was saved.",
				"type", "varchar_ascii",
				"length", int64(255),
				"not null", true,
			),
		),
		"indexes", phparray.Of(
			"expire", phparray.List("expire"),
			"created", phparray.List("created"),
		),
		"primary key", phparray.List("cid"),
	)
}

// DatabaseBackendFactory is Drupal\Core\Cache\DatabaseBackendFactory, the
// cache.backend.database service.
type DatabaseBackendFactory struct {
	Connection *db.Connection
	Checksum   TagsChecksumProvider
	Settings   SettingsGetter
	Time       RequestTimer
	// Serializer is the serialization.phpserialize argument; nil is ValueSerializer.
	Serializer Serializer
}

// Get is get(): the DatabaseBackend of bin.
func (f *DatabaseBackendFactory) Get(bin string) *DatabaseBackend {
	maxRows := f.maxRowsForBin(bin)
	b := NewDatabaseBackend(f.Connection, f.Checksum, bin, f.Time, &maxRows)
	if f.Serializer != nil {
		b.Serializer = f.Serializer
	}
	return b
}

// Factory is the factory as a CacheFactoryInterface (Get returns the concrete backend, as
// DatabaseBackendFactoryTest reads getMaxRows() from it).
func (f *DatabaseBackendFactory) Factory() Factory { return databaseFactory{f} }

type databaseFactory struct{ f *DatabaseBackendFactory }

func (d databaseFactory) Get(bin string) (Backend, error) { return d.f.Get(bin), nil }

// maxRowsForBin is getMaxRowsForBin(): the bin's database_cache_max_rows setting, else its
// default, else DatabaseDefaultMaxRows.
func (f *DatabaseBackendFactory) maxRowsForBin(bin string) int64 {
	var settings *phparray.Array
	if f.Settings != nil {
		settings, _ = f.Settings.Get("database_cache_max_rows", nil).(*phparray.Array)
	}
	if settings != nil {
		// First, look for a cache bin specific setting.
		if bins, ok := settings.Value("bins").(*phparray.Array); ok && bins.Value(bin) != nil {
			return phparray.ToInt(bins.Value(bin))
		}
		// Second, use configured default backend.
		if def := settings.Value("default"); def != nil {
			return phparray.ToInt(def)
		}
	}
	// Fall back to the default max rows if nothing else is configured.
	return DatabaseDefaultMaxRows
}

// numericFloat is a float cast of a fetched numeric value (PDO returns numeric columns as
// strings).
func numericFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int64:
		return float64(x)
	}
	f, _ := strconv.ParseFloat(strings.TrimSpace(phparray.ScalarString(v)), 64)
	return f
}
