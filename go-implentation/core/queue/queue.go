package queue

import (
	"context"
	"time"
)

// Item is a claimed queue item: PHP's stdClass with item_id, data, created and, for the
// memory queue, expire.
type Item struct {
	ItemID  int64
	Data    any
	Created int64
	Expire  int64
}

// Queue is QueueInterface. ClaimItem returns nil when there is no item to claim (PHP's
// FALSE).
type Queue interface {
	// CreateItem is createItem(): the new item's ID.
	CreateItem(ctx context.Context, data any) (int64, error)
	// NumberOfItems is numberOfItems().
	NumberOfItems(ctx context.Context) (int, error)
	// ClaimItem is claimItem($lease_time): the item, leased for leaseTime seconds, or nil.
	ClaimItem(ctx context.Context, leaseTime int) (*Item, error)
	// DeleteItem is deleteItem().
	DeleteItem(ctx context.Context, item *Item) error
	// ReleaseItem is releaseItem(): whether the item was released.
	ReleaseItem(ctx context.Context, item *Item) (bool, error)
	// CreateQueue is createQueue().
	CreateQueue(ctx context.Context) error
	// DeleteQueue is deleteQueue().
	DeleteQueue(ctx context.Context) error
}

// ReliableQueue is ReliableQueueInterface: a queue that keeps the order of its items and
// never loses one. It adds no methods; Reliable marks the implementations.
type ReliableQueue interface {
	Queue
	Reliable()
}

// DelayableQueue is DelayableQueueInterface.
type DelayableQueue interface {
	Queue
	// DelayItem is delayItem($item, $delay): the item's lease is moved to delay seconds
	// from now. A negative delay is an InvalidArgumentException (ErrInvalidArgument).
	DelayItem(ctx context.Context, item *Item, delay int) (bool, error)
}

// GarbageCollector is QueueGarbageCollectionInterface.
type GarbageCollector interface {
	GarbageCollection(ctx context.Context) error
}

// Time is the part of TimeInterface the queues use; *datetime.Time implements it. nil means
// the system clock (the request time is then the current time).
type Time interface {
	RequestTime() int64
	CurrentTime() int64
}

type systemTime struct{}

func (systemTime) RequestTime() int64 { return time.Now().Unix() }
func (systemTime) CurrentTime() int64 { return time.Now().Unix() }

func timeOrSystem(t Time) Time {
	if t == nil {
		return systemTime{}
	}
	return t
}
