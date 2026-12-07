// Command gopal-build is the module build pipeline (doc 03 §5). Run it from the Go module
// (go-implentation) with the toolchain go.mod names and cgo:
//
//	gopal-build host   [-o gopal] [-tags T] [-trimpath=false] [-version V]
//	gopal-build module [-o dist/modules] [-tags T] [-trimpath=false] [-version V] DIR
//	gopal-build middleware [-o dist/modules] [-tags T] [-trimpath=false] [-version V] DIR
//	gopal-build abi    [-tags T] [-trimpath=false]
//
// host builds cmd/gopal stamped with the ABI fingerprint; module builds DIR (modules/ban) as
// a Go plugin, DIR/plugin, into OUT/<name>/<name>.so with its manifest <name>.module.json;
// middleware builds a server-tier middleware plugin (doc 13 §4) the same way, with a manifest
// of kind "middleware"; abi prints the fingerprint. A module loads only into a host built with the same -tags and
// -trimpath from the same sources. -tags gopal_dynamic builds a host with no sdk module
// compiled in, so that every one is loaded as a plugin.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/ext"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/gopalbuild"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	var o gopalbuild.Options
	fs.StringVar(&o.Tags, "tags", "", "build tags (comma-separated), the same for the host and its modules")
	fs.BoolVar(&o.Trimpath, "trimpath", true, "build with -trimpath")
	fs.StringVar(&o.Version, "version", "", "release version stamped into the host and manifests")
	ctx := context.Background()
	var err error
	switch os.Args[1] {
	case "host":
		out := fs.String("o", "gopal", "output binary")
		_ = fs.Parse(os.Args[2:])
		var abi string
		if abi, err = gopalbuild.BuildHost(ctx, o, *out); err == nil {
			fmt.Printf("built %s (abi %s)\n", *out, abi)
		}
	case "module", "middleware":
		out := fs.String("o", "dist/modules", "plugin directory")
		_ = fs.Parse(os.Args[2:])
		if fs.NArg() != 1 {
			usage()
		}
		build := gopalbuild.BuildModule
		if os.Args[1] == "middleware" {
			build = gopalbuild.BuildMiddleware
		}
		var m *ext.Manifest
		if m, err = build(ctx, o, fs.Arg(0), *out); err == nil {
			fmt.Printf("built %s and %s (abi %s)\n", ext.PluginPath(*out, m.Name), ext.ManifestPath(*out, m.Name), m.ABI)
		}
	case "abi":
		_ = fs.Parse(os.Args[2:])
		var abi string
		if abi, err = gopalbuild.Fingerprint(ctx, o); err == nil {
			fmt.Println(abi)
		}
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gopal-build:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: gopal-build host [-o FILE] | module [-o DIR] MODULE_DIR | middleware [-o DIR] DIR | abi   (flags: -tags, -trimpath, -version)")
	os.Exit(2)
}
