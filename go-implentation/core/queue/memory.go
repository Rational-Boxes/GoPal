package queue

import (
	"context"
	"slices"
	"sync"
)

// Memory is Drupal\Core\Queue\Memory: a queue held in memory for the life of the object
// (one request in Drupal). It is not reliable and not delayable. Safe for concurrent use.
type Memory struct {
	// Time is datetime.time; nil is the system clock.
	Time Time

	mu         sync.Mutex
	order      []int64
	queue      map[int64]*Item
	idSequence int64
}

var _ Queue = (*Memory)(nil)

// NewMemory is `new Memory($name)` (the name is not used).
func NewMemory(name string) *Memory {
	return &Memory{queue: map[int64]*Item{}}
}

// CreateItem is createItem(): IDs count from 0.
func (q *Memory) CreateItem(_ context.Context, data any) (int64, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.queue == nil {
		q.queue = map[int64]*Item{}
	}
	item := &Item{ItemID: q.idSequence, Data: data, Created: timeOrSystem(q.Time).CurrentTime()}
	q.idSequence++
	q.queue[item.ItemID] = item
	q.order = append(q.order, item.ItemID)
	return item.ItemID, nil
}

// NumberOfItems is numberOfItems().
func (q *Memory) NumberOfItems(context.Context) (int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.queue), nil
}

// ClaimItem is claimItem(): the first item without a lease. The item returned is the
// queue's own (PHP objects are handles), so its Expire is the lease.
func (q *Memory) ClaimItem(_ context.Context, leaseTime int) (*Item, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, id := range q.order {
		item := q.queue[id]
		if item.Expire == 0 {
			item.Expire = timeOrSystem(q.Time).CurrentTime() + int64(leaseTime)
			return item, nil
		}
	}
	return nil, nil
}

// DeleteItem is deleteItem().
func (q *Memory) DeleteItem(_ context.Context, item *Item) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, ok := q.queue[item.ItemID]; ok {
		delete(q.queue, item.ItemID)
		q.order = slices.DeleteFunc(q.order, func(id int64) bool { return id == item.ItemID })
	}
	return nil
}

// ReleaseItem is releaseItem(): false when the item is gone or not leased.
func (q *Memory) ReleaseItem(_ context.Context, item *Item) (bool, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if stored, ok := q.queue[item.ItemID]; ok && stored.Expire != 0 {
		stored.Expire = 0
		return true, nil
	}
	return false, nil
}

// CreateQueue is createQueue(): nothing to do.
func (q *Memory) CreateQueue(context.Context) error { return nil }

// DeleteQueue is deleteQueue().
func (q *Memory) DeleteQueue(context.Context) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.queue = map[int64]*Item{}
	q.order = nil
	q.idSequence = 0
	return nil
}

// Items is the protected $queue property in item order, for tests that read it as PHP
// tests do by reflection. The items are the queue's own.
func (q *Memory) Items() []*Item {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]*Item, 0, len(q.order))
	for _, id := range q.order {
		out = append(out, q.queue[id])
	}
	return out
}
