// Package staticmodules links the sdk modules into the binary that imports it (static mode,
// doc 03 §8): importing it for its side effect registers each module with ext.RegisterStatic.
// cmd/gopal imports it unless built with the gopal_dynamic tag, which leaves every sdk
// module to be loaded as a plugin. The host's own modules (system, user, block, help) are
// part of internal/site and are not listed here.
//
// Doc 03 has gopal-build generate this list (static_gen.go); it is written by hand until
// there are more modules.
package staticmodules

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/core/ext"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/automated_cron"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/ban"
)

func init() {
	ext.RegisterStatic("automated_cron", automated_cron.New)
	ext.RegisterStatic("ban", ban.New)
}
