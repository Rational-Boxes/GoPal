package lock

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// DatabaseTable is DatabaseLockBackend::TABLE_NAME.
const DatabaseTable = "semaphore"

// Database is Drupal\Core\Lock\DatabaseLockBackend (the lock service): locks are rows of
// the semaphore table, created when the first lock is taken, holding this backend's lock
// ID and an expiry in microtime. Like Drupal's, one backend belongs to one request (or
// one cron run): ReleaseAll at its end is Drupal's shutdown function.
type Database struct {
	Base
	conn *db.Connection
	// Now is microtime(TRUE); nil is the system clock.
	Now func() float64

	mu    sync.Mutex
	locks map[string]bool
}

var _ Backend = (*Database)(nil)

// NewDatabase is `new DatabaseLockBackend($database)`.
func NewDatabase(conn *db.Connection) *Database {
	d := &Database{conn: conn, locks: map[string]bool{}}
	d.MayBeAvailable = d.LockMayBeAvailable
	return d
}

func (d *Database) microtime() float64 {
	if d.Now != nil {
		return d.Now()
	}
	return float64(time.Now().UnixMicro()) / 1e6
}

func (d *Database) held(name string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.locks[name]
}

func (d *Database) setHeld(name string, held bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if held {
		d.locks[name] = true
	} else {
		delete(d.locks, name)
	}
}

// Acquire is acquire($name, $timeout): a lock this backend holds is extended; another is
// inserted, retrying once when an expired lock of someone else was broken.
func (d *Database) Acquire(ctx context.Context, name string, timeout float64) (bool, error) {
	name = normalizeName(name)
	// Insure that the timeout is at least 1 ms.
	timeout = max(timeout, 0.001)
	expire := d.microtime() + timeout
	if d.held(name) {
		// Try to extend the expiration of a lock we already acquired.
		q, err := d.conn.Update(DatabaseTable, nil).Fields(phparray.Of("expire", expire)).AddCondition("name", name, "=")
		if err == nil {
			q, err = q.AddCondition("value", d.LockID(), "=")
		}
		if err != nil {
			return false, err
		}
		affected, err := q.Execute(ctx)
		if err != nil {
			return false, err
		}
		if affected == 0 {
			// The lock was broken.
			d.setHeld(name, false)
		}
		return affected > 0, nil
	}
	// Optimistically try to acquire the lock, then retry once if it fails. The first time
	// through the loop cannot be a retry.
	retry := false
	for {
		_, err := d.conn.Insert(DatabaseTable, nil).Fields(phparray.Of(
			"name", name,
			"value", d.LockID(),
			"expire", expire,
		), nil).Execute(ctx)
		switch {
		case err == nil:
			// We track all acquired locks.
			d.setHeld(name, true)
			// We never need to try again.
			retry = false
		case errors.Is(err, db.ErrIntegrityConstraintViolation):
			// Some other request acquired the lock but did not release it. Retry once when
			// lockMayBeAvailable() cleared an expired row.
			if retry {
				retry = false
			} else if retry, err = d.LockMayBeAvailable(ctx, name); err != nil {
				return false, err
			}
		default:
			// Create the semaphore table if it does not exist and retry.
			if !d.ensureTableExists(ctx) {
				return false, err
			}
			// Retry only once.
			retry = !retry
		}
		if !retry {
			break
		}
	}
	return d.held(name), nil
}

// LockMayBeAvailable is lockMayBeAvailable(): true when no row holds the lock, or the row
// had expired and was deleted.
func (d *Database) LockMayBeAvailable(ctx context.Context, name string) (bool, error) {
	name = normalizeName(name)
	st, err := d.conn.Query(ctx, "SELECT [expire], [value] FROM {semaphore} WHERE [name] = :name", phparray.Of(":name", name), nil)
	var row *phparray.Array
	if err != nil {
		// If the table does not exist yet then the lock may be available.
		if err := d.catchException(ctx, err); err != nil {
			return false, err
		}
	} else if row, _, err = st.FetchAssoc(); err != nil {
		return false, err
	}
	if row == nil {
		return true, nil
	}
	expire := floatValue(row.Value("expire"))
	if d.microtime() > expire {
		// We check two conditions to prevent a race condition where another request
		// acquired the lock and set a new expire time. We add a small number to $expire to
		// avoid errors with float to string conversion.
		q, err := d.conn.Delete(DatabaseTable, nil).AddCondition("name", name, "=")
		if err == nil {
			q, err = q.AddCondition("value", phparray.ScalarString(row.Value("value")), "=")
		}
		if err == nil {
			q, err = q.AddCondition("expire", 0.0001+expire, "<=")
		}
		if err != nil {
			return false, err
		}
		affected, err := q.Execute(ctx)
		return affected > 0, err
	}
	return false, nil
}

// Release is release().
func (d *Database) Release(ctx context.Context, name string) error {
	name = normalizeName(name)
	d.setHeld(name, false)
	q, err := d.conn.Delete(DatabaseTable, nil).AddCondition("name", name, "=")
	if err == nil {
		q, err = q.AddCondition("value", d.LockID(), "=")
	}
	if err != nil {
		return err
	}
	if _, err := q.Execute(ctx); err != nil {
		return d.catchException(ctx, err)
	}
	return nil
}

// ReleaseAll is releaseAll($lock_id): the locks of lockID ("" is this backend's), when this
// backend acquired any.
func (d *Database) ReleaseAll(ctx context.Context, lockID string) error {
	d.mu.Lock()
	acquired := len(d.locks) > 0
	d.locks = map[string]bool{}
	d.mu.Unlock()
	// Only attempt to release locks if any were acquired.
	if !acquired {
		return nil
	}
	if lockID == "" {
		lockID = d.LockID()
	}
	q, err := d.conn.Delete(DatabaseTable, nil).AddCondition("value", lockID, "=")
	if err != nil {
		return err
	}
	if _, err := q.Execute(ctx); err != nil {
		return d.catchException(ctx, err)
	}
	return nil
}

// ensureTableExists is ensureTableExists(): true when the table was created, or another
// process created it first (a database exception).
func (d *Database) ensureTableExists(ctx context.Context) bool {
	err := d.conn.Schema().CreateTable(ctx, DatabaseTable, DatabaseSchema())
	if err == nil {
		return true
	}
	return errors.Is(err, db.ErrSchema) || errors.Is(err, db.ErrDatabase) || errors.Is(err, db.ErrIntegrityConstraintViolation)
}

// catchException is catchException(): the error is returned only when the table exists.
func (d *Database) catchException(ctx context.Context, err error) error {
	exists, terr := d.conn.Schema().TableExists(ctx, DatabaseTable, true)
	if terr != nil {
		return errors.Join(err, terr)
	}
	if exists {
		return err
	}
	return nil
}

// normalizeName is normalizeName(): a US-ASCII name of at most 255 bytes is kept; a longer
// ASCII one keeps as much as fits with its hash appended; any other is its hash.
func normalizeName(name string) string {
	ascii := utf8.ValidString(name)
	for i := 0; ascii && i < len(name); i++ {
		if name[i] >= 0x80 {
			ascii = false
		}
	}
	if len(name) <= 255 && ascii {
		return name
	}
	hash := utility.HashBase64(name)
	if !ascii {
		return hash
	}
	return name[:255-len(hash)] + hash
}

// SchemaDefinition is schemaDefinition().
func (d *Database) SchemaDefinition() *phparray.Array { return DatabaseSchema() }

// DatabaseSchema is DatabaseLockBackend::schemaDefinition(), the semaphore table.
func DatabaseSchema() *phparray.Array {
	return phparray.Of(
		"description", "Table for holding semaphores, locks, flags, etc. that cannot be stored as state since they must not be cached.",
		"fields", phparray.Of(
			"name", phparray.Of("description", "Primary Key: Unique name.", "type", "varchar_ascii", "length", int64(255), "not null", true, "default", ""),
			"value", phparray.Of("description", "A value for the semaphore.", "type", "varchar_ascii", "length", int64(255), "not null", true, "default", ""),
			"expire", phparray.Of("description", "A Unix timestamp with microseconds indicating when the semaphore should expire.", "type", "float", "size", "big", "not null", true),
		),
		"indexes", phparray.Of(
			"value", phparray.List("value"),
			"expire", phparray.List("expire"),
		),
		"primary key", phparray.List("name"),
	)
}

// floatValue is PHP's (float) cast of a column value.
func floatValue(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int64:
		return float64(x)
	case int:
		return float64(x)
	}
	f, _ := strconv.ParseFloat(strings.TrimSpace(phparray.ScalarString(v)), 64)
	return f
}
