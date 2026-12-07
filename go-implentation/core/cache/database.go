package cache

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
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
// table.
//
// Only its construction is ported so far; it does not implement Backend yet (the reads,
// writes, invalidation, garbage collection and table creation on core/db are still to
// come), so DatabaseBackendFactory is not a Factory either.
type DatabaseBackend struct {
	connection *db.Connection
	checksum   TagsChecksum
	time       RequestTimer
	bin        string
	maxRows    int64
}

// NewDatabaseBackend is new DatabaseBackend($connection, $checksum_provider, $bin,
// $serializer, $time, $max_rows). A nil maxRows is DatabaseDefaultMaxRows. Cache data are
// Go values, so there is no serializer.
func NewDatabaseBackend(connection *db.Connection, checksum TagsChecksum, bin string, time RequestTimer, maxRows *int64) *DatabaseBackend {
	b := &DatabaseBackend{
		connection: connection,
		checksum:   checksum,
		time:       time,
		// All cache tables should be prefixed with 'cache_'.
		bin:     "cache_" + bin,
		maxRows: DatabaseDefaultMaxRows,
	}
	if maxRows != nil {
		b.maxRows = *maxRows
	}
	return b
}

// MaxRows is getMaxRows(): the maximum number of rows the bin table keeps.
func (b *DatabaseBackend) MaxRows() int64 { return b.maxRows }

// DatabaseBackendFactory is Drupal\Core\Cache\DatabaseBackendFactory, the
// cache.backend.database service.
type DatabaseBackendFactory struct {
	Connection *db.Connection
	Checksum   TagsChecksum
	Settings   SettingsGetter
	Time       RequestTimer
}

// Get is get(): the DatabaseBackend of bin.
func (f *DatabaseBackendFactory) Get(bin string) *DatabaseBackend {
	maxRows := f.maxRowsForBin(bin)
	return NewDatabaseBackend(f.Connection, f.Checksum, bin, f.Time, &maxRows)
}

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
