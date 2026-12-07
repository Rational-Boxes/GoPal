package queue

import (
	"context"
	"errors"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// DatabaseTable is DatabaseQueue::TABLE_NAME.
const DatabaseTable = "queue"

// ErrInvalidArgument is \InvalidArgumentException.
var ErrInvalidArgument = errors.New("invalid argument")

// DatabaseQueue is Drupal\Core\Queue\DatabaseQueue: every queue in one `queue` table,
// created when the first item is written. Item data is encoded with
// serialization.ValueEncode (decision 3: Gopal's JSON encoding, not PHP's serialize()).
type DatabaseQueue struct {
	name string
	conn *db.Connection
	// Time is datetime.time; nil is the system clock.
	Time Time
}

var (
	_ ReliableQueue    = (*DatabaseQueue)(nil)
	_ DelayableQueue   = (*DatabaseQueue)(nil)
	_ GarbageCollector = (*DatabaseQueue)(nil)
)

// NewDatabaseQueue is `new DatabaseQueue($name, $connection)`.
func NewDatabaseQueue(name string, conn *db.Connection, t Time) *DatabaseQueue {
	return &DatabaseQueue{name: name, conn: conn, Time: t}
}

// Reliable marks the queue as a ReliableQueueInterface.
func (*DatabaseQueue) Reliable() {}

// Name is the queue's name.
func (q *DatabaseQueue) Name() string { return q.name }

// CreateItem is createItem(): the table is created when the insert fails because it is
// missing, and the insert tried again.
func (q *DatabaseQueue) CreateItem(ctx context.Context, data any) (int64, error) {
	id, err := q.doCreateItem(ctx, data)
	if err != nil {
		// If there was an exception, try to create the table.
		if !q.ensureTableExists(ctx) {
			// If the exception happened for other reason than the missing table,
			// propagate the exception.
			return 0, err
		}
		// Now that the table has been created, try again.
		return q.doCreateItem(ctx, data)
	}
	return id, nil
}

// doCreateItem is doCreateItem(): created is the current time, not the request time,
// because many items might be created by a single request which takes longer than a
// second.
func (q *DatabaseQueue) doCreateItem(ctx context.Context, data any) (int64, error) {
	encoded, err := serialization.ValueEncode(data)
	if err != nil {
		return 0, err
	}
	id, err := q.conn.Insert(DatabaseTable, nil).Fields(phparray.Of(
		"name", q.name,
		"data", string(encoded),
		"created", timeOrSystem(q.Time).CurrentTime(),
	), nil).Execute(ctx)
	if err != nil {
		return 0, err
	}
	return phparray.ToInt(id), nil
}

// NumberOfItems is numberOfItems(): 0 when the table does not exist.
func (q *DatabaseQueue) NumberOfItems(ctx context.Context) (int, error) {
	st, err := q.conn.Query(ctx, "SELECT COUNT([item_id]) FROM {"+DatabaseTable+"} WHERE [name] = :name", phparray.Of(":name", q.name), nil)
	if err != nil {
		// If there is no table there cannot be any items.
		return 0, q.catchException(ctx, err)
	}
	v, _, err := st.FetchField(0)
	if err != nil {
		return 0, err
	}
	return int(phparray.ToInt(v)), nil
}

// ClaimItem is claimItem(): the oldest item without a lease gets one of leaseTime seconds
// from the current time. If another consumer claims it first, the next one is tried, until
// one is claimed or none is left. nil when the table does not exist.
func (q *DatabaseQueue) ClaimItem(ctx context.Context, leaseTime int) (*Item, error) {
	for {
		st, err := q.conn.QueryRange(ctx, "SELECT [data], [created], [item_id] FROM {"+DatabaseTable+"} q WHERE [expire] = 0 AND [name] = :name ORDER BY [created], [item_id] ASC", 0, 1, phparray.Of(":name", q.name), nil)
		var row *phparray.Array
		if err != nil {
			if err := q.catchException(ctx, err); err != nil {
				return nil, err
			}
		} else if row, _, err = st.FetchAssoc(); err != nil {
			return nil, err
		}
		// If the table does not exist there are no items currently available to claim.
		if row == nil {
			return nil, nil
		}
		itemID := phparray.ToInt(row.Value("item_id"))
		// Try to update the item. Only one consumer can succeed in updating the same row.
		// The current time, not the request time, so that a long-running consumer does
		// not steal time from the lease.
		update, err := q.conn.Update(DatabaseTable, nil).Fields(phparray.Of(
			"expire", timeOrSystem(q.Time).CurrentTime()+int64(leaseTime),
		)).AddCondition("item_id", itemID, "=")
		if err == nil {
			update, err = update.AddCondition("expire", int64(0), "=")
		}
		if err != nil {
			return nil, err
		}
		affected, err := update.Execute(ctx)
		if err != nil {
			return nil, err
		}
		// If there are affected rows, this update succeeded.
		if affected > 0 {
			data, err := serialization.ValueDecode([]byte(phparray.ScalarString(row.Value("data"))))
			if err != nil {
				return nil, err
			}
			return &Item{ItemID: itemID, Data: data, Created: phparray.ToInt(row.Value("created"))}, nil
		}
	}
}

// ReleaseItem is releaseItem(): the lease is cleared. true when the table does not exist
// (the item is then considered released).
func (q *DatabaseQueue) ReleaseItem(ctx context.Context, item *Item) (bool, error) {
	return q.setExpire(ctx, item, 0)
}

// DelayItem is delayItem(): the lease ends delay seconds from the current time.
func (q *DatabaseQueue) DelayItem(ctx context.Context, item *Item, delay int) (bool, error) {
	// Only allow a positive delay interval.
	if delay < 0 {
		return false, &invalidArgumentError{"$delay must be non-negative"}
	}
	// Add the delay relative to the current time.
	return q.setExpire(ctx, item, timeOrSystem(q.Time).CurrentTime()+int64(delay))
}

func (q *DatabaseQueue) setExpire(ctx context.Context, item *Item, expire int64) (bool, error) {
	update, err := q.conn.Update(DatabaseTable, nil).Fields(phparray.Of("expire", expire)).AddCondition("item_id", item.ItemID, "=")
	if err != nil {
		return false, err
	}
	affected, err := update.Execute(ctx)
	if err != nil {
		// If the table doesn't exist the item is considered released or nonexistent.
		return true, q.catchException(ctx, err)
	}
	return affected > 0, nil
}

// DeleteItem is deleteItem().
func (q *DatabaseQueue) DeleteItem(ctx context.Context, item *Item) error {
	del, err := q.conn.Delete(DatabaseTable, nil).AddCondition("item_id", item.ItemID, "=")
	if err != nil {
		return err
	}
	if _, err := del.Execute(ctx); err != nil {
		return q.catchException(ctx, err)
	}
	return nil
}

// CreateQueue is createQueue(): all queues share the table, which is created on demand,
// so there is nothing to do.
func (q *DatabaseQueue) CreateQueue(context.Context) error { return nil }

// DeleteQueue is deleteQueue().
func (q *DatabaseQueue) DeleteQueue(ctx context.Context) error {
	del, err := q.conn.Delete(DatabaseTable, nil).AddCondition("name", q.name, "=")
	if err != nil {
		return err
	}
	if _, err := del.Execute(ctx); err != nil {
		return q.catchException(ctx, err)
	}
	return nil
}

// GarbageCollection is garbageCollection(): the items of failed batches older than ten
// days are deleted, and expired leases of every queue are reset, measured against the
// request time.
func (q *DatabaseQueue) GarbageCollection(ctx context.Context) error {
	requestTime := timeOrSystem(q.Time).RequestTime()
	err := func() error {
		// Clean up the queue for failed batches.
		del, err := q.conn.Delete(DatabaseTable, nil).AddCondition("created", requestTime-864000, "<")
		if err == nil {
			del, err = del.AddCondition("name", "drupal_batch:%", "LIKE")
		}
		if err != nil {
			return err
		}
		if _, err := del.Execute(ctx); err != nil {
			return err
		}
		// Reset expired items in the default queue implementation table. If that's not
		// used, this will simply be a no-op.
		update, err := q.conn.Update(DatabaseTable, nil).Fields(phparray.Of("expire", int64(0))).AddCondition("expire", int64(0), "<>")
		if err == nil {
			update, err = update.AddCondition("expire", requestTime, "<")
		}
		if err != nil {
			return err
		}
		_, err = update.Execute(ctx)
		return err
	}()
	if err != nil {
		return q.catchException(ctx, err)
	}
	return nil
}

// ensureTableExists is ensureTableExists(): true when the table was created, or another
// process created it first (a database exception).
func (q *DatabaseQueue) ensureTableExists(ctx context.Context) bool {
	err := q.conn.Schema().CreateTable(ctx, DatabaseTable, DatabaseSchema())
	if err == nil {
		return true
	}
	return errors.Is(err, db.ErrSchema) || errors.Is(err, db.ErrDatabase) || errors.Is(err, db.ErrIntegrityConstraintViolation)
}

// catchException is catchException(): the error is returned only when the table exists.
func (q *DatabaseQueue) catchException(ctx context.Context, err error) error {
	exists, terr := q.conn.Schema().TableExists(ctx, DatabaseTable, true)
	if terr != nil {
		return errors.Join(err, terr)
	}
	if exists {
		return err
	}
	return nil
}

// SchemaDefinition is schemaDefinition().
func (q *DatabaseQueue) SchemaDefinition() *phparray.Array { return DatabaseSchema() }

// DatabaseSchema is DatabaseQueue::schemaDefinition(), the queue table.
func DatabaseSchema() *phparray.Array {
	return phparray.Of(
		"description", "Stores items in queues.",
		"fields", phparray.Of(
			"item_id", phparray.Of("type", "serial", "unsigned", true, "not null", true, "description", "Primary Key: Unique item ID."),
			"name", phparray.Of("type", "varchar_ascii", "length", int64(255), "not null", true, "default", "", "description", "The queue name."),
			"data", phparray.Of("type", "blob", "not null", false, "size", "big", "serialize", true, "description", "The arbitrary data for the item."),
			"expire", phparray.Of("type", "int", "not null", true, "default", int64(0), "description", "Timestamp when the claim lease expires on the item.", "size", "big"),
			"created", phparray.Of("type", "int", "not null", true, "default", int64(0), "description", "Timestamp when the item was created.", "size", "big"),
		),
		"primary key", phparray.List("item_id"),
		"indexes", phparray.Of(
			"name_created", phparray.List("name", "created"),
			"expire", phparray.List("expire"),
		),
	)
}

type invalidArgumentError struct{ msg string }

func (e *invalidArgumentError) Error() string        { return e.msg }
func (e *invalidArgumentError) Is(target error) bool { return target == ErrInvalidArgument }
