// Package buildinfo holds values stamped into the host at build time by gopal-build.
package buildinfo

// Stamped with -ldflags "-X …/internal/buildinfo.Version=… -X …/internal/buildinfo.ABI=…".
var (
	Version = "dev"
	ABI     = "unset"
)

// DrupalEquivalent is the Drupal release whose behaviour Gopal reproduces (doc 00).
const DrupalEquivalent = "11.4.14"
