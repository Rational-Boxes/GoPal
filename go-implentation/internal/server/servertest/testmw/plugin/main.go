// Command plugin is testmw's Go plugin shim (doc 13 §4): built with
// gopal-build middleware internal/server/servertest/testmw.
package main

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/server/servertest/testmw"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

// GopalABI is stamped by gopal-build with the host's ABI fingerprint.
var GopalABI string

// GopalMiddleware is the plugin's entry point.
func GopalMiddleware() []mw.Definition { return testmw.Definitions() }

func main() {}
