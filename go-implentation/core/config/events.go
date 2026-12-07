package config

import (
	"context"
	"slices"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// More ConfigEvents names.
const (
	EventImportValidate         = "config.importer.validate"
	EventImport                 = "config.importer.import"
	EventImportMissingContent   = "config.importer.missing_content"
	EventStorageTransformImport = "config.transform.import"
	EventStorageTransformExport = "config.transform.export"
)

// StoppableEvent is the part of Symfony's Event the dispatcher checks after each listener.
type StoppableEvent interface {
	IsPropagationStopped() bool
}

// EventBase is Drupal\Component\EventDispatcher\Event: stopPropagation().
type EventBase struct{ stopped bool }

// StopPropagation is stopPropagation().
func (e *EventBase) StopPropagation() { e.stopped = true }

// IsPropagationStopped is isPropagationStopped().
func (e *EventBase) IsPropagationStopped() bool { return e.stopped }

// StorageTransformEvent is Drupal\Core\Config\StorageTransformEvent: listeners of
// config.transform.import and config.transform.export change Storage.
type StorageTransformEvent struct {
	EventBase
	Storage Storage
}

// ImporterEvent is ConfigImporterEvent.
type ImporterEvent struct {
	EventBase
	Importer *ConfigImporter
}

// Changelist is getChangelist(NULL, $collection).
func (e *ImporterEvent) Changelist(collection string) Changelist {
	return e.Importer.StorageComparer().Changelist(collection)
}

// MissingContentEvent is Drupal\Core\Config\Importer\MissingContentEvent: content entity
// UUID => [entity_type, bundle, uuid].
type MissingContentEvent struct {
	EventBase
	MissingContent *phparray.Array
}

// ResolveMissingContent is resolveMissingContent().
func (e *MissingContentEvent) ResolveMissingContent(uuid string) *MissingContentEvent {
	e.MissingContent.Delete(uuid)
	return e
}

// Listener is an event listener.
type Listener func(ctx context.Context, event any) error

// Dispatcher is the event_dispatcher service as configuration uses it: listeners by event
// name, called by priority (higher first, then in the order added), stopping when the
// event's propagation is stopped. Safe for concurrent use.
type Dispatcher struct {
	mu        sync.RWMutex
	listeners map[string][]prioritized
}

type prioritized struct {
	priority int
	listener Listener
}

var _ EventDispatcher = (*Dispatcher)(nil)

// AddListener is addListener($event_name, $listener, $priority).
func (d *Dispatcher) AddListener(name string, l Listener, priority int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.listeners == nil {
		d.listeners = map[string][]prioritized{}
	}
	list := append(d.listeners[name], prioritized{priority: priority, listener: l})
	slices.SortStableFunc(list, func(a, b prioritized) int { return b.priority - a.priority })
	d.listeners[name] = list
}

// HasListeners is hasListeners($event_name).
func (d *Dispatcher) HasListeners(name string) bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.listeners[name]) > 0
}

// Dispatch is dispatch($event, $event_name); the first error stops it.
func (d *Dispatcher) Dispatch(ctx context.Context, name string, event any) error {
	d.mu.RLock()
	list := slices.Clone(d.listeners[name])
	d.mu.RUnlock()
	for _, p := range list {
		if s, ok := event.(StoppableEvent); ok && s.IsPropagationStopped() {
			return nil
		}
		if err := p.listener(ctx, event); err != nil {
			return err
		}
	}
	return nil
}
