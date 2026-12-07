package queue

import (
	"fmt"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// FactoryInterface is QueueFactoryInterface: a queue service (queue.database, …) giving a
// queue by name.
type FactoryInterface interface {
	Get(name string) Queue
}

// DatabaseFactory is QueueDatabaseFactory (queue.database).
type DatabaseFactory struct {
	Conn *db.Connection
	Time Time
}

// Get is get().
func (f *DatabaseFactory) Get(name string) Queue { return NewDatabaseQueue(name, f.Conn, f.Time) }

// Settings is the part of Drupal\Core\Site\Settings QueueFactory reads.
type Settings interface {
	Get(name string, def any) any
}

// Factory is QueueFactory (the queue service): it picks each queue's service from the
// settings queue_reliable_service_NAME (a reliable queue), queue_service_NAME and
// queue_default, else queue.database, and keeps the queues it made.
type Factory struct {
	// Settings may be nil (no settings).
	Settings Settings
	// Services are the queue factory services (the queue_factory service locator) by ID.
	Services map[string]FactoryInterface

	mu     sync.Mutex
	queues map[string]Queue
}

// Get is get($name, $reliable).
func (f *Factory) Get(name string, reliable bool) (Queue, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if q, ok := f.queues[name]; ok {
		return q, nil
	}
	setting := func(key string, def any) any {
		if f.Settings == nil {
			return def
		}
		return f.Settings.Get(key, def)
	}
	serviceName := ""
	// If it is a reliable queue, check the specific settings first.
	if reliable {
		serviceName, _ = setting("queue_reliable_service_"+name, nil).(string)
	}
	// If no reliable queue was defined, check the service and global settings, fall back
	// to queue.database.
	if serviceName == "" {
		serviceName, _ = setting("queue_service_"+name, setting("queue_default", "queue.database")).(string)
	}
	factory, ok := f.Services[serviceName]
	if !ok {
		return nil, fmt.Errorf(`queue: you have requested a non-existent service "%s"`, serviceName)
	}
	if f.queues == nil {
		f.queues = map[string]Queue{}
	}
	q := factory.Get(name)
	f.queues[name] = q
	return q, nil
}
