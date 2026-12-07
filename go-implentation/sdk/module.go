package sdk

import (
	"cmp"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Module is a Gopal module (doc 03 §2): the Go port of one Drupal module. The host gets it
// from the static registry (compiled in) or from a plugin's GopalModule symbol, and calls
// Register once per kernel snapshot. Register must only declare things: services are built
// later, lazily, from the Container.
type Module interface {
	// Name is the module's machine name, the same as Drupal's (ban, node, …).
	Name() string
	// Path is the module's directory relative to the Drupal root (core/modules/ban). The
	// host reads the module's YAML files (routing, permissions, links, libraries) from it.
	Path() string
	// Register declares the module's code to the host (doc 03 §4).
	Register(r *Registrar) error
}

// BaseModule implements Name and Path; a module embeds it and adds Register.
type BaseModule struct {
	ModName string
	ModPath string
}

// Name is the module's machine name.
func (b BaseModule) Name() string { return b.ModName }

// Path is the module's directory relative to the Drupal root.
func (b BaseModule) Path() string { return b.ModPath }

// Registrations is what the enabled modules registered: the input of the host's kernel
// snapshot. The host makes one with NewRegistrations and gives each module a Registrar
// on it.
type Registrations struct {
	// Container holds the services: the host's own (database, logger, url_generator) and
	// the modules'.
	Container   *Container
	Services    []ServiceDefinition
	Middlewares []MiddlewareDefinition
	Forms       []FormDefinition
	Hooks       []HookImplementation
	Schemas     []SchemaDefinition
	// Subscribers are the modules' event listeners (events.go); QueueWorkers their queue
	// worker plugins (cron.go).
	Subscribers  []SubscriberDefinition
	QueueWorkers []QueueWorkerDefinition
}

// NewRegistrations is an empty set of registrations on c (a new Container when nil).
func NewRegistrations(c *Container) *Registrations {
	if c == nil {
		c = NewContainer()
	}
	return &Registrations{Container: c}
}

// Registrar is what a module's Register receives: it records the module's registrations,
// each tagged with the module's name.
type Registrar struct {
	module string
	regs   *Registrations
}

// NewRegistrar is the Registrar for module, recording into regs.
func NewRegistrar(module string, regs *Registrations) *Registrar {
	return &Registrar{module: module, regs: regs}
}

// Module is the name of the module registering.
func (r *Registrar) Module() string { return r.module }

// Container is the service container the module's code will run with. Services in it are
// not built during Register; a hook implementation keeps the container and looks services
// up when it runs.
func (r *Registrar) Container() *Container { return r.regs.Container }

// ServiceDefinition is a service a module provides (a *.services.yml entry).
type ServiceDefinition struct {
	Module, ID         string
	Tags               []ServiceTag
	BackendOverridable bool
}

// ServiceTag is a service tag with its priority.
type ServiceTag struct {
	Name     string
	Priority int
}

// ProvideOption changes a service definition.
type ProvideOption func(*ServiceDefinition)

// Tag tags the service (tags: - { name: …, priority: … }).
func Tag(name string, priority int) ProvideOption {
	return func(d *ServiceDefinition) { d.Tags = append(d.Tags, ServiceTag{Name: name, Priority: priority}) }
}

// BackendOverridable is the backend_overridable tag. Recorded; settings-based backend
// overrides are not implemented yet.
func BackendOverridable() ProvideOption {
	return func(d *ServiceDefinition) { d.BackendOverridable = true }
}

// Provide registers the service id, built by ctor the first time it is looked up (Drupal
// services are lazy too). ctor gets the container for its dependencies.
func Provide[T any](r *Registrar, id string, ctor func(c *Container) (T, error), opts ...ProvideOption) {
	def := ServiceDefinition{Module: r.module, ID: id}
	for _, o := range opts {
		o(&def)
	}
	r.regs.Services = append(r.regs.Services, def)
	module := r.module
	r.regs.Container.define(id, module, func(c *Container) (v any, err error) {
		defer Recover(module, &err)
		return ctor(c)
	})
}

// MiddlewareDefinition is a site-tier HTTP middleware (an http_middleware service): Wrap
// around the next handler, with Drupal's priority (higher is outer).
type MiddlewareDefinition struct {
	Module, ID string
	Priority   int
	Factory    func(c *Container) (func(next http.Handler) http.Handler, error)
}

// Middleware registers the http_middleware service id with its tag priority. factory
// builds the wrapper once, when the host builds its handler.
func (r *Registrar) Middleware(id string, priority int, factory func(c *Container) (func(next http.Handler) http.Handler, error)) {
	r.regs.Middlewares = append(r.regs.Middlewares, MiddlewareDefinition{Module: r.module, ID: id, Priority: priority, Factory: factory})
}

// FormDefinition is a form class, under the name routes give in _form.
type FormDefinition struct {
	Module, Name string
	// Factory builds the form; the host checks it is a core/form Form.
	Factory func(c *Container) (any, error)
}

// Form registers the form class name (the PHP class string of _form in the module's
// routing YAML; a leading backslash is ignored). factory returns a core/form.Form; the
// type is any because core/form imports this package.
func (r *Registrar) Form(name string, factory func(c *Container) (any, error)) {
	r.regs.Forms = append(r.regs.Forms, FormDefinition{Module: r.module, Name: strings.TrimPrefix(name, `\`), Factory: factory})
}

// SchemaDefinition is a table of hook_schema(), as Drupal's Schema API array.
type SchemaDefinition struct {
	Module, Table string
	Spec          *phparray.Array
}

// Schema registers a table of the module's hook_schema(): the host creates it when the
// module is installed and drops it when it is uninstalled.
func (r *Registrar) Schema(table string, spec *phparray.Array) {
	r.regs.Schemas = append(r.regs.Schemas, SchemaDefinition{Module: r.module, Table: table, Spec: spec})
}

// Hook is a hook whose implementations have type F (doc 03 §4). The defining package
// declares it once: var HookHelp = sdk.DefineHook[HelpFunc]("help").
type Hook[F any] struct{ name string }

// DefineHook declares the hook name with implementation type F.
func DefineHook[F any](name string) Hook[F] { return Hook[F]{name: name} }

// Name is the hook's name (help, form_alter, …).
func (h Hook[F]) Name() string { return h.name }

// HookImplementation is one module's implementation of a hook; Fn has the hook's type.
type HookImplementation struct {
	Hook, Module string
	Fn           any
}

// Implement registers fn as the module's implementation of h.
func Implement[F any](r *Registrar, h Hook[F], fn F) {
	r.regs.Hooks = append(r.regs.Hooks, HookImplementation{Hook: h.name, Module: r.module, Fn: fn})
}

// Implementation is a typed hook implementation.
type Implementation[F any] struct {
	Module string
	Fn     F
}

// Implementations are the implementations of h, in registration (module) order.
func Implementations[F any](regs *Registrations, h Hook[F]) []Implementation[F] {
	var list []Implementation[F]
	for _, impl := range regs.Hooks {
		if impl.Hook != h.name {
			continue
		}
		if fn, ok := impl.Fn.(F); ok {
			list = append(list, Implementation[F]{Module: impl.Module, Fn: fn})
		}
	}
	return list
}

// SortMiddlewares orders middleware definitions as doc 13 §3 does: priority descending (the
// highest is outermost), then ID.
func SortMiddlewares(list []MiddlewareDefinition) {
	slices.SortStableFunc(list, func(a, b MiddlewareDefinition) int {
		if c := cmp.Compare(b.Priority, a.Priority); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
}

// Container holds services by ID (Drupal's service container, reduced to what modules use
// so far). Host services are set with Set; module services are defined with Provide and
// built on first lookup. Services are meant to be built while the host assembles the
// site: a lookup that races the construction of the same service reports it as circular.
type Container struct {
	mu       sync.Mutex
	services map[string]*service
}

type service struct {
	module   string
	ctor     func(*Container) (any, error)
	value    any
	built    bool
	building bool
}

// NewContainer is an empty container.
func NewContainer() *Container { return &Container{services: map[string]*service{}} }

// Set puts a built service in the container (the host's own services).
func (c *Container) Set(id string, v any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.services[id] = &service{module: "core", value: v, built: true}
}

// Has is whether the container has the service.
func (c *Container) Has(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.services[id]
	return ok
}

func (c *Container) define(id, module string, ctor func(*Container) (any, error)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.services[id] = &service{module: module, ctor: ctor}
}

// ErrServiceNotFound is returned by Get for an unknown service ID.
var ErrServiceNotFound = errors.New("service not found")

// Get is the service id as a T, building it if needed.
func Get[T any](c *Container, id string) (T, error) {
	var zero T
	v, err := c.get(id)
	if err != nil {
		return zero, err
	}
	t, ok := v.(T)
	if !ok {
		return zero, fmt.Errorf("sdk: service %s is a %T, not a %T", id, v, zero)
	}
	return t, nil
}

func (c *Container) get(id string) (any, error) {
	c.mu.Lock()
	s, ok := c.services[id]
	if !ok {
		c.mu.Unlock()
		return nil, fmt.Errorf("sdk: %w: %s", ErrServiceNotFound, id)
	}
	if s.built {
		c.mu.Unlock()
		return s.value, nil
	}
	if s.building {
		c.mu.Unlock()
		return nil, fmt.Errorf("sdk: circular reference to service %s", id)
	}
	s.building = true
	c.mu.Unlock()
	v, err := s.ctor(c)
	c.mu.Lock()
	defer c.mu.Unlock()
	s.building = false
	if err != nil {
		return nil, fmt.Errorf("sdk: building service %s (module %s): %w", id, s.module, err)
	}
	s.value, s.built = v, true
	return v, nil
}

// PanicError is a panic in module code, recovered at a host→module call (doc 03 §4).
type PanicError struct {
	Module string
	Value  any
}

func (e *PanicError) Error() string { return fmt.Sprintf("module %s panicked: %v", e.Module, e.Value) }

// Recover turns a panic into a *PanicError naming module, stored in *err. Use it deferred
// at each call into module code: defer sdk.Recover(module, &err).
func Recover(module string, err *error) {
	if v := recover(); v != nil {
		*err = &PanicError{Module: module, Value: v}
	}
}
