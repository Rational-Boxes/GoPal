// Package alpha is spike module A: it defines a hook and provides a service.
package alpha

import (
	"context"
	"strings"
	"sync/atomic"

	"github.com/Rational-Boxes/GoPal/go-implentation/spikes/pluginabi/modules/alpha/api"
	"github.com/Rational-Boxes/GoPal/go-implentation/spikes/pluginabi/sdk"
)

type module struct{}

// New returns the module.
func New() sdk.Module { return module{} }

func (module) Name() string { return "alpha" }

func (module) Register(r *sdk.Registrar) error {
	sdk.Provide(r, api.CounterService, func() api.Counter { return &counter{} })
	sdk.Implement(r, api.HookGreeting, func(ctx context.Context, name string) (string, error) {
		return "alpha says hello " + name, nil
	})
	r.Controller("alpha.greet_all", greetAll)
	return nil
}

// greetAll invokes every module's HookGreeting implementation.
func greetAll(ctx context.Context, name string) (string, error) {
	var out []string
	errs := sdk.Each(sdk.KernelFrom(ctx), api.HookGreeting,
		func(module string, fn func(context.Context, string) (string, error)) error {
			s, err := fn(ctx, name)
			if err == nil {
				out = append(out, s)
			}
			return err
		})
	for _, e := range errs {
		out = append(out, "ERROR: "+e.Error())
	}
	return strings.Join(out, " | "), nil
}

type counter struct{ n atomic.Int64 }

func (c *counter) Inc() int64 { return c.n.Add(1) }
