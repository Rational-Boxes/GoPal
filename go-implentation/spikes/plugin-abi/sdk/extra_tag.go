//go:build gopal_spike_extra

package sdk

// ExtraTagged exists only when built with -tags gopal_spike_extra. It is used to
// show that a build-tag difference changes the ABI.
const ExtraTagged = true
