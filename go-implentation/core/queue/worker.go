package queue

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/plugin"
)

// DefaultQueueCronTime is QueueWorkerManagerInterface::DEFAULT_QUEUE_CRON_TIME: the lease
// time, in seconds, of a worker whose cron definition has none or an invalid one.
const DefaultQueueCronTime = 15

// Worker is QueueWorkerInterface (a plugin): ProcessItem processes one item's data. It
// reports what the PHP worker throws as errors: *DelayedRequeueError, *RequeueError and
// *SuspendQueueError, or any other error (a \Exception).
type Worker interface {
	PluginID() string
	PluginDefinition() *phparray.Array
	ProcessItem(ctx context.Context, data any) error
}

// WorkerBase is QueueWorkerBase (PluginBase): the plugin ID and definition. A worker embeds
// it and adds ProcessItem.
type WorkerBase struct {
	ID         string
	Definition *phparray.Array
}

// PluginID is getPluginId().
func (b WorkerBase) PluginID() string { return b.ID }

// PluginDefinition is getPluginDefinition().
func (b WorkerBase) PluginDefinition() *phparray.Array { return b.Definition }

// WorkerFactory builds the worker pluginID (a derivative ID for a derived worker) from its
// definition: the plugin class with ContainerFactory.
type WorkerFactory func(pluginID string, definition *phparray.Array) (Worker, error)

// Deriver is a deriver class's getDerivativeDefinitions($base_plugin_definition): the
// derivative definitions keyed by derivative ID.
type Deriver func(base *phparray.Array) *phparray.Array

// WorkerManager is QueueWorkerManager (plugin.manager.queue_worker): the queue workers'
// definitions, from their #[QueueWorker] attributes, with derivatives, processed by
// processDefinition(), and the workers built from them.
//
// adapt: PHP discovers the attribute classes in Plugin/QueueWorker of every module's
// namespace. Gopal's workers are registered (Register; sdk modules through
// sdk.Registrar.QueueWorker), with a Go factory standing in for the class and a Go
// deriver for the deriver class. The queue_info alter hook is not invoked (no module
// implements it yet), and the definitions are kept in memory, not in the discovery cache.
type WorkerManager struct {
	mu         sync.Mutex
	registered []registeredWorker
	plugins    *plugin.DefaultPluginManager
}

type registeredWorker struct {
	definition *phparray.Array
	factory    WorkerFactory
	deriver    Deriver
}

// NewWorkerManager is the plugin.manager.queue_worker service with no workers.
func NewWorkerManager() *WorkerManager {
	m := &WorkerManager{}
	d := &discovery.Trait{Defs: m.discover}
	m.plugins = &plugin.DefaultPluginManager{
		Discovery: d,
		ProcessDefinition: func(definition *phparray.Array, pluginID string) error {
			m.ProcessDefinition(definition, pluginID)
			return nil
		},
	}
	return m
}

// Register adds a worker: its attribute (id, title, cron, and provider), the factory of its
// class and, for a derived worker, its deriver.
func (m *WorkerManager) Register(definition *phparray.Array, factory WorkerFactory, deriver Deriver) {
	m.mu.Lock()
	m.registered = append(m.registered, registeredWorker{definition: definition.Copy(), factory: factory, deriver: deriver})
	m.mu.Unlock()
	m.plugins.ClearCachedDefinitions()
}

// discover is the attribute discovery decorated by DerivativeDiscoveryDecorator: a
// derived worker is replaced by its derivatives, "BASE:DERIVATIVE", each the derivative
// definition (which the deriver usually merges with the base one).
func (m *WorkerManager) discover() *phparray.Array {
	m.mu.Lock()
	registered := append([]registeredWorker(nil), m.registered...)
	m.mu.Unlock()
	out := phparray.New()
	for _, w := range registered {
		id := phparray.ScalarString(w.definition.Value("id"))
		if w.deriver == nil {
			out.Set(id, w.definition.Copy())
			continue
		}
		derivatives := w.deriver(w.definition.Copy())
		if derivatives == nil {
			continue
		}
		for k, v := range derivatives.All() {
			pluginID := id
			if derivativeID := phparray.ScalarString(k); derivativeID != "" {
				pluginID = id + ":" + derivativeID
			}
			out.Set(pluginID, v)
		}
	}
	return out
}

// ProcessDefinition is processDefinition(): a definition with a cron key gets the default
// lease time when its time is missing or not positive.
func (m *WorkerManager) ProcessDefinition(definition *phparray.Array, pluginID string) {
	// Safeguard to ensure the default lease time is used in the case of a malformed
	// queue worker annotation where cron is specified without a time, or an invalid time
	// is provided.
	if definition.Value("cron") == nil {
		return
	}
	cron, ok := definition.Value("cron").(*phparray.Array)
	if !ok {
		return
	}
	time := cron.Value("time")
	if time == nil {
		time = int64(0)
	}
	if phparray.Compare(time, int64(0)) <= 0 {
		cron.Set("time", int64(DefaultQueueCronTime))
	}
}

// Definitions is getDefinitions().
func (m *WorkerManager) Definitions() *phparray.Array { return m.plugins.Definitions() }

// Definition is getDefinition().
func (m *WorkerManager) Definition(pluginID string, exceptionOnInvalid bool) (any, error) {
	return m.plugins.Definition(pluginID, exceptionOnInvalid)
}

// CreateInstance is createInstance(): the worker built by its base plugin's factory.
func (m *WorkerManager) CreateInstance(pluginID string) (Worker, error) {
	def, err := m.plugins.Definition(pluginID, true)
	if err != nil {
		return nil, err
	}
	definition, _ := def.(*phparray.Array)
	base, _, _ := strings.Cut(pluginID, ":")
	m.mu.Lock()
	var factory WorkerFactory
	for _, w := range m.registered {
		if phparray.ScalarString(w.definition.Value("id")) == base {
			factory = w.factory
		}
	}
	m.mu.Unlock()
	if factory == nil {
		return nil, fmt.Errorf("queue: the %q plugin has no class", pluginID)
	}
	return factory(pluginID, definition)
}
