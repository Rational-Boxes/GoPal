// Package beta is spike module B: it implements alpha's hook and uses alpha's service
// through alpha's api package, across the plugin boundary.
package beta

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/spikes/pluginabi/modules/alpha/api"
	"github.com/Rational-Boxes/GoPal/go-implentation/spikes/pluginabi/sdk"
)

type module struct{}

// New returns the module.
func New() sdk.Module { return module{} }

func (module) Name() string { return "beta" }

func (module) Register(r *sdk.Registrar) error {
	sdk.Implement(r, api.HookGreeting, func(ctx context.Context, name string) (string, error) {
		if name == "panic" {
			panic("beta was asked to panic")
		}
		c, err := sdk.Get[api.Counter](sdk.KernelFrom(ctx), api.CounterService)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("beta(%s) greets %s; alpha counter=%d", Version, name, c.Inc()), nil
	})
	r.Controller("beta.version", func(context.Context, string) (string, error) { return Version, nil })
	r.Controller("beta.panic", func(context.Context, string) (string, error) { panic("controller panic") })
	r.Controller("beta.slow", func(ctx context.Context, ms string) (string, error) {
		n, _ := strconv.Atoi(ms)
		time.Sleep(time.Duration(n) * time.Millisecond)
		return "slept " + ms + "ms in " + Version, nil
	})
	// A panic in a goroutine the module starts itself cannot be recovered by the host.
	r.Controller("beta.goroutine_panic", func(context.Context, string) (string, error) {
		go func() { panic("panic in a module goroutine") }()
		time.Sleep(time.Second)
		return "unreachable", nil
	})
	return nil
}
