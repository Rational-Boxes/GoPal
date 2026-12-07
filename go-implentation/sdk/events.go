package sdk

import (
	"cmp"
	"context"
	"slices"
)

// Event is an event whose listeners take an E (doc 03 §4, "Event subscriber"). The package
// that dispatches it declares it once: var KernelTerminate =
// sdk.DefineEvent[*TerminateEvent]("kernel.terminate"). Names and priorities are Drupal's.
type Event[E any] struct{ name string }

// DefineEvent declares the event name with event type E.
func DefineEvent[E any](name string) Event[E] { return Event[E]{name: name} }

// Name is the event's name (kernel.terminate, …).
func (e Event[E]) Name() string { return e.name }

// SubscriberDefinition is one module's listener of an event (a method an
// EventSubscriberInterface lists in getSubscribedEvents()); Fn has type
// func(context.Context, E) error.
type SubscriberDefinition struct {
	Event, Module, ID string
	Priority          int
	Fn                any
}

// Subscribe registers fn, named id (service:method), as the module's listener of ev with
// Drupal's priority (higher runs first).
func Subscribe[E any](r *Registrar, ev Event[E], id string, priority int, fn func(ctx context.Context, event E) error) {
	r.regs.Subscribers = append(r.regs.Subscribers, SubscriberDefinition{Event: ev.name, Module: r.module, ID: id, Priority: priority, Fn: fn})
}

// Subscriber is a typed listener.
type Subscriber[E any] struct {
	Module, ID string
	Priority   int
	Fn         func(ctx context.Context, event E) error
}

// Subscribers are the listeners of ev, by priority descending, then in registration
// (module) order, as the event dispatcher sorts them.
func Subscribers[E any](regs *Registrations, ev Event[E]) []Subscriber[E] {
	var list []Subscriber[E]
	for _, s := range regs.Subscribers {
		if s.Event != ev.name {
			continue
		}
		if fn, ok := s.Fn.(func(context.Context, E) error); ok {
			list = append(list, Subscriber[E]{Module: s.Module, ID: s.ID, Priority: s.Priority, Fn: fn})
		}
	}
	slices.SortStableFunc(list, func(a, b Subscriber[E]) int { return cmp.Compare(b.Priority, a.Priority) })
	return list
}
