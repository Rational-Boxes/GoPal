// Package sdk is a minimal stand-in for gopal/sdk (doc 03 §4). It has just enough
// registration API to answer the Spike A questions (doc 10, Stage 0). It is not the real SDK.
package sdk

import (
	"context"
	"fmt"
	"runtime/debug"
	"sync"
)

// APIVersion is part of the ABI surface: changing anything in this package changes the fingerprint.
const APIVersion = "0.1-spike"

// Module is what a plugin's GopalModule() returns.
type Module interface {
	Name() string
	Register(r *Registrar) error
}

// Controller is a named callable, like a Drupal _controller string.
type Controller func(ctx context.Context, arg string) (string, error)

type impl struct {
	module string
	fn     any
}

type serviceDef struct {
	module string
	ctor   func() any
}

// Registrar collects one module's registrations while a snapshot is built.
type Registrar struct {
	module      string
	hooks       map[string][]impl
	services    map[string]serviceDef
	controllers map[string]impl
}

// Controller registers a named controller.
func (r *Registrar) Controller(name string, c Controller) { r.controllers[name] = impl{r.module, c} }

// Hook is a typed hook handle; the defining package declares it with DefineHook.
type Hook[F any] struct{ name string }

// DefineHook declares a hook with implementation signature F.
func DefineHook[F any](name string) Hook[F] { return Hook[F]{name: name} }

// Implement registers fn as the current module's implementation of h.
func Implement[F any](r *Registrar, h Hook[F], fn F) {
	r.hooks[h.name] = append(r.hooks[h.name], impl{r.module, fn})
}

// Provide registers a lazily created service.
func Provide[T any](r *Registrar, id string, ctor func() T) {
	r.services[id] = serviceDef{r.module, func() any { return ctor() }}
}

// Kernel is an immutable snapshot of every enabled module's registrations.
type Kernel struct {
	Generation  int
	Modules     []string
	hooks       map[string][]impl
	services    map[string]serviceDef
	controllers map[string]impl

	mu   sync.Mutex
	inst map[string]any
}

// Build runs Register for every module and returns a new snapshot.
func Build(generation int, mods []Module) (*Kernel, error) {
	r := &Registrar{hooks: map[string][]impl{}, services: map[string]serviceDef{}, controllers: map[string]impl{}}
	k := &Kernel{Generation: generation, inst: map[string]any{}}
	for _, m := range mods {
		r.module = m.Name()
		if err := Safe(m.Name(), "Register", func() error { return m.Register(r) }); err != nil {
			return nil, err
		}
		k.Modules = append(k.Modules, m.Name())
	}
	k.hooks, k.services, k.controllers = r.hooks, r.services, r.controllers
	return k, nil
}

// PanicError is a recovered panic, attributed to a module.
type PanicError struct {
	Module, Op string
	Value      any
	Stack      string
}

func (e *PanicError) Error() string {
	return fmt.Sprintf("module %s panicked in %s: %v", e.Module, e.Op, e.Value)
}

// Safe runs f, turning a panic into a *PanicError that names the module.
func Safe(module, op string, f func() error) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = &PanicError{Module: module, Op: op, Value: p, Stack: string(debug.Stack())}
		}
	}()
	return f()
}

// Each calls every implementation of h in registration order. Failures and panics are collected.
func Each[F any](k *Kernel, h Hook[F], call func(module string, fn F) error) []error {
	var errs []error
	for _, im := range k.hooks[h.name] {
		fn, ok := im.fn.(F)
		if !ok {
			errs = append(errs, fmt.Errorf("module %s: hook %s implementation has type %T", im.module, h.name, im.fn))
			continue
		}
		if err := Safe(im.module, "hook "+h.name, func() error { return call(im.module, fn) }); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// Get returns a service from the snapshot, creating it on first use.
func Get[T any](k *Kernel, id string) (T, error) {
	var zero T
	def, ok := k.services[id]
	if !ok {
		return zero, fmt.Errorf("unknown service %q", id)
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	v, ok := k.inst[id]
	if !ok {
		if err := Safe(def.module, "service "+id, func() error { v = def.ctor(); return nil }); err != nil {
			return zero, err
		}
		k.inst[id] = v
	}
	t, ok := v.(T)
	if !ok {
		return zero, fmt.Errorf("service %q is %T, which does not implement %T", id, v, (*T)(nil))
	}
	return t, nil
}

// Call invokes a named controller with panic recovery.
func (k *Kernel) Call(ctx context.Context, name, arg string) (string, error) {
	im, ok := k.controllers[name]
	if !ok {
		return "", fmt.Errorf("no controller %q", name)
	}
	var out string
	err := Safe(im.module, "controller "+name, func() error {
		var err error
		out, err = im.fn.(Controller)(WithKernel(ctx, k), arg)
		return err
	})
	return out, err
}

type kernelKey struct{}

// WithKernel pins a snapshot into a request context.
func WithKernel(ctx context.Context, k *Kernel) context.Context {
	return context.WithValue(ctx, kernelKey{}, k)
}

// KernelFrom returns the snapshot pinned into ctx.
func KernelFrom(ctx context.Context) *Kernel { return ctx.Value(kernelKey{}).(*Kernel) }
