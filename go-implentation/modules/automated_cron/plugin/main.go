// Command plugin is the -buildmode=plugin shim of the automated_cron module (doc 03 §3): build it with
// `gopal-build module modules/automated_cron`. It is identical for every module apart from the import.
package main

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/automated_cron"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// GopalABI is stamped by gopal-build: -ldflags "-X main.GopalABI=<fingerprint>".
var GopalABI string

// GopalModule is the single entry point the host looks up.
func GopalModule() sdk.Module { return automated_cron.New() }

// main is never run: a plugin's main is ignored. It lets `go build ./...` build the package.
func main() {}
