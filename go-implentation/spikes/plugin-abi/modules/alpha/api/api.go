// Package api is alpha's public surface. Other modules import it; it ends up
// compiled into several .so files and must be identical in each (doc 03 §6).
package api

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/spikes/pluginabi/sdk"
)

// HookGreeting is defined by alpha and may be implemented by any module.
var HookGreeting = sdk.DefineHook[func(ctx context.Context, name string) (string, error)]("greeting")

// CounterService is the ID of a service alpha provides.
const CounterService = "alpha.counter"

// Counter is the interface of alpha's counter service. Another plugin type-asserts to it,
// which only works if both plugins agree on this package's identity.
type Counter interface{ Inc() int64 }
