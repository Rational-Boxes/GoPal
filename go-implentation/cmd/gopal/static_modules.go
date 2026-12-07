//go:build !gopal_dynamic

package main

// The sdk modules compiled into the binary (static mode, doc 03 §8). Building with
// -tags gopal_dynamic (gopal-build host -tags gopal_dynamic) leaves them out, so that they
// are loaded from -plugin-dir instead.
import _ "github.com/Rational-Boxes/GoPal/go-implentation/internal/staticmodules"
