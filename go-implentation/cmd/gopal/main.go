// Command gopal is the Gopal host binary (doc 02 §3).
package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/Rational-Boxes/GoPal/go-implentation/internal/buildinfo"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Printf("gopal %s (sdk %s, Drupal %s equivalent, %s %s/%s, abi %s)\n",
			buildinfo.Version, sdk.APIVersion, buildinfo.DrupalEquivalent,
			runtime.Version(), runtime.GOOS, runtime.GOARCH, buildinfo.ABI)
		return
	}
	fmt.Fprintln(os.Stderr, "usage: gopal version   (more commands arrive with Stage 1+)")
	os.Exit(2)
}
