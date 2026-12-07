package sdk

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// CronHook is hook_cron(): periodic work. The host's cron service (core/cron, Drupal\Core\
// Cron) calls every module's implementation in module order, as the anonymous user, and
// logs an error an implementation returns without stopping the others.
type CronHook func(ctx context.Context) error

// HookCron is hook_cron().
var HookCron = DefineHook[CronHook]("cron")

// QueueWorkerDefinition is a queue worker plugin a module provides (a class with the
// #[QueueWorker] attribute in its Plugin/QueueWorker namespace).
type QueueWorkerDefinition struct {
	Module string
	// Definition is the attribute: id, title, cron (['time' => seconds]) and deriver.
	Definition *phparray.Array
	// Factory builds the worker pluginID (BASE:DERIVATIVE for a derived worker) with its
	// definition; it returns a core/queue Worker (the type is any because the host checks
	// it, as for forms).
	Factory func(c *Container, pluginID string, definition *phparray.Array) (any, error)
	// Deriver, when not nil, is the deriver class's getDerivativeDefinitions(): the
	// derivative definitions keyed by derivative ID.
	Deriver func(base *phparray.Array) *phparray.Array
}

// QueueWorker registers a queue worker plugin: its attribute definition (with "id"), the
// factory of its class and, for a derived worker, its deriver (nil otherwise).
func (r *Registrar) QueueWorker(definition *phparray.Array, factory func(c *Container, pluginID string, definition *phparray.Array) (any, error), deriver func(base *phparray.Array) *phparray.Array) {
	def := definition.Copy()
	if !def.Has("provider") {
		def.Set("provider", r.module)
	}
	r.regs.QueueWorkers = append(r.regs.QueueWorkers, QueueWorkerDefinition{Module: r.module, Definition: def, Factory: factory, Deriver: deriver})
}
