// Command plugin is the -buildmode=plugin shim for module alpha (doc 03 §3).
package main

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/spikes/pluginabi/modules/alpha"
	"github.com/Rational-Boxes/GoPal/go-implentation/spikes/pluginabi/sdk"
)

// GopalABI is stamped by build.sh with -ldflags "-X main.GopalABI=<fingerprint>".
var GopalABI string

// GopalModule is the single entry point the host looks up.
func GopalModule() sdk.Module { return alpha.New() }
